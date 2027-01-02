"""First Python step without uv. usage: py.py KDEPS WORKDIR. Needs no uv on PATH."""
import json, os, re, shutil, subprocess, sys, time, urllib.request, urllib.error, glob
K, W = sys.argv[1], sys.argv[2]; WIN = os.name == "nt"
os.makedirs(W, exist_ok=True); os.chdir(W); os.environ.update(NO_COLOR="1", KDEPS_YES="1", KDEPS_API_AUTH_TOKEN="tok")
def say(m): print(f"\n##### {m}", flush=True)
def sh(c, n=12, **kw):
    print("$ " + (c if isinstance(c, str) else " ".join(c)), flush=True); t0 = time.time()
    r = subprocess.run(c, shell=isinstance(c, str), stdin=subprocess.DEVNULL, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, timeout=400, **kw)
    o = r.stdout.decode("utf8", "replace"); print("\n".join([l[:500] for l in o.replace("\r", "\n").split("\n") if l.strip()][-n:])); print(f"[exit {r.returncode}, {time.time()-t0:.1f} s]", flush=True); return o
MSG="uv is not installed"
def ask(body='{"q":"hi"}', t=300):
    rq = urllib.request.Request("http://127.0.0.1:16395/api/v1/chat", body.encode(), {"Authorization": "Bearer tok", "Content-Type": "application/json"}, method="POST")
    t0 = time.time()
    try: r = urllib.request.urlopen(rq, timeout=t); o = f"{r.read().decode()[:1200]} [{r.status}]"
    except urllib.error.HTTPError as e: o = f"{e.read().decode()[:1200]} [{e.code}]"
    except Exception as e: o = f"no answer: {e}"
    print(o, f"[{time.time()-t0:.1f} s]", flush=True)
A = os.path.join(W, "my-agent")
STEP = """actionId: analyze
name: A
component:
  name: python
  with:
%s    script: |
%s
"""
SEE = "import json, sys\nprint(json.dumps({'version': sys.version.split()[0], 'exe': sys.executable}))"
def step(script=SEE, extra=""):
    open(A + "/resources/analyze.yaml", "w").write(STEP % (extra, "\n".join("      " + l for l in script.split("\n"))))
def run(name, n=5):
    say(name); p = subprocess.Popen([K, "run", "--dev"], cwd=A, stdout=open(A + "/log", "wb"), stderr=subprocess.STDOUT, stdin=subprocess.DEVNULL)
    for _ in range(180):
        try: urllib.request.urlopen("http://127.0.0.1:16395/health", timeout=2); break
        except Exception: time.sleep(.5)
    ask(); time.sleep(.5); p.kill(); p.wait(); time.sleep(1)
    print("-- terminal:"); print("\n".join(l[:400] for l in open(A + "/log", encoding="utf8", errors="replace").read().split("\n") if l.strip() and "curl" not in l and "-H" not in l).split("Try it")[0][-1500:] if n == 0 else "\n".join([l[:500] for l in open(A + "/log", encoding="utf8", errors="replace").read().split("\n") if l.strip()][-n:]), flush=True)
sh([K, "--version"])
say("before"); print("uv", shutil.which("uv"), "python3", shutil.which("python3"), "python", shutil.which("python")); sh("python3 --version")
sh([K, "new", "my-agent"], n=4); sh([K, "add", "python", "analyze"], cwd=A, n=12)
r = open(A + "/resources/response.yaml").read(); open(A + "/resources/response.yaml", "w").write(r.replace("    answer:", "    py: get('analyze')\n    answer:"))
step(); sh([K, "validate"], cwd=A, n=4); sh([K, "test"], cwd=A, n=6); sh([K, "doctor", "."], cwd=A, n=10); sh([K, "run", "--plan"], cwd=A, n=20)
run("1 no uv", 8)
say("2 install uv as the page says")
if WIN: sh(["powershell", "-ExecutionPolicy", "Bypass", "-Command", "irm https://astral.sh/uv/install.ps1 | iex"])
else: sh("curl -LsSf https://astral.sh/uv/install.sh | sh")
B = os.path.join(os.path.expanduser("~"), ".local", "bin"); print("uv files", glob.glob(B + "/uv*")); print("same terminal:", shutil.which("uv"))
if WIN: sh(["powershell", "-Command", "[Environment]::GetEnvironmentVariable('Path','User')"])
else: sh("grep -rs 'local/bin/env' ~/.profile ~/.bashrc ~/.zshrc ~/.zshenv ~/.bash_profile")
run("2b same terminal after the install", 2)
os.environ["PATH"] = B + os.pathsep + os.environ["PATH"]; sh("uv --version"); sh("uv python list --only-installed")
run("3 with uv, first run"); run("4 again")
step("import requests, json\nprint(json.dumps({'requests': requests.__version__}))"); run("5 package not named", 8)
sh("python3 -m pip install --break-system-packages requests" if not WIN else "python -m pip install requests", n=2); run("6 after pip install")
step("import requests, json\nprint(json.dumps({'requests': requests.__version__}))", "    packages: [requests]\n"); run("7 packages: [requests]")
step(SEE, "    packages: [no-such-package-kdeps-x]\n"); run("8 package name wrong", 8)
step(SEE, '    pythonVersion: "3.11"\n'); run("9 pythonVersion 3.11")
step(SEE, '    pythonVersion: "3.99"\n'); run("10 pythonVersion 3.99", 8)
f = A + "/workflow.yaml"; w = open(f).read(); open(f, "w").write(w.replace("deploy:\n", 'deploy:\n  runtime:\n    pythonVersion: "3.13"\n    pythonPackages: [requests]\n', 1))
step("import requests, json, sys\nprint(json.dumps({'requests': requests.__version__, 'v': sys.version.split()[0]}))"); run("11 workflow.yaml")
say("12 other parts"); sh([K, "clean", "--help"], n=14); sh([K, "model", "--stop"], n=3)
