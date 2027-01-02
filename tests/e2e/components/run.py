#!/usr/bin/env python3
"""Run catalog components for real, each in a project of its own.

    run.py ROOT [NAME ...]

For each case: a project with one route, a step that calls the component with
the inputs of the case, and a response with its output. kdeps run starts it,
one POST calls it, and the answer is compared with the text the case expects.
The kdeps on PATH is used, so a runner tests the release that it installed.

Cases that need a network host, a browser or a system package are for a GitHub
runner (.github/workflows/real-model-pages.yml). Components that need a paid key
or an account of a person are not here.
"""

import json
import os
import shutil
import signal
import sqlite3
import subprocess
import sys
import time
import urllib.error
import urllib.request
from pathlib import Path

PORT = 16480
TOKEN = "components-run"

WORKFLOW = """apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: {name}
  description: One component, called one time
  version: "1.0.0"
  targetActionId: out
deploy:
  apiServer:
    hostIp: "127.0.0.1"
    portNum: {port}
    routes:
      - path: /c
        methods: [POST]
"""

LATER = """  input:
    listen:
      - {id: reminders, later: {}}
"""

OUT = """actionId: out
name: Out
flow:
  requires: [c]
apiResponse:
  success: true
  response:
    result: "{{ output('c') }}"
"""


def write(path, text):
    path = Path(path)
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(text)
    return str(path)


def sh(command, cwd=None, env=None):
    return subprocess.run(
        command, shell=True, cwd=cwd, env=env, check=False, capture_output=True, text=True
    )


# ---- what the cases need on disk -------------------------------------------


def site(work):
    """A small website on 127.0.0.1 with a sitemap and one broken link."""
    root = work / "site"
    write(root / "index.html", '<html><head><title>Home of the test site</title></head><body>'
          '<h1>Home</h1><p>Opening hours are nine to five.</p>'
          '<a href="/about.html">About</a> <a href="/gone.html">Gone</a></body></html>')
    write(root / "about.html", '<html><head><title>About the test site</title></head><body>'
          '<h1>About</h1><p>The shop sells green tea.</p><a href="/">Home</a></body></html>')
    write(root / "sitemap.xml", '<?xml version="1.0" encoding="UTF-8"?>'
          '<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">'
          f'<url><loc>http://127.0.0.1:{PORT + 1}/</loc></url>'
          f'<url><loc>http://127.0.0.1:{PORT + 1}/about.html</loc></url></urlset>')
    return subprocess.Popen(
        [sys.executable, "-m", "http.server", str(PORT + 1), "--bind", "127.0.0.1"],
        cwd=root, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL,
    )


def sqlite_db(work):
    path = work / "shop.db"
    path.unlink(missing_ok=True)
    db = sqlite3.connect(path)
    db.execute("create table items(id integer primary key, name text, price real)")
    db.execute("insert into items(name, price) values ('tea', 4.5), ('cup', 7)")
    db.commit()
    db.close()
    os.environ["KDEPS_SQL_CONNECTIONS_SHOP_CONNECTION"] = f"sqlite://{path}"


def form_pdf(work):
    """A PDF with one text field and one box, made with reportlab."""
    path = work / "form.pdf"
    code = (
        "from reportlab.pdfgen import canvas\n"
        f"c = canvas.Canvas({str(path)!r})\n"
        "c.drawString(72, 720, 'Name:')\n"
        "c.acroForm.textfield(name='name', x=130, y=705, width=200, height=20)\n"
        "c.acroForm.checkbox(name='member', x=130, y=670)\n"
        "c.save()\n"
    )
    done = sh(f"uv run --quiet --with reportlab python3 {write(work / 'form_pdf.py', code)}")
    if done.returncode != 0:
        print("form.pdf not made:", done.stderr[-300:])


def scanned_pdf(work):
    """A PDF that is a picture of text, with no text layer."""
    path = work / "scan.pdf"
    code = (
        "from PIL import Image, ImageDraw, ImageFont\n"
        "img = Image.new('RGB', (1240, 500), 'white')\n"
        "d = ImageDraw.Draw(img)\n"
        "try:\n"
        "    f = ImageFont.truetype('DejaVuSans.ttf', 64)\n"
        "except OSError:\n"
        "    f = ImageFont.load_default(size=64)\n"
        "d.text((60, 180), 'Invoice number 4711', fill='black', font=f)\n"
        f"img.save({str(path)!r}, 'PDF', resolution=150)\n"
    )
    done = sh(f"uv run --quiet --with pillow python3 {write(work / 'scan_pdf.py', code)}")
    if done.returncode != 0:
        print("scan.pdf not made:", done.stderr[-300:])


def other_agent(work):
    """A second kdeps project, which the a2a component starts as an agent."""
    shutil.rmtree(work / "helper", ignore_errors=True)
    done = sh("kdeps new helper </dev/null", cwd=work)
    if done.returncode != 0:
        print("kdeps new helper failed:", (done.stdout + done.stderr)[-300:])


def file_server(work):
    """A folder in place of a server, as the file servers page says."""
    files(work)
    shutil.rmtree(work / "test-server", ignore_errors=True)
    (work / "test-server").mkdir()
    os.environ["FILE_SERVER_URL"] = str(work / "test-server")


def chrome(work):
    """A Chrome that listens on port 9222, for browser_cdp_open."""
    for name in ("google-chrome", "chromium", "chromium-browser"):
        path = shutil.which(name)
        if not path:
            continue
        log = open(work / "chrome.log", "w")
        started = subprocess.Popen(
            [path, "--headless=new", "--no-sandbox", "--disable-gpu", "--remote-debugging-port=9222",
             f"--user-data-dir={work / 'chrome-profile'}", "about:blank"],
            stdout=log, stderr=subprocess.STDOUT, start_new_session=True,
        )
        for _ in range(40):
            try:
                urllib.request.urlopen("http://127.0.0.1:9222/json/version", timeout=2).read()
                return started
            except OSError:
                time.sleep(0.5)
        print("Chrome did not listen on port 9222:", (work / "chrome.log").read_text(errors="replace")[-600:])
        return started
    print("no Chrome on this computer")
    return None


def files(work):
    write(work / "old.csv", "id,name,price\n1,tea,4.50\n2,cup,7.00\n")
    write(work / "new.csv", "id,name,price\n1,tea,4.75\n2,cup,7.00\n3,pot,19.00\n")
    write(work / "log.txt", "".join(f"line {n}\n" for n in range(1, 31)))


# ---- the cases ---------------------------------------------------------------
# name: the component. with: its inputs ({W} is the work folder, {SITE} the test
# site). want: a text that the answer must hold. needs: what to make first.
# steps: more components that run before it in the same project (id: name, with).

MCP_SERVER = """import json, sys
for line in sys.stdin:
    m = json.loads(line)
    i = m.get("id")
    if m.get("method") == "initialize":
        r = {"protocolVersion": m["params"]["protocolVersion"], "capabilities": {"tools": {}},
             "serverInfo": {"name": "t", "version": "1"}}
    elif m.get("method") == "tools/list":
        r = {"tools": [{"name": "add", "description": "Add two numbers",
             "inputSchema": {"type": "object", "properties": {"a": {"type": "number"}, "b": {"type": "number"}}}}]}
    elif m.get("method") == "tools/call":
        a = m["params"]["arguments"]
        r = {"content": [{"type": "text", "text": "sum is %s" % (a["a"] + a["b"])}]}
    else:
        continue
    sys.stdout.write(json.dumps({"jsonrpc": "2.0", "id": i, "result": r}) + "\\n")
    sys.stdout.flush()
"""

CASES = [
    # No network host, no extra program.
    {"name": "md5_file", "with": {"file_path": "{W}/log.txt"}, "want": "log.txt", "needs": [files]},
    {"name": "tail_file", "with": {"file_path": "{W}/log.txt", "lines": 2}, "want": "line 30", "needs": [files]},
    {"name": "compare_files", "with": {"old_path": "{W}/old.csv", "new_path": "{W}/new.csv", "key": "id"},
     "want": "4.75", "needs": [files]},
    {"name": "table_query", "with": {"files": ["{W}/new.csv"], "query": "select name from new where price > 10"},
     "want": "pot", "needs": [files]},
    {"name": "sql_read", "with": {"connectionName": "shop", "query": "select name from items where price > 5"},
     "want": "cup", "needs": [sqlite_db]},
    {"name": "sql", "with": {"connectionName": "shop", "query": "insert into items(name, price) values (?, ?)",
                             "params": ["pot", 19]}, "want": "rowsAffected", "needs": [sqlite_db]},
    {"name": "approval_request", "with": {"action": "rm build", "tool_name": "bash_exec"}, "want": "kdeps approve"},
    {"name": "approval_list", "with": {"format": "json"}, "want": "bash_exec",
     "steps": [("ask", "approval_request", {"action": "rm build", "tool_name": "bash_exec"})]},
    {"name": "bash_job_list", "with": {}, "want": "sleep 30",
     "steps": [("job", "bash_exec", {"command": "sleep 30", "background": True})]},
    {"name": "bash_job_wait", "with": {"job_id": 1, "timeout": 20}, "want": "finished-job",
     "steps": [("job", "bash_exec", {"command": "sleep 2; echo finished-job", "background": True})]},
    {"name": "bash_job_stop", "with": {"job_id": 1}, "want": "1",
     "steps": [("job", "bash_exec", {"command": "sleep 30", "background": True})]},
    {"name": "memory_delete", "with": {"key": "wifi"}, "want": "wifi",
     "steps": [("save", "memory_save", {"key": "wifi", "value": "tulip42"})]},
    {"name": "memory_query", "with": {"query": 'filter(memory, .key == "wifi")'}, "want": "tulip42",
     "steps": [("save", "memory_save", {"key": "wifi", "value": "tulip42"})]},
    {"name": "later_add", "with": {"at": "in 2 hours", "text": "call the supplier", "id": "call-1"},
     "want": "call-1"},
    {"name": "later_list", "with": {}, "want": "call the supplier",
     "steps": [("add", "later_add", {"at": "in 2 hours", "text": "call the supplier", "id": "call-1"})]},
    {"name": "later_cancel", "with": {"id": "call-1"}, "want": "call-1",
     "steps": [("add", "later_add", {"at": "in 2 hours", "text": "call the supplier", "id": "call-1"})]},
    {"name": "embedding", "with": {"operation": "index", "text": "Refunds take 14 days.", "collection": "faq"},
     "want": "", "then": ("embedding_search", {"query": "refund days", "collection": "faq"}, "14 days")},
    {"name": "pdf_form_read", "with": {"file_path": "{W}/form.pdf"}, "want": "member", "needs": [form_pdf]},
    {"name": "pdf_form_fill", "with": {"template": "{W}/form.pdf", "file_path": "{W}/filled.pdf",
                                       "values": {"name": "Ada", "member": True}},
     "want": "filled.pdf", "needs": [form_pdf],
     "then": ("pdf_form_read", {"file_path": "{W}/filled.pdf"}, "Ada")},
    {"name": "mcp", "with": {"server": "python3", "args": ["{W}/mcp_server.py"], "tool": "add",
                             "arguments": {"a": 2, "b": 40}}, "want": "sum is 42", "needs": ["mcp"]},
    {"name": "mcp", "label": "mcp list", "with": {"server": "python3", "args": ["{W}/mcp_server.py"],
                                                  "operation": "list"}, "want": "Add two numbers",
     "needs": ["mcp"]},
    {"name": "a2a", "label": "a2a list", "with": {"server": "kdeps", "operation": "list",
                                                  "args": ["run", "{W}/helper/workflow.yaml", "--a2a"]},
     "want": "Ask the agent a question", "needs": [other_agent]},
    {"name": "a2a", "with": {"server": "kdeps", "skill": "api_v1_chat", "arguments": {"q": "Hello"},
                             "args": ["run", "{W}/helper/workflow.yaml", "--a2a"], "timeout": 170},
     "want": "answer", "needs": [other_agent], "net": True},
    {"name": "file_server_put", "with": {"files": ["{W}/old.csv"], "to": "in"}, "want": "old.csv",
     "needs": [file_server]},
    {"name": "file_server_list", "with": {"path": "in"}, "want": "old.csv", "needs": [file_server]},
    {"name": "file_server_move", "with": {"path": "in/old.csv", "to": "done/old.csv"}, "want": "done",
     "needs": [file_server]},
    {"name": "file_server_get", "with": {"path": "done/old.csv", "save_to": "{W}/fetched"}, "want": "old.csv",
     "needs": [file_server]},
    {"name": "file_server_delete", "with": {"path": "done/old.csv"}, "want": "old.csv", "needs": [file_server]},
    # A website on this computer.
    {"name": "site_pages", "with": {"url": "{SITE}/", "titles": True}, "want": "About the test site",
     "needs": ["site"]},
    {"name": "site_read", "with": {"url": "{SITE}/"}, "want": "green tea", "needs": ["site"]},
    {"name": "site_check", "with": {"url": "{SITE}/", "outside": False}, "want": "gone.html", "needs": ["site"]},
    # A host on the internet, no key.
    {"name": "wikipedia", "with": {"query": "Ada Lovelace"}, "want": "Lovelace", "net": True},
    {"name": "web_search", "with": {"query": "kdeps AI agent framework", "limit": 3}, "want": "http", "net": True,
     "excuse": "DuckDuckGo blocked this search"},
    {"name": "hf_search", "with": {"query": "Llama-3.2-1B-Instruct GGUF", "limit": 3}, "want": "GGUF",
     "net": True},
    {"name": "hf_repo_files", "with": {"repo": "bartowski/Llama-3.2-1B-Instruct-GGUF"}, "want": ".gguf",
     "net": True},
    # A program that kdeps or the runner installs.
    {"name": "ocr_pdf", "with": {"file": "{W}/scan.pdf"}, "want": "4711", "needs": [scanned_pdf], "net": True},
    {"name": "clipboard_copy", "with": {"text": "copied by kdeps"}, "want": "true", "net": True},
    {"name": "browser_cdp_open", "with": {}, "want": "webSocketDebuggerUrl", "needs": [chrome], "net": True},
    {"name": "browser", "with": {"url": "{SITE}/", "actions": [{"action": "click", "selector": "text=About"}]},
     "want": "green tea", "needs": ["site"], "net": True, "wait": 600},
    {"name": "browser_session", "with": {"action": "open", "sessionId": "run", "headless": True,
                                         "idleTimeout": "30s"}, "want": "ws://", "net": True, "wait": 600,
     "then": ("browser_session", {"action": "close", "sessionId": "run"}, "run")},
]


def resource(action_id, component, inputs, requires=None):
    doc = {"actionId": action_id, "name": action_id, "component": {"name": component, "with": inputs}}
    if requires:
        doc["flow"] = {"requires": requires}
    return json.dumps(doc, indent=2) + "\n"  # JSON is YAML


def fill(value, work):
    if isinstance(value, str):
        return value.replace("{W}", str(work)).replace("{SITE}", f"http://127.0.0.1:{PORT + 1}")
    if isinstance(value, list):
        return [fill(v, work) for v in value]
    if isinstance(value, dict):
        return {k: fill(v, work) for k, v in value.items()}
    return value


def call(project, log_path, wait):
    """Start the project, POST one time, stop it. Returns (status, body, seconds)."""
    env = dict(os.environ, KDEPS_API_AUTH_TOKEN=TOKEN)
    with open(log_path, "w") as log:
        server = subprocess.Popen(
            ["kdeps", "run", str(project)], stdout=log, stderr=subprocess.STDOUT,
            env=env, start_new_session=True, stdin=subprocess.DEVNULL,
        )
    try:
        ready = False
        for _ in range(240):
            if server.poll() is not None:
                return 0, "kdeps run ended before it was ready", 0.0
            try:
                urllib.request.urlopen(f"http://127.0.0.1:{PORT}/health", timeout=2).read()
                ready = True
                break
            except OSError:
                time.sleep(0.5)
        if not ready:
            return 0, "not ready after 120 s", 0.0
        request = urllib.request.Request(
            f"http://127.0.0.1:{PORT}/c", data=b"{}", method="POST",
            headers={"Content-Type": "application/json", "Authorization": f"Bearer {TOKEN}"},
        )
        start = time.time()
        try:
            with urllib.request.urlopen(request, timeout=wait) as response:
                return response.status, response.read().decode(errors="replace"), time.time() - start
        except urllib.error.HTTPError as e:
            return e.code, e.read().decode(errors="replace"), time.time() - start
        except OSError as e:
            return 0, f"no answer: {e}", time.time() - start
    finally:
        try:
            os.killpg(server.pid, signal.SIGTERM)
            server.wait(timeout=20)
        except (OSError, subprocess.TimeoutExpired):
            try:
                os.killpg(server.pid, signal.SIGKILL)
            except OSError:
                pass
        for _ in range(40):  # the port is free again
            try:
                urllib.request.urlopen(f"http://127.0.0.1:{PORT}/health", timeout=1).read()
                time.sleep(0.25)
            except OSError:
                break


def run_one(root, work, label, component, inputs, steps, want, wait, excuse=""):
    names = [component] + [step[1] for step in steps]
    extra = LATER if any(name.startswith("later_") for name in names) else ""
    project = root / "projects" / label.replace(" ", "-")
    shutil.rmtree(project, ignore_errors=True)
    write(project / "workflow.yaml", WORKFLOW.format(name="c-" + component.replace("_", "-"), port=PORT) + extra)
    requires = []
    for step_id, step_component, step_inputs in steps:
        write(project / "resources" / f"{step_id}.yaml",
              resource(step_id, step_component, fill(step_inputs, work), list(requires)))
        requires.append(step_id)
    write(project / "resources" / "c.yaml", resource("c", component, fill(inputs, work), requires))
    write(project / "resources" / "out.yaml", OUT)
    log_path = root / "logs" / (label.replace(" ", "-") + ".log")
    log_path.parent.mkdir(parents=True, exist_ok=True)
    status, body, seconds = call(project, log_path, wait)
    good = status == 200 and want in body
    if not good and excuse and excuse in log_path.read_text(errors="replace"):
        # The service refused this computer; the component said so.
        print(f"NOTE  {label}  HTTP {status}: {excuse}")
        return None
    print(f"{'PASS' if good else 'FAIL'}  {label}  HTTP {status}  {seconds:.1f} s")
    print("      " + body.replace("\n", " ")[:500])
    if not good:
        print(f"      wanted: {want!r}; last lines of kdeps run:")
        for line in log_path.read_text(errors="replace").splitlines()[-12:]:
            print("      | " + line[:300])
    return good


def main():
    root = Path(sys.argv[1]).resolve()
    only = sys.argv[2:]
    work = root / "work"
    work.mkdir(parents=True, exist_ok=True)
    with_net = os.environ.get("COMPONENTS_NET", "1") != "0"
    site_server = None
    extra = []
    made = set()
    failed, passed, noted = [], [], []
    try:
        for case in CASES:
            label = case.get("label", case["name"])
            if only and label not in only and case["name"] not in only:
                continue
            if case.get("net") and not with_net:
                continue
            for need in case.get("needs", []):
                if need in made:
                    continue
                made.add(need)
                if need == "site":
                    site_server = site(work)
                    time.sleep(1)
                elif need == "mcp":
                    write(work / "mcp_server.py", MCP_SERVER)
                else:
                    started = need(work)
                    if started is not None:
                        extra.append(started)
                        time.sleep(3)
            wait = case.get("wait", 180)
            good = run_one(root, work, label, case["name"], case["with"], case.get("steps", []),
                           case["want"], wait, case.get("excuse", ""))
            if good is None:
                noted.append(label)
                continue
            if good and "then" in case:
                component, inputs, want = case["then"]
                good = run_one(root, work, f"{label} then {component}", component, inputs, [], want, wait)
            (passed if good else failed).append(label)
    finally:
        if site_server:
            site_server.terminate()
        for process in extra:
            try:
                os.killpg(process.pid, signal.SIGTERM)
            except OSError:
                pass
    print(f"\n{len(passed)} passed, {len(failed)} failed" + (": " + ", ".join(failed) if failed else ""))
    if noted:
        print("refused by the service, not counted: " + ", ".join(noted))
    return 1 if failed else 0


if __name__ == "__main__":
    sys.exit(main())
