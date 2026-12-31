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

package image

import (
	"errors"
	"fmt"
	"strings"

	"github.com/kdeps/kdeps/v3/pkg/llmserver/recipe"
)

// keyScript puts the API key into LLM_API_KEY, from the variable that the
// image names, and stops a server that must have a key and has none.
const keyScript = `_key_env=%q
eval "_key=\${$_key_env:-}"
LLM_API_KEY="${_key:-${LLM_API_KEY:-}}"
export LLM_API_KEY
if [ "${LLM_AUTH_REQUIRED:-}" = "true" ] && [ -z "$LLM_API_KEY" ]; then
  echo "kdeps: this server needs an API key: set $_key_env" >&2
  exit 1
fi
if [ -n "$LLM_API_KEY" ]; then
  export OPENAI_API_KEY="${OPENAI_API_KEY:-$LLM_API_KEY}"
fi

`

const noKeyCheckScript = `if [ -n "$LLM_API_KEY" ]; then
  echo "kdeps: warning: this server does not check the API key (the recipe has no engine.api_key)" >&2
fi

`

// gatewayKeyScript runs before the engine starts: the key goes into the
// configuration of the gateway, so it must not have quotes or spaces.
const gatewayKeyScript = `case "$LLM_API_KEY" in
  *[!A-Za-z0-9._~+/=-]*)
    echo "kdeps: the API key can have only letters, digits and . _ ~ + / = -" >&2
    exit 1 ;;
esac

`

const needModelScript = `if [ -z "${LLM_MODEL:-}" ]; then
  echo "kdeps: no model: set LLM_MODEL, or build the image with --model" >&2
  exit 1
fi

`

// stopScript stops the engine when docker stops the container.
const stopScript = `ENGINE_PID=$!
trap 'kill -TERM "$ENGINE_PID" 2>/dev/null; wait "$ENGINE_PID"; exit 0' TERM INT
`

// ollamaModelScript downloads the model when Ollama does not have it, and
// stops the container when it cannot. The pull runs in the background so
// that docker stop does not have to wait for it.
const ollamaModelScript = `i=0
until ollama list >/dev/null 2>&1; do
  i=$((i+1))
  if [ $i -ge 60 ] || ! kill -0 "$ENGINE_PID" 2>/dev/null; then
    echo "kdeps: Ollama did not start" >&2
    exit 1
  fi
  sleep 1
done
if [ -z "${LLM_MODEL:-}" ]; then
  echo "kdeps: no LLM_MODEL: the server starts with the models it already has"
elif ! ollama show "$LLM_MODEL" >/dev/null 2>&1; then
  echo "kdeps: downloading the model $LLM_MODEL (only at the first start)"
  ollama pull "$LLM_MODEL" & PULL_PID=$!
  if ! wait "$PULL_PID"; then
    echo "kdeps: could not download the model $LLM_MODEL: check the name at https://ollama.com/library and the network" >&2
    exit 1
  fi
fi
`

// gatewayScript is the proxy in front of an engine that cannot check a key.
// It has no access log and no buffers, so an answer streams. The arguments
// are the public port, the engine port, the health path and the port again.
const gatewayScript = `# The gateway: it checks the API key, the engine is reachable only through it
_check=""
if [ -n "$LLM_API_KEY" ]; then
  _check="if (\$http_authorization != \"Bearer $LLM_API_KEY\") { return 401 '{\"error\":{\"message\":\"Wrong or missing API key: send Authorization: Bearer KEY\",\"type\":\"invalid_request_error\",\"code\":\"invalid_api_key\"}}'; }"
fi
umask 077
cat > /tmp/kdeps-gateway.conf <<EOF
pid /tmp/kdeps-gateway.pid;
error_log /dev/stderr error;
events {}
http {
  access_log off;
  default_type application/json;
  client_max_body_size 0;
  client_body_temp_path /tmp/kdeps-gateway-body;
  proxy_temp_path /tmp/kdeps-gateway-proxy;
  proxy_http_version 1.1;
  proxy_buffering off;
  proxy_read_timeout 1h;
  proxy_send_timeout 1h;
  proxy_set_header Host 127.0.0.1:%[2]d;
  proxy_set_header Connection "";
  server {
    listen %[1]d;
    location = %[3]s { proxy_pass http://127.0.0.1:%[2]d; }
    location / {
      $_check
      proxy_pass http://127.0.0.1:%[2]d;
    }
  }
}
EOF
nginx -c /tmp/kdeps-gateway.conf
echo "kdeps: ready on port %[1]d"
`

// RenderEntrypoint produces the container entrypoint that starts the engine.
func RenderEntrypoint(req BuildRequest) (string, error) {
	if req.Recipe == nil {
		return "", errors.New("recipe is required")
	}
	r := req.Recipe

	var b strings.Builder
	b.WriteString("#!/bin/sh\nset -e\n# kdeps model-server entrypoint\n\n")
	fmt.Fprintf(&b, keyScript, req.apiKeyEnv())
	if r.Engine.APIKey == "" {
		b.WriteString(noKeyCheckScript)
	}
	if r.NeedsModel() && r.ModelFileFormat() == "" {
		b.WriteString(needModelScript)
	}

	gateway := r.Engine.APIKey == recipe.APIKeyGateway
	if gateway {
		b.WriteString(gatewayKeyScript)
	}

	cmd := shellJoin(r.Engine.Command)
	ollama := r.Engine.Kind == recipe.EngineOllama
	if !ollama && !gateway && !r.Engine.OpenAIBridge {
		fmt.Fprintf(&b, "exec %s\n", cmd)
		return b.String(), nil
	}

	fmt.Fprintf(&b, "%s &\n%s", cmd, stopScript)
	if ollama {
		b.WriteString(ollamaModelScript)
	}
	switch {
	case gateway:
		fmt.Fprintf(&b, gatewayScript, r.API.Port, r.Engine.InternalPort, r.API.Health.Path)
	case ollama && r.Engine.OpenAIBridge:
		b.WriteString("# Start Ollama again on the published port (it has its own /v1)\n")
		b.WriteString("kill \"$ENGINE_PID\" 2>/dev/null || true\nwait \"$ENGINE_PID\" 2>/dev/null || true\n")
		fmt.Fprintf(&b, "export OLLAMA_HOST=\"0.0.0.0:%d\"\nexec %s\n", r.API.Port, cmd)
		return b.String(), nil
	}
	b.WriteString("wait \"$ENGINE_PID\"\n")
	return b.String(), nil
}
