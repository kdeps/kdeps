# Temporary: records each request, so a test can see what PowerShell sent.
import json, sys, threading
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
LOG = sys.argv[1]
class H(BaseHTTPRequestHandler):
    def _do(self):
        n = int(self.headers.get('Content-Length') or 0)
        body = self.rfile.read(n).decode('utf-8', 'replace')
        ct = self.headers.get('Content-Type', '')
        ok = None
        if 'json' in ct:
            try: json.loads(body); ok = True
            except Exception: ok = False
        auth = self.headers.get('Authorization', '')
        rec = dict(method=self.command, path=self.path, port=self.server.server_port, auth_len=len(auth),
                   auth_start=auth[:10], ct=ct[:40], session=self.headers.get('X-Session-Id'),
                   cookie=self.headers.get('Cookie'), json_ok=ok,
                   body=body if 'multipart' not in ct else [l for l in body.split('\r\n') if 'Content-Disposition' in l])
        with open(LOG, 'a') as f: f.write(json.dumps(rec) + '\n')
        out = b'{"echo":true}\n'
        self.send_response(200); self.send_header('Content-Type', 'application/json')
        self.send_header('Set-Cookie', 'sid=abc'); self.send_header('Content-Length', str(len(out))); self.end_headers(); self.wfile.write(out)
    do_GET = do_POST = do_PUT = _do
    def log_message(self, *a): pass
for p in (16395, 16396):
    threading.Thread(target=ThreadingHTTPServer(('127.0.0.1', p), H).serve_forever, daemon=True).start()
threading.Event().wait()
