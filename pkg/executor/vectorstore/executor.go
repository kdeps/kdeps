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

// Package vectorstore executes vectorStore: resources, adding documents to
// and searching a vector database. Supported providers: qdrant (default),
// azureaisearch, chroma, pinecone, opensearch, elasticsearch, weaviate,
// mariadb, dolt, mysql, pgvector, postgres, postgresql, alloydb, cloudsql,
// mongodb, mongo.
package vectorstore

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"

	lcemb "github.com/tmc/langchaingo/embeddings"
	lchemb_bedrock "github.com/tmc/langchaingo/embeddings/bedrock"
	lchemb_cybertron "github.com/tmc/langchaingo/embeddings/cybertron"
	lchemb_hf "github.com/tmc/langchaingo/embeddings/huggingface"
	lchemb_jina "github.com/tmc/langchaingo/embeddings/jina"
	lchemb_voyage "github.com/tmc/langchaingo/embeddings/voyageai"
	lcgoogleai "github.com/tmc/langchaingo/llms/googleai"
	lchf "github.com/tmc/langchaingo/llms/huggingface"
	lcopenai "github.com/tmc/langchaingo/llms/openai"
	"github.com/tmc/langchaingo/schema"
	lcvectorstores "github.com/tmc/langchaingo/vectorstores"
	lcazure "github.com/tmc/langchaingo/vectorstores/azureaisearch"
	lcdolt "github.com/tmc/langchaingo/vectorstores/dolt"
	lcmariadb "github.com/tmc/langchaingo/vectorstores/mariadb"
	lcmongovector "github.com/tmc/langchaingo/vectorstores/mongovector"
	lcpgvector "github.com/tmc/langchaingo/vectorstores/pgvector"
	lcqdrant "github.com/tmc/langchaingo/vectorstores/qdrant"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	kdepsconfig "github.com/kdeps/kdeps/v3/pkg/config"
	kdeps_debug "github.com/kdeps/kdeps/v3/pkg/debug"
	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/executor"

	"github.com/kdeps/kdeps/v3/pkg/nethosts"
)

const (
	providerBedrock       = "bedrock"
	opAddDocuments        = "add_documents"
	providerAzureAI       = "azureaisearch"
	providerChroma        = "chroma"
	providerDolt          = "dolt"
	providerMariaDB       = "mariadb"
	providerElasticsearch = "elasticsearch"
	// elasticCandidatesPerResult is how many near vectors Elasticsearch reads for each result.
	elasticCandidatesPerResult = 10
	providerMySQL              = "mysql"
	providerAlloyDB            = "alloydb"
	backendOllama              = "ollama"
	providerGoogle             = "google"
	providerGroq               = "groq"
	backendOpenAICompat        = "openai"
	providerDeepSeek           = "deepseek"
	providerCohere             = "cohere"
	keyEmbeddings              = "embeddings"
)

// Executor runs vectorStore: resources.
type Executor struct{}

// NewExecutor creates a new vector store executor.
func NewExecutor() *Executor {
	kdeps_debug.Log("enter: vectorstore.NewExecutor")
	return &Executor{}
}

// Execute runs the configured vector store operation.
func (e *Executor) Execute(
	execCtx *executor.ExecutionContext,
	cfg *domain.VectorStoreConfig,
) (interface{}, error) {
	kdeps_debug.Log("enter: vectorstore.Execute")

	cfg, err := resolveConfig(execCtx, cfg)
	if err != nil {
		return nil, err
	}

	// The drivers of the databases make their own connections.
	if cfg.URL != "" {
		if err = nethosts.CheckDSN(cfg.URL); err != nil {
			return nil, fmt.Errorf("vectorstore: %w", err)
		}
	}
	if cfg.Provider == providerBedrock || cfg.EmbedBackend == providerBedrock {
		if err = nethosts.CheckBedrock(); err != nil {
			return nil, fmt.Errorf("vectorstore: %w", err)
		}
	}

	ctx := execCtx.Ctx

	switch cfg.Operation {
	case opAddDocuments:
		return executeAddDocuments(ctx, cfg)
	case "similarity_search":
		return executeSimilaritySearch(ctx, cfg)
	default:
		return nil, fmt.Errorf(
			"vectorstore: unknown operation %q (use add_documents, similarity_search)",
			cfg.Operation,
		)
	}
}

func executeAddDocuments(ctx context.Context, cfg *domain.VectorStoreConfig) (interface{}, error) {
	if len(cfg.Documents) == 0 {
		return nil, errors.New("vectorstore add_documents: documents is required")
	}

	store, err := buildStore(ctx, cfg)
	if err != nil {
		return nil, err
	}

	docs := make([]schema.Document, len(cfg.Documents))
	for i, d := range cfg.Documents {
		docs[i] = schema.Document{
			PageContent: d.Content,
			Metadata:    d.Metadata,
		}
	}

	ids, err := store.AddDocuments(ctx, docs, collectionOptions(cfg)...)
	if err != nil {
		return nil, fmt.Errorf("vectorstore add_documents: %w", err)
	}

	return map[string]interface{}{
		"added": len(ids),
		"ids":   ids,
	}, nil
}

func executeSimilaritySearch(
	ctx context.Context,
	cfg *domain.VectorStoreConfig,
) (interface{}, error) {
	if cfg.Query == "" {
		return nil, errors.New("vectorstore similarity_search: query is required")
	}

	store, err := buildStore(ctx, cfg)
	if err != nil {
		return nil, err
	}

	topK := normalizeTopK(cfg.TopK)

	docs, err := store.SimilaritySearch(
		ctx,
		cfg.Query,
		topK,
		collectionOptions(cfg)...,
	)
	if err != nil {
		return nil, fmt.Errorf("vectorstore similarity_search: %w", err)
	}

	results := make([]map[string]interface{}, len(docs))
	for i, d := range docs {
		results[i] = map[string]interface{}{
			"content":  d.PageContent,
			"metadata": d.Metadata,
		}
	}

	b, _ := json.Marshal(results)
	return map[string]interface{}{
		"results": results,
		"count":   len(results),
		"json":    string(b),
	}, nil
}

// collectionOptions gives the collection name to the stores that take it with each call.
// The SQL stores and MongoDB get the name when the store is made, and refuse it here.
func collectionOptions(cfg *domain.VectorStoreConfig) []lcvectorstores.Option {
	switch cfg.Provider {
	case providerMariaDB, providerDolt, providerMySQL,
		"pgvector", "postgres", "postgresql", providerAlloyDB, "cloudsql",
		"mongodb", "mongo":
		return nil
	default:
		return []lcvectorstores.Option{lcvectorstores.WithNameSpace(cfg.Collection)}
	}
}

// embeddingSize asks the embedding model for one vector and gives its length.
// MariaDB and Dolt need the length to make the table.
func embeddingSize(ctx context.Context, embedder lcemb.Embedder) (int, error) {
	vector, err := embedder.EmbedQuery(ctx, "size")
	if err != nil {
		return 0, fmt.Errorf("vectorstore: find the vector size of the embedding model: %w", err)
	}
	if len(vector) == 0 {
		return 0, errors.New("vectorstore: the embedding model gave an empty vector")
	}
	return len(vector), nil
}

// withMultiStatements adds multiStatements=true to a MySQL connection string.
// The Dolt store sends more than one statement in a call.
func withMultiStatements(dsn string) string {
	if strings.Contains(dsn, "multiStatements=") {
		return dsn
	}
	if strings.Contains(dsn, "?") {
		return dsn + "&multiStatements=true"
	}
	return dsn + "?multiStatements=true"
}

func buildStore(
	ctx context.Context,
	cfg *domain.VectorStoreConfig,
) (lcvectorstores.VectorStore, error) {
	if cfg.Collection == "" {
		return nil, errors.New("vectorstore: collection is required")
	}
	if cfg.EmbedModel == "" && cfg.Provider != providerBedrock {
		return nil, errors.New("vectorstore: embedModel is required")
	}

	switch cfg.Provider {
	case providerAzureAI:
		return buildAzureAISearchStore(ctx, cfg)
	case providerBedrock:
		return buildBedrockStore(ctx, cfg)
	case providerChroma:
		return buildChromaStore(ctx, cfg)
	case "pinecone":
		return buildPineconeStore(ctx, cfg)
	case "opensearch", providerElasticsearch:
		return buildOpenSearchStore(ctx, cfg)
	case "weaviate":
		return buildWeaviateStore(ctx, cfg)
	case providerMariaDB, providerDolt, providerMySQL:
		return buildMySQLStore(ctx, cfg)
	case "pgvector", "postgres", "postgresql", providerAlloyDB, "cloudsql":
		return buildPostgresStore(ctx, cfg)
	case "mongodb", "mongo":
		return buildMongoStore(ctx, cfg)
	case "redis":
		return buildRedisStore(ctx, cfg)
	default:
		return buildQdrantStore(ctx, cfg)
	}
}

func buildRedisStore(
	ctx context.Context,
	cfg *domain.VectorStoreConfig,
) (lcvectorstores.VectorStore, error) {
	return newRedisStore(ctx, cfg)
}

func buildBedrockStore(
	ctx context.Context,
	cfg *domain.VectorStoreConfig,
) (lcvectorstores.VectorStore, error) {
	// Bedrock KB handles embedding server-side — no local embedder needed.
	return newBedrockStore(ctx, cfg)
}

func buildQdrantStore(
	ctx context.Context,
	cfg *domain.VectorStoreConfig,
) (lcvectorstores.VectorStore, error) {
	if cfg.URL == "" {
		return nil, errors.New("vectorstore: url is required")
	}

	qdrantURL, err := url.Parse(cfg.URL)
	if err != nil {
		return nil, fmt.Errorf("vectorstore: invalid url %q: %w", cfg.URL, err)
	}

	embedder, err := buildEmbedder(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("vectorstore: build embedder: %w", err)
	}

	if cfg.Operation == opAddDocuments {
		if err = ensureQdrantCollection(ctx, cfg, embedder); err != nil {
			return nil, err
		}
	}

	opts := []lcqdrant.Option{
		lcqdrant.WithURL(*qdrantURL),
		lcqdrant.WithCollectionName(cfg.Collection),
		lcqdrant.WithEmbedder(embedder),
	}
	if cfg.APIKey != "" {
		opts = append(opts, lcqdrant.WithAPIKey(cfg.APIKey))
	}

	store, err := lcqdrant.New(opts...)
	if err != nil {
		return nil, fmt.Errorf("vectorstore: qdrant: %w", err)
	}
	return &store, nil
}

// ensureQdrantCollection makes the collection when the Qdrant server does not have it,
// with the vector size of the embedding model and cosine distance.
func ensureQdrantCollection(ctx context.Context, cfg *domain.VectorStoreConfig, embedder lcemb.Embedder) error {
	collectionURL := strings.TrimSuffix(cfg.URL, "/") + "/collections/" + url.PathEscape(cfg.Collection)
	status, _, err := qdrantRequest(ctx, cfg, http.MethodGet, collectionURL, nil)
	if err != nil || status != http.StatusNotFound {
		return err
	}
	size, err := embeddingSize(ctx, embedder)
	if err != nil {
		return err
	}
	payload, _ := json.Marshal(map[string]interface{}{
		"vectors": map[string]interface{}{"size": size, "distance": "Cosine"},
	})
	status, body, err := qdrantRequest(ctx, cfg, http.MethodPut, collectionURL, payload)
	if err != nil {
		return err
	}
	if status != http.StatusOK {
		return fmt.Errorf("vectorstore: qdrant: create collection %s: status %d: %s", cfg.Collection, status, body)
	}
	return nil
}

func qdrantRequest(
	ctx context.Context,
	cfg *domain.VectorStoreConfig,
	method, address string,
	payload []byte,
) (int, string, error) {
	req, err := http.NewRequestWithContext(ctx, method, address, bytes.NewReader(payload))
	if err != nil {
		return 0, "", fmt.Errorf("vectorstore: qdrant: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if cfg.APIKey != "" {
		req.Header.Set("Api-Key", cfg.APIKey)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, "", fmt.Errorf("vectorstore: qdrant: %w", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(body), nil
}

func buildChromaStore(ctx context.Context, cfg *domain.VectorStoreConfig) (lcvectorstores.VectorStore, error) {
	embedder, err := buildEmbedder(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("vectorstore: build embedder: %w", err)
	}
	url := cfg.URL
	if url == "" {
		d, _ := kdepsconfig.GetDefaults()
		url = d.VectorStore.ChromaURL // executor defaults vector_store.chroma_url
	}
	return newChromaStore(cfg, url, embedder), nil
}

func buildPineconeStore(ctx context.Context, cfg *domain.VectorStoreConfig) (lcvectorstores.VectorStore, error) {
	embedder, err := buildEmbedder(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("vectorstore: build embedder: %w", err)
	}
	return newPineconeStore(cfg, embedder)
}

func buildOpenSearchStore(ctx context.Context, cfg *domain.VectorStoreConfig) (lcvectorstores.VectorStore, error) {
	embedder, err := buildEmbedder(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("vectorstore: build embedder: %w", err)
	}
	return newOpenSearchStore(cfg, embedder)
}

func buildWeaviateStore(ctx context.Context, cfg *domain.VectorStoreConfig) (lcvectorstores.VectorStore, error) {
	embedder, err := buildEmbedder(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("vectorstore: build embedder: %w", err)
	}
	return newWeaviateStore(cfg, embedder)
}

func buildMySQLStore(ctx context.Context, cfg *domain.VectorStoreConfig) (lcvectorstores.VectorStore, error) {
	embedder, err := buildEmbedder(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("vectorstore: build embedder: %w", err)
	}
	// Reach the database first, so that a wrong address costs no call to the embedding model.
	if err = pingMySQL(ctx, cfg.URL); err != nil {
		return nil, fmt.Errorf("vectorstore %s: %w", cfg.Provider, err)
	}
	size, err := embeddingSize(ctx, embedder)
	if err != nil {
		return nil, err
	}
	tables := []string{cfg.Collection, cfg.Collection + "_collections"}
	if cfg.Provider == providerDolt {
		if err = createDoltTables(ctx, withMultiStatements(cfg.URL), tables); err != nil {
			return nil, fmt.Errorf("vectorstore dolt: %w", err)
		}
		store, storeErr := lcdolt.New(
			ctx,
			lcdolt.WithConnectionURL(withMultiStatements(cfg.URL)),
			lcdolt.WithEmbedder(embedder),
			lcdolt.WithDatabaseName(cfg.Collection),
			lcdolt.WithVectorDimensions(size),
			// Dolt refuses the first documents of a new table when the vector index is there before them.
			lcdolt.WithCreateEmbeddingIndexAfterAddDocuments(true),
			lcdolt.WithEmbeddingTableName(tables[0]),
			lcdolt.WithCollectionTableName(tables[1]),
		)
		if storeErr != nil {
			return nil, fmt.Errorf("vectorstore dolt: %w", storeErr)
		}
		return &store, nil
	}
	store, storeErr := lcmariadb.New(
		ctx,
		lcmariadb.WithConnectionURL(cfg.URL),
		lcmariadb.WithEmbedder(embedder),
		lcmariadb.WithDatabaseName(cfg.Collection),
		lcmariadb.WithVectorDimensions(size),
		lcmariadb.WithEmbeddingTableName(tables[0]),
		lcmariadb.WithCollectionTableName(tables[1]),
	)
	if storeErr != nil {
		return nil, fmt.Errorf("vectorstore mariadb: %w", storeErr)
	}
	return &store, nil
}

func pingMySQL(ctx context.Context, dsn string) error {
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return err
	}
	defer db.Close()
	return db.PingContext(ctx)
}

// createDoltTables makes the two tables before the Dolt store of langchaingo does.
// That store makes the embedding column without NOT NULL, and Dolt refuses a vector index on such a column.
func createDoltTables(ctx context.Context, dsn string, tables []string) error {
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return err
	}
	defer db.Close()
	statements := []string{
		fmt.Sprintf("CREATE TABLE IF NOT EXISTS %s (name varchar(720), cmetadata json, "+
			"`uuid` varchar(36) NOT NULL, UNIQUE (name), PRIMARY KEY (uuid))", tables[1]),
		fmt.Sprintf("CREATE TABLE IF NOT EXISTS %s (collection_id varchar(36), embedding json NOT NULL, "+
			"document longtext, cmetadata json, `uuid` varchar(36) NOT NULL, "+
			"CONSTRAINT %s_collection_id_fkey FOREIGN KEY (collection_id) REFERENCES %s (uuid) ON DELETE CASCADE, "+
			"PRIMARY KEY (uuid))", tables[0], tables[0], tables[1]),
	}
	for _, statement := range statements {
		if _, err = db.ExecContext(ctx, statement); err != nil {
			return err
		}
	}
	return nil
}

func buildPostgresStore(
	ctx context.Context,
	cfg *domain.VectorStoreConfig,
) (lcvectorstores.VectorStore, error) {
	embedder, err := buildEmbedder(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("vectorstore: build embedder: %w", err)
	}
	store, storeErr := lcpgvector.New(
		ctx,
		lcpgvector.WithConnectionURL(cfg.URL),
		lcpgvector.WithEmbedder(embedder),
		lcpgvector.WithCollectionName(cfg.Collection),
	)
	if storeErr != nil {
		return nil, fmt.Errorf("vectorstore pgvector: %w", storeErr)
	}
	return &store, nil
}

func buildMongoStore(
	ctx context.Context,
	cfg *domain.VectorStoreConfig,
) (lcvectorstores.VectorStore, error) {
	embedder, err := buildEmbedder(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("vectorstore: build embedder: %w", err)
	}
	if cfg.URL == "" {
		return nil, errors.New("vectorstore mongodb: url is required")
	}
	client, connErr := mongo.Connect(options.Client().ApplyURI(cfg.URL))
	if connErr != nil {
		return nil, fmt.Errorf("vectorstore mongodb: connect: %w", connErr)
	}
	dbName := cfg.APIKey
	if dbName == "" {
		d, _ := kdepsconfig.GetDefaults()
		dbName = d.VectorStore.MongoDBDatabase // executor defaults vector_store.mongodb_database
	}
	store := lcmongovector.New(client.Database(dbName).Collection(cfg.Collection), embedder)
	return &store, nil
}

func buildAzureAISearchStore(
	ctx context.Context,
	cfg *domain.VectorStoreConfig,
) (lcvectorstores.VectorStore, error) {
	embedder, err := buildEmbedder(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("vectorstore: build embedder: %w", err)
	}

	opts := []lcazure.Option{
		lcazure.WithEmbedder(embedder),
	}
	if cfg.URL != "" {
		opts = append(opts, lcazure.WithEndpoint(cfg.URL))
	}
	if cfg.APIKey != "" {
		opts = append(opts, lcazure.WithAPIKey(cfg.APIKey))
	}

	store, err := lcazure.New(opts...)
	if err != nil {
		return nil, fmt.Errorf("vectorstore: azureaisearch: %w", err)
	}
	return &store, nil
}

func buildEmbedder(ctx context.Context, cfg *domain.VectorStoreConfig) (lcemb.Embedder, error) {
	switch cfg.EmbedBackend {
	case providerGoogle:
		apiKey := os.Getenv("GOOGLE_API_KEY")
		client, err := lcgoogleai.New(ctx,
			lcgoogleai.WithAPIKey(apiKey),
			lcgoogleai.WithDefaultModel(cfg.EmbedModel),
		)
		if err != nil {
			return nil, err
		}
		return lcemb.NewEmbedder(client)
	case "huggingface":
		token := os.Getenv("HF_TOKEN")
		if token == "" {
			token = os.Getenv("HUGGINGFACEHUB_API_TOKEN")
		}
		llmClient, hfErr := lchf.New(lchf.WithToken(token))
		if hfErr != nil {
			return nil, fmt.Errorf("vectorstore: build huggingface client: %w", hfErr)
		}
		opts := []lchemb_hf.Option{lchemb_hf.WithClient(*llmClient)}
		if cfg.EmbedModel != "" {
			opts = append(opts, lchemb_hf.WithModel(cfg.EmbedModel))
		}
		return lchemb_hf.NewHuggingface(opts...)
	case "jina":
		return lchemb_jina.NewJina(
			lchemb_jina.WithAPIKey(os.Getenv("JINA_API_KEY")),
			lchemb_jina.WithModel(cfg.EmbedModel),
		)
	case "voyageai":
		return lchemb_voyage.NewVoyageAI(
			lchemb_voyage.WithToken(os.Getenv("VOYAGEAI_API_KEY")),
			lchemb_voyage.WithModel(cfg.EmbedModel),
		)
	case providerBedrock:
		return lchemb_bedrock.NewBedrock(
			lchemb_bedrock.WithModel(cfg.EmbedModel),
		)
	case "cybertron":
		client, err := lchemb_cybertron.NewCybertron(
			lchemb_cybertron.WithModel(cfg.EmbedModel),
		)
		if err != nil {
			return nil, fmt.Errorf("vectorstore: build cybertron client: %w", err)
		}
		return lcemb.NewEmbedder(client)
	default:
		return buildOpenAICompatEmbedder(cfg)
	}
}

func buildOpenAICompatEmbedder(cfg *domain.VectorStoreConfig) (lcemb.Embedder, error) {
	apiKey, err := kdepsconfig.ProviderToken(cfg.EmbedBackend, cfg.EmbedBaseURL)
	if err != nil {
		return nil, fmt.Errorf("build openai compat embedder: %w", err)
	}
	baseURL := cfg.EmbedBaseURL
	if baseURL == "" {
		baseURL = openAICompatBaseURL(cfg.EmbedBackend)
	}
	if apiKey == "" && cfg.EmbedBackend == backendOllama {
		apiKey = backendOllama // a local Ollama needs no key, and the client refuses an empty one
	}
	if err = nethosts.CheckOpenAI(baseURL); err != nil {
		return nil, err
	}

	opts := []lcopenai.Option{
		lcopenai.WithToken(apiKey),
		lcopenai.WithModel(cfg.EmbedModel),
		lcopenai.WithEmbeddingModel(cfg.EmbedModel), // without it the client asks for its own default model
	}
	if baseURL != "" {
		opts = append(opts, lcopenai.WithBaseURL(baseURL))
	}

	client, err := lcopenai.New(opts...)
	if err != nil {
		return nil, fmt.Errorf("build openai compat embedder: %w", err)
	}
	return lcemb.NewEmbedder(client)
}

// providerEnvKey is the API key environment variable of a cloud provider.
func providerEnvKey(backend string) string {
	if p, ok := kdepsconfig.LookupProvider(backend); ok {
		return p.EnvVar
	}
	return ""
}

// openAICompatBaseURL is the OpenAI-compatible embeddings base URL of
// backend: local Ollama, cohere's compatibility endpoint, or a provider from
// the providers asset set that serves embeddings.
func openAICompatBaseURL(backend string) string {
	switch backend {
	case backendOllama:
		return "http://localhost:11434/v1"
	case "cohere":
		return "https://api.cohere.com/compatibility/v1"
	}
	return kdepsconfig.EmbeddingBaseURL(backend)
}
