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


# E2E: network.proxy, network.no_proxy and network.ca_file of config.yaml. A
# proxy that opens HTTPS with the certificate of a company is the only way to
# the host api.corp.example, for kdeps and for the programs it starts.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing a company network..."

if ! command -v python3 &> /dev/null || ! command -v openssl &> /dev/null; then
    test_skipped "company network - python3 or openssl not available"
    return 0 2>/dev/null || exit 0
fi
case "$(uname -s)" in
    MINGW*|MSYS*|CYGWIN*)
        test_skipped "company network - Windows has no file with the system certificates"
        return 0 2>/dev/null || exit 0 ;;
esac

CN_DIR=$(mktemp -d)
CN_PID=""
trap 'kill $CN_PID 2>/dev/null; rm -rf "$CN_DIR"' EXIT
mkdir -p "$CN_DIR/app"

openssl req -x509 -newkey rsa:2048 -nodes -days 2 -subj "/CN=Example Corp Root CA" \
    -addext "keyUsage=critical,keyCertSign,cRLSign" \
    -keyout "$CN_DIR/ca.key" -out "$CN_DIR/ca.pem" >/dev/null 2>&1
openssl req -newkey rsa:2048 -nodes -subj "/CN=api.corp.example" \
    -keyout "$CN_DIR/host.key" -out "$CN_DIR/host.csr" >/dev/null 2>&1
printf 'subjectAltName=DNS:api.corp.example\nextendedKeyUsage=serverAuth\n' > "$CN_DIR/host.ext"
openssl x509 -req -days 2 -in "$CN_DIR/host.csr" -CA "$CN_DIR/ca.pem" -CAkey "$CN_DIR/ca.key" -CAcreateserial \
    -extfile "$CN_DIR/host.ext" -out "$CN_DIR/host.crt" >/dev/null 2>&1

cat > "$CN_DIR/proxy.py" <<'PY'
import http.server, socketserver, ssl, sys
folder = sys.argv[1]
tls = ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER)
tls.load_cert_chain(folder + "/host.crt", folder + "/host.key")

class Proxy(http.server.BaseHTTPRequestHandler):
    def do_CONNECT(self):
        self.send_response(200)
        self.end_headers()
        try:
            conn = tls.wrap_socket(self.connection, server_side=True)
            request = conn.recv(65536).decode()
            body = b"through the proxy"
            conn.sendall(b"HTTP/1.1 200 OK\r\nConnection: close\r\nContent-Length: %d\r\n\r\n%s" % (len(body), body))
            conn.close()
        except OSError:
            pass
        self.close_connection = True

    def log_message(self, *args):
        pass

class Server(socketserver.ThreadingMixIn, http.server.HTTPServer):
    daemon_threads = True

server = Server(("127.0.0.1", 0), Proxy)
open(folder + "/port", "w").write(str(server.server_port))
server.serve_forever()
PY
python3 "$CN_DIR/proxy.py" "$CN_DIR" &
CN_PID=$!
for _ in $(seq 1 50); do
    [ -s "$CN_DIR/port" ] && break
    sleep 0.1
done
CN_PORT=$(cat "$CN_DIR/port")

cat > "$CN_DIR/app/workflow.yaml" <<YAML
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: company-network-e2e
  version: "1.0.0"
  targetActionId: response
resources:
  - actionId: web
    name: Web
    flow: {onError: {action: continue}}
    component: {name: http_request, with: {url: "https://api.corp.example/x"}}
  - actionId: script
    name: Script
    flow: {onError: {action: continue}}
    component:
      name: exec
      with:
        command: python3 "$CN_DIR/app/fetch.py"
  - actionId: response
    name: Response
    flow: {requires: [web, script]}
    apiResponse:
      success: true
      response: {web: "{{ output('web') }}", script: "{{ output('script') }}"}
YAML

cat > "$CN_DIR/app/fetch.py" <<'PY'
import os, urllib.request
print("python " + urllib.request.urlopen("https://api.corp.example/x").read().decode())
print("local " + os.environ["NO_PROXY"])
PY

# The settings of the test alone: config.yaml in a new folder, no proxy of the
# machine.
cn_kdeps() {
    env -u HTTPS_PROXY -u https_proxy -u HTTP_PROXY -u http_proxy -u NO_PROXY -u no_proxy \
        -u SSL_CERT_FILE -u REQUESTS_CA_BUNDLE -u CURL_CA_BUNDLE KDEPS_CONFIG_PATH="$CN_DIR/config.yaml" "$KDEPS_BIN" "$@"
}

# The parts of kdeps that the run needs come from the network of the machine.
"$KDEPS_BIN" validate "$CN_DIR/app" >/dev/null 2>&1

cn_kdeps config --set "network.proxy=http://127.0.0.1:$CN_PORT" >/dev/null 2>&1
CN_OUT=$(cn_kdeps run "$CN_DIR/app" 2>&1)
if [[ "$CN_OUT" == *'does not trust \"Example Corp Root CA\"'*"network.ca_file"* && "$CN_OUT" != *"through the proxy"* ]]; then
    test_passed "company network - an unknown certificate is refused, and the error names the setting"
else
    test_failed "company network - an unknown certificate is refused, and the error names the setting" "$CN_OUT"
fi

cn_kdeps config --set "network.ca_file=$CN_DIR/ca.pem" --set network.no_proxy=.other.example >/dev/null 2>&1
CN_OUT=$(cn_kdeps run "$CN_DIR/app" 2>&1)
if [[ "$CN_OUT" == *"through the proxy"* ]]; then
    test_passed "company network - http_request uses network.proxy and network.ca_file"
else
    test_failed "company network - http_request uses network.proxy and network.ca_file" "$CN_OUT"
fi
if [[ "$CN_OUT" == *"python through the proxy"*"local localhost,127.0.0.1,::1,.other.example"* ]]; then
    test_passed "company network - a program that a step starts uses them too"
else
    test_failed "company network - a program that a step starts uses them too" "$CN_OUT"
fi

CN_OUT=$(cn_kdeps model-server build --engine ollama --model llama3.2 --show-dockerfile 2>&1)
if [[ "$CN_OUT" == *"COPY company-ca.crt "*"SSL_CERT_FILE="*"BEGIN CERTIFICATE"* ]]; then
    test_passed "company network - an image gets the certificate"
else
    test_failed "company network - an image gets the certificate" "$CN_OUT"
fi

CN_OUT=$(cn_kdeps config --set "network.ca_file=$CN_DIR/ca.key" 2>&1)
if [[ "$CN_OUT" == *"has no certificate"* ]]; then
    test_passed "company network - a file with no certificate is refused"
else
    test_failed "company network - a file with no certificate is refused" "$CN_OUT"
fi
