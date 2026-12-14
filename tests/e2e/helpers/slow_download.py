"""A file server that sends one file slowly, for the first-run progress E2E.

    python3 slow_download.py <file> <port file> <seconds> [parent pid]

It binds a free port on 127.0.0.1, writes the port to <port file>, and sends
<file> to each GET (any path) with a Content-Length, in 20 parts spread over
<seconds>. With a parent pid it exits once that process is gone (POSIX only).
"""
import http.server as h, os, sys, threading, time

DATA = open(sys.argv[1], "rb").read()
SECONDS = float(sys.argv[3])
PARTS = 20


class Handler(h.BaseHTTPRequestHandler):
    protocol_version = "HTTP/1.1"

    def log_message(self, *a):
        pass

    def do_GET(self):
        self.send_response(200)
        self.send_header("Content-Type", "application/gzip")
        self.send_header("Content-Length", str(len(DATA)))
        self.end_headers()
        step = max(1, -(-len(DATA) // PARTS))
        for i in range(0, len(DATA), step):
            self.wfile.write(DATA[i:i + step])
            self.wfile.flush()
            time.sleep(SECONDS / PARTS)


def watch_parent(pid):
    while True:
        try:
            os.kill(pid, 0)
        except OSError:
            os._exit(0)
        time.sleep(1)


srv = h.ThreadingHTTPServer(("127.0.0.1", 0), Handler)
with open(sys.argv[2], "w") as f:
    f.write(str(srv.server_address[1]))
# On Windows, a Git Bash pid is not a Windows pid: os.kill would not find
# it and the server would stop at once.
if len(sys.argv) > 4 and os.name != "nt":
    threading.Thread(target=watch_parent, args=(int(sys.argv[4]),), daemon=True).start()
srv.serve_forever()
