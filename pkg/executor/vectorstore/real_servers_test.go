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
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tmc/langchaingo/schema"

	"github.com/kdeps/kdeps/v3/pkg/domain"
)

// These tests keep the faults that a run against real servers showed (2027-01-01).

type recordedCall struct {
	method, path, query, body string
}

// recorder is a test server that keeps each call and answers with what answer gives.
func recorder(t *testing.T, answer func(r *http.Request) (int, string)) (*httptest.Server, func() []recordedCall) {
	t.Helper()
	var mu sync.Mutex
	var calls []recordedCall
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		mu.Lock()
		calls = append(calls, recordedCall{r.Method, r.URL.Path, r.URL.RawQuery, string(body)})
		mu.Unlock()
		status, text := answer(r)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(text))
	}))
	t.Cleanup(srv.Close)
	return srv, func() []recordedCall {
		mu.Lock()
		defer mu.Unlock()
		return append([]recordedCall(nil), calls...)
	}
}

func threeNumbers() *stubVectorEmbedder {
	return &stubVectorEmbedder{vectors: [][]float32{{0.1, 0.2, 0.3}}}
}

// The embedding call must name the model of the step. It named text-embedding-ada-002 for each model.
func TestBuildEmbedder_SendsTheModelOfTheStep(t *testing.T) {
	srv, calls := recorder(t, func(*http.Request) (int, string) {
		return http.StatusOK, `{"data":[{"embedding":[0.1,0.2,0.3],"index":0}]}`
	})
	embedder, err := buildEmbedder(t.Context(), &domain.VectorStoreConfig{
		EmbedBackend: "ollama", EmbedModel: "all-minilm", EmbedBaseURL: srv.URL,
	})
	require.NoError(t, err)
	_, err = embedder.EmbedQuery(t.Context(), "hello")
	require.NoError(t, err)
	require.Len(t, calls(), 1)
	assert.Contains(t, calls()[0].body, `"model":"all-minilm"`)
}

// pgvector, MariaDB, Dolt and MongoDB refuse a collection name with each call ("unsupported options").
func TestCollectionOptions(t *testing.T) {
	for _, provider := range []string{"pgvector", "postgres", "alloydb", "mariadb", "mysql", "dolt", "mongodb"} {
		assert.Empty(t, collectionOptions(&domain.VectorStoreConfig{Provider: provider, Collection: "docs"}), provider)
	}
	for _, provider := range []string{"", "qdrant", "pinecone", "redis"} {
		assert.Len(t, collectionOptions(&domain.VectorStoreConfig{Provider: provider, Collection: "docs"}), 1, provider)
	}
}

func TestWithMultiStatements(t *testing.T) {
	assert.Equal(t, "u:p@tcp(h:3306)/db?multiStatements=true", withMultiStatements("u:p@tcp(h:3306)/db"))
	assert.Equal(t, "u:p@tcp(h)/db?tls=true&multiStatements=true", withMultiStatements("u:p@tcp(h)/db?tls=true"))
	assert.Equal(t, "u:p@tcp(h)/db?multiStatements=false", withMultiStatements("u:p@tcp(h)/db?multiStatements=false"))
}

func TestEmbeddingSize(t *testing.T) {
	size, err := embeddingSize(t.Context(), threeNumbers())
	require.NoError(t, err)
	assert.Equal(t, 3, size)
	_, err = embeddingSize(t.Context(), &stubVectorEmbedder{err: assert.AnError})
	require.Error(t, err)
}

// A Qdrant server with no such collection gave "Collection `docs` doesn't exist".
func TestEnsureQdrantCollection_MakesAMissingCollection(t *testing.T) {
	srv, calls := recorder(t, func(r *http.Request) (int, string) {
		if r.Method == http.MethodGet {
			return http.StatusNotFound, `{"status":{"error":"Not found"}}`
		}
		return http.StatusOK, `{"result":true}`
	})
	cfg := &domain.VectorStoreConfig{URL: srv.URL + "/", Collection: "docs", APIKey: "k"}
	require.NoError(t, ensureQdrantCollection(t.Context(), cfg, threeNumbers()))
	got := calls()
	require.Len(t, got, 2)
	assert.Equal(t, http.MethodPut, got[1].method)
	assert.Equal(t, "/collections/docs", got[1].path)
	assert.JSONEq(t, `{"vectors":{"size":3,"distance":"Cosine"}}`, got[1].body)
}

func TestEnsureQdrantCollection_LeavesACollectionThatIsThere(t *testing.T) {
	srv, calls := recorder(t, func(*http.Request) (int, string) { return http.StatusOK, `{}` })
	cfg := &domain.VectorStoreConfig{URL: srv.URL, Collection: "docs"}
	require.NoError(t, ensureQdrantCollection(t.Context(), cfg, threeNumbers()))
	assert.Len(t, calls(), 1)
}

func TestEnsureQdrantCollection_Errors(t *testing.T) {
	srv, _ := recorder(t, func(r *http.Request) (int, string) {
		if r.Method == http.MethodGet {
			return http.StatusNotFound, `{}`
		}
		return http.StatusBadRequest, `{"status":{"error":"bad"}}`
	})
	cfg := &domain.VectorStoreConfig{URL: srv.URL, Collection: "docs"}
	err := ensureQdrantCollection(t.Context(), cfg, threeNumbers())
	require.Error(t, err)
	assert.Contains(t, err.Error(), "create collection docs")
	require.Error(t, ensureQdrantCollection(t.Context(), cfg, &stubVectorEmbedder{err: assert.AnError}))
	cfg.URL = "http://127.0.0.1:1"
	require.Error(t, ensureQdrantCollection(t.Context(), cfg, threeNumbers()))
}

// OpenSearch stored the vectors as plain numbers ("Field 'vector' is not knn_vector type").
func TestOpenSearchStore_MakesTheIndexWithAVectorField(t *testing.T) {
	srv, calls := recorder(t, func(r *http.Request) (int, string) {
		if r.Method == http.MethodHead {
			return http.StatusNotFound, ``
		}
		return http.StatusOK, `{"errors":false}`
	})
	store, err := newOpenSearchStore(&domain.VectorStoreConfig{
		Provider: "opensearch", URL: srv.URL, Collection: "docs",
	}, threeNumbers())
	require.NoError(t, err)
	_, err = store.AddDocuments(t.Context(), []schema.Document{{PageContent: "a"}})
	require.NoError(t, err)
	got := calls()
	require.Len(t, got, 3)
	assert.Equal(t, http.MethodPut, got[1].method)
	assert.Equal(t, "/docs", got[1].path)
	assert.Contains(t, got[1].body, `"type":"knn_vector"`)
	assert.Contains(t, got[1].body, `"dimension":3`)
	assert.Equal(t, "refresh=true", got[2].query)
}

// Elasticsearch has its own field type and its own search form ("[knn] unknown field [vector]").
func TestOpenSearchStore_Elasticsearch(t *testing.T) {
	srv, calls := recorder(t, func(r *http.Request) (int, string) {
		switch {
		case r.Method == http.MethodHead:
			return http.StatusNotFound, ``
		case strings.HasSuffix(r.URL.Path, "/_search"):
			return http.StatusOK, `{"hits":{"hits":[{"_score":0.9,"_source":{"text":"a","meta":{"source":"x"}}}]}}`
		default:
			return http.StatusOK, `{"errors":false}`
		}
	})
	store, err := newOpenSearchStore(&domain.VectorStoreConfig{
		Provider: "elasticsearch", URL: srv.URL, Collection: "docs",
	}, threeNumbers())
	require.NoError(t, err)
	_, err = store.AddDocuments(t.Context(), []schema.Document{{PageContent: "a"}})
	require.NoError(t, err)
	docs, err := store.SimilaritySearch(t.Context(), "q", 2)
	require.NoError(t, err)
	require.Len(t, docs, 1)
	assert.Equal(t, "x", docs[0].Metadata["source"])
	got := calls()
	assert.Contains(t, got[1].body, `"type":"dense_vector"`)
	var search map[string]interface{}
	require.NoError(t, json.Unmarshal([]byte(got[3].body), &search))
	knn := search["knn"].(map[string]interface{})
	assert.Equal(t, "vector", knn["field"])
	assert.InDelta(t, 20, knn["num_candidates"], 0)
}

func TestOpenSearchStore_IndexAndBulkErrors(t *testing.T) {
	refuse := func(status int, bulk string) error {
		srv, _ := recorder(t, func(r *http.Request) (int, string) {
			switch r.Method {
			case http.MethodHead:
				return http.StatusNotFound, ``
			case http.MethodPut:
				return status, `{"error":"no"}`
			default:
				return http.StatusOK, bulk
			}
		})
		store, err := newOpenSearchStore(&domain.VectorStoreConfig{URL: srv.URL, Collection: "docs"}, threeNumbers())
		require.NoError(t, err)
		_, err = store.AddDocuments(t.Context(), []schema.Document{{PageContent: "a"}})
		return err
	}
	err := refuse(http.StatusBadRequest, `{}`)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "create index docs")
	err = refuse(http.StatusOK, `{"errors":true,"items":[]}`)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "refused documents")
}

func chromaServer(t *testing.T) (*httptest.Server, func() []recordedCall) {
	t.Helper()
	return recorder(t, func(r *http.Request) (int, string) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/collections"):
			return http.StatusOK, `{"id":"c-1","name":"docs"}`
		case strings.HasSuffix(r.URL.Path, "/c-1/add"):
			return http.StatusCreated, `{}`
		case strings.HasSuffix(r.URL.Path, "/c-1/query"):
			return http.StatusOK, `{"documents":[["a","b"]],"metadatas":[[{"source":"x"},null]],"distances":[[0.5,1]]}`
		default:
			return http.StatusNotFound, `{}`
		}
	})
}

// A Chroma server from 1.0 has only the v2 API ("410 Gone" with the v1 client).
func TestChromaStore_AddAndSearch(t *testing.T) {
	srv, calls := chromaServer(t)
	store := newChromaStore(&domain.VectorStoreConfig{Collection: "docs"}, srv.URL+"/", threeNumbers())

	ids, err := store.AddDocuments(t.Context(), []schema.Document{
		{PageContent: "a", Metadata: map[string]interface{}{"source": "x"}},
		{PageContent: "b"},
	})
	require.NoError(t, err)
	assert.Len(t, ids, 2)
	got := calls()
	require.Len(t, got, 2)
	assert.Equal(t, chromaCollectionsPath, got[0].path)
	assert.JSONEq(t, `{"name":"docs","get_or_create":true}`, got[0].body)
	assert.Contains(t, got[1].body, `"metadatas":[{"source":"x"},null]`)
	assert.Contains(t, got[1].body, `"embeddings":[[0.1,0.2,0.3],[0.1,0.2,0.3]]`)

	docs, err := store.SimilaritySearch(t.Context(), "q", 2)
	require.NoError(t, err)
	require.Len(t, docs, 2)
	assert.Equal(t, "a", docs[0].PageContent)
	assert.Equal(t, "x", docs[0].Metadata["source"])
	assert.Empty(t, docs[1].Metadata)
	assert.InDelta(t, 0.5, docs[1].Score, 0.001)

	none, err := store.AddDocuments(t.Context(), nil)
	require.NoError(t, err)
	assert.Nil(t, none)
}

func TestChromaStore_Errors(t *testing.T) {
	answerWith := func(status int, text string) *chromaStore {
		srv, _ := recorder(t, func(*http.Request) (int, string) { return status, text })
		return newChromaStore(&domain.VectorStoreConfig{Collection: "docs"}, srv.URL, threeNumbers())
	}
	docs := []schema.Document{{PageContent: "a"}}

	_, err := answerWith(http.StatusGone, `{}`).AddDocuments(t.Context(), docs)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "v2 API")

	_, err = answerWith(http.StatusInternalServerError, `no`).SimilaritySearch(t.Context(), "q", 1)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "status 500")

	_, err = answerWith(http.StatusOK, `{}`).AddDocuments(t.Context(), docs)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no collection id")

	store := answerWith(http.StatusOK, `{"id":"c-1"}`)
	found, err := store.SimilaritySearch(t.Context(), "q", 1)
	require.NoError(t, err)
	assert.Empty(t, found)

	store.embedder = &stubVectorEmbedder{err: assert.AnError}
	_, err = store.AddDocuments(t.Context(), docs)
	require.Error(t, err)
	_, err = store.SimilaritySearch(t.Context(), "q", 1)
	require.Error(t, err)

	store.embedder = &wrongCountEmbedder{}
	_, err = store.AddDocuments(t.Context(), []schema.Document{{PageContent: "a"}, {PageContent: "b"}})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "wrong number of vectors")
}

func TestChromaStore_SearchAnswerThatIsNotJSON(t *testing.T) {
	srv, _ := recorder(t, func(r *http.Request) (int, string) {
		if strings.HasSuffix(r.URL.Path, "/query") {
			return http.StatusOK, `not json`
		}
		return http.StatusOK, `{"id":"c-1"}`
	})
	store := newChromaStore(&domain.VectorStoreConfig{Collection: "docs"}, srv.URL, threeNumbers())
	_, err := store.SimilaritySearch(t.Context(), "q", 1)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "parse the search answer")
}

// A Weaviate search gave the text of a document and not its metadata.
func TestWeaviateStore_SearchAsksForTheMetadata(t *testing.T) {
	srv, calls := recorder(t, func(r *http.Request) (int, string) {
		if strings.HasPrefix(r.URL.Path, "/v1/schema/") {
			return http.StatusOK, `{"class":"Docs","properties":[
				{"name":"text","dataType":["text"]},
				{"name":"source","dataType":["text"]},
				{"name":"pages","dataType":["int[]"]},
				{"name":"owner","dataType":["Person"]},
				{"name":"place","dataType":["geoCoordinates"]}]}`
		}
		return http.StatusOK, `{"data":{"Get":{"Docs":[{"text":"a","source":"manual","_additional":{"distance":0.2}}]}}}`
	})
	store, err := newWeaviateStore(&domain.VectorStoreConfig{URL: srv.URL, Collection: "docs"}, threeNumbers())
	require.NoError(t, err)
	docs, err := store.SimilaritySearch(t.Context(), "q", 1)
	require.NoError(t, err)
	require.Len(t, docs, 1)
	assert.Equal(t, "manual", docs[0].Metadata["source"])
	got := calls()
	assert.Equal(t, "/v1/schema/Docs", got[0].path)
	assert.Contains(t, got[1].body, `text source pages`)
	assert.NotContains(t, got[1].body, "owner")
	assert.NotContains(t, got[1].body, "place")
}

func TestWeaviateStore_PropertyNamesWithoutTheClass(t *testing.T) {
	srv, _ := recorder(t, func(*http.Request) (int, string) { return http.StatusNotFound, `` })
	store, err := newWeaviateStore(&domain.VectorStoreConfig{URL: srv.URL, Collection: "docs"}, threeNumbers())
	require.NoError(t, err)
	assert.Equal(t, []string{"text"}, store.propertyNames(t.Context()))
	store.baseURL = "http://127.0.0.1:1"
	assert.Equal(t, []string{"text"}, store.propertyNames(t.Context()))
}

func TestCreateDoltTables_AndPing_NoServer(t *testing.T) {
	require.Error(t, pingMySQL(t.Context(), "u:p@tcp(127.0.0.1:1)/db"))
	require.Error(t, createDoltTables(t.Context(), "u:p@tcp(127.0.0.1:1)/db", []string{"docs", "docs_collections"}))
	require.Error(t, pingMySQL(t.Context(), "not a dsn"))
}
