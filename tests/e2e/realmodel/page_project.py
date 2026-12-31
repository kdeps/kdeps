#!/usr/bin/env python3
"""Write the project of a tutorial page as it is after step N.

Usage: page_project.py PAGE.md DIR [LAST_STEP]
The rules are those of cmd/docs_tutorials_internal_test.go: a code block whose
first line names a file is that file; "(add to the end)" and "(change this
line)" change the file that an earlier block wrote.
"""
import os
import re
import sys

page, out = sys.argv[1], sys.argv[2]
last = int(sys.argv[3]) if len(sys.argv) > 3 else 99
text = open(page, encoding="utf-8").read()
cut = re.search(r"(?m)^## %d\. " % (last + 1), text)
if cut:
    text = text[: cut.start()]
name_re = re.compile(r"^(?:#|--|<!--)\s+([\w./-]*\.\w+)\s*(?:\(([^)]*)\))?\s*(?:-->)?\s*$")
for m in re.finditer(r"(?ms)^```(\w*)[^\n]*\n(.*?)^```", text):
    body = m.group(2)
    first, _, rest = body.partition("\n")
    name = name_re.match(first)
    if not name:
        continue
    path = os.path.join(out, name.group(1))
    os.makedirs(os.path.dirname(path) or ".", exist_ok=True)
    old = open(path, encoding="utf-8").read() if os.path.exists(path) else ""
    note = name.group(2) or ""
    if note == "add to the end":
        body = old + rest
    elif note == "change this line":
        line = rest.rstrip("\n")
        key = line.split(":", 1)[0]
        rows = old.split("\n")
        for i, row in enumerate(rows):
            if row.startswith(key + ":"):
                rows[i] = line
                break
        else:
            sys.exit("no line starts with %r in %s" % (key, name.group(1)))
        body = "\n".join(rows)
    elif note:
        sys.exit("unknown note (%s)" % note)
    with open(path, "w", encoding="utf-8") as f:
        f.write(body)
