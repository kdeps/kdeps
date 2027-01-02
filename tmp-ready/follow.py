"""Follow the README of a ready-made agent as a newcomer: the install block
starts the server, then each block with curl runs in order, then extra steps."""
import os
import re
import signal
import subprocess
import sys
import time

name, readme = sys.argv[1], sys.argv[2]
extra = sys.argv[3] if len(sys.argv) > 3 else ''
text = open(readme, encoding='utf-8').read()
blocks = re.findall(r'```bash\n(.*?)```', text, re.S)
start = next((b for b in blocks if f'kdeps run {name}' in b), None)
env = dict(os.environ, KDEPS_API_AUTH_TOKEN='dev-token')
base = {k: v for k, v in os.environ.items() if k != 'KDEPS_API_AUTH_TOKEN'}
LOG = 'server.log'
pos = 0


def log():
    return open(LOG, errors='replace').read()


def shown():
    global pos
    s = log()
    new, pos = s[pos:], len(s)
    if new.strip():
        print('>>> server:\n' + new[-3500:], flush=True)


def sh(cmd):
    t0 = time.time()
    try:
        p = subprocess.run(['bash', '-c', cmd], stdout=subprocess.PIPE, stderr=subprocess.STDOUT,
                           timeout=1500, env=env, text=True, errors='replace')
        out, rc = p.stdout, p.returncode
    except subprocess.TimeoutExpired as x:
        out, rc = f'TIMEOUT {x.stdout}', 'timeout'
    print(f'$ {cmd.strip()[:1500]}\n{out[-6000:]}\n--- exit {rc}, {time.time() - t0:.1f} s', flush=True)


srv = None
open(LOG, 'w').close()
if start:
    print('##### START\n' + start, flush=True)
    srv = subprocess.Popen(['bash', '-c', start], stdout=open(LOG, 'a'), stderr=subprocess.STDOUT,
                           stdin=subprocess.DEVNULL, env=base, start_new_session=True)
    t0 = time.time()
    while time.time() - t0 < 1500 and srv.poll() is None and 'eady!' not in log():
        time.sleep(1)
    print(f'--- ready after {time.time() - t0:.0f} s, exit={srv.poll()}')
    shown()
skip = re.compile(r'docker |\bkdeps (install|run|build|test|validate)\b')
for b in blocks:
    if b == start or 'curl' not in b or skip.search(b):
        continue
    for cmd in re.split(r'\n\s*\n|\n(?=curl )', b):
        if cmd.strip():
            sh(cmd)
            shown()
if extra and os.path.exists(extra):
    print('##### EXTRA', flush=True)
    for cmd in re.split(r'\n\s*\n', open(extra).read()):
        if cmd.strip():
            sh(cmd)
            shown()
if srv and srv.poll() is None:
    os.killpg(srv.pid, signal.SIGINT)
    time.sleep(3)
print('##### END SERVER')
shown()
