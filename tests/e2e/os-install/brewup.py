import os, subprocess, tempfile
from term import Term
t = Term("zsh", "1", tempfile.mkdtemp()); t.run("brew tap kdeps/tap", 100)
d = subprocess.run(["brew", "--repo", "kdeps/tap"], capture_output=True, text=True).stdout.strip()
g = lambda *a: subprocess.run(["git", "-C", d, *a], capture_output=True, text=True).stdout
g("reset", "--hard", "0d1cb7d247e26338c8a68c908d476ab2d30a69ed")
t.run("brew install kdeps/tap/kdeps", 120); t.run("kdeps --version"); t.run("brew update && brew upgrade kdeps", 300); t.run("kdeps --version")
t.run("brew uninstall kdeps"); t.run("command -v kdeps"); os._exit(0)
