import os, sys, tempfile
from pathlib import Path
from term import Term, say
here = Path(__file__).resolve().parents[3]
t = Term(sys.argv[1], "1", tempfile.mkdtemp())
say("install.ps1 of this branch"); t.run(f"Get-Content -Raw {here}\\install.ps1 | iex"); t.run("kdeps telemetry off"); t.run("kdeps --version")
t.run(f"& ([scriptblock]::Create((Get-Content -Raw {here}\\install.ps1))) -Tag v3.48.0 -BinDir C:\\tools\\bin"); t.run("C:\\tools\\bin\\kdeps.exe --version"); os._exit(0)
