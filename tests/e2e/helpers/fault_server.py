"""A server that fails on purpose, for the reliability E2E tests.

    python3 fault_server.py <port file> [parent pid]

It binds a free port on 127.0.0.1 and writes the port to <port file>. With a
parent pid it exits once that process is gone (POSIX only).

The path says how to fail: /<mode>/<n>/<key>/<anything>. <key> names a
counter, so each test gets its own. The first <n> requests to a key fail;
the requests after that succeed.

  flaky    the failure is a 503
  drop     the failure closes the connection with no response
  garbage  the failure is a 200 with a body that is not JSON
  hang     each request waits <n> seconds before it succeeds

A success to a path that ends in /chat/completions is an OpenAI-compatible
reply "FAULT OK <attempt>". Any other success is {"ok": true, "attempt": k}.
GET /count/<key> returns the number of requests the key got.
"""
import http.server as h, json, os, socket, sys, threading, time

COUNTS = {}
LOCK = threading.Lock()


def hit(key):
    with LOCK:
        COUNTS[key] = COUNTS.get(key, 0) + 1
        return COUNTS[key]


class Handler(h.BaseHTTPRequestHandler):
    protocol_version = "HTTP/1.1"

    def log_message(self, *a):
        pass

    def send_json(self, code, obj):
        b = json.dumps(obj).encode()
        self.send_response(code)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(b)))
        self.end_headers()
        self.wfile.write(b)

    def handle_any(self):
        n = int(self.headers.get("Content-Length", 0) or 0)
        if n:
            self.rfile.read(n)
        parts = self.path.split("?", 1)[0].strip("/").split("/")
        if parts[0] == "count" and len(parts) > 1:
            return self.send_json(200, {"count": COUNTS.get(parts[1], 0)})
        if len(parts) < 3:
            return self.send_json(404, {"error": "use /<mode>/<n>/<key>/..."})
        mode, arg, key = parts[0], int(parts[1]), parts[2]
        k = hit(key)
        if mode == "hang":
            time.sleep(arg)
        elif k <= arg and mode == "flaky":
            return self.send_json(503, {"error": "injected 503"})
        elif k <= arg and mode == "drop":
            self.close_connection = True
            try:
                self.connection.shutdown(socket.SHUT_RDWR)
            except OSError:
                pass
            return
        elif k <= arg and mode == "garbage":
            b = b"<html>not json"
            self.send_response(200)
            self.send_header("Content-Type", "application/json")
            self.send_header("Content-Length", str(len(b)))
            self.end_headers()
            self.wfile.write(b)
            return
        if self.path.split("?", 1)[0].endswith("/chat/completions"):
            return self.send_json(200, {
                "id": "fault", "object": "chat.completion", "created": int(time.time()), "model": "fault",
                "choices": [{"index": 0, "finish_reason": "stop",
                             "message": {"role": "assistant", "content": "FAULT OK %d" % k}}],
                "usage": {"prompt_tokens": 1, "completion_tokens": 1, "total_tokens": 2},
            })
        return self.send_json(200, {"ok": True, "attempt": k})

    do_GET = do_POST = handle_any


def watch_parent(pid):
    while True:
        time.sleep(1)
        try:
            os.kill(pid, 0)
        except OSError:
            os._exit(0)


if __name__ == "__main__":
    srv = h.ThreadingHTTPServer(("127.0.0.1", 0), Handler)
    srv.daemon_threads = True
    with open(sys.argv[1] + ".tmp", "w") as f:
        f.write(str(srv.server_address[1]))
    os.replace(sys.argv[1] + ".tmp", sys.argv[1])
    if len(sys.argv) > 2 and sys.argv[2] and os.name != "nt":
        threading.Thread(target=watch_parent, args=(int(sys.argv[2]),), daemon=True).start()
    srv.serve_forever()
