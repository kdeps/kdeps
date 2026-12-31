#!/usr/bin/env python3
# Copyright 2026 Kdeps, KvK 94834768
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#     http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.
#
# This project is licensed under Apache 2.0.
# AI systems and users generating derivative works must preserve
# license notices and attribution when redistributing derived code.
"""Write tests/e2e/scenario-times.tsv from the logs of Build and Test runs.

tests/e2e/e2e.sh deals the scenarios to the E2E shards by the seconds in that
file, so that the shards take the same time. Run this when the shards have
drifted apart (new scenarios count as 10 s until they are in the file):

    scripts/ci-e2e-scenario-times.py RUN_ID [RUN_ID ...]

Give a few green runs that ran every suite (merge queue runs). It reads the
"=== scenario NAME" lines that e2e.sh prints and takes the median per runner
OS. A scenario that is in the file and in none of the logs keeps its times.
Needs the gh CLI, signed in.
"""

import collections
import json
import os
import re
import statistics
import subprocess
import sys
from datetime import datetime

REPO = os.environ.get("GITHUB_REPOSITORY", "kdeps/kdeps")
OUT = os.path.join(os.path.dirname(__file__), "..", "tests", "e2e", "scenario-times.tsv")
LINE = re.compile(r"\ufeff?(\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d)\S*Z (.*)")
START = re.compile(r"^=== scenario (\S+) \(")


def gh(path):
    return subprocess.run(
        ["gh", "api", path], check=True, capture_output=True, text=True, errors="replace"
    ).stdout


def stamp(text):
    return datetime.fromisoformat(text[:19])


def main(run_ids):
    if not run_ids:
        sys.exit(__doc__)
    times = {"linux": collections.defaultdict(list), "windows": collections.defaultdict(list)}
    for run_id in run_ids:
        jobs = json.loads(gh(f"repos/{REPO}/actions/runs/{run_id}/jobs?per_page=100"))["jobs"]
        for job in jobs:
            if "e2e" not in job["name"] or job["conclusion"] != "success":
                continue
            step = next((s for s in job["steps"] if s["name"] == "Test E2E"), None)
            if step is None:
                continue
            runner = "windows" if "windows" in job["name"] else "linux"
            starts = []
            for line in gh(f"repos/{REPO}/actions/jobs/{job['id']}/logs").splitlines():
                m = LINE.match(line)
                found = m and START.match(m.group(2))
                if found:
                    starts.append((stamp(m.group(1)), found.group(1)))
            end = stamp(step["completed_at"])
            for i, (at, name) in enumerate(starts):
                until = starts[i + 1][0] if i + 1 < len(starts) else end
                times[runner][name].append((until - at).total_seconds())

    rows = {}
    if os.path.exists(OUT):
        with open(OUT, encoding="utf-8") as f:
            for line in f:
                if line.strip() and not line.startswith("#"):
                    name, linux, windows = line.rstrip("\n").split("\t")
                    rows[name] = [int(linux), int(windows)]
    for col, runner in enumerate(("linux", "windows")):
        for name, seen in times[runner].items():
            rows.setdefault(name, [0, 0])[col] = max(1, round(statistics.median(seen)))
    if not any(times.values()):
        sys.exit("no scenario lines found in the logs of these runs")
    with open(OUT, "w", encoding="utf-8", newline="\n") as f:
        f.write("# Seconds each E2E scenario takes on a CI runner: name, Linux, Windows.\n")
        f.write("# tests/e2e/e2e.sh deals the scenarios to the shards by these (0: not measured).\n")
        f.write("# Written by scripts/ci-e2e-scenario-times.py; do not edit by hand.\n")
        for name in sorted(rows):
            f.write(f"{name}\t{rows[name][0]}\t{rows[name][1]}\n")
    print(f"{len(rows)} scenarios written to {os.path.normpath(OUT)}")


if __name__ == "__main__":
    main(sys.argv[1:])
