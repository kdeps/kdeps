import json, sys
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
TEXTS = ["/start", "My name is Ana. What is a good dinner for two?", "What is my name?", None]
state = {"given": 0}
class H(BaseHTTPRequestHandler):
    def reply(self, obj):
        body = json.dumps(obj).encode()
        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)
    def do_GET(self):
        if "getUpdates" in self.path and state["given"] < len(TEXTS):
            i = state["given"]
            state["given"] += 1
            m = {"message_id": i + 1, "chat": {"id": 42}, "from": {"id": 7}}
            if TEXTS[i]: m["text"] = TEXTS[i]
            else: m["photo"] = []
            print("USER", TEXTS[i], flush=True)
            return self.reply({"ok": True, "result": [{"update_id": 100 + i, "message": m}]})
        self.reply({"ok": True, "result": []})
    def do_POST(self):
        body = self.rfile.read(int(self.headers.get("Content-Length", 0))).decode()
        if "getUpdates" in self.path: return self.do_GET()
        print("BOT", self.path.split("/")[-1], body, flush=True)
        self.reply({"ok": True, "result": {"message_id": 1}})
    def log_message(self, *a): pass
ThreadingHTTPServer(("127.0.0.1", 18084), H).serve_forever()
