#!/bin/bash
# One-off runs of deploy instructions that the docs describe: the systemd
# service, HTTPS with a certificate of your own on port 443, Knative and KEDA.
# No keys, no registry, a throwaway kind cluster. Each part goes on after a
# failure and prints what it saw.
#
#   KDEPS_BIN=./kdeps PARTS="systemd tls knative keda" bash tests/e2e/deploy_extra.sh

set -uo pipefail

KDEPS_BIN="$(realpath "${KDEPS_BIN:-./kdeps}")"
PARTS="${PARTS:-systemd tls knative keda}"
WORK="$(mktemp -d)"
NAME=my-agent
IMAGE="$NAME:1.0.0"
PORT=16395
CLUSTER=kdeps-deploy-extra
FAILED=0
TOKEN="$(openssl rand -hex 24)"

pass() { echo "PASS: $1"; }
fail() { echo "FAIL: $1"; FAILED=$((FAILED + 1)); }
note() { echo; echo "=== $1"; }
has() { [[ " $PARTS " == *" $1 "* ]]; }

wait_for() { # URL SECONDS [curl options]
    local url="$1" secs="$2"; shift 2
    for _ in $(seq "$secs"); do
        curl -fsS -o /dev/null "$@" "$url" 2>/dev/null && return 0
        sleep 1
    done
    return 1
}

chat() { # BASE [curl options]: one call of the page's curl, prints body and status
    local base="$1"; shift
    curl -sS -m 180 -w '\n%{http_code}\n' "$@" -X POST "$base/api/v1/chat" \
        -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" -d '{"q": "Hello"}'
}

new_project() { # DIR
    mkdir -p "$(dirname "$1")"
    (cd "$(dirname "$1")" && "$KDEPS_BIN" new "$(basename "$1")" </dev/null >/dev/null)
}

set_scale() { # FILE LINES...: put a scale block under deploy:
    local file="$1"; shift
    local block="deploy:\n  scale:"
    for line in "$@"; do block="$block\n    $line"; done
    sed -i "0,/^deploy:/s//$block/" "$file"
}

export HOME="${HOME:-/root}"

# ---------------------------------------------------------------------------
if has systemd; then
    note "systemd page: the unit of docs/v2/deploy/keep-running.md"
    sudo useradd --system --create-home --shell /usr/sbin/nologin kdeps 2>&1 || true
    sudo install -m 0755 "$KDEPS_BIN" /usr/local/bin/kdeps
    new_project "$WORK/srv/$NAME"
    sudo rm -rf "/srv/$NAME" && sudo mv "$WORK/srv/$NAME" "/srv/$NAME"
    echo "KDEPS_API_AUTH_TOKEN=$TOKEN" | sudo tee "/srv/$NAME/.env" >/dev/null
    [ -n "${KDEPS_ASSETS_SRC:-}" ] && echo "KDEPS_ASSETS_SRC=$KDEPS_ASSETS_SRC" | sudo tee -a "/srv/$NAME/.env" >/dev/null
    sudo chmod 600 "/srv/$NAME/.env"
    sudo chown -R kdeps:kdeps "/srv/$NAME"
    sudo tee /etc/systemd/system/$NAME.service >/dev/null <<EOF
[Unit]
Description=$NAME (kdeps)
After=network-online.target
Wants=network-online.target

[Service]
User=kdeps
WorkingDirectory=/srv/$NAME
Environment=KDEPS_BIND_PORT=$PORT
ExecStart=/usr/local/bin/kdeps run workflow.yaml
Restart=on-failure
RestartSec=5
KillMode=mixed
TimeoutStopSec=75

[Install]
WantedBy=multi-user.target
EOF
    sudo systemctl daemon-reload
    sudo systemctl enable --now $NAME && pass "systemctl enable --now" || fail "systemctl enable --now"
    if wait_for "http://localhost:$PORT/health" 90; then
        pass "/health answers under systemd"
        out="$(chat "http://localhost:$PORT")"; echo "$out"
        [ "$(echo "$out" | tail -1)" = "200" ] && pass "the chat call answers 200 (the token comes from .env)" || fail "the chat call does not answer 200"
    else
        fail "/health does not answer in 90s"
    fi
    sudo journalctl -u $NAME --no-pager | tail -25
    echo "active: $(systemctl is-active $NAME)   user of the process: $(ps -o user= -p "$(systemctl show -p MainPID --value $NAME)" 2>/dev/null)"

    note "systemd page: a second start on the same port is an error (KDEPS_BIND_PORT)"
    out="$(cd "/srv/$NAME" && sudo -u kdeps env KDEPS_BIND_PORT=$PORT KDEPS_API_AUTH_TOKEN="$TOKEN" timeout 30 /usr/local/bin/kdeps run workflow.yaml 2>&1 | tail -5)"
    echo "$out"
    echo "$out" | grep -qiE 'in use|already' && pass "a port in use is an error with KDEPS_BIND_PORT" || fail "no 'in use' error with KDEPS_BIND_PORT"

    note "systemd page: Restart=on-failure starts kdeps again after a kill"
    pid1="$(systemctl show -p MainPID --value $NAME)"
    sudo kill -9 "$pid1"
    sleep 12
    pid2="$(systemctl show -p MainPID --value $NAME)"
    echo "pid before $pid1, after $pid2, active: $(systemctl is-active $NAME)"
    { [ "$pid2" != "0" ] && [ "$pid1" != "$pid2" ] && wait_for "http://localhost:$PORT/health" 60; } \
        && pass "systemd starts the agent again" || fail "the agent is not back after a kill"

    note "systemd page: systemctl stop"
    start=$(date +%s)
    sudo systemctl stop $NAME
    echo "stop took $(( $(date +%s) - start ))s, result: $(systemctl show -p Result --value $NAME)"
    [ "$(systemctl show -p Result --value $NAME)" = "success" ] && pass "a clean stop" || fail "the stop is not clean"
    sudo journalctl -u $NAME --no-pager | tail -8
fi

# ---------------------------------------------------------------------------
if has tls; then
    note "TLS page: Try HTTPS on your computer (certificate files, kdeps run)"
    new_project "$WORK/tls/$NAME"
    cd "$WORK/tls/$NAME" || exit 1
    openssl req -x509 -newkey rsa:2048 -nodes -days 30 -subj /CN=localhost \
        -keyout server.key -out server.crt 2>/dev/null
    sed -i '0,/^deploy:/s//deploy:\n  certFile: "server.crt"\n  keyFile: "server.key"/' workflow.yaml
    "$KDEPS_BIN" validate . >/dev/null && pass "kdeps validate with certFile and keyFile" || fail "kdeps validate with certFile"
    KDEPS_API_AUTH_TOKEN="$TOKEN" KDEPS_BIND_PORT=$PORT "$KDEPS_BIN" run --dev >"$WORK/tls.log" 2>&1 &
    TLS_PID=$!
    if wait_for "https://localhost:$PORT/health" 60 -k; then
        pass "curl -k https://localhost:$PORT/health answers"
    else
        fail "https /health does not answer"
    fi
    grep -n 'https://' "$WORK/tls.log" | head -3
    grep -q "https://localhost:$PORT" "$WORK/tls.log" && pass "kdeps run prints its Try it command with https://" || fail "no https:// in the Try it command"
    status="$(curl -s -o /dev/null -w '%{http_code}' "http://localhost:$PORT/health")"
    [ "$status" = "400" ] && pass "a call with http:// gets 400" || fail "a call with http:// gets $status"
    out="$(chat "https://localhost:$PORT" -k)"; echo "$out" | tail -2
    [ "$(echo "$out" | tail -1)" = "200" ] && pass "the chat call over HTTPS answers 200" || fail "the chat call over HTTPS does not answer 200"
    kill "$TLS_PID" 2>/dev/null; wait "$TLS_PID" 2>/dev/null
    tail -5 "$WORK/tls.log"

    if has systemd; then
        note "TLS page with the systemd unit: port 443 as a user that is not root"
        sudo cp server.crt server.key "/srv/$NAME/"
        sudo sed -i '0,/^deploy:/s//deploy:\n  certFile: "server.crt"\n  keyFile: "server.key"/' "/srv/$NAME/workflow.yaml"
        sudo chown kdeps:kdeps "/srv/$NAME/server.crt" "/srv/$NAME/server.key"
        sudo sed -i "s/^Environment=KDEPS_BIND_PORT=.*/Environment=KDEPS_BIND_PORT=443/" /etc/systemd/system/$NAME.service
        sudo systemctl daemon-reload
        sudo systemctl restart $NAME
        sleep 15
        echo "without AmbientCapabilities: active=$(systemctl is-active $NAME)"
        sudo journalctl -u $NAME --no-pager | tail -6
        wait_for "https://localhost/health" 5 -k && fail "port 443 opens without the capability (the page says it cannot)" \
            || pass "without AmbientCapabilities the agent does not open port 443"
        sudo sed -i "s/^Environment=KDEPS_BIND_PORT=443/Environment=KDEPS_BIND_PORT=443\nAmbientCapabilities=CAP_NET_BIND_SERVICE/" /etc/systemd/system/$NAME.service
        sudo systemctl daemon-reload
        sudo systemctl restart $NAME
        if wait_for "https://localhost/health" 90 -k; then
            pass "with AmbientCapabilities=CAP_NET_BIND_SERVICE, https://localhost/health answers on 443"
            out="$(chat "https://localhost" -k)"; echo "$out" | tail -2
            [ "$(echo "$out" | tail -1)" = "200" ] && pass "the chat call on 443 answers 200" || fail "the chat call on 443 does not answer 200"
        else
            fail "https on 443 does not answer with the capability"
            sudo journalctl -u $NAME --no-pager | tail -15
        fi
        sudo systemctl stop $NAME
    fi

    note "TLS in an image: port 443, the health check of Docker"
    sed -i 's/portNum: 16395/portNum: 443/' workflow.yaml
    mkdir -p data && mv server.crt server.key data/
    sed -i 's#certFile: "server.crt"#certFile: "data/server.crt"#; s#keyFile: "server.key"#keyFile: "data/server.key"#' workflow.yaml
    grep -nE 'certFile|keyFile|portNum' workflow.yaml
    if "$KDEPS_BIN" bundle build . --tag tls-agent:1.0.0 >"$WORK/tls-build.log" 2>&1; then
        grep -nE 'EXPOSE|HEALTHCHECK|  CMD' <("$KDEPS_BIN" bundle build . --show-dockerfile 2>&1)
        tail -4 "$WORK/tls-build.log"
        docker run -d --name deploy-extra-tls -p 8443:443 -e KDEPS_API_AUTH_TOKEN="$TOKEN" tls-agent:1.0.0 >/dev/null
        if wait_for "https://localhost:8443/health" 90 -k; then
            pass "the container serves HTTPS on port 443 as a user that is not root"
        else
            fail "the container does not serve HTTPS on 443"
        fi
        docker logs deploy-extra-tls >"$WORK/tls-run.log" 2>&1; tail -12 "$WORK/tls-run.log"
        sleep 100   # start period 30s, then 3 checks 30s apart
        health="$(docker inspect -f '{{.State.Health.Status}}' deploy-extra-tls)"
        docker inspect -f '{{range .State.Health.Log}}{{.ExitCode}} {{.Output}}{{end}}' deploy-extra-tls | tail -3
        [ "$health" = "healthy" ] && pass "docker reports the HTTPS container healthy" || fail "docker reports the HTTPS container '$health'"
        docker rm -f deploy-extra-tls >/dev/null
    else
        tail -20 "$WORK/tls-build.log"
        fail "kdeps bundle build with certificate files"
    fi
fi

# ---------------------------------------------------------------------------
if has knative || has keda; then
    note "A project and an image for the cluster"
    new_project "$WORK/k8s/$NAME"
    cd "$WORK/k8s/$NAME" || exit 1
    "$KDEPS_BIN" bundle build . >"$WORK/build.log" 2>&1 && pass "kdeps bundle build" || { tail -20 "$WORK/build.log"; fail "kdeps bundle build"; }
    kind create cluster --name "$CLUSTER" --wait 120s >/dev/null 2>&1 || fail "kind create cluster"
    kind load docker-image "$IMAGE" --name "$CLUSTER" >/dev/null 2>&1 || fail "kind load docker-image"
    kubectl create secret generic "$NAME-auth" --from-literal=api-token="$TOKEN"
fi

if has knative; then
    note "Kubernetes page: the default file on a cluster with Knative Serving and Kourier"
    cp workflow.yaml "$WORK/workflow.orig"
    set_scale workflow.yaml "min: 0" "max: 2" "idle: 30s"
    "$KDEPS_BIN" export k8s . --output "$WORK/knative.yaml" 2>&1 | tail -5
    grep -nE 'autoscaling|scale|timeoutSeconds|containerConcurrency|image:' "$WORK/knative.yaml"
    KN=https://github.com/knative/serving/releases/latest/download
    kubectl apply -f "$KN/serving-crds.yaml" >/dev/null
    kubectl apply -f "$KN/serving-core.yaml" >/dev/null
    kubectl apply -f https://github.com/knative/net-kourier/releases/latest/download/kourier.yaml >/dev/null
    kubectl patch configmap/config-network -n knative-serving --type merge \
        -p '{"data":{"ingress-class":"kourier.ingress.networking.knative.dev"}}'
    kubectl patch configmap/config-domain -n knative-serving --type merge -p '{"data":{"example.com":""}}'
    # The image is only on the node, so Knative must not look up its digest in a registry.
    kubectl patch configmap/config-deployment -n knative-serving --type merge \
        -p '{"data":{"registries-skipping-tag-resolving":"index.docker.io,docker.io,kind.local,ko.local,dev.local"}}'
    kubectl wait --for=condition=Available deployment --all -n knative-serving --timeout=240s >/dev/null || fail "Knative Serving is not ready"
    kubectl wait --for=condition=Available deployment --all -n kourier-system --timeout=180s >/dev/null || fail "Kourier is not ready"
    kubectl get pods -n knative-serving --no-headers | awk '{print $1, $3}'
    sleep 10
    kubectl apply -f "$WORK/knative.yaml" && pass "kubectl apply of the Knative Service" || fail "kubectl apply of the Knative Service"
    if kubectl wait --for=condition=Ready "ksvc/$NAME" --timeout=240s; then
        pass "the Knative Service is Ready"
    else
        fail "the Knative Service is not Ready"
        kubectl get ksvc,revision,pods -o wide
        kubectl describe revision | tail -30
        kubectl describe pods -l "app=$NAME" | tail -30
        kubectl logs -l "app=$NAME" --all-containers --tail=30
    fi
    kubectl get ksvc "$NAME"
    host="$(kubectl get ksvc "$NAME" -o jsonpath='{.status.url}' | sed 's#^https\?://##')"
    kubectl port-forward -n kourier-system service/kourier 18080:80 >/dev/null 2>&1 &
    KN_PID=$!
    sleep 3
    out="$(chat "http://localhost:18080" -H "Host: $host")"; echo "$out" | tail -2
    [ "$(echo "$out" | tail -1)" = "200" ] && pass "a call through Knative answers 200" || fail "a call through Knative does not answer 200"
    echo "pods now: $(kubectl get pods -l "app=$NAME" --no-headers 2>/dev/null | wc -l)"
    echo "waiting 150s for scale to zero (idle: 30s)"
    sleep 150
    pods="$(kubectl get pods -l "app=$NAME" --no-headers 2>/dev/null | grep -vc Terminating)"
    [ "$pods" = "0" ] && pass "no pod after the idle time: scale to zero" || { fail "$pods pod(s) left after the idle time"; kubectl get pods -l "app=$NAME"; }
    start=$(date +%s)
    out="$(chat "http://localhost:18080" -H "Host: $host")"; echo "$out" | tail -2
    echo "the first call from zero took $(( $(date +%s) - start ))s"
    [ "$(echo "$out" | tail -1)" = "200" ] && pass "a call wakes a pod from zero and answers 200" || fail "a call from zero does not answer 200"
    kill "$KN_PID" 2>/dev/null
    kubectl delete -f "$WORK/knative.yaml" >/dev/null 2>&1
    cp "$WORK/workflow.orig" workflow.yaml
fi

if has keda; then
    note "Kubernetes page: engine keda on a cluster with KEDA and its HTTP add-on"
    cp workflow.yaml "$WORK/workflow.orig"
    set_scale workflow.yaml "min: 0" "max: 2" "idle: 30s" "engine: keda"
    "$KDEPS_BIN" export k8s . --output "$WORK/keda.yaml" 2>&1 | tail -5
    awk '/^kind: HTTPScaledObject/{f=1} f' "$WORK/keda.yaml"
    helm repo add kedacore https://kedacore.github.io/charts >/dev/null 2>&1
    helm repo update >/dev/null 2>&1
    helm install keda kedacore/keda --namespace keda --create-namespace --wait --timeout 5m >/dev/null 2>&1 || fail "helm install keda"
    helm install http-add-on kedacore/keda-add-ons-http --namespace keda --wait --timeout 5m >/dev/null 2>&1 || fail "helm install keda-add-ons-http"
    helm list -n keda
    kubectl get svc -n keda --no-headers | awk '{print $1, $5}'
    if kubectl apply -f "$WORK/keda.yaml"; then
        pass "kubectl apply of the KEDA file"
    else
        fail "kubectl apply of the KEDA file"
    fi
    sleep 20
    kubectl get httpscaledobject,deployment,pods 2>&1
    kubectl describe httpscaledobject "$NAME" 2>&1 | tail -20
    proxy="$(kubectl get svc -n keda --no-headers | awk '/interceptor-proxy/{print $1}')"
    kubectl port-forward -n keda "service/$proxy" 18081:8080 >/dev/null 2>&1 &
    KEDA_PID=$!
    sleep 3
    for hostname in "$NAME" "$NAME.default.svc.cluster.local" "localhost:18081"; do
        start=$(date +%s)
        out="$(chat "http://localhost:18081" -H "Host: $hostname")"
        echo "Host $hostname: status $(echo "$out" | tail -1) after $(( $(date +%s) - start ))s: $(echo "$out" | head -1 | cut -c1-160)"
        [ "$(echo "$out" | tail -1)" = "200" ] && { KEDA_HOST="$hostname"; break; }
    done
    [ -n "${KEDA_HOST:-}" ] && pass "a call through the KEDA interceptor answers 200 (Host: $KEDA_HOST)" || fail "no call through the KEDA interceptor answers 200"
    kubectl get pods -l "app=$NAME"
    echo "waiting 150s for scale to zero"
    sleep 150
    pods="$(kubectl get pods -l "app=$NAME" --no-headers 2>/dev/null | grep -vc Terminating)"
    [ "$pods" = "0" ] && pass "no pod after the idle time: scale to zero" || { fail "$pods pod(s) left after the idle time"; kubectl get pods -l "app=$NAME"; }
    kill "$KEDA_PID" 2>/dev/null
fi

kind delete cluster --name "$CLUSTER" >/dev/null 2>&1
echo
if [ "$FAILED" -gt 0 ]; then
    echo "$FAILED failed"
    exit 1
fi
echo "all passed"
