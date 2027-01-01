#!/usr/bin/env bash
# Temporary: the vector store page against each provider that runs in a container.
set -u
here=$(cd "$(dirname "$0")" && pwd); repo=$(cd "$here/../../.." && pwd)
. "$here/lib.sh"
work=$(mktemp -d); cd "$work"
export HOME="$work/home"; mkdir -p "$HOME"
say "kdeps of this branch"; (cd "$repo" && go build -o "$work/bin/kdeps" .); export PATH="$work/bin:$PATH"; kdeps --version

say "servers"
d() { docker run -d "$@" >/dev/null 2>"$work/docker.err" || { echo "could not start: $*"; tail -2 "$work/docker.err"; }; }
d --name ollama -p 11434:11434 ollama/ollama
d --name qdrant -p 6333:6333 qdrant/qdrant
d --name chroma -p 8000:8000 chromadb/chroma
d --name chroma05 -p 8001:8000 chromadb/chroma:0.5.23
d --name chroma06 -p 8002:8000 chromadb/chroma:0.6.3
d --name atlas -p 27018:27017 mongodb/mongodb-atlas-local
d --name opensearch -p 9200:9200 -e discovery.type=single-node -e DISABLE_SECURITY_PLUGIN=true -e OPENSEARCH_INITIAL_ADMIN_PASSWORD=Secret-12345x opensearchproject/opensearch:2
d --name elastic -p 9201:9200 -e discovery.type=single-node -e xpack.security.enabled=false -e ES_JAVA_OPTS='-Xms512m -Xmx512m' docker.elastic.co/elasticsearch/elasticsearch:8.17.0
d --name weaviate -p 8080:8080 -e AUTHENTICATION_ANONYMOUS_ACCESS_ENABLED=true -e PERSISTENCE_DATA_PATH=/var/lib/weaviate -e DEFAULT_VECTORIZER_MODULE=none semitechnologies/weaviate:1.28.2
d --name pgvector -p 5433:5432 -e POSTGRES_PASSWORD=secret pgvector/pgvector:pg17
d --name maria -p 3308:3306 -e MARIADB_ROOT_PASSWORD=secret -e MARIADB_DATABASE=docsdb mariadb:11.8
d --name mysql9 -p 3309:3306 -e MYSQL_ROOT_PASSWORD=secret -e MYSQL_DATABASE=docsdb mysql:9
d --name dolt -p 3310:3306 -e DOLT_ROOT_PASSWORD=secret -e DOLT_ROOT_HOST=% -e DOLT_DATABASE=docsdb dolthub/dolt-sql-server
d --name mongo -p 27017:27017 mongo:8
d --name redis -p 6379:6379 redis/redis-stack-server
for i in $(seq 1 60); do curl -s -o /dev/null http://localhost:11434/ && break; sleep 2; done
docker exec ollama ollama pull all-minilm 2>&1 | tail -1
curl -s http://localhost:11434/v1/embeddings -d '{"model":"all-minilm","input":"hello"}' | python3 -c 'import json,sys; print("embedding size", len(json.load(sys.stdin)["data"][0]["embedding"]))'
up() { for i in $(seq 1 60); do curl -s -o /dev/null "$1" && { echo "$1 up after $((i*2)) s"; return; }; sleep 2; done; echo "$1 NOT up"; }
up http://localhost:6333/; up http://localhost:8000/api/v2/heartbeat; up http://localhost:8001/api/v1/heartbeat; up http://localhost:9200/; up http://localhost:9201/; up http://localhost:8080/v1/.well-known/ready
sleep 20; docker ps -a --format '{{.Names}} {{.Status}}'

# vec NAME PROVIDER URL [COLLECTION] [APIKEY]
vec() {
  local name=$1 provider=$2 url=$3 coll=${4:-docs} key=${5:-}
  say "vector store: $name"
  local dir="v-$name"; wf "$dir" vectors index search
  cat > "$dir/resources/index.yaml" <<Y
actionId: index
component:
  name: vector_store
  with:
    provider: $provider
    url: "$url"
    collection: $coll
    apiKey: "$key"
    operation: add_documents
    embedModel: all-minilm
    embedBackend: ollama
    documents:
      - content: "kdeps is a YAML-based AI agent framework."
        metadata: { source: readme }
      - content: "A bicycle needs oil on its chain each month."
        metadata: { source: manual }
      - content: "Order 7 ships on Monday from the Utrecht shop."
        metadata: { source: orders }
Y
  cat > "$dir/resources/search.yaml" <<Y
actionId: search
flow:
  requires: [index]
component:
  name: vector_store
  with:
    provider: $provider
    url: "$url"
    collection: $coll
    apiKey: "$key"
    operation: similarity_search
    query: "How do I look after my bike?"
    topK: 2
    embedModel: all-minilm
    embedBackend: ollama
Y
  [ -n "$key" ] || sed -i '/apiKey: ""/d' "$dir/resources/index.yaml" "$dir/resources/search.yaml"
  run1 "$dir"
}
vec qdrant-no-collection qdrant http://localhost:6333
curl -s -X PUT http://localhost:6333/collections/docs -H 'Content-Type: application/json' -d '{"vectors":{"size":384,"distance":"Cosine"}}'; echo
vec qdrant qdrant http://localhost:6333
vec chroma chroma http://localhost:8000
vec chroma-0.5 chroma http://localhost:8001
vec chroma-0.6 chroma http://localhost:8002
vec opensearch opensearch http://localhost:9200
vec elasticsearch elasticsearch http://localhost:9201
vec weaviate weaviate http://localhost:8080
vec weaviate-capital weaviate http://localhost:8080 Docs
vec pgvector pgvector 'postgres://postgres:secret@localhost:5433/postgres'
vec pgvector-sslmode pgvector 'postgres://postgres:secret@localhost:5433/postgres?sslmode=disable'
vec mariadb mariadb 'root:secret@tcp(localhost:3308)/docsdb'
vec mysql mysql 'root:secret@tcp(localhost:3309)/docsdb'
vec dolt dolt 'root:secret@tcp(localhost:3310)/docsdb'
vec mongodb mongodb mongodb://localhost:27017
vec redis redis redis://localhost:6379
docker exec atlas mongosh --quiet --eval 'db.getSiblingDB("kdeps").createCollection("docs"); db.getSiblingDB("kdeps").docs.createSearchIndex("vector_index","vectorSearch",{fields:[{type:"vector",path:"plot_embedding",numDimensions:384,similarity:"cosine"}]})' 2>&1 | tail -3
sleep 20
vec mongodb-atlas-local mongodb 'mongodb://localhost:27018/?directConnection=true'
sleep 15
say "second run of each, to see a search after the index is ready"
for n in opensearch elasticsearch weaviate pgvector mariadb dolt mongodb-atlas-local redis qdrant chroma-0.6; do say "again: $n"; run1 "v-$n"; done
vec unreachable qdrant http://localhost:6999
say "end"
# run 3
