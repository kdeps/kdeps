#!/bin/bash
# Copyright 2026 Kdeps, KvK 94834768
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#     http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.

# E2E: a web app on top of an agent. HTTPS with the default scale to zero.

set -uo pipefail
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"
cd "$SCRIPT_DIR"

echo "Testing a web app on top of an agent..."

if ! command -v python3 &> /dev/null; then
    test_skipped "Web app - python3 not available"
    return 0 2>/dev/null || exit 0
fi

WA_DIR=$(mktemp -d)
WA_PID=""
wa_port() { python3 -c 'import socket; s=socket.socket(); s.bind(("127.0.0.1",0)); print(s.getsockname()[1]); s.close()'; }
wa_stop() {
    [ -n "$WA_PID" ] && { kill "$WA_PID" 2>/dev/null; wait "$WA_PID" 2>/dev/null; }
    WA_PID=""
}
# wa_start DIR PORT [flags]: run the workflow and wait for "Server ready!".
wa_start() {
    local dir="$1" port="$2"; shift 2
    "$KDEPS_BIN" run "$dir/workflow.yaml" "$@" > "$dir.log" 2>&1 &
    WA_PID=$!
    wait_for_kdeps_port "$port" 30
}
# wa_check NAME WANT GOT: GOT has the text WANT.
wa_check() {
    case "$3" in
        *"$2"*) test_passed "Web app - $1" ;;
        *) test_failed "Web app - $1" "want: $2, got: $3" ;;
    esac
}

# HTTPS: the port answers TLS, also when kdeps holds it to scale to zero.
if command -v openssl &> /dev/null; then
    WA_PORT=$(wa_port)
    mkdir -p "$WA_DIR/tls"
    # Relative file names: with no path conversion (for -subj), the openssl of
    # Windows does not know the /tmp of this shell.
    (cd "$WA_DIR/tls" && MSYS_NO_PATHCONV=1 openssl req -x509 -newkey rsa:2048 -nodes -days 2 \
        -subj /CN=localhost -keyout key.pem -out crt.pem 2>/dev/null)
    cat > "$WA_DIR/tls/workflow.yaml" <<EOF
apiVersion: kdeps.io/v1
kind: Workflow
metadata: {name: web-app-tls, version: "1.0.0", targetActionId: a}
deploy:
  certFile: crt.pem
  keyFile: key.pem
  apiServer:
    hostIp: "127.0.0.1"
    portNum: $WA_PORT
    routes: [{path: /hi, methods: [GET], public: true}]
resources:
  - actionId: a
    apiResponse: {response: tls-ok}
EOF
    if wa_start "$WA_DIR/tls" "$WA_PORT"; then
        OUT=$(curl -sk -i -m 20 "https://127.0.0.1:$WA_PORT/hi")
        wa_check "HTTPS answers on the port that kdeps holds" "tls-ok" "$OUT"
        wa_check "the session cookie is Secure" "; Secure" "$OUT"
        wa_check "the printed address is https" "https://127.0.0.1:$WA_PORT/hi" "$(cat "$WA_DIR/tls.log")"
    else
        fail_server_startup "Web app - HTTPS server startup" "$WA_DIR/tls.log"
    fi
    wa_stop
    grep -v keyFile "$WA_DIR/tls/workflow.yaml" > "$WA_DIR/tls/w2" && mv "$WA_DIR/tls/w2" "$WA_DIR/tls/workflow.yaml"
    wa_check "validate refuses a certFile with no keyFile" "needs deploy.keyFile" \
        "$("$KDEPS_BIN" validate "$WA_DIR/tls" 2>&1)"
else
    test_skipped "Web app - HTTPS (openssl not available)"
fi

# An app route: the request waits for the app, links and redirects hold under
# the path of the route, and the app stops with kdeps.
WA_PORT=$(wa_port)
WA_APP_PORT=$(wa_port)
mkdir -p "$WA_DIR/app/site"
cat > "$WA_DIR/app/site/app.py" <<EOF
import http.server, time
time.sleep(1)
class App(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        self.send_response(302 if self.path == "/old" else 200)
        if self.path == "/old":
            self.send_header("Location", "/new")
        self.end_headers()
        self.wfile.write(("app saw " + self.path + " under " + self.headers["X-Forwarded-Prefix"]).encode())
http.server.HTTPServer(("127.0.0.1", $WA_APP_PORT), App).serve_forever()
EOF
cat > "$WA_DIR/app/workflow.yaml" <<EOF
apiVersion: kdeps.io/v1
kind: Workflow
metadata: {name: web-app-proxy, version: "1.0.0", targetActionId: none}
deploy:
  webServer:
    hostIp: "127.0.0.1"
    portNum: $WA_PORT
    routes:
      - {path: /app, serverType: app, publicPath: ./site, appPort: $WA_APP_PORT, command: "python3 app.py && echo ended"}
EOF
if wa_start "$WA_DIR/app" "$WA_PORT"; then
    wa_check "the first request waits for the app and gets the slash" "app saw / under /app" \
        "$(curl -sL -m 60 "http://127.0.0.1:$WA_PORT/app")"
    wa_check "a redirect of the app stays under its route" "app saw /new under /app" \
        "$(curl -sL -m 20 "http://127.0.0.1:$WA_PORT/app/old")"
else
    fail_server_startup "Web app - app route startup" "$WA_DIR/app.log"
fi
wa_stop
case "$(uname -s 2>/dev/null)" in
    MINGW* | MSYS* | CYGWIN*) ;; # kill ends kdeps there without a chance to stop the app
    *)
        curl -s -m 5 "http://127.0.0.1:$WA_APP_PORT/" > /dev/null
        wa_check "the app stops with kdeps" "7" "$?"
        ;;
esac
wa_check "run --plan shows the pages" "/app: the app on port $WA_APP_PORT, started with: python3 app.py" \
    "$("$KDEPS_BIN" run "$WA_DIR/app/workflow.yaml" --plan 2>&1)"
sed "s/serverType: app, //" "$WA_DIR/app/workflow.yaml" > "$WA_DIR/app/w2" && mv "$WA_DIR/app/w2" "$WA_DIR/app/workflow.yaml"
wa_check "validate refuses a route with no serverType" "serverType is missing" \
    "$("$KDEPS_BIN" validate "$WA_DIR/app" 2>&1)"

# Static pages: no hidden files, single page apps, and the pages stay after a
# save in dev mode.
WA_PORT=$(wa_port)
mkdir -p "$WA_DIR/pages/public"
echo "spa-index" > "$WA_DIR/pages/public/index.html"
echo "SECRET=1" > "$WA_DIR/pages/public/.env"
cat > "$WA_DIR/pages/workflow.yaml" <<EOF
apiVersion: kdeps.io/v1
kind: Workflow
metadata: {name: web-app-pages, version: "1.0.0", targetActionId: a}
deploy:
  apiServer:
    hostIp: "127.0.0.1"
    portNum: $WA_PORT
    routes: [{path: /hi, methods: [GET], public: true}]
  webServer:
    hostIp: "127.0.0.1"
    portNum: $WA_PORT
    routes: [{path: /, serverType: static, publicPath: ./public, spa: true}]
resources:
  - actionId: a
    apiResponse: {response: before-save}
EOF
if wa_start "$WA_DIR/pages" "$WA_PORT" --dev; then
    wa_check "a page of a single page app gets index.html" "spa-index" "$(curl -s -m 20 "http://127.0.0.1:$WA_PORT/users/7")"
    wa_check "HEAD works" "200" "$(curl -s -m 20 -I "http://127.0.0.1:$WA_PORT/" | head -1)"
    wa_check "hidden files are not served" "404" \
        "$(curl -s -m 20 -o "$NULL_PATH" -w '%{http_code}' "http://127.0.0.1:$WA_PORT/.env")"
    sed "s/before-save/after-save/" "$WA_DIR/pages/workflow.yaml" > "$WA_DIR/pages/w2"
    cat "$WA_DIR/pages/w2" > "$WA_DIR/pages/workflow.yaml"
    for _ in $(seq 30); do
        curl -s -m 5 "http://127.0.0.1:$WA_PORT/hi" | grep -q after-save && break
        sleep 0.5
    done
    wa_check "the pages stay after a save in dev mode" "spa-index" "$(curl -s -m 20 "http://127.0.0.1:$WA_PORT/")"
else
    fail_server_startup "Web app - static pages startup" "$WA_DIR/pages.log"
fi
wa_stop
wa_check "a project with no resources folder can be packaged" "web-app-pages-1.0.0.kdeps" \
    "$(cd "$WA_DIR" && "$KDEPS_BIN" build --to package pages 2>&1)"

# Path parameters, and a private route beside a public one that also matches
# ("command curl": the curl of common.sh sends the API token).
WA_PORT=$(wa_port)
mkdir -p "$WA_DIR/params"
cat > "$WA_DIR/params/workflow.yaml" <<EOF
apiVersion: kdeps.io/v1
kind: Workflow
metadata: {name: web-app-params, version: "1.0.0", targetActionId: a}
deploy:
  apiServer:
    hostIp: "127.0.0.1"
    portNum: $WA_PORT
    routes:
      - {path: "/users/:id", methods: [GET], public: true}
      - {path: /users/admin, methods: [GET]}
resources:
  - actionId: a
    validations: {routes: ["/users/:id"]}
    apiResponse: {response: "user {{ get('id') }}"}
EOF
if wa_start "$WA_DIR/params" "$WA_PORT"; then
    wa_check "a path parameter is readable" "user 7" "$(curl -s -m 20 "http://127.0.0.1:$WA_PORT/users/7?id=8")"
    wa_check "a public /users/:id does not open /users/admin" "401" \
        "$(command curl -s -m 20 -o "$NULL_PATH" -w '%{http_code}' "http://127.0.0.1:$WA_PORT/users/admin")"
else
    fail_server_startup "Web app - path parameters startup" "$WA_DIR/params.log"
fi
wa_stop

# A browser form: a checkbox, a field left empty, and a field that repeats.
WA_PORT=$(wa_port)
mkdir -p "$WA_DIR/form"
cat > "$WA_DIR/form/workflow.yaml" <<EOF
apiVersion: kdeps.io/v1
kind: Workflow
metadata: {name: web-app-form, version: "1.0.0", targetActionId: a}
deploy:
  apiServer:
    hostIp: "127.0.0.1"
    portNum: $WA_PORT
    routes: [{path: /form, methods: [POST], public: true}]
resources:
  - actionId: a
    validations:
      required: [name]
      rules:
        - {field: age, type: integer, min: 18}
        - {field: ok, type: boolean}
        - {field: tags, type: array}
        - {field: size, type: integer, enum: [1, 2]}
    apiResponse: {response: {tags: "{{ get('tags') }}"}}
EOF
if wa_start "$WA_DIR/form" "$WA_PORT"; then
    wa_check "a browser form passes its rules" '"tags":["a","b"]' \
        "$(curl -s -m 20 "http://127.0.0.1:$WA_PORT/form" -d 'name=x&age=&ok=on&tags=a&tags=b&size=2')"
    wa_check "enum counts for a number" "must be one of: [1 2]" \
        "$(curl -s -m 20 "http://127.0.0.1:$WA_PORT/form" -d 'name=x&size=3')"
else
    fail_server_startup "Web app - form startup" "$WA_DIR/form.log"
fi
wa_stop
sed "s/min: 18/min: 18, max: 2/" "$WA_DIR/form/workflow.yaml" > "$WA_DIR/form/w2" && mv "$WA_DIR/form/w2" "$WA_DIR/form/workflow.yaml"
wa_check "validate refuses a min above its max" "min 18 is more than max 2" \
    "$("$KDEPS_BIN" validate "$WA_DIR/form" 2>&1)"

# --- end of the scenarios ---
rm -rf "$WA_DIR"
echo ""
