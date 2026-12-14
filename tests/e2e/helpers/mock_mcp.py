"""A mock MCP server for E2E tests.

    python3 mock_mcp.py               # stdio: one JSON-RPC message per line
    python3 mock_mcp.py --http PORT   # Streamable HTTP on 127.0.0.1:PORT/mcp

Tools: echo (returns text), getenv (returns the named environment variable).
The HTTP mode hands out a session id at initialize and wants it after. With
MOCK_MCP_TOKEN set, it answers 401 to a request without "Authorization: Bearer
<token>".
"""
import http.server as h, json, os, sys

TOOLS = [
    {"name": "echo", "description": "Return the text argument",
     "inputSchema": {"type": "object", "properties": {"text": {"type": "string"}}, "required": ["text"]}},
    {"name": "getenv", "description": "Return an environment variable",
     "inputSchema": {"type": "object", "properties": {"name": {"type": "string"}}, "required": ["name"]}},
]
SESSION = "e2e-session"


def handle(req):
    """Return the answer to one request, or None for a notification."""
    if "id" not in req:
        return None
    rid, method, params = req["id"], req.get("method"), req.get("params") or {}
    if method == "initialize":
        result = {"protocolVersion": params.get("protocolVersion", "2025-06-18"),
                  "capabilities": {"tools": {}}, "serverInfo": {"name": "mock-mcp", "version": "1"}}
    elif method == "tools/list":
        result = {"tools": TOOLS}
    elif method == "tools/call":
        args = params.get("arguments") or {}
        if params.get("name") == "echo":
            text = str(args.get("text", ""))
        elif params.get("name") == "getenv":
            text = os.environ.get(str(args.get("name", "")), "")
        else:
            return {"jsonrpc": "2.0", "id": rid, "error": {"code": -32601, "message": "unknown tool"}}
        result = {"content": [{"type": "text", "text": text}]}
    else:
        return {"jsonrpc": "2.0", "id": rid, "error": {"code": -32601, "message": "unknown method"}}
    return {"jsonrpc": "2.0", "id": rid, "result": result}


class H(h.BaseHTTPRequestHandler):
    def log_message(self, *a):
        pass

    def do_DELETE(self):
        self.send_response(200)
        self.end_headers()

    def do_POST(self):
        token = os.environ.get("MOCK_MCP_TOKEN")
        if token and self.headers.get("Authorization") != "Bearer " + token:
            self.send_response(401)
            self.end_headers()
            return
        req = json.loads(self.rfile.read(int(self.headers.get("Content-Length", 0))) or b"{}")
        if req.get("method") != "initialize" and self.headers.get("Mcp-Session-Id") != SESSION:
            self.send_response(400)
            self.end_headers()
            return
        resp = handle(req)
        if resp is None:
            self.send_response(202)
            self.end_headers()
            return
        b = json.dumps(resp).encode()
        self.send_response(200)
        if req.get("method") == "initialize":
            self.send_header("Mcp-Session-Id", SESSION)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(b)))
        self.end_headers()
        self.wfile.write(b)


if len(sys.argv) > 2 and sys.argv[1] == "--http":
    h.ThreadingHTTPServer(("127.0.0.1", int(sys.argv[2])), H).serve_forever()
else:
    for line in sys.stdin:
        line = line.strip()
        if not line:
            continue
        resp = handle(json.loads(line))
        if resp is not None:
            print(json.dumps(resp), flush=True)
