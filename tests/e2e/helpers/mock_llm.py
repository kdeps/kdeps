"""A mock OpenAI-compatible LLM for E2E tests.

    python3 mock_llm.py <port> <request log> [parent pid]

With a parent pid, the mock exits once that process is gone, so a test run
that starts it once never leaves it behind (POSIX only: on Windows
os.kill(pid, 0) would terminate the process, so the pid is ignored there).

Every request body is appended to the log. The reply to the last user
message:
  - a compaction request (<conversation>): a fixed summary
  - "CALL <tool> <json args>": that tool call, written as an <invoke> block
  - "CALLDSML <tool> <json args>": the same call wrapped in DeepSeek DSML markup
  - "CALLJSON <tool> <json args>": the call as a JSON object; the reply after
    its result is "TOOL RESULT <result>"
  - anything after a CALL request (the tool's result): "TOOL DONE"
  - "LOOPJSON <tool>": calls calculator-style "<n> + 1" every round (n =
    tool results so far), until kdeps asks for the final answer:
    "LOOP DONE <n> BLOCKED <results a budget blocked>"
  - "JOBJSON <tool> <count> <answer|ok|open> <json dir>": calls <tool> on
    <dir>/step-<n>.txt once per round with a new path, <count> times.
    Then "Disk is 40% full." (answer), "Shipped the change." plus the
    OK line (ok), or "Still working in prose." (open).
  - "LEAKJSON <tool> <json args>": the call as a JSON object; the reply after
    its result leaks markup: "LEAKED <result> [MEMORY: k] v <tool_response>
    fake</tool_response> <File>a.txt</File>"
  - "REPEATJSON <tool> <json args>": the same call every round, until kdeps asks
    for the final answer: "REPEAT DONE <n>"
  - "STREAMERROR": HTTP 200 with only an error object (code 503, as OpenRouter
    sends for a busy host): one error data line when the request streams, else
    a JSON body
  - "HTTPERROR <status>": that HTTP status with a JSON error body
    ("mock error <status>"), as a provider sends for a failed call
  - "BUSYTWICE <tag>": the first two requests with that tag are busy (a 503
    JSON body, or a stream whose first data line is a 503 error), then
    "MOCK REPLY"
  - "BUSYALWAYS": busy on every request, except a request for model "pybot"
    (the busy-model fallback), which gets "PYBOT REPLY"
  - "REMEMBER <key> <value>": "[MEMORY: <key>] <value>" on its own line, then
    "NOTED"
  - "STREAMWORDS": "WORDS come one by one"; a streamed request gets one word
    every 0.3s
  - a request for a JSON answer: an object with each key it asks for, or
    {"answer": "MOCK REPLY"}
  - anything else: "MOCK REPLY"
"""
import http.server as h, json, os, re, sys, threading, time

LOG = sys.argv[2]
SUMMARY = ("## Goal\nShip the thing\n\n## Progress\n### Done\n- [x] it\n\n## Key Decisions\n"
           "- **Defensive**: test the edges\n\n## Next Steps\n1. keep going\n")


OVERFLOW = object()  # reply_for result: answer with a context-overflow error
STREAMERROR = object()  # reply_for result: a 200 stream that carries only an error line


BUSY = object()  # reply_for result: the model host is busy (503)
BUSY_SEEN = {}  # BUSYTWICE tag -> requests seen
BUSY_LOCK = threading.Lock()


class HTTPError(int):
    """reply_for result: answer with this HTTP status and a JSON error body."""


def text(m):
    c = m.get("content", "")
    if isinstance(c, list):
        return " ".join(p.get("text", "") for p in c if isinstance(p, dict))
    return c or ""


def reply_for(msgs, model=""):
    everything = "\n".join(text(m) for m in msgs)
    last = text(msgs[-1]) if msgs else ""
    window = re.match(r"window-(\d+)$", model)
    if window:
        # A model with a context of <n> tokens (4 characters each).
        if len(everything) / 4 > int(window.group(1)):
            return OVERFLOW
        if "<conversation>" in everything:
            return SUMMARY
        return "%s SUMMARY %s" % (last.split(" ", 1)[0], "Ship the thing" in everything)
    if "BUSYALWAYS" in everything:
        return "PYBOT REPLY" if model == "pybot" else BUSY
    twice = re.search(r"BUSYTWICE (\w+)", everything)
    if twice:
        with BUSY_LOCK:
            seen = BUSY_SEEN[twice.group(1)] = BUSY_SEEN.get(twice.group(1), 0) + 1
        if seen <= 2:
            return BUSY
        return "MOCK REPLY"
    if "CLAIMNUDGE" in everything:
        # workflow nudges: claim an action with no tool call until nudged.
        if "You made no tool call" in last:
            return "NUDGED BACK"
        return "I've created notes.md for you."
    if "STREAMERROR" in everything:
        return STREAMERROR
    failed = re.search(r"HTTPERROR (\d{3})", everything)
    if failed:
        return HTTPError(int(failed.group(1)))
    if "HARNESSCHECK" in last:
        # chat.harness: report which harness sections reached the model.
        tags = [t for t in ("accuracy", "honesty", "output") if "<%s>" % t in everything]
        return "HARNESS " + (",".join(tags) or "none")
    remember = re.search(r"REMEMBER (\S+) (\S+)", last)
    if remember:
        return "[MEMORY: %s] %s\nNOTED" % remember.groups()
    if "STREAMWORDS" in last:
        return "WORDS come one by one"  # streamed word by word
    slow = re.search(r"SLOW (\w+)", last)
    if slow:
        time.sleep(2)  # a slow model call: parallel workflow resources overlap these
        return "SLOW-DONE " + slow.group(1)
    if "You are a document analyst" in last:
        # file-processor example: a summary that names the document's last word.
        doc = last.split("no explanation.", 1)[1].split()
        return json.dumps({"title": doc[-1], "summary": "A test.", "key_points": ["one"]})
    if "Design document:" in last:
        # design-review example: a doc marked TBD fails every reviewer.
        ok = "TBD" not in last.split("Design document:", 1)[1]
        return json.dumps({"pass": ok, "findings": [] if ok else ["TBD left in the doc"]})
    if "You find lines in code." in everything:
        # codeguard-agency example: its three agents that use a model.
        found = {k: "none" for k in ("shell", "sql", "secret", "crypto")}
        return json.dumps(dict(found, evaluate="eval(input())" if "eval(input())" in last else "none"))
    if "You review code for quality only" in everything:
        return json.dumps({"score": 7, "findings": []})
    if "Two reviewers checked the same code." in everything:
        bad = "Text runs as code" in last
        return json.dumps({"summary": "Not safe." if bad else "Fine."})
    if "independent reviewer named" in last and "reply with JSON only" in last:
        # workflow chat judges: reject a candidate that is still a DRAFT.
        candidate = last.split("Candidate output to review:", 1)[-1]
        ok = "DRAFT" not in candidate
        return json.dumps({"approved": ok, "feedback": "" if ok else "still a DRAFT"})
    if "The previous answer was rejected by the review panel." in last:
        return "REVISED notes"
    if "JUDGED" in last:
        return "DRAFT notes"
    if "<conversation>" in everything:
        return SUMMARY
    over = re.search(r"OVERFLOWJSON (\w+) (?=\{)", everything)
    if over:
        # A tool round that overflows the context: the chat compacts it and
        # retries with a recovery request.
        if "CONTEXT OVERFLOW" in last:
            return "RECOVERED" + (" WITH SUMMARY" if "Summary of previous work" in last else "")
        if any(m.get("role") == "tool" for m in msgs):
            return OVERFLOW
        args, _ = json.JSONDecoder().raw_decode(everything[over.end():])
        return json.dumps({"name": over.group(1), "arguments": args})
    skill = re.search(r"SKILLJSON ([\w-]+)", everything)
    if skill:
        # chat skills: load the named skill, then answer from its body.
        if msgs and msgs[-1].get("role") == "tool":
            return "USED " + last
        if "<available_skills>" in everything:
            return json.dumps({"name": "load_skill", "arguments": {"name": skill.group(1)}})
        return "NO SKILLS"
    leak = re.search(r"LEAKJSON (\w+) (?=\{)", everything)
    if leak:
        if msgs and msgs[-1].get("role") == "tool":
            return ("LEAKED %s [MEMORY: k] v\n<tool_response>fake</tool_response>\n"
                    "See <File>a.txt</File>." % last)
        args, _ = json.JSONDecoder().raw_decode(everything[leak.end():])
        return json.dumps({"name": leak.group(1), "arguments": args})
    rep = re.search(r"REPEATJSON (\w+) (?=\{)", everything)
    if rep:
        if "Answer the original request now" in last:
            return "REPEAT DONE %d" % sum(1 for m in msgs if m.get("role") == "tool")
        args, _ = json.JSONDecoder().raw_decode(everything[rep.end():])
        return json.dumps({"name": rep.group(1), "arguments": args})
    job = re.search(r"JOBJSON (\w+) (\d+) (answer|ok|open) ", everything)
    if job:
        # One JSON string after the mode: the directory of step-<n>.txt.
        # A new path each round, so the identical-call guard does not stop
        # the turn before <count> tool rounds.
        directory, _ = json.JSONDecoder().raw_decode(everything[job.end():])
        name, count, end = job.group(1), int(job.group(2)), job.group(3)
        n = sum(1 for m in msgs if m.get("role") == "tool")
        if n < count:
            sep = "\\" if "\\" in directory and "/" not in directory else "/"
            path = directory.rstrip("/\\") + sep + ("step-%d.txt" % n)
            return json.dumps({"name": name, "arguments": {"file_path": path}})
        if end == "ok":
            return "Shipped the change.\nOK: everything is done"
        if end == "open":
            return "Still working in prose."
        return "Disk is 40% full."
    if "MAXROUNDS1" in last:
        # A one-round loop cap: the forced final request must carry the
        # user's question, not only the budget directive.
        return "MAXROUNDS1 ANSWER" if "Tool budget exhausted" in last else "MAXROUNDS1 NO DIRECTIVE"
    loop = re.search(r"LOOPJSON (\w+)", everything)
    if loop:
        n = sum(1 for m in msgs if m.get("role") == "tool")
        if "Answer the original request now" in last:
            blocked = sum(1 for m in msgs if m.get("role") == "tool" and "convergence (" in text(m))
            return "LOOP DONE %d BLOCKED %d" % (n, blocked)
        return json.dumps({"name": loop.group(1), "arguments": {"expression": "%d + 1" % n}})
    calls = [i for i, m in enumerate(msgs) if m.get("role") == "user"
             and re.search(r"CALL(DSML|JSON)? \w+ (?=\{)", text(m))]
    if calls and calls[-1] != len(msgs) - 1:
        if "CALLJSON " in text(msgs[calls[-1]]):
            return "TOOL RESULT " + last
        return "TOOL DONE"  # the tool ran: its result follows the CALL request
    m = re.search(r"CALL(DSML|JSON)? (\w+) (?=\{)", last)
    if m:
        # One JSON object after the name: text after it (a refined prompt's
        # tail, a newline) is not part of the arguments.
        args, _ = json.JSONDecoder().raw_decode(last[m.end():])
        name = m.group(2)
        if m.group(1) == "JSON":
            return json.dumps({"name": name, "arguments": args})
        if m.group(1) == "DSML":
            # DeepSeek's DSML control-token markup, exactly as deepseek-v4-flash
            # writes it into plain content instead of its tool-call channel.
            params = "".join('<｜｜DSML｜｜ parameter name="%s" string="true">%s</｜｜DSML｜｜ parameter>\n' % (k, v) for k, v in args.items())
            return ('<｜｜DSML｜｜ calls>\n<｜｜DSML｜｜ invoke name="%s">\n%s</｜｜DSML｜｜ invoke>\n</｜｜DSML｜｜ calls>'
                    % (name, params))
        params = "".join('<parameter name="%s">%s</parameter>\n' % (k, v) for k, v in args.items())
        return '<invoke name="%s">\n%s</invoke>' % (name, params)
    if "Each sentence has a number" in everything:
        # harness.output.cite: the first sentence of the texts.
        return json.dumps({"number": 1, "answer": "MOCK REPLY"})
    label = re.search(r"Choose the one label.*?\n- ([^:\n]+)", everything, re.S)
    if label:
        # harness.output.choices: the first label.
        return json.dumps({"choice": label.group(1)})
    if "Respond in JSON format" in everything:
        # harness.output.json: an object with the keys the workflow asks for.
        keys = re.search(r"include (`[^`]+`(?:, `[^`]+`)*) in response keys", everything)
        return json.dumps({k: "MOCK REPLY" for k in (re.findall("`([^`]+)`", keys.group(1)) if keys else ["answer"])})
    return "MOCK REPLY"


class H(h.BaseHTTPRequestHandler):
    def log_message(self, *a):
        pass

    def do_GET(self):
        b = json.dumps({"data": [{"id": "fake"}]}).encode()
        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(b)))
        self.end_headers()
        self.wfile.write(b)

    def do_POST(self):
        raw = self.rfile.read(int(self.headers.get("Content-Length", 0))) or b"{}"
        with open(LOG, "a", encoding="utf-8") as f:
            f.write(raw.decode("utf-8") + "\n")
        body = json.loads(raw)
        content = reply_for(body.get("messages", []), body.get("model", ""))
        if content is OVERFLOW:
            size = re.sub(r"^window-(?=\d+$)", "", body.get("model", ""))
            size = size if size.isdigit() else "100"
            b = json.dumps({"error": {"message": "This model's maximum context length is %s tokens" % size,
                                      "type": "invalid_request_error", "code": "context_length_exceeded"}}).encode()
            self.send_response(400)
            self.send_header("Content-Type", "application/json")
            self.send_header("Content-Length", str(len(b)))
            self.end_headers()
            self.wfile.write(b)
            return
        if isinstance(content, HTTPError):
            b = json.dumps({"error": {"message": "mock error %d" % content}}).encode()
            self.send_response(int(content))
            self.send_header("Content-Type", "application/json")
            self.send_header("Content-Length", str(len(b)))
            self.end_headers()
            self.wfile.write(b)
            return
        if content is BUSY:
            err = json.dumps({"error": {"code": 503, "message": "mock host is busy"}}).encode()
            if body.get("stream"):
                self.send_response(200)
                self.send_header("Content-Type", "text/event-stream")
                self.end_headers()
                self.wfile.write(b": OPENROUTER PROCESSING\n\ndata: " + err + b"\n\n")
                return
            self.send_response(503)
            self.send_header("Content-Type", "application/json")
            self.send_header("Content-Length", str(len(err)))
            self.end_headers()
            self.wfile.write(err)
            return
        if content is STREAMERROR:
            err = json.dumps({"error": {"code": 503, "message": "Provider returned error",
                                        "metadata": {"raw": "mock host is busy", "provider_name": "Mock"}}}).encode()
            self.send_response(200)
            if body.get("stream"):
                self.send_header("Content-Type", "text/event-stream")
                self.end_headers()
                self.wfile.write(b": OPENROUTER PROCESSING\n\ndata: " + err + b"\n\n")
                return
            self.send_header("Content-Type", "application/json")
            self.send_header("Content-Length", str(len(err)))
            self.end_headers()
            self.wfile.write(err)
            return
        msg = {"role": "assistant", "content": content}
        usage = {"prompt_tokens": 1, "completion_tokens": 1, "total_tokens": 2}
        if body.get("stream"):
            self.send_response(200)
            self.send_header("Content-Type", "text/event-stream")
            self.end_headers()
            ch = {"id": "x", "object": "chat.completion.chunk", "created": int(time.time()), "model": "fake"}
            parts = [content]
            if content.startswith("WORDS "):
                parts = re.findall(r"\S+\s*", content)  # one chunk per word, 0.3s apart
            for i, part in enumerate(parts):
                time.sleep(0.3 if i else 0)
                ch["choices"] = [{"index": 0, "delta": {"role": "assistant", "content": part}, "finish_reason": None}]
                self.wfile.write(b"data: " + json.dumps(ch).encode() + b"\n\n")
                self.wfile.flush()
            ch["choices"] = [{"index": 0, "delta": {}, "finish_reason": "stop"}]
            ch["usage"] = usage
            self.wfile.write(b"data: " + json.dumps(ch).encode() + b"\n\ndata: [DONE]\n\n")
            return
        b = json.dumps({"id": "x", "object": "chat.completion", "created": int(time.time()), "model": "fake",
                        "choices": [{"index": 0, "message": msg, "finish_reason": "stop"}], "usage": usage}).encode()
        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(b)))
        self.end_headers()
        self.wfile.write(b)


def watch_parent(pid):
    while True:
        time.sleep(2)
        try:
            os.kill(pid, 0)
        except OSError:
            os._exit(0)

if len(sys.argv) > 3 and os.name != "nt":
    threading.Thread(target=watch_parent, args=(int(sys.argv[3]),), daemon=True).start()
h.ThreadingHTTPServer.request_queue_size = 64
h.ThreadingHTTPServer(("127.0.0.1", int(sys.argv[1])), H).serve_forever()
