
"""A stand-in for the API of GitHub: python3 mock_github.py PORT FOLDER

It has the repository ann/shop with the issues in FOLDER/issues.json, and writes
each request that changes something as a line in FOLDER/writes.log.
"""

import json
import os
import re
import sys
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

FOLDER = sys.argv[2]


def issues():
    with open(os.path.join(FOLDER, "issues.json"), encoding="utf-8") as f:
        return json.load(f)


class GitHub(BaseHTTPRequestHandler):
    def log_message(self, *_):
        pass

    def reply(self, status, body):
        data = json.dumps(body).encode()
        self.send_response(status)  # with the header Date
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(data)))
        self.end_headers()
        self.wfile.write(data)

    def do_GET(self):
        path = self.path.split("?")[0].removeprefix("/repos/ann/shop")
        one = re.fullmatch(r"/issues/(\d+)", path)
        if path == "/issues":
            self.reply(200, sorted(issues(), key=lambda i: i["created_at"], reverse=True))
        elif path == "/labels":
            self.reply(200, [{"name": "bug"}, {"name": "enhancement"}, {"name": "question"}])
        elif one:
            self.reply(200, issues()[int(one[1]) - 1])
        else:
            self.reply(404, {"message": "Not Found"})

    def do_POST(self):
        body = self.rfile.read(int(self.headers["Content-Length"])).decode()
        with open(os.path.join(FOLDER, "writes.log"), "a", encoding="utf-8") as f:
            f.write(f"{self.path} {self.headers.get('Authorization')} {body}\n")
        self.reply(201, {"html_url": "https://github.com/ann/shop/issues/1#issuecomment-1"})


ThreadingHTTPServer(("127.0.0.1", int(sys.argv[1])), GitHub).serve_forever()
