"""A stand-in for a vLLM server that moves the KV cache with NIXL.

It has no model. It answers the chat API, gives the metrics that the llm-d
router reads, and keeps what each request had, so a test can see how the
router and the llm-d sidecar split the work on a request:
a prefill request has kv_transfer_params.do_remote_decode, and the decode
request has the engine id that the prefill server gave.

Usage: vllm_standin.py NAME PORT
GET /log gives the requests as JSON.
"""
import json
import sys
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

NAME, PORT = sys.argv[1], int(sys.argv[2])
LOG = []
METRICS = (
    '# TYPE vllm:num_requests_waiting gauge\nvllm:num_requests_waiting{model_name="m"} 0\n'
    '# TYPE vllm:num_requests_running gauge\nvllm:num_requests_running{model_name="m"} 0\n'
    '# TYPE vllm:kv_cache_usage_perc gauge\nvllm:kv_cache_usage_perc{model_name="m"} 0.1\n'
)


class Handler(BaseHTTPRequestHandler):
    protocol_version = "HTTP/1.1"

    def log_message(self, *args):
        pass

    def reply(self, body, ctype="application/json"):
        data = body.encode()
        self.send_response(200)
        self.send_header("Content-Type", ctype)
        self.send_header("Content-Length", str(len(data)))
        self.end_headers()
        self.wfile.write(data)

    def body(self):
        # The sidecar sends its requests in chunks.
        if "chunked" not in self.headers.get("Transfer-Encoding", ""):
            return self.rfile.read(int(self.headers.get("Content-Length", 0)))
        data = b""
        while True:
            size = int(self.rfile.readline().strip().split(b";")[0], 16)
            if size == 0:
                self.rfile.readline()
                return data
            data += self.rfile.read(size)
            self.rfile.readline()

    def do_GET(self):
        if self.path == "/metrics":
            self.reply(METRICS, "text/plain; version=0.0.4")
        elif self.path == "/log":
            self.reply(json.dumps(LOG))
        else:
            self.reply(json.dumps({"object": "list", "data": [{"id": "m", "object": "model"}]}))

    def do_POST(self):
        request = json.loads(self.body() or b"{}")
        kv = request.get("kv_transfer_params") or {}
        LOG.append({"path": self.path, "kv": kv, "max_tokens": request.get("max_tokens"),
                    "prefiller": self.headers.get("x-prefiller-host-port")})
        answer = {
            "id": "x", "object": "chat.completion", "model": "m",
            "choices": [{"index": 0, "finish_reason": "stop",
                         "message": {"role": "assistant", "content": "from " + NAME}}],
            "usage": {"prompt_tokens": 5, "completion_tokens": 2, "total_tokens": 7},
        }
        if kv.get("do_remote_decode"):
            answer["kv_transfer_params"] = {
                "remote_engine_id": "engine-" + NAME, "remote_block_ids": [1, 2],
                "remote_host": "127.0.0.1", "remote_port": 5600,
            }
        self.reply(json.dumps(answer))


ThreadingHTTPServer(("127.0.0.1", PORT), Handler).serve_forever()
