"""What each step says when its program is missing.
usage: need.py KDEPS WORKDIR [NAME...]   env NEED_PATH = PATH for kdeps. One project per step, kdeps run one time."""
import os, subprocess, sys, time, base64
K, W = os.path.abspath(sys.argv[1]), os.path.abspath(sys.argv[2]); only = sys.argv[3:]
os.makedirs(W, exist_ok=True); D = W + "/data"; os.makedirs(D, exist_ok=True)
env = dict(os.environ, NO_COLOR="1", KDEPS_YES="1", EMAIL_ADDRESS="a@gmail.com", EMAIL_PASSWORD="x"); env["PATH"] = os.environ.get("NEED_PATH", env["PATH"])
for k in ("MSYSTEM", "SHELL"):
    if os.name == "nt": env.pop(k, None)
F = D.replace("\\", "/")
open(D + "/a.txt", "w").write("hello\nworld\n"); open(D + "/a.html", "w").write("<h1>Hello</h1><p>world</p>")
open(D + "/a.rtf", "w").write(r"{\rtf1\ansi Hello rtf}"); open(D + "/a.org", "w").write("* Hello\norg text\n")
# 1x1 picture, and a silent wav
open(D + "/a.png", "wb").write(base64.b64decode("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg=="))
import struct
pcm = b"\0\0" * 16000; open(D + "/a.wav", "wb").write(b"RIFF" + struct.pack("<I", 36 + len(pcm)) + b"WAVEfmt " + struct.pack("<IHHIIHH", 16, 1, 1, 16000, 32000, 2, 16) + b"data" + struct.pack("<I", len(pcm)) + pcm)
if not os.path.exists(D + "/a.pdf"): open(D + "/a.pdf", "wb").write(b"%PDF-1.1\n1 0 obj<</Type/Catalog/Pages 2 0 R>>endobj 2 0 obj<</Type/Pages/Kids[3 0 R]/Count 1>>endobj 3 0 obj<</Type/Page/Parent 2 0 R/MediaBox[0 0 200 200]>>endobj\ntrailer<</Root 1 0 R>>\n")
open(D + "/a.m4a", "wb").write(b"\0\0\0\x20ftypM4A " + b"\0" * 200)
C = {
 "calculator": {"expression": "2+2"}, "read_file": {"file_path": F + "/a.txt"}, "write_file": {"file_path": F + "/w.txt", "content": "x"},
 "edit_file": {"file_path": F + "/a.txt", "match": "hello", "text": "hallo"}, "list_files": {"path": F}, "tail_file": {"file_path": F + "/a.txt"}, "md5_file": {"file_path": F + "/a.txt"},
 "file": {"operation": "read", "path": F + "/a.txt"}, "feed_read": {"url": "https://github.com/kdeps/kdeps/releases.atom", "limit": 1},
 "web_scraper": {"url": "https://github.com/kdeps/kdeps"}, "web_search": {"query": "kdeps"}, "wikipedia": {"query": "Amsterdam"}, "hf_search": {"query": "llama"}, "hf_repo_files": {"repo": "a/b"},
 "email_send": {"to": "a@example.com", "subject": "s", "text": "t"}, "email_read": {"limit": 1}, "sql_list_tables": {"db_path": F + "/x.db"}, "sql_query": {"db_path": F + "/x.db", "query": "select 1"},
 "mcp": {"server": "nothing", "tool": "x"}, "a2a": {"url": "http://127.0.0.1:1", "message": "x"}, "clipboard_copy": {"text": "x"},
 "git": {"operation": "init", "workingDir": F}, "bash_exec": {"command": "echo hi"}, "exec": {"command": "echo hi"},
 "browser": {"url": "https://example.com"}, "browser_session": {}, "browser_cdp_open": {}, "computer_use": {"task": "x"}, "python": {"script": "print(1)"},
 "ocr_image": {"file": F + "/a.png"}, "ocr_pdf": {"file": F + "/a.pdf"}, "speak_text_offline": {"text": "hello"}, "transcribe_audio_offline": {"file": F + "/a.wav"}, "transcribe_audio": {"file": F + "/a.m4a", "backend": "local"},
 "load_document": {"source": F + "/a.rtf"}, "load_document_pandoc": {"source": F + "/a.org", "type": "pandoc"}, "load_document_lynx": {"source": F + "/a.html", "type": "html_lynx"},
 "pdf_write": {"file_path": F + "/o.pdf", "content": "# Hi"},
}
def sh(a, cwd, t=300):
    t0 = time.time()
    try: r = subprocess.run([K] + a, cwd=cwd, env=env, stdin=subprocess.DEVNULL, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, timeout=t); o, c = r.stdout.decode("utf8", "replace"), r.returncode
    except subprocess.TimeoutExpired as e: o, c = (e.stdout or b"").decode("utf8", "replace"), "timeout"
    return o, c, time.time() - t0
import json, threading
from concurrent.futures import ThreadPoolExecutor
lock = threading.Lock()
def one(n, w):
    buf = []
    def print(*a, **k): buf.append(" ".join(map(str, a)))
    comp = n.replace("_pandoc", "").replace("_lynx", "") if n.startswith("load_") else n
    P = W + "/" + n; os.makedirs(P + "/resources", exist_ok=True)
    open(P + "/workflow.yaml", "w").write(f"apiVersion: kdeps.io/v1\nkind: Workflow\nmetadata:\n  name: {n.replace('_','-')}\n  version: \"1.0.0\"\n  targetActionId: out\n")
    open(P + "/resources/s.yaml", "w").write(f"actionId: s\ncomponent:\n  name: {comp}\n  with: {json.dumps(w)}\n")
    open(P + "/resources/out.yaml", "w").write("actionId: out\nflow:\n  requires: [s]\napiResponse:\n  response:\n    r: \"{{ output('s') }}\"\n")
    print(f"\n##### {n}", flush=True)
    for a in (["validate"], ["doctor", "."], ["run"]):
        if a[0] == "doctor" and not os.environ.get("NEED_DOCTOR"): continue
        o, c, s = sh(a, P); L = [l[:600] for l in o.replace("\r", "\n").split("\n") if l.strip()]
        print(f"$ kdeps {' '.join(a)} [exit {c}, {s:.0f} s]"); 
        if a[0] != "validate" or c: print("\n".join("   " + l for l in L[-(25 if a[0]=="doctor" else 7):]), flush=True)
    with lock: __builtins__.print("\n".join(buf), flush=True)
T = [(n, w) for n, w in C.items() if not only or n in only]
one(*T[0])
with ThreadPoolExecutor(int(os.environ.get("NEED_JOBS", "4"))) as ex: list(ex.map(lambda t: one(*t), T[1:]))
