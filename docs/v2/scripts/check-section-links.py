#!/usr/bin/env python3
"""Check the #section part of each link between the pages of the built site.

VitePress reports a link to a page that does not exist, but not a link to a
section that does not exist. Run this from docs/v2 after `npm run build`:

    python3 scripts/check-section-links.py

It prints each broken link and exits 1 when it finds one.
"""
import html
import os
import re
import sys
import urllib.parse

DIST = ".vitepress/dist"


def target_page(page, path):
    """The built file that a link from page to path opens."""
    if path == "":
        return page
    if not path.startswith("/"):
        path = os.path.normpath(os.path.join(os.path.dirname(page), path))
    if path.endswith("/"):
        return path + "index.html"
    return path if path.endswith(".html") else path + ".html"


def main():
    if not os.path.isdir(DIST):
        sys.exit(f"{DIST} not found: run npm run build in docs/v2 first")
    ids, pages = {}, []
    for root, _, files in os.walk(DIST):
        for name in files:
            if not name.endswith(".html"):
                continue
            full = os.path.join(root, name)
            with open(full, encoding="utf8") as f:
                text = f.read()
            page = "/" + os.path.relpath(full, DIST).replace(os.sep, "/")
            ids[page] = set(re.findall(r'\sid="([^"]+)"', text))
            pages.append((page, text))

    broken = []
    for page, text in pages:
        main_part = re.search(r"<main.*?</main>", text, re.S)
        body = main_part.group(0) if main_part else text
        for href in sorted(set(re.findall(r'<a[^>]+href="([^"]+)"', body))):
            href = html.unescape(href)
            if href.startswith(("http", "mailto:", "//")):
                continue
            path, _, section = href.partition("#")
            if not section:
                continue
            target = target_page(page, path)
            if target not in ids:
                broken.append(f"{page} -> {href}  (no such page)")
            elif urllib.parse.unquote(section) not in ids[target]:
                broken.append(f"{page} -> {href}")

    for line in sorted(broken):
        print(line)
    print(f"{len(pages)} pages, {len(broken)} broken section links")
    return 1 if broken else 0


if __name__ == "__main__":
    sys.exit(main())
