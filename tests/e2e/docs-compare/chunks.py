"""Prints the parts of the handbook to index, one JSON text on each line. chunks.py DIR"""
import glob, json, os, sys
for path in sorted(glob.glob(os.path.join(sys.argv[1], "*.md"))):
    paras = [p.strip() for p in open(path).read().split("\n\n") if p.strip()]
    title, body = paras[0].lstrip("# "), paras[1:]
    size = 5 if len(body) > 20 else 1
    for i in range(0, len(body), size):
        print(json.dumps({"text": title + ": " + " ".join(body[i:i + size])}))
