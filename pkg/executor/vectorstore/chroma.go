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

package vectorstore

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/google/uuid"
	lcemb "github.com/tmc/langchaingo/embeddings"
	"github.com/tmc/langchaingo/schema"
	lcvectorstores "github.com/tmc/langchaingo/vectorstores"

	"github.com/kdeps/kdeps/v3/pkg/domain"
)

// chromaCollectionsPath is the v2 API of a Chroma server, with the tenant and the database
// that a server has from the start.
const chromaCollectionsPath = "/api/v2/tenants/default_tenant/databases/default_database/collections"

// chromaStore implements vectorstores.VectorStore with the v2 REST API of Chroma.
// The Chroma client of langchaingo uses the v1 API, which Chroma 1.0 removed.
type chromaStore struct {
	baseURL    string
	collection string
	embedder   lcemb.Embedder
	client     *http.Client
}

var _ lcvectorstores.VectorStore = (*chromaStore)(nil)

func newChromaStore(cfg *domain.VectorStoreConfig, url string, embedder lcemb.Embedder) *chromaStore {
	return &chromaStore{
		baseURL:    strings.TrimSuffix(url, "/"),
		collection: cfg.Collection,
		embedder:   embedder,
		client:     http.DefaultClient,
	}
}

// collectionID gives the id of the collection. The server makes the collection when it is not there.
func (s *chromaStore) collectionID(ctx context.Context) (string, error) {
	body, err := s.post(ctx, s.baseURL+chromaCollectionsPath, map[string]interface{}{
		"name":          s.collection,
		"get_or_create": true,
	})
	if err != nil {
		return "", err
	}
	var answer struct {
		ID string `json:"id"`
	}
	if unmarshalErr := json.Unmarshal(body, &answer); unmarshalErr != nil || answer.ID == "" {
		return "", fmt.Errorf("vectorstore chroma: the server gave no collection id: %s", string(body))
	}
	return answer.ID, nil
}

func (s *chromaStore) AddDocuments(
	ctx context.Context,
	docs []schema.Document,
	_ ...lcvectorstores.Option,
) ([]string, error) {
	if len(docs) == 0 {
		return nil, nil
	}
	texts := make([]string, len(docs))
	ids := make([]string, len(docs))
	metadatas := make([]map[string]interface{}, len(docs))
	for i, d := range docs {
		texts[i] = d.PageContent
		ids[i] = uuid.NewString()
		if len(d.Metadata) > 0 { // the server refuses an empty object, and accepts null
			metadatas[i] = d.Metadata
		}
	}
	vectors, embedErr := s.embedder.EmbedDocuments(ctx, texts)
	if embedErr != nil {
		return nil, fmt.Errorf("chroma add_documents: embed: %w", embedErr)
	}
	if len(vectors) != len(docs) {
		return nil, errors.New("chroma: embedder returned wrong number of vectors")
	}
	id, err := s.collectionID(ctx)
	if err != nil {
		return nil, err
	}
	_, err = s.post(ctx, s.baseURL+chromaCollectionsPath+"/"+id+"/add", map[string]interface{}{
		"ids":        ids,
		"embeddings": vectors,
		"documents":  texts,
		"metadatas":  metadatas,
	})
	if err != nil {
		return nil, err
	}
	return ids, nil
}

func (s *chromaStore) SimilaritySearch(
	ctx context.Context,
	query string,
	numDocuments int,
	_ ...lcvectorstores.Option,
) ([]schema.Document, error) {
	vector, embedErr := embedQuery(ctx, s.embedder, "chroma", query)
	if embedErr != nil {
		return nil, embedErr
	}
	id, err := s.collectionID(ctx)
	if err != nil {
		return nil, err
	}
	body, err := s.post(ctx, s.baseURL+chromaCollectionsPath+"/"+id+"/query", map[string]interface{}{
		"query_embeddings": [][]float32{vector},
		"n_results":        normalizeTopK(numDocuments),
		"include":          []string{"documents", "metadatas", "distances"},
	})
	if err != nil {
		return nil, err
	}
	var answer struct {
		Documents [][]string                 `json:"documents"`
		Metadatas [][]map[string]interface{} `json:"metadatas"`
		Distances [][]float32                `json:"distances"`
	}
	if unmarshalErr := json.Unmarshal(body, &answer); unmarshalErr != nil {
		return nil, fmt.Errorf("vectorstore chroma: parse the search answer: %w", unmarshalErr)
	}
	if len(answer.Documents) == 0 {
		return []schema.Document{}, nil
	}
	docs := make([]schema.Document, len(answer.Documents[0]))
	for i, text := range answer.Documents[0] {
		docs[i] = schema.Document{PageContent: text, Metadata: map[string]interface{}{}}
		if len(answer.Metadatas) > 0 && i < len(answer.Metadatas[0]) && answer.Metadatas[0][i] != nil {
			docs[i].Metadata = answer.Metadatas[0][i]
		}
		if len(answer.Distances) > 0 && i < len(answer.Distances[0]) {
			docs[i].Score = 1 / (1 + answer.Distances[0][i])
		}
	}
	return docs, nil
}

// post sends a JSON body and gives the answer body. A status that is not 200 or 201 is an error.
func (s *chromaStore) post(ctx context.Context, url string, payload interface{}) ([]byte, error) {
	data, marshalErr := json.Marshal(payload)
	if marshalErr != nil {
		return nil, fmt.Errorf("vectorstore chroma: %w", marshalErr)
	}
	req, reqErr := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(data))
	if reqErr != nil {
		return nil, fmt.Errorf("vectorstore chroma: %w", reqErr)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, doErr := s.client.Do(req)
	if doErr != nil {
		return nil, fmt.Errorf("vectorstore chroma: %w", doErr)
	}
	defer resp.Body.Close()
	body, readErr := io.ReadAll(resp.Body)
	if readErr != nil {
		return nil, fmt.Errorf("vectorstore chroma: read the answer: %w", readErr)
	}
	switch resp.StatusCode {
	case http.StatusOK, http.StatusCreated:
		return body, nil
	case http.StatusNotFound, http.StatusGone, http.StatusMethodNotAllowed:
		return nil, fmt.Errorf(
			"vectorstore chroma: status %d from %s (kdeps needs a Chroma server with the v2 API): %s",
			resp.StatusCode, url, string(body),
		)
	default:
		return nil, fmt.Errorf("vectorstore chroma: status %d: %s", resp.StatusCode, string(body))
	}
}
