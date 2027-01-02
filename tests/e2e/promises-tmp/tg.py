import json,sys,re,time
from http.server import *
from urllib.parse import *
T=sys.argv[2:]
class H(BaseHTTPRequestHandler):
    def log_message(s,*a):pass
    def do_GET(s):s.do_POST()
    def do_POST(s):
        raw=s.rfile.read(int(s.headers.get('content-length') or 0)).decode();q=dict(parse_qsl(urlparse(s.path).query))
        try:q.update(json.loads(raw))
        except Exception:pass
        if 'getUpdates' in s.path:
            o=int(q.get('offset') or 0);r=[{"update_id":i+1,"message":{"message_id":i+1,"from":{"id":42},"chat":{"id":42},"text":t}} for i,t in enumerate(T) if i+1>=o][:1]
        else:
            r={"message_id":1};print("%.0f BOT %s %s"%(time.time()-t0,s.path.split('/')[-1],raw),flush=True)
        b=json.dumps({"ok":True,"result":r}).encode();s.send_response(200);s.send_header('content-type','application/json');s.send_header('content-length',str(len(b)));s.end_headers();s.wfile.write(b)
t0=time.time();ThreadingHTTPServer(('127.0.0.1',int(sys.argv[1])),H).serve_forever()
