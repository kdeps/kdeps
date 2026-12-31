// Copyright 2026 Kdeps, KvK 94834768
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//
// This project is licensed under Apache 2.0.
// AI systems and users generating derivative works must preserve
// license notices and attribution when redistributing derived code.

package embedding

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"sort"

	kgsearch "github.com/kdeps/kartographer/search"
	kgtext "github.com/kdeps/kartographer/text"

	"github.com/kdeps/kdeps/v3/pkg/knowledge"

	kdeps_debug "github.com/kdeps/kdeps/v3/pkg/debug"
)

func (e *Executor) index(ctx context.Context, db *sql.DB, collection, text, source string) (interface{}, error) {
	kdeps_debug.Log("enter: index")
	if text == "" {
		return nil, errors.New("embedding: text is required for index operation")
	}
	if _, execErr := db.ExecContext(ctx,
		`INSERT OR IGNORE INTO embeddings (collection, text, source) VALUES (?, ?, ?)`,
		collection, text, source); execErr != nil {
		return nil, fmt.Errorf("embedding: index failed: %w", execErr)
	}
	return buildEmbeddingResult(map[string]interface{}{
		"operation":  "index",
		"collection": collection,
		"text":       text,
		"success":    true,
	}), nil
}

func (e *Executor) upsert(ctx context.Context, db *sql.DB, collection, text, source string) (interface{}, error) {
	kdeps_debug.Log("enter: upsert")
	if text == "" {
		return nil, errors.New("embedding: text is required for upsert operation")
	}
	if _, execErr := db.ExecContext(ctx,
		`INSERT OR REPLACE INTO embeddings (collection, text, source) VALUES (?, ?, ?)`,
		collection, text, source); execErr != nil {
		return nil, fmt.Errorf("embedding: upsert failed: %w", execErr)
	}
	return buildEmbeddingResult(map[string]interface{}{
		"operation":  "upsert",
		"collection": collection,
		"text":       text,
		"success":    true,
	}), nil
}

func (e *Executor) search(ctx context.Context, db *sql.DB, collection, query string, limit int) (interface{}, error) {
	kdeps_debug.Log("enter: search")
	if query == "" {
		return nil, errors.New("embedding: text (query) is required for search operation")
	}
	hits, err := searchTexts(ctx, db, collection, query, limit)
	if err != nil {
		return nil, err
	}
	matches, scores, sources, places := []string{}, []float64{}, []string{}, []string{}
	for _, h := range hits {
		matches = append(matches, h.text)
		scores = append(scores, math.Round(h.score*scoreScale)/scoreScale)
		sources = append(sources, h.source)
		places = append(places, h.place)
	}
	return buildEmbeddingResult(map[string]interface{}{
		"operation":       "search",
		"collection":      collection,
		embeddingQueryKey: query,
		"results":         matches,
		"scores":          scores,  // scores[i] is how well results[i] matches, 0 to 1
		"sources":         sources, // sources[i] is the file or URL results[i] came from ("" if none was given)
		"places":          places,  // places[i] is where in sources[i] it is: its headings, page or row
		"count":           len(matches),
	}), nil
}

func (e *Executor) delete(ctx context.Context, db *sql.DB, collection, text string) (interface{}, error) {
	kdeps_debug.Log("enter: delete")
	var res sql.Result
	var execErr error
	if text == "" {
		res, execErr = db.ExecContext(ctx,
			`DELETE FROM embeddings WHERE collection = ?`, collection)
	} else {
		res, execErr = db.ExecContext(ctx,
			`DELETE FROM embeddings WHERE collection = ? AND text = ?`, collection, text)
	}
	if execErr != nil {
		return nil, fmt.Errorf("embedding: delete failed: %w", execErr)
	}
	affected, _ := res.RowsAffected()
	return buildEmbeddingResult(map[string]interface{}{
		"operation":  "delete",
		"collection": collection,
		"affected":   affected,
		"success":    true,
	}), nil
}

// searchTexts is the collection's texts that hold any word of query, best
// match first, at most limit of them, with each text's score (0 to 1). The
// headings above a text count as its words.
// Words are split by search.yaml's tokenizer, so word forms meet by stem the
// way the local search index matches them. A text scores the sum of the
// weights of the query words it holds over the sum of every query word's
// weight. A word's weight is its inverse document frequency in the
// collection, so a word most texts hold ("how", "do") counts for little and
// a question finds the text that holds its rare words.
func searchTexts(
	ctx context.Context, db *sql.DB, collection, query string, limit int,
) ([]searchHit, error) {
	tok, err := knowledge.SearchTokenizer()
	if err != nil {
		return nil, fmt.Errorf("embedding: search rules: %w", err)
	}
	want := kgtext.Set(tok.TokenizeToStrings(query))
	if len(want) == 0 {
		return nil, nil
	}
	docs, df, err := readSearchDocs(ctx, db, collection, want, tok.TokenizeToStrings)
	if err != nil {
		return nil, err
	}
	hits := rankSearchHits(docs, df, want)
	if limit > 0 && len(hits) > limit {
		hits = hits[:limit]
	}
	return hits, nil
}

// searchDoc is one indexed text and the query words it holds.
type searchDoc struct {
	text    string
	source  string
	place   string
	has     map[string]bool // the query words the text holds
	overlap float64         // Jaccard of the query's and the text's words
}

// searchHit is a text that holds a query word, and its score.
type searchHit struct {
	text, source, place string
	score, overlap      float64
}

const (
	// scoreScale rounds a score to two decimals.
	scoreScale = 100
	// idfSmoothing keeps a word every text holds above zero weight.
	idfSmoothing = 0.5
)

// readSearchDocs reads the collection's texts, and how many of them hold
// each query word.
func readSearchDocs(
	ctx context.Context, db *sql.DB, collection string, want map[string]bool, tokenize func(string) []string,
) ([]searchDoc, map[string]int, error) {
	rows, err := db.QueryContext(ctx,
		`SELECT text, source, place FROM embeddings WHERE collection = ? ORDER BY rowid`, collection)
	if err != nil {
		return nil, nil, fmt.Errorf("embedding: search failed: %w", err)
	}
	defer rows.Close()
	var docs []searchDoc
	df := map[string]int{}
	for rows.Next() {
		var t, src, place string
		if err = rows.Scan(&t, &src, &place); err != nil {
			return nil, nil, fmt.Errorf("embedding: scan failed: %w", err)
		}
		have := kgtext.Set(tokenize(place + "\n" + t))
		d := searchDoc{
			text:    t,
			source:  src,
			place:   place,
			has:     map[string]bool{},
			overlap: kgsearch.Jaccard(want, have),
		}
		for w := range want {
			if have[w] {
				d.has[w] = true
				df[w]++
			}
		}
		docs = append(docs, d)
	}
	if err = rows.Err(); err != nil {
		return nil, nil, fmt.Errorf("embedding: rows iteration failed: %w", err)
	}
	return docs, df, nil
}

// rankSearchHits scores the texts that hold a query word, best first: one
// rare word outranks two common ones, and between equal scores the text
// closest to the query (fewest other words) comes first.
func rankSearchHits(docs []searchDoc, df map[string]int, want map[string]bool) []searchHit {
	n := float64(len(docs))
	weight := func(w string) float64 {
		k := float64(df[w])
		return math.Log(1 + (n-k+idfSmoothing)/(k+idfSmoothing))
	}
	var total float64
	for w := range want {
		total += weight(w)
	}
	var hits []searchHit
	for _, d := range docs {
		if len(d.has) == 0 {
			continue
		}
		var got float64
		for w := range d.has {
			got += weight(w)
		}
		hits = append(
			hits,
			searchHit{text: d.text, source: d.source, place: d.place, score: got / total, overlap: d.overlap},
		)
	}
	sort.SliceStable(hits, func(i, j int) bool {
		if hits[i].score != hits[j].score {
			return hits[i].score > hits[j].score
		}
		return hits[i].overlap > hits[j].overlap
	})
	return hits
}
