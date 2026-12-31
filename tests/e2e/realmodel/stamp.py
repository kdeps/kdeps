#!/usr/bin/env python3
"""Put the seconds since the start before each line of a terminal log.

A progress line is written many times with new numbers: one of them is kept
for each 10 seconds.
"""
import re
import sys
import time

start = time.time()
last_bar = -100.0
buf = b""
last_shape = ""
digits = re.compile(r"[0-9.#\-]+")
ansi = re.compile(r"\x1b\[[0-9;?]*[A-Za-z]")
while True:
    chunk = sys.stdin.buffer.read1(4096)
    if not chunk:
        break
    buf += chunk
    parts = re.split(rb"[\r\n]+", buf)
    buf = parts.pop()
    for raw in parts:
        line = ansi.sub("", raw.decode("utf-8", "replace")).rstrip()
        if not line:
            continue
        now = time.time() - start
        shape = digits.sub("0", line)
        if shape == last_shape and now - last_bar < 10:
            continue  # a progress line: the same words with new numbers
        if shape != last_shape or now - last_bar >= 10:
            last_shape, last_bar = shape, now
        print("%6.1fs  %s" % (now, line), flush=True)
