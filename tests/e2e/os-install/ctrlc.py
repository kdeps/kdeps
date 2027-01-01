import os, sys, tempfile
from term import Term, say
t = Term(sys.argv[1], "1", tempfile.mkdtemp())
say("Ctrl+C stops a Windows program"); t.type("ping -t 127.0.0.1"); t.wait_for("TTL", 10); t.ctrl_c(10)
t.run("irm https://raw.githubusercontent.com/kdeps/kdeps/main/install.ps1 | iex"); t.run("kdeps --version"); t.run("kdeps new my-agent"); t.run("cd my-agent")
say("Ctrl+C stops kdeps"); t.type("kdeps run --dev"); t.wait_for("#code=", 60); print(t.text()[-300:]); t.ctrl_c(20)
t.run("kdeps model --stop"); os._exit(0)
