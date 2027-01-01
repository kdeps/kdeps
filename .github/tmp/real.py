import hashlib, os, re, shutil, socket, subprocess, sys, threading, time, pathlib
kdeps = os.path.abspath(sys.argv[1]); work = pathlib.Path(sys.argv[2]).absolute(); work.mkdir()
SHA = re.search(r'alias: "ernie4.5:0.3b-q2".*?sha256: "(\w+)"', open("assets/models/gguf.yaml").read(), re.S)[1]
print("aria2c:", shutil.which("aria2c"))
limit, rate = 0, 0
def pump(a, b, down):
    n = 0
    try:
        while (d := a.recv(65536)):
            b.sendall(d); n += len(d)
            if down and rate: time.sleep(len(d) / rate)
            if down and limit and n > limit: break
    except OSError: pass
    for s in (a, b):
        try: s.shutdown(socket.SHUT_RDWR)
        except OSError: pass
def client(c):
    head = b""
    while b"\r\n\r\n" not in head: head += c.recv(4096)
    host, port = head.split()[1].decode().split(":")
    up = socket.create_connection((host, int(port))); c.sendall(b"HTTP/1.1 200 OK\r\n\r\n")
    threading.Thread(target=pump, args=(c, up, False), daemon=True).start(); pump(up, c, True)
srv = socket.create_server(("127.0.0.1", 0))
def accept():
    while True: threading.Thread(target=client, args=(srv.accept()[0],), daemon=True).start()
threading.Thread(target=accept, daemon=True).start()
src = work / "src"; (src / "resources").mkdir(parents=True)
(src / "workflow.yaml").write_text('apiVersion: kdeps.io/v1\nkind: Workflow\nmetadata:\n  name: real\n  version: "1.0.0"\n  targetActionId: chat\n')
(src / "resources/chat.yaml").write_text('actionId: chat\nname: Chat\nchat:\n  model:\n    name: ernie4.5:0.3b-q2\n    backend: gguf\n  context:\n    prompt: hi\n')
env = dict(os.environ, HTTPS_PROXY="http://127.0.0.1:%d" % srv.getsockname()[1])
subprocess.run([kdeps, "build", "--to", "package", str(src), "--output", str(work / "out")], check=True)
pkg = str(next((work / "out").glob("**/*.kdeps")))
goos, arch = subprocess.check_output(["go", "env", "GOOS", "GOARCH"], text=True).split()
def start(models):
    e = dict(env, KDEPS_MODELS_DIR=str(models)); models.mkdir(exist_ok=True)
    return subprocess.Popen([kdeps, "build", "--to", "binary", pkg, "--arch", goos + "-" + arch, "--include-models", "--output", str(work / "out")],
        env=e, stdin=subprocess.DEVNULL, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True, encoding="utf-8", errors="replace")
def check(models, name):
    print(name, sorted(p.name for p in models.iterdir()))
    f = next(models.glob("*.gguf")); ok = hashlib.sha256(f.read_bytes()).hexdigest() == SHA
    assert ok and not list(models.glob("*.part*")), name
    print("OK", name)
limit = 50 << 20
m = work / "m1"; out = start(m).communicate(timeout=400)[0]; print(out[-5000:]); check(m, "connection cut every 50 MB")
assert out.count("continues in") >= 2
limit, rate = 0, 25 << 20
m = work / "m2"; p = start(m)
while not list(m.glob("*.resume")): time.sleep(.1); assert p.poll() is None, p.stdout.read()
p.kill(); p.wait(); print("killed with", [(x.name, x.stat().st_size) for x in m.iterdir()], next(m.glob("*.resume")).read_text()[-120:])
rate = 0; out = start(m).communicate(timeout=400)[0]; print(out[:1500]); check(m, "killed and started again")
assert "  0%" not in out and "(0%)" not in out
