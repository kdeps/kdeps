#!/usr/bin/env bash
# Follows the LLM server pages (docs/v2/llm-server, docs/v2/reference/llm-server)
# with the kdeps on the PATH, Docker and small real models: starts a server,
# connects kdeps and another client to it, uses a key, and lets the coordinator
# merge the answers of two servers.
# Each check prints "CHECK ok" or "CHECK FAIL". It checks what the server and
# kdeps did, not how good an answer is.
#
# Usage: llm_server.sh REPO_ROOT [ollama|llamacpp|coordinator|recipe|router|prefill|kubernetes ...]
# The part kubernetes needs kind and kubectl too. It is not in the default list.
# The parts router and prefill need Docker Compose and the images of the llm-d router.
# It needs Docker, curl, python3, 15 GB of free disk and the network.

ROOT=$(cd "$1" && pwd)
shift
PARTS=${*:-ollama llamacpp coordinator recipe router prefill}
WORK=$(mktemp -d "$HOME/llm-server-XXXXXX")
FAILS=0
APP_PID=""
APP_PORT=16395
# A small model file (0.5 GB) for the llama.cpp engines: kdeps knows no GGUF
# name that is this small.
GGUF_URL=https://huggingface.co/Qwen/Qwen2.5-0.5B-Instruct-GGUF/resolve/main/qwen2.5-0.5b-instruct-q4_k_m.gguf

title() { printf '\n\n########## %s ##########\n' "$*"; }
note() { printf -- '--- %s\n' "$*"; }
check() { # TEXT COMMAND...
    local text=$1
    shift
    if "$@" > /dev/null 2>&1; then
        echo "CHECK ok:   $text"
    else
        echo "CHECK FAIL: $text"
        FAILS=$((FAILS + 1))
    fi
}
not() { ! "$@"; }
show() { # COMMAND...: prints the command and what it prints
    echo "\$ $*"
    "$@" 2>&1 | cut -c1-600
    return "${PIPESTATUS[0]}"
}
code() { curl -s -o "$WORK/body" -w '%{http_code}' -m 300 "$@"; }
# new_home: a computer with no kdeps settings.
new_home() {
    HOME=$(mktemp -d "$WORK/home-XXXX")
    export HOME
}
config_file() { cat "$HOME/.kdeps/config.yaml" 2> /dev/null; }
settings() { config_file | grep -v '^ *#' | grep -v '^ *$'; }

# check_model TEXT PORT [KEY]: waits until the server lists its models.
check_model() {
    local text=$1
    shift
    wait_model "$@" > "$WORK/wait" 2>&1
    local up=$?
    cat "$WORK/wait"
    check "$text" test "$up" = 0
}
wait_model() { # PORT [KEY]
    local t0=$SECONDS
    until [ "$(code "http://127.0.0.1:$1/v1/models" -H "Authorization: Bearer ${2:-none}")" = 200 ]; do
        [ -z "$(docker ps -q)" ] && note "no server is running on port $1" && return 1
        if [ $((SECONDS - t0)) -gt 400 ]; then
            note "no answer on port $1 after 400 s"
            docker ps -q | xargs -r -n 1 docker logs --tail 20
            return 1
        fi
        sleep 3
    done
    note "the server on port $1 lists its models after $((SECONDS - t0)) s: $(cut -c1-300 "$WORK/body")"
}
chat_body() { printf '{"model":"%s","messages":[{"role":"user","content":"What is the capital of France? One word."}]}' "$1"; }
stop_servers() {
    docker ps -q | xargs -r docker stop -t 2 > /dev/null 2>&1
    docker ps -aq | xargs -r docker rm -f > /dev/null 2>&1
}

# project [MODEL]: a chat step; with no MODEL it names none.
project() {
    rm -rf "$WORK/app"
    mkdir -p "$WORK/app/resources"
    cat > "$WORK/app/workflow.yaml" << YAML
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: client
  version: "1.0.0"
  targetActionId: answer
deploy:
  apiServer:
    portNum: $APP_PORT
    routes:
      - path: /ask
        methods: [POST]
YAML
    {
        printf 'actionId: helper\nchat:\n'
        [ -n "${1:-}" ] && printf '  model:\n    name: %s\n' "$1"
        printf '  context:\n    prompt: "{{ get('"'"'q'"'"') }}"\n'
    } > "$WORK/app/resources/helper.yaml"
    cat > "$WORK/app/resources/answer.yaml" << 'YAML'
actionId: answer
flow:
  requires: [helper]
apiResponse:
  response:
    answer: "{{ get('helper').message.content }}"
YAML
}
# ask_kdeps: runs the project and asks it one question. The reply is in $WORK/body.
ask_kdeps() {
    (cd "$WORK/app" && KDEPS_API_AUTH_TOKEN=tok exec kdeps run > "$WORK/app.log" 2>&1) &
    APP_PID=$!
    local ready=0
    for _ in $(seq 1 120); do
        curl -s -o /dev/null "http://127.0.0.1:$APP_PORT/health" && ready=1 && break
        kill -0 "$APP_PID" 2> /dev/null || break
        sleep 1
    done
    [ "$ready" = 1 ] || note "the project did not start"
    note "POST /ask -> HTTP $(code "http://127.0.0.1:$APP_PORT/ask" -H "Authorization: Bearer tok" \
        -H "Content-Type: application/json" -d '{"q":"What is the capital of France? One word."}')"
    cut -c1-700 "$WORK/body"
    echo
    cut -c1-300 "$WORK/app.log" | tail -12
    pkill -INT -P "$APP_PID" 2> /dev/null
    kill -INT "$APP_PID" 2> /dev/null
    wait "$APP_PID" 2> /dev/null
    sleep 1
}
answered() { grep -qi paris "$WORK/body"; }

# other_client URL KEY MODEL: the openai package of Python.
other_client() {
    "$WORK/venv/bin/python" - "$@" << 'PY'
import sys
from openai import OpenAI
url, key, model = sys.argv[1:4]
c = OpenAI(base_url=url, api_key=key)
print("models:", [m.id for m in c.models.list()])
q = [{"role": "user", "content": "What is the capital of France? One word."}]
print("answer:", c.chat.completions.create(model=model, messages=q).choices[0].message.content)
parts = [p.choices[0].delta.content or "" for p in c.chat.completions.create(model=model, messages=q, stream=True) if p.choices]
print("streamed:", len(parts), "parts:", "".join(parts))
PY
}

part_ollama() {
    title "Start a server, as the page says (llm-server/index.md)"
    kdeps model-server engines
    show kdeps model-server show ollama
    new_home
    show kdeps model-server run --engine ollama --model llama3.2 -p 8000 -d
    check_model "the server answers with no key" 8000
    note "chat with curl -> HTTP $(code http://127.0.0.1:8000/v1/chat/completions -H 'Content-Type: application/json' -d "$(chat_body llama3.2)")"
    cut -c1-400 "$WORK/body"; echo
    check "curl gets an answer" answered

    title "Connect kdeps: client-config"
    show kdeps model-server client-config --url http://127.0.0.1:8000/v1
    check "without --save nothing is written" not grep -q "127.0.0.1:8000" "$HOME/.kdeps/config.yaml"
    show kdeps model-server client-config --save --url http://127.0.0.1:8000/v1
    settings
    project llama3.2
    ask_kdeps
    check "a chat that names the model answers through the server" answered
    project
    ask_kdeps
    check "a chat that names no model uses the only model of the server" answered

    title "Connect with variables: --format export and env"
    new_home
    show kdeps model-server client-config --url http://127.0.0.1:8000/v1 --format export
    kdeps model-server client-config --url http://127.0.0.1:8000/v1 --format export > "$WORK/export.sh" 2> /dev/null
    project llama3.2
    # shellcheck disable=SC1091
    (. "$WORK/export.sh" && ask_kdeps)
    check "the lines of --format export work in a shell" answered
    new_home
    show kdeps model-server client-config --url http://127.0.0.1:8000/v1 --format env
    kdeps model-server client-config --url http://127.0.0.1:8000/v1 --format env > "$WORK/app/.env" 2> /dev/null
    ask_kdeps
    check "the lines of --format env work in the .env file of the project" answered
    stop_servers

    title "A server with a key"
    new_home
    LLM_API_KEY=my-key show kdeps model-server run --engine ollama --model llama3.2 -p 8000 -d
    check_model "the server answers with the key" 8000 my-key
    check "chat with no key is refused (401)" test "$(code http://127.0.0.1:8000/v1/chat/completions -H 'Content-Type: application/json' -d "$(chat_body llama3.2)")" = 401
    check "/v1/models with no key is refused (401)" test "$(code http://127.0.0.1:8000/v1/models)" = 401
    check "/v1/models with the wrong key is refused (401)" test "$(code http://127.0.0.1:8000/v1/models -H 'Authorization: Bearer bad')" = 401
    show kdeps model-server client-config --save --url http://127.0.0.1:8000/v1
    check "--save with no key saves nothing" not grep -q "127.0.0.1:8000" "$HOME/.kdeps/config.yaml"
    show kdeps model-server client-config --save --url http://127.0.0.1:8000/v1 --api-key my-key
    settings | sed 's/my-key/<the key>/'
    project llama3.2
    ask_kdeps
    check "kdeps answers through the server with the key" answered
    other_client http://127.0.0.1:8000/v1 my-key llama3.2 | tee "$WORK/body"
    check "another client (the openai package) answers with the key" answered
    other_client http://127.0.0.1:8000/v1 bad llama3.2 > "$WORK/body" 2>&1
    check "another client with the wrong key is refused" grep -q "401" "$WORK/body"
    stop_servers

    title "The image on its own, and the compose file of the example"
    show kdeps model-server build --engine ollama --model llama3.2 --tag kdeps-llm-ollama:dev > "$WORK/build.log"
    tail -8 "$WORK/build.log"
    (cd "$ROOT/examples/llm-server" && LLM_API_KEY=my-key docker compose up -d 2>&1 | tail -3)
    check_model "docker compose up: the server answers with the key" 8000 my-key
    check "docker compose up: refused with no key" test "$(code http://127.0.0.1:8000/v1/models)" = 401
    (cd "$ROOT/examples/llm-server" && docker compose down -v 2>&1 | tail -2)
    stop_servers
}

part_llamacpp() {
    title "llama-server: a name of kdeps model --list, and a file"
    new_home
    kdeps model --list --type gguf | head -5
    show kdeps model-server build --engine llama-server --model llama3.2:1b
    check "a name with no GGUF file: the error names the engine that has it" not kdeps model-server build --engine llama-server --model llama3.2:1b
    LLM_API_KEY=my-key show kdeps model-server run --engine llama-server --model "$GGUF_URL" -p 8001 -d
    check_model "llama-server answers with the key" 8001 my-key
    code http://127.0.0.1:8001/v1/chat/completions -H 'Authorization: Bearer my-key' -H 'Content-Type: application/json' -d "$(chat_body llama3.2:1b)" > /dev/null
    cut -c1-400 "$WORK/body"; echo
    check "llama-server: a chat answers" answered
    check "llama-server: a chat with no key is refused (401)" test "$(code http://127.0.0.1:8001/v1/chat/completions -H 'Content-Type: application/json' -d "$(chat_body llama3.2:1b)")" = 401
    note "llama-server: /v1/models with no key -> HTTP $(code http://127.0.0.1:8001/v1/models)"
    stop_servers
    curl -fsSL -o "$WORK/my-model.gguf" "$GGUF_URL"
    (cd "$WORK" && show kdeps model-server run --engine llama-server --model ./my-model.gguf -p 8001 -d)
    check_model "llama-server answers with a file of your own" 8001
    stop_servers

    title "llamafile"
    LLM_API_KEY=my-key show kdeps model-server run --engine llamafile --model llama3.2:1b -p 8002 -d
    check_model "llamafile answers with the key" 8002 my-key
    code http://127.0.0.1:8002/v1/chat/completions -H 'Authorization: Bearer my-key' -H 'Content-Type: application/json' -d "$(chat_body llama3.2:1b)" > /dev/null
    check "llamafile: a chat answers" answered
    check "llamafile: a chat with no key is refused (401)" test "$(code http://127.0.0.1:8002/v1/chat/completions -H 'Content-Type: application/json' -d "$(chat_body llama3.2:1b)")" = 401
    check "llamafile: the list of models is open, also with a key set (cli.md says so)" test "$(code http://127.0.0.1:8002/v1/models)" = 200
    stop_servers
}

part_coordinator() {
    title "The coordinator in front of two servers (one with a key)"
    new_home
    show kdeps model-server run --engine ollama --model llama3.2 -p 8000 -d
    LLM_API_KEY=pool-key show kdeps model-server run --engine llama-server --model "$GGUF_URL" -p 8001 -d
    wait_model 8000
    wait_model 8001 pool-key
    cd "$WORK" || exit 1
    cat > coordinator.yaml << 'YAML'
pick: 8
timeout: 5m
merge:
  base_url: http://127.0.0.1:8000/v1
  model: llama3.2
pool:
  - base_url: http://127.0.0.1:8000/v1
  - base_url: http://127.0.0.1:8001/v1
    api_key_env: POOL_KEY
    good_at: [code, math]
YAML
    kdeps model-server coordinator --ask "What is the capital of France?" > "$WORK/body" 2>&1
    cat "$WORK/body"
    check "with POOL_KEY not set the coordinator names the variable and stops" grep -q POOL_KEY "$WORK/body"
    export POOL_KEY=pool-key
    kdeps model-server coordinator --ask "What is the capital of France?" > "$WORK/body" 2> "$WORK/numbers"
    note "stdout:"; cat "$WORK/body"
    note "stderr:"; cat "$WORK/numbers"
    check "--ask prints the merged answer" answered
    { echo 'subagents:'; echo '  max: 3'; echo '  pick: 2'; } >> coordinator.yaml
    kdeps model-server coordinator --ask "Answer three questions: 1. What is the capital of France? 2. What is 17 times 23? 3. Who wrote Hamlet?" 2>&1 | tee "$WORK/body"
    check "a question with parts gets an answer" answered

    title "The coordinator as a server"
    LLM_API_KEY=my-key kdeps model-server coordinator > "$WORK/coordinator.log" 2>&1 &
    local pid=$!
    sleep 5
    cat "$WORK/coordinator.log"
    check "/health needs no key" test "$(code http://127.0.0.1:8100/health)" = 200
    check "/v1/models needs the key" test "$(code http://127.0.0.1:8100/v1/models)" = 401
    show kdeps model-server client-config --save --url http://127.0.0.1:8100/v1 --model coordinator --api-key my-key
    settings | sed 's/my-key/<the key>/'
    project
    ask_kdeps
    check "kdeps answers through the coordinator" answered
    other_client http://127.0.0.1:8100/v1 my-key coordinator | tee "$WORK/body"
    check "another client answers through the coordinator" answered
    kill "$pid"
    stop_servers
}

part_recipe() {
    title "A recipe of your own: llm-servers/ID.yml in the project folder"
    new_home
    mkdir -p "$WORK/recipe/llm-servers"
    cd "$WORK/recipe" || exit 1
    sed -e 's/^id: .*/id: my-llama/' -e 's/^name: .*/name: My llama/' "$ROOT/assets/recipes/llama-server.yaml" > llm-servers/my-llama.yml
    kdeps model-server engines | tee "$WORK/body"
    check "a .yml recipe of the project is in the list" grep -q my-llama "$WORK/body"
    show kdeps model-server run --engine my-llama --model "$GGUF_URL" -p 8003 -d
    check_model "the server of your own recipe answers" 8003
    cp "$ROOT/examples/llm-server/custom-recipe.yaml" llm-servers/
    show kdeps model-server show custom-openai
    check "the recipe of the example is accepted" kdeps model-server show custom-openai
    stop_servers
}

# The section "The router without Kubernetes" of the reference page: the
# llm-d router and its proxy in their own images, started by kdeps with Docker
# Compose, in front of two llama-server containers.
router_asks() { # COUNT: COUNT different questions through the router; prints how many got HTTP 200
    local ok=0 i
    for i in $(seq 1 "$1"); do
        [ "$(code -m 60 http://127.0.0.1:8081/v1/chat/completions -H 'Content-Type: application/json' \
            -d "{\"model\":\"m\",\"max_tokens\":8,\"messages\":[{\"role\":\"user\",\"content\":\"Question $RANDOM: what is $i plus $i?\"}]}")" = 200 ] && ok=$((ok + 1))
    done
    echo "$ok"
}
# prompt_tokens PORT: the tokens that the server on PORT read since its start.
prompt_tokens() {
    curl -s -m 10 "http://127.0.0.1:$1/metrics" | awk '/^llamacpp:prompt_tokens_total/ {print int($2)}'
}
server_worked() { [ "$(prompt_tokens "$1")" -gt 0 ]; }
part_router() {
    title "The llm-d router in front of two servers, with Docker Compose and no Kubernetes"
    new_home
    cd "$WORK" || exit 1
    show kdeps model-server run --engine llama-server --model "$GGUF_URL" -p 8001 -d
    show kdeps model-server run --engine llama-server --model "$GGUF_URL" -p 8004 -d
    check_model "the first server answers" 8001
    check_model "the second server answers" 8004
    check "the first server gives its load on /metrics" test "$(code http://127.0.0.1:8001/metrics)" = 200
    local second
    second=$(docker ps -q --filter publish=8004)

    show kdeps model-server router --engine llama-server --server 127.0.0.1:8001 --server 127.0.0.1:8004 --start
    local started=$?
    check "router --start ends with no error" test "$started" = 0
    local compose="docker compose -f $WORK/llm-router/docker-compose.yml"
    local t0=$SECONDS
    until [ "$(router_asks 1)" = 1 ] || [ $((SECONDS - t0)) -gt 180 ]; do sleep 3; done
    note "the router answers after $((SECONDS - t0)) s"
    $compose ps
    check "the router and its proxy run" test "$($compose ps -q --status running | wc -l)" = 2
    local ok
    ok=$(router_asks 8)
    note "$ok of 8 questions got an answer; tokens read: $(prompt_tokens 8001) and $(prompt_tokens 8004)"
    check "8 of 8 questions get an answer through the router" test "$ok" = 8
    check "the first server got work" server_worked 8001
    check "the second server got work" server_worked 8004
    code http://127.0.0.1:8081/v1/chat/completions -H 'Content-Type: application/json' \
        -d '{"model":"m","stream":true,"max_tokens":8,"messages":[{"role":"user","content":"Say hello."}]}' > /dev/null
    check "a streamed answer comes through the router" grep -q '^data: \[DONE\]' "$WORK/body"
    note "the log of the router:"
    $compose logs --no-log-prefix --tail 400 2>&1 | grep -iE '"level":"error"|panic|llamacpp' | cut -c1-400 | head -20

    title "A server stops: the router reads the load and gives it no more work"
    docker stop -t 2 "$second" > /dev/null
    sleep 15
    ok=$(router_asks 6)
    note "$ok of 6 questions got an answer with one server stopped"
    check "with one server stopped, 6 of 6 questions get an answer" test "$ok" = 6

    title "--watch takes the stopped server out of the list and puts it back"
    kdeps model-server router --engine llama-server --server 127.0.0.1:8001 --server 127.0.0.1:8004 \
        --watch --watch-every 2s > "$WORK/watch.log" 2>&1 &
    local watch=$!
    sleep 12
    cat "$WORK/llm-router/router/endpoints.yaml"
    check "the stopped server is not in the list" not grep -q 8004 "$WORK/llm-router/router/endpoints.yaml"
    # The server ran with --rm, so its container is gone: a new one on the same port.
    kdeps model-server run --engine llama-server --model "$GGUF_URL" -p 8004 -d --build=false > /dev/null 2>&1
    wait_model 8004
    sleep 8
    check "the server is back in the list" grep -q 8004 "$WORK/llm-router/router/endpoints.yaml"
    sleep 10
    ok=$(router_asks 8)
    note "$ok of 8 questions got an answer; tokens read by the server that came back: $(prompt_tokens 8004)"
    check "8 of 8 questions get an answer after the server came back" test "$ok" = 8
    check "the server that came back got work" server_worked 8004
    kill -INT "$watch"
    wait "$watch" 2> /dev/null
    cut -c1-300 "$WORK/watch.log"
    check "the containers are the same after the list changed" test "$($compose ps -q --status running | wc -l)" = 2
    $compose down 2>&1 | tail -3
    stop_servers
}

# The section "Prefill servers without Kubernetes": the llm-d router and the
# llm-d sidecar in their own images. vLLM with NIXL needs GPUs, so stand-ins
# (vllm_standin.py) take the place of the engines, and the sidecar starts with
# the arguments that kdeps model-server run --role decode gives it.
standin_log() { curl -s -m 10 "http://127.0.0.1:$1/log"; }
part_prefill() {
    title "Prefill and decode servers behind the llm-d router, with Docker and no Kubernetes"
    new_home
    cd "$WORK" || exit 1
    local pids="" name port
    for name in prefill-a:9101 prefill-b:9102 decode:8200; do
        port=${name#*:}
        python3 "$ROOT/tests/e2e/realmodel/vllm_standin.py" "${name%:*}" "$port" &
        pids="$pids $!"
    done
    kdeps model-server run --engine vllm --model org/m --gpu cuda --build=false \
        --role decode --address 10.0.0.11 -p 9201 -d > "$WORK/run.log" 2>&1
    grep -n 'sidecar' "$WORK/run.log" | cut -c1-300
    local sidecar
    sidecar=$(grep -o 'ghcr.io/llm-d/llm-d-router-disagg-sidecar:.*' "$WORK/run.log" | head -1)
    check "kdeps names the image and the arguments of the sidecar" test -n "$sidecar"
    # The runner has no GPU, so the server of kdeps did not start and kdeps
    # removed its sidecar. The same sidecar, in front of the stand-in.
    check "kdeps leaves no sidecar when the server does not start" test -z "$(docker ps -q --filter name=kdeps-llm-sidecar-9201)"
    # shellcheck disable=SC2086
    show docker run -d --rm --network host --name kdeps-llm-sidecar-9201 $sidecar
    show kdeps model-server router --engine vllm --server 127.0.0.1:9201 \
        --prefill-server 127.0.0.1:9101 --prefill-server 127.0.0.1:9102 --start
    local started=$?
    check "router --start ends with no error" test "$started" = 0
    local compose="docker compose -f $WORK/llm-router/docker-compose.yml"
    local t0=$SECONDS
    until [ "$(router_asks 1)" = 1 ] || [ $((SECONDS - t0)) -gt 180 ]; do sleep 3; done
    note "the router answers after $((SECONDS - t0)) s"
    local ok
    ok=$(router_asks 8)
    check "8 of 8 questions get an answer through the router and the sidecar" test "$ok" = 8
    cut -c1-300 "$WORK/body"; echo
    check "the answer is from the decode server" grep -q 'from decode' "$WORK/body"
    standin_log 9101 > "$WORK/prefill-a.json"
    standin_log 9102 > "$WORK/prefill-b.json"
    standin_log 8200 > "$WORK/decode.json"
    python3 - "$WORK" << 'PY' | tee "$WORK/split"
import json, sys
work = sys.argv[1]
a, b, d = (json.load(open(f"{work}/{n}.json")) for n in ("prefill-a", "prefill-b", "decode"))
print("requests: prefill-a", len(a), "prefill-b", len(b), "decode", len(d))
prefill = a + b
print("prefill ok:", bool(prefill) and all(r["kv"].get("do_remote_decode") and r["max_tokens"] == 1 for r in prefill))
print("decode ok:", len(d) == len(prefill) and all(str(r["kv"].get("remote_engine_id", "")).startswith("engine-prefill-") for r in d))
print("both prefill servers worked:", bool(a) and bool(b))
PY
    check "each prefill request only reads the prompt (one token, for a remote decode)" grep -q 'prefill ok: True' "$WORK/split"
    check "each decode request names the prefill server that read its prompt" grep -q 'decode ok: True' "$WORK/split"
    check "the router used the two prefill servers" grep -q 'both prefill servers worked: True' "$WORK/split"
    note "a client cannot choose the prefill server: the router sets the header"
    code -m 60 http://127.0.0.1:8081/v1/chat/completions -H 'Content-Type: application/json' \
        -H 'x-prefiller-host-port: 192.0.2.1:1' -d "$(chat_body m)" > /dev/null
    check "a request with a prefill header of its own still gets an answer" grep -q 'from decode' "$WORK/body"
    note "the log of the sidecar:"
    docker logs --tail 5 kdeps-llm-sidecar-9201 2>&1 | cut -c1-400
    $compose down 2>&1 | tail -3
    docker rm -f kdeps-llm-sidecar-9201 > /dev/null 2>&1
    # shellcheck disable=SC2086
    kill $pids 2> /dev/null
}

# The section Kubernetes of the page, in a throwaway kind cluster: kind load
# stands for docker push.
exec 3>&1 # check hides what its command prints: this goes past it
rollout() { # NAME SECONDS
    local t0=$SECONDS
    kubectl rollout status "deployment/$1" --timeout="$2s" > "$WORK/rollout" 2>&1
    local done=$?
    { tail -2 "$WORK/rollout"; note "$1: $((SECONDS - t0)) s until ready (status $done)"; } >&3
    [ "$done" = 0 ] || { kubectl get pods; kubectl describe pods | tail -30; kubectl logs "deployment/$1" --tail=20; } >&3
    return "$done"
}
# ask_pod: asks the agent in the cluster. The reply is in $WORK/body.
ask_pod() {
    kubectl port-forward service/my-agent 16395:16395 > /dev/null 2>&1 &
    local forward=$!
    for _ in $(seq 30); do
        curl -fs -o /dev/null http://127.0.0.1:16395/health && break
        sleep 1
    done
    note "status $(code -X POST http://127.0.0.1:16395/api/v1/chat -H 'Authorization: Bearer tok' \
        -H 'Content-Type: application/json' -d '{"q":"What is the capital of France? One word."}'): $(cut -c1-500 "$WORK/body")"
    kill "$forward"
    wait "$forward" 2> /dev/null
}
part_kubernetes() {
    title "Kubernetes: a model server and an agent in one cluster"
    new_home
    cd "$WORK" || exit 1
    local llm=registry.example.com/llm
    kdeps model-server build --engine ollama --model llama3.2 --tag $llm:1 > build.log 2>&1
    check "the image of the model server is built" docker image inspect $llm:1
    kind create cluster --name llm --wait 120s 2>&1 | tail -3
    kind load docker-image $llm:1 --name llm
    show kdeps model-server export k8s --engine ollama --image $llm:1 --model llama3.2 -o llm.yaml
    show kubectl apply -f llm.yaml
    check "the model server downloads its model and is ready" rollout kdeps-llm-ollama 900
    kubectl get pods,service

    note "an agent in the same cluster"
    kdeps new my-agent < /dev/null > /dev/null 2>&1
    cd my-agent || exit 1
    sed -i 's/^    name: pybot/    name: llama3.2/' resources/llm.yaml
    sed -i 's|^deploy:|&\n  scale: {min: 1, max: 1}\n  runtime:\n    env:\n      KDEPS_DEFAULT_BACKEND: openai\n      KDEPS_LLM_BASE_URL: http://kdeps-llm-ollama:8000/v1|' workflow.yaml
    check "the project is valid" kdeps validate .
    kdeps build . > ../agent.log 2>&1 || tail -20 ../agent.log
    docker image ls my-agent
    docker run --rm --entrypoint sh my-agent:1.0.0 -c 'ls /app/.kdeps/models 2> /dev/null' > ../models.txt
    check "the image of the agent has no model file" not grep -q llamafile ../models.txt
    kind load docker-image my-agent:1.0.0 --name llm
    show kdeps build --to k8s . --output k8s.yaml
    kubectl create secret generic my-agent-auth --from-literal=api-token=tok
    kubectl apply -f k8s.yaml
    check "the agent is ready" rollout my-agent 180
    ask_pod
    check "the agent answers with the model server" grep -q Paris "$WORK/body"

    note "a key, and a volume for the model"
    cd "$WORK" || exit 1
    kubectl create secret generic llm-key --from-literal=api-key=my-key
    show kdeps model-server export k8s --engine ollama --image $llm:1 --model llama3.2 \
        --storage 10Gi --api-key-secret llm-key -o llm.yaml
    show kubectl apply -f llm.yaml
    check "the model server with a key and a volume is ready" rollout kdeps-llm-ollama 900
    ask_pod
    check "without the key the agent gets no answer" not grep -q Paris "$WORK/body"
    kubectl create secret generic my-agent-env --from-literal=OPENAI_API_KEY=my-key
    kubectl rollout restart deployment/my-agent
    check "the agent with the key is ready" rollout my-agent 180
    sleep 15 # the old pod still serves for some seconds
    ask_pod
    check "with the key the agent answers" grep -q Paris "$WORK/body"
    kubectl exec deployment/kdeps-llm-ollama -- touch /root/.ollama/mark
    kubectl delete pod -l app.kubernetes.io/name=kdeps-llm-ollama
    check "the new pod is ready" rollout kdeps-llm-ollama 300
    check "the new pod has the volume of the old one" kubectl exec deployment/kdeps-llm-ollama -- test -f /root/.ollama/mark
    ask_pod
    check "the agent answers after a new start" grep -q Paris "$WORK/body"
    kubectl delete -f llm.yaml

    note "a model in the image: no --model"
    kdeps model-server build --engine llama-server --model "$GGUF_URL" --tag $llm:2 > build.log 2>&1
    check "the image with the model is built" docker image inspect $llm:2
    kind load docker-image $llm:2 --name llm
    # The name of the first server, so the agent finds it.
    show kdeps model-server export k8s --engine llama-server --image $llm:2 --name kdeps-llm-ollama -o llm.yaml
    kubectl apply -f llm.yaml
    check "the server with the model in the image is ready" rollout kdeps-llm-ollama 300
    ask_pod
    check "the agent answers with the second server" grep -q Paris "$WORK/body"
    kind delete cluster --name llm
}

title "The computer"
kdeps --version
docker --version
echo "CPUs: $(nproc)"
free -g | head -2
df -h "$HOME" | tail -1
python3 -m venv "$WORK/venv" && "$WORK/venv/bin/pip" -q install openai
trap 'kind delete cluster --name llm > /dev/null 2>&1; stop_servers; rm -rf "$WORK"' EXIT

for part in $PARTS; do
    case $part in
        ollama | llamacpp | coordinator | recipe | router | prefill | kubernetes) "part_$part" ;;
        *) echo "unknown part: $part"; FAILS=$((FAILS + 1)) ;;
    esac
done
title "Done: $FAILS checks failed"
[ "$FAILS" -eq 0 ]
