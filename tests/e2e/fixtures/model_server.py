"""Serve the files of a folder for E2E model downloads.

Usage: python3 model_server.py <folder> <port> <mode file>
The mode file holds "ok" or "cut". With "cut", each download sends half of
the file and then closes the connection. The mode is read on each request.
"""
import os
import sys
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

ROOT, PORT, MODE_FILE = sys.argv[1], int(sys.argv[2]), sys.argv[3]


class Handler(BaseHTTPRequestHandler):
    def log_message(self, *args):
        pass

    def do_HEAD(self):
        self.reply(head=True)

    def do_GET(self):
        self.reply(head=False)

    def reply(self, head):
        path = os.path.join(ROOT, os.path.basename(self.path.split("?")[0]))
        if not os.path.isfile(path):
            self.send_error(404)
            return
        with open(path, "rb") as f:
            data = f.read()
        with open(MODE_FILE) as f:
            mode = f.read().strip()
        self.send_response(200)
        self.send_header("Content-Length", str(len(data)))
        self.end_headers()
        if head:
            return
        try:
            self.wfile.write(data[: len(data) // 2] if mode == "cut" else data)
            self.wfile.flush()
        except OSError:
            pass
        if mode == "cut":
            self.close_connection = True


ThreadingHTTPServer(("127.0.0.1", PORT), Handler).serve_forever()
