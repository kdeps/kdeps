"""Types the commands of the README, the install page and the Quickstart in real terminals.
follow.py PART SHELL WAY   PART: quickstart | update   WAY: brew | script | ps | scoop"""
import os, re, shutil, subprocess, sys, tempfile, time
from pathlib import Path
from term import Term, WIN, say
PART, SHELL, WAY = sys.argv[1:4]
OLD, NEW = "3.48.0", "3.49.0"
ROOT = Path(__file__).resolve().parents[3]
V2 = ROOT / "docs/v2"
pages = {"install": V2 / "start/installation.md", "ref": V2 / "reference/start/installation.md", "qs": V2 / "workflow/quickstart.md", "readme": ROOT / "README.md"}
PS = SHELL in ("pwsh", "powershell")
LABEL = {"brew": "(Homebrew)", "script": "(script)", "ps": "(PowerShell)", "scoop": "(Scoop)"}[WAY]
KIND = "Windows (PowerShell)" if PS else "macOS or Linux"
HOME = Path.home()

def block(page, contains, label=""):
    """The text of the first code block of a page that has these words."""
    s = pages[page].read_text(encoding="utf-8")
    if re.search(rf"^```\w*\n{re.escape(contains)}\n```", s, re.M): return contains
    for m in re.finditer(r"^( *)```(\w*)(.*)\n([\s\S]*?)^ *```", s, re.M):
        if contains in m[4] and label in m[3]: return "\n".join(x[len(m[1]):] for x in m[4].rstrip("\n").split("\n"))
    raise SystemExit(f"no block with {contains!r} {label!r} on {page}")

def project_file(d): return Path(d) / "resources/response.yaml"
def add_line(d, line):
    f = project_file(d); s = f.read_text(encoding="utf-8")
    f.write_text(re.sub(r"(?m)^( *)(answer:.*\n)", lambda m: m[0] + m[1] + line + "\n", s, count=1), encoding="utf-8", newline="\n")
    print(f"(editor: added {line!r} below answer:)"); time.sleep(3)
def drop_line(d, word):
    f = project_file(d); f.write_text("".join(x for x in f.read_text(encoding="utf-8").splitlines(True) if word not in x), encoding="utf-8", newline="\n"); time.sleep(3)
def left():
    if WIN:
        c = "Get-CimInstance Win32_Process | ? { $_.Name -match 'kdeps|llama|python' -and $_.CommandLine -notmatch 'follow.py' } | % { \"$($_.ProcessId) $($_.Name) $($_.CommandLine)\" }"
        o = subprocess.run(["pwsh", "-NoProfile", "-c", c], capture_output=True, text=True).stdout
    else:
        o = "\n".join(x for x in subprocess.run(["ps", "-axo", "pid,command"], capture_output=True, text=True).stdout.splitlines() if re.search("kdeps|llama|pybot", x) and "follow.py" not in x and "/runner" not in x)
    print("processes of kdeps:", "\n".join(x[:150] for x in o.splitlines()) or "none")
def serve(t, cmd, wait=120):
    say(f"terminal 1: {cmd}"); t.type(cmd); s = t.wait_for(r"#code=|Open in a browser[\s\S]*http\S+/\n[\s\S]*$", wait)
    print(t.text()); print(f"   -> {'ready after %.1f s' % s if s is not None else 'NOT READY'}", flush=True)
    return s is not None

work = Path(tempfile.mkdtemp(prefix="first")).resolve()
def first_install(t, bucket_only=False):
    if WAY == "scoop":
        t.run("irm get.scoop.sh -OutFile scoop.ps1; ./scoop.ps1 -RunAsAdmin" if PS else "", 180)
        t.run('$env:Path += ";$env:USERPROFILE\\scoop\\shims"')
        if bucket_only: return t.run(block("install", "kdeps", LABEL).split("\n")[0], 100)
    return t.run(block("install", "kdeps", LABEL), 600)

def find(t):
    t.run("Get-Command kdeps | Format-List Source" if PS else "command -v kdeps"); return t.run("kdeps --version")

def uninstall(t, proj):
    say("uninstall, as the page says"); t.run("kdeps clean"); t.run("kdeps backup", 300)
    t.run("kdeps model --stop")
    t.run({"brew": "brew uninstall kdeps", "script": "rm ~/.local/bin/kdeps", "ps": 'Remove-Item "$env:USERPROFILE\\.local\\bin\\kdeps.exe"', "scoop": "scoop uninstall kdeps"}[WAY], 120)
    if WAY == "ps": t.run('Remove-Item -Force "$env:USERPROFILE\\.local\\bin\\.kdeps.exe.*"'); t.run(block("ref", "$rest ="))
    out = t.run("rm -r ~/.kdeps")
    print("~/.kdeps is there:", (HOME / ".kdeps").exists()); left()
    t3 = Term(SHELL, "new terminal", str(work)); find(t3)

say(f"{PART} {SHELL} {WAY}")
os.chdir(work)
t1 = Term(SHELL, "1", str(work))
t1.run("$PSVersionTable.PSVersion.ToString()" if PS else "uname -a; echo $SHELL $0")

if PART == "quickstart":
    say("step 1, install"); first_install(t1); find(t1)
    if t1.ok in ("False", "1", "127"): t1 = Term(SHELL, "1", str(work)); print("(terminal 1 is a new one)")
    say("a new terminal"); t2 = Term(SHELL, "2", str(work)); find(t2); t2.run("kdeps doctor")
    say("step 2"); t1.run(block("qs", "kdeps new my-agent")); proj = work / "my-agent"
    t2.run("cd my-agent")
    serve(t1, block("qs", "kdeps run --dev"))
    say("step 4"); t2.run("kdeps config --token"); t2.run(block("qs", "Hello!", KIND))
    say("step 6"); add_line(proj, "question: get('q')"); t2.run(block("qs", "What can you do?", KIND))
    say("step 7"); t2.run(block("qs", "kdeps test"))
    say("step 8"); t2.run(block("qs", "kdeps add http_request")); add_line(proj, "status: get('fetch').statusCode"); t2.run(block("qs", "What can you do?", KIND))
    drop_line(proj, "status:"); t2.run(block("qs", "kdeps remove fetch")); t2.run(block("qs", "What can you do?", KIND))
    say("step 9, a real model"); t1.ctrl_c(); left()
    model, run = block("qs", "kdeps model llama3.2").split("\n"); t1.run(model, 300)
    if serve(t1, run, 900):
        for q in ("Hello!", "What can you do?"): t2.run(block("qs", q, KIND), 300)
        t2.run(block("qs", "Hello!", KIND).replace("Hello!", "What is the capital of France?"), 300)
    t2.run("kdeps doctor"); t1.ctrl_c(); left()
    say("second start with the model"); serve(t1, run, 300); t2.run(block("qs", "Hello!", KIND), 300)
    t2.run("kdeps model --stop"); t1.ctrl_c(); left()
    say("README: ready-made agent")
    inst, run = [x.split(" #")[0].strip() for x in block("readme", "kdeps install chatgpt-clone").split("\n")]
    t1.run("cd .."); t1.run(inst, 300); serve(t1, run, 40); t2.run("curl.exe -s -o NUL -w '%{http_code}' http://localhost:16395/" if PS else "curl -s -o /dev/null -w '%{http_code}\\n' http://localhost:16395/")
    t1.ctrl_c(); t2.run("cd .."); uninstall(t2, proj)
else:
    say(f"install {OLD}, then update")
    if WAY in ("brew", "scoop"):
        # The tap or the bucket as it was with the older release.
        if WAY == "brew":
            t1.run("brew tap kdeps/tap", 200); git = ["git", "-C", subprocess.run(["brew", "--repo", "kdeps/tap"], capture_output=True, text=True).stdout.strip()]
        else:
            first_install(t1, bucket_only=True); t1.run("scoop update", 60); git = ["git", "-C", str(HOME / "scoop/buckets/kdeps")]
        out = lambda *a: subprocess.run(git + list(a), capture_output=True, text=True, encoding="utf-8").stdout
        files = [f for f in out("ls-files").splitlines() if re.search(r"kdeps\.(rb|json)$", f) and "Cask" not in f]
        old = next(c for c in out("log", "--format=%H").splitlines() if any(f'"{OLD}"' in out("show", f"{c}:{f}") or f"/v{OLD}/" in out("show", f"{c}:{f}") for f in files))
        print("bucket or tap at", old, files, out("reset", "--hard", old))
        t1.run("brew install kdeps/tap/kdeps" if WAY == "brew" else "scoop install kdeps", 300)
    elif PS: t1.run(block("ref", "-BinDir C:").replace(f"v{NEW}", f"v{OLD}").replace(" -BinDir C:\\tools\\bin", ""), 300)
    else: t1.run(f"curl -LsSf https://raw.githubusercontent.com/kdeps/kdeps/main/install.sh | sh -s -- {OLD}", 300)
    t2 = Term(SHELL, "2", str(work)); find(t2)
    t1 = Term(SHELL, "1", str(work)); t2.run("kdeps new my-agent"); t2.run("cd my-agent"); t1.run("cd my-agent")
    serve(t1, "kdeps run --dev"); ask = block("qs", "Hello!", KIND); t2.run(ask)
    say("update while the agent runs"); t2.run("kdeps upgrade --self --check"); t2.run("kdeps upgrade --self", 300)
    if WAY == "brew": t2.run("brew update && brew upgrade kdeps", 300)
    if WAY == "scoop":
        t2.run("scoop update kdeps", 300)
        say("the agent is stopped, at once"); t1.ctrl_c(); t2.run("scoop update", 60); t2.run("scoop update kdeps", 300); time.sleep(11); t2.run("scoop update kdeps", 300)
    t2.run("kdeps --version")
    if WAY != "scoop": say("the old agent still answers"); t2.run(ask)
    if WAY in ("ps", "script"):
        say("more updates while it runs")
        for v in (OLD, None, NEW):
            t2.type("kdeps upgrade --self" + (f" --target-version {v}" if v else ""))
            if v:
                t2.asked = 10**9; seen = t2.wait_for(r"\[y/N\]|\[Y/n\]", 30); t2.asked = 0
                if seen is not None: print("(question, answer y)"); t2.p.write("y\r"); time.sleep(1); t2.asked = len(t2.buf)
            print("prompt:", t2.wait_prompt(300)); print(t2.text()); t2.run("kdeps --version")
        if WIN: print("files:", [x.name for x in (HOME / ".local/bin").iterdir()])
        t2.run(ask)
    say("the parts of kdeps")
    for l in block("install", "kdeps upgrade --check").split("\n")[:2]: t2.run(l.split(" #")[0].strip(), 300)
    if WAY != "scoop": t1.ctrl_c()
    time.sleep(12); say("the same project with the new version"); t2.run("kdeps validate"); t2.run("kdeps test"); serve(t1, "kdeps run --dev"); t2.run(ask)
    if PS:
        say("a .env file from echo"); t1.ctrl_c(); t1.run('echo "KDEPS_API_AUTH_TOKEN=from-env-file-123" > .env'); serve(t1, "kdeps run --dev")
        t2.run(ask.replace("$(kdeps config --token)", "from-env-file-123"))
    say("kdeps model --stop while the agent runs"); t2.run("kdeps model --stop"); t2.run(ask)
    t1.ctrl_c(); left(); t2.run("cd ..")
    if WAY in ("brew", "scoop"):
        say("go back to the older version, as kdeps prints"); t2.run("kdeps model --stop"); out = t2.run(f"kdeps upgrade --self --target-version {OLD}")
        for l in out[out.rindex("run:"):].splitlines()[1:]:
            if re.match(r"\s+(brew|scoop|curl|& \()", l): t2.run(l.strip(), 300)
        WAY = "script" if WAY == "brew" else "ps"; t2 = Term(SHELL, "2 new", str(work)); find(t2)
    uninstall(t2, None)
say("end")
os._exit(0)
