#!/usr/bin/env python3
"""A fake Telegram, Slack and Discord for the chat bot E2E (Python stdlib only).

Usage: chat_services.py PORT LOG

  /telegram/bot<TOKEN>/METHOD  Bot API; only the token "good" is accepted.
                               getUpdates returns the pushed updates.
                               getFile gives the path photos/<file_id>.jpg.
  /telegram/file/bot<TOKEN>/PATH  the bytes of a file: "JPEG of <PATH>"
  /slack/METHOD                Web API; apps.connections.open gives /socket.
                               Only the tokens "xapp-good" and "xoxb-good" work.
  /socket                      Socket Mode websocket
  /discord/PATH                REST API
  /push/telegram, /push/slack  POST a JSON event for the bot

LOG gets one line per call: NAME BODY. getUpdates is logged by its status.
"""
import base64
import hashlib
import http.server
import json
import os
import re
import sys
import threading
import urllib.parse

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from ws_gateway import GUID, recv_frame, send_text  # noqa: E402

PORT, LOG = int(sys.argv[1]), sys.argv[2]
LOCK = threading.Lock()
UPDATES = []
SOCKETS = []


def log(name, text=""):
    with LOCK, open(LOG, "a", encoding="utf-8") as f:
        f.write(f"{name} {text}\n")


def upload_fields(text):
    """A file upload: the fields and the name of the file, not its bytes."""
    parts = re.findall(r'name="([^"]+)"(?:; filename="([^"]+)")?\r\n(?:[^\r]+\r\n)*\r\n([^\r]*)', text)
    return " ".join(f"{n}=@{f}" if f else f"{n}={v}" for n, f, v in parts)


class Handler(http.server.BaseHTTPRequestHandler):
    protocol_version = "HTTP/1.1"

    def log_message(self, *args):
        pass

    def answer(self, body, status=200):
        data = json.dumps(body).encode()
        self.send_response(status)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(data)))
        self.end_headers()
        self.wfile.write(data)

    def do_GET(self):
        if self.path.startswith("/socket"):
            return self.socket()
        return self.do_POST()

    def do_POST(self):
        text = self.rfile.read(int(self.headers.get("Content-Length") or 0)).decode(errors="replace")
        url = urllib.parse.urlparse(self.path)
        service, _, rest = url.path.strip("/").partition("/")
        token = self.headers.get("Authorization", "")
        if service == "push":
            event = json.loads(text)
            if rest == "telegram":
                UPDATES.append(event)
            else:
                for conn in list(SOCKETS):
                    send_text(conn, text)
            return self.answer({"ok": True, "sockets": len(SOCKETS)})
        if service == "telegram":
            return self.telegram(rest, urllib.parse.parse_qs(url.query), text)
        if "multipart/form-data" in self.headers.get("Content-Type", ""):
            text = upload_fields(text)
        if url.query:
            text = (url.query + " " + text).strip()
        log(f"{service}/{rest}", text)
        if service == "slack":
            if rest.startswith("upload/"):
                # The address of files.getUploadURLExternal: it takes no token.
                return self.answer({"ok": not token})
            if token not in ("Bearer xapp-good", "Bearer xoxb-good"):
                return self.answer({"ok": False, "error": "invalid_auth"})
            if rest == "files.getUploadURLExternal":
                return self.answer({"ok": True, "file_id": "F9",
                                    "upload_url": f"http://127.0.0.1:{PORT}/slack/upload/F9"})
            if rest == "files.completeUploadExternal":
                if "channel_id=C1" not in text:
                    return self.answer({"ok": False, "error": "channel_not_found"})
                return self.answer({"ok": True, "files": [{"id": "F9", "permalink": "https://slack.example/F9"}]})
            return self.answer({"ok": True, "ts": "9.9", "url": f"ws://127.0.0.1:{PORT}/socket"})
        return self.answer({"id": "1"})

    def telegram(self, rest, query, text):
        if rest.startswith("file/"):
            token, _, path = rest[len("file/"):].partition("/")
            log("telegram/file", path)
            if token != "botgood" or not path.startswith("photos/"):
                return self.answer({"ok": False, "error_code": 404, "description": "Not Found"}, 404)
            data = b"\xff\xd8JPEG of " + path.encode()
            self.send_response(200)
            self.send_header("Content-Type", "application/octet-stream")
            self.send_header("Content-Length", str(len(data)))
            self.end_headers()
            self.wfile.write(data)
            return None
        token, _, method = rest.partition("/")
        if method in ("sendPhoto", "sendDocument"):
            text = upload_fields(text)
        if method != "getUpdates":
            log("telegram/" + method, text)
        if token != "botgood":
            return self.answer({"ok": False, "error_code": 401, "description": "Unauthorized"}, 401)
        if method == "getUpdates":
            offset = int(query.get("offset", ["0"])[0])
            return self.answer({"ok": True, "result": [u for u in UPDATES if u["update_id"] >= offset]})
        if method == "getFile":
            file_id = query.get("file_id", [""])[0]
            if file_id == "gone":
                return self.answer({"ok": False, "error_code": 400,
                                    "description": "Bad Request: wrong file_id or the file is temporarily unavailable"}, 400)
            return self.answer({"ok": True, "result": {"file_id": file_id, "file_path": f"photos/{file_id}.jpg"}})
        return self.answer({"ok": True, "result": {"message_id": 1}})

    def socket(self):
        key = self.headers["Sec-WebSocket-Key"]
        accept = base64.b64encode(hashlib.sha1((key + GUID).encode()).digest()).decode()
        self.wfile.write(
            ("HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\n"
             f"Sec-WebSocket-Accept: {accept}\r\n\r\n").encode())
        self.wfile.flush()
        conn = self.connection
        send_text(conn, json.dumps({"type": "hello"}))
        SOCKETS.append(conn)
        log("socket/open")
        try:
            while True:
                opcode, payload = recv_frame(conn)
                if opcode == 8:
                    break
                log("socket/got", payload.decode(errors="replace"))
        except (ConnectionError, OSError):
            pass
        SOCKETS.remove(conn)
        self.close_connection = True


if __name__ == "__main__":
    http.server.ThreadingHTTPServer(("127.0.0.1", PORT), Handler).serve_forever()
