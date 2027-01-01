#!/bin/bash
# usage: ollama_image.sh step|config|ubuntu|offline
set -uo pipefail
K=$PWD/kdeps; C=$1; W=$(mktemp -d); export HOME=$W/h; mkdir -p "$HOME/.kdeps"; cd "$W"
n() { printf '\n##### %s\n' "$*"; }
"$K" new my-agent </dev/null >/dev/null; cd my-agent
if [ "$C" = config ]; then
  printf 'llm:\n  backend: ollama\n' > "$HOME/.kdeps/config.yaml"
  sed -i 's/^    name: pybot/    name: llama3.2:1b/' resources/llm.yaml
else
  sed -i 's/^    name: pybot/    name: llama3.2:1b\n    backend: ollama/' resources/llm.yaml
fi
[ "$C" = ubuntu ] && sed -i 's/^deploy:/deploy:\n  runtime:\n    baseOS: ubuntu/' workflow.yaml
[ "$C" = offline ] && export KDEPS_OFFLINE_MODE=true
"$K" validate . | tail -5
n "Dockerfile"; "$K" build . --show-dockerfile | grep -inE '^FROM|ollama|^ENV|apk|llamafile'
n "build"; "$K" build . > b.log 2>&1; echo "build exit $?"; tail -8 b.log
docker images my-agent; docker history my-agent:1.0.0 --format '{{.Size}} {{.CreatedBy}}' | cut -c1-110 | grep -v '^0B' | head -12
export KDEPS_API_AUTH_TOKEN=tok
n "run"
NET=(); [ "$C" = offline ] && { docker network create --internal inner >/dev/null; NET=(--network inner); }
docker run -d --name agent "${NET[@]}" -p 16395:16395 -p 127.0.0.1:11434:11434 -e KDEPS_API_AUTH_TOKEN my-agent:1.0.0
for _ in $(seq 180); do docker exec agent wget -qO- http://localhost:16395/health >/dev/null 2>&1 && break; docker ps -q | grep -q . || break; sleep 1; done
echo "healthy after about $SECONDS s (from the start of the script)"; docker logs agent 2>&1 | tr '\r' '\n' | grep -v '^pulling' | tail -50
for i in 1 2; do
  n "ask $i"; s=$SECONDS
  docker exec agent curl -sS -m 400 -w ' [%{http_code}]\n' -X POST http://localhost:16395/api/v1/chat -H "Authorization: Bearer tok" -H "Content-Type: application/json" -d '{"q": "What is the capital of France? One word."}' | cut -c1-900
  echo "after $((SECONDS-s)) s"
done
n "inside"; docker exec agent sh -c 'id; command -v ollama; ollama list; ls -la /app /app/.ollama /app/.kdeps/models; tail -5 /var/log/ollama.err.log; grep -ci "gpu" /var/log/ollama.err.log'
docker logs agent 2>&1 | tr '\r' '\n' | tail -15
n "ollama from outside"; curl -sS -m 5 http://127.0.0.1:11434/api/tags | cut -c1-200
n "health"; docker inspect agent --format '{{.State.Status}} {{if .State.Health}}{{.State.Health.Status}}{{end}}'
n "stop"; s=$SECONDS; docker stop agent; echo "stopped in $((SECONDS-s)) s, exit $(docker inspect agent --format '{{.State.ExitCode}}')"
