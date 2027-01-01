"""Makes the edits of docs/v2/workflow/customize.md in resources/llm.yaml.

    python3 customize.py PAGE role|prompt

role: the lines below context: become the ones of "Give it a role".
prompt: the prompt line becomes the lines of "Look something up".
"""
import re
import sys

page, edit = open(sys.argv[1]).read(), sys.argv[2]
blocks = re.findall(r"```yaml\n(.*?)```", page, re.S)
path = "resources/llm.yaml"
text = open(path).read()
if edit == "role":
    new = next(b for b in blocks if "scenario:" in b).split("  context:\n", 1)[1]
    text = text.split("  context:\n", 1)[0] + "  context:\n" + new
else:
    new = next(b for b in blocks if "get('weather')" in b)
    old = "    prompt: \"{{ get('q') }}\"\n"
    assert old in text, "the prompt line of the page is not in " + path
    text = text.replace(old, new)
open(path, "w").write(text)
