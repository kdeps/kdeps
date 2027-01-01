"""blocks.py PAGE DIR: write each code block that starts with "# path" to DIR."""
import re, sys, pathlib
for b in re.findall(r"```\w+\n(.*?)```", open(sys.argv[1]).read(), re.S):
    m = re.match(r"# (\S+\.ya?ml)\n", b)
    if m:
        p = pathlib.Path(sys.argv[2], m[1]); p.parent.mkdir(parents=True, exist_ok=True); p.write_text(b); print("wrote", p)
