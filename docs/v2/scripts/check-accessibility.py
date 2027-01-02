#!/usr/bin/env python3
"""Check each page of the built site for accessibility faults a reader hits.

The checks are the ones a build can decide from the HTML alone (WCAG 2.2
level A unless noted):

- the page names its language: <html lang> (3.1.1)
- the page has a title (2.4.2)
- each image has alt text, empty for a decorative one (1.1.1)
- each inline SVG is hidden (aria-hidden="true"), named (aria-label,
  aria-labelledby or <title>), or has text of its own, as a D2 diagram's
  labels are (1.1.1)
- each link has text, alt text or an aria-label (2.4.4)
- each table header cell has text: a screen reader says it with each cell of
  the column (1.3.1)
- no id is used twice on a page (4.1.1 in WCAG 2.1; ids and labels
  still point at the first one only)
- a content page has one h1, and its headings go down one level at a time
  (1.3.1, 2.4.6)

A redirect stub (the meta-refresh pages for old addresses) has no content,
so only the first two checks apply to it. 404.html is drawn by the theme's
script, so the heading check skips it.

Run this from docs/v2 after `npm run build`:

    python3 scripts/check-accessibility.py

It prints each fault and exits 1 when it finds one. Pass a directory to
check another build.
"""
import collections
import os
import sys
from html.parser import HTMLParser

DIST = ".vitepress/dist"
VOID = {
    "area", "base", "br", "col", "embed", "hr", "img", "input", "link",
    "meta", "source", "track", "wbr",
}
HEADINGS = {"h1": 1, "h2": 2, "h3": 3, "h4": 4, "h5": 5, "h6": 6}


class Page(HTMLParser):
    """Collects what the checks need from one page."""

    def __init__(self):
        super().__init__(convert_charrefs=True)
        self.faults = []
        self.lang = None
        self.title = ""
        self.redirect = False
        self.ids = collections.Counter()
        self.headings = []
        self._in_title = False
        self._links = []  # open <a> elements: [href, text]
        self._th = None  # text of the open <th>
        self._svg_depth = 0
        self._svg = None  # [attrs, named, has_text] of the outermost <svg>

    def handle_starttag(self, tag, attrs):
        a = {k: (v or "") for k, v in attrs}
        if tag == "html":
            self.lang = a.get("lang")
        elif tag == "meta" and a.get("http-equiv", "").lower() == "refresh":
            self.redirect = True
        if self._svg_depth:
            self._svg_depth += 1
            if tag == "title":
                self._svg[1] = True
            if tag == "text":
                self._svg[2] = True
            return
        if tag == "svg":
            self._svg_depth = 1
            named = bool(a.get("aria-label") or a.get("aria-labelledby"))
            self._svg = [a, named, False]
            for link in self._links:
                link[1] += a.get("aria-label", "")
            return
        if tag == "title":
            self._in_title = True
        if "id" in a:
            self.ids[a["id"]] += 1
        if tag == "th":
            self._th = a.get("aria-label", "")
        if tag in HEADINGS:
            self.headings.append(HEADINGS[tag])
        if tag == "img":
            if "alt" not in a:
                self.faults.append(f"image without alt: {a.get('src', '')[:80]}")
            for link in self._links:
                link[1] += a.get("alt", "")
        if tag == "a" and "href" in a:
            self._links.append([a["href"], a.get("aria-label", "")])

    def handle_startendtag(self, tag, attrs):
        self.handle_starttag(tag, attrs)
        if tag not in VOID:
            self.handle_endtag(tag)

    def handle_endtag(self, tag):
        if self._svg_depth:
            self._svg_depth -= 1
            if self._svg_depth == 0:
                a, named, has_text = self._svg
                if a.get("aria-hidden") != "true" and not named and not has_text:
                    self.faults.append(
                        f"svg with no name or text: class={a.get('class', '')!r}")
            return
        if tag == "title":
            self._in_title = False
        if tag == "th" and self._th is not None:
            if not self._th.strip():
                self.faults.append("table header cell without text")
            self._th = None
        if tag == "a" and self._links:
            href, text = self._links.pop()
            if not text.strip():
                self.faults.append(f"link without text: {href[:80]}")

    def handle_data(self, data):
        if self._in_title:
            self.title += data
        if self._th is not None:
            self._th += data
        for link in self._links:
            link[1] += data


def check(path, rel):
    page = Page()
    with open(path, encoding="utf8") as f:
        page.feed(f.read())
    faults = []
    if not page.lang:
        faults.append("no lang on <html>")
    if not page.title.strip():
        faults.append("no <title>")
    if page.redirect:
        return faults
    faults += page.faults
    faults += [f"id used {n} times: {i}" for i, n in page.ids.items() if n > 1]
    if rel != "404.html":
        h1 = page.headings.count(1)
        if h1 != 1:
            faults.append(f"{h1} h1 headings, want 1")
        prev = 0
        for level in page.headings:
            if prev and level > prev + 1:
                faults.append(f"heading jumps from h{prev} to h{level}")
            prev = level
    return faults


def main():
    dist = sys.argv[1] if len(sys.argv) > 1 else DIST
    if not os.path.isdir(dist):
        sys.exit(f"{dist} not found: run npm run build in docs/v2 first")
    pages = found = 0
    for root, _, files in os.walk(dist):
        for name in sorted(files):
            if not name.endswith(".html"):
                continue
            full = os.path.join(root, name)
            rel = os.path.relpath(full, dist)
            pages += 1
            for fault in check(full, rel):
                found += 1
                print(f"{rel}: {fault}")
    print(f"{pages} pages, {found} accessibility faults")
    sys.exit(1 if found else 0)


if __name__ == "__main__":
    main()
