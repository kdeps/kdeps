import http.server,json,sys
class H(http.server.BaseHTTPRequestHandler):
    def log_message(s,*a):pass
    def do_GET(s):s.send_response(200);s.end_headers();s.wfile.write(b'{"data":[{"id":"x"}]}')
    def do_POST(s):
        b=json.loads(s.rfile.read(int(s.headers['content-length'])))
        open('./last.json','w').write(json.dumps(b,indent=1))
        t=open('./reply.txt').read().strip()
        s.send_response(200)
        if b.get('stream'):
            s.send_header('content-type','text/event-stream');s.end_headers()
            s.wfile.write(('data: '+json.dumps({"choices":[{"index":0,"delta":{"role":"assistant","content":t},"finish_reason":None}]})+'\n\ndata: '+json.dumps({"choices":[{"index":0,"delta":{},"finish_reason":"stop"}]})+'\n\ndata: [DONE]\n\n').encode())
        else:
            s.send_header('content-type','application/json');s.end_headers()
            s.wfile.write(json.dumps({"choices":[{"index":0,"message":{"role":"assistant","content":t},"finish_reason":"stop"}],"usage":{"prompt_tokens":1,"completion_tokens":1,"total_tokens":2}}).encode())
http.server.ThreadingHTTPServer(('127.0.0.1',9911),H).serve_forever()
