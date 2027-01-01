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

"""An editor for `kdeps lsp`: lsp_steps.py KDEPS FILE TEXT.

It opens FILE, puts the cursor on the name in the first TEXT, such as
get('llm'), and prints what the server answers about the step, one line for
each request.
"""

import json
import pathlib
import subprocess
import sys

kdeps, name, wanted = sys.argv[1:4]
path = pathlib.Path(name).resolve()
text = path.read_text(encoding="utf-8")
before = text[: text.index(wanted)] + wanted[: wanted.index("'") + 2]
place = {"line": before.count("\n"), "character": len(before.split("\n")[-1])}
document = {"uri": path.as_uri()}
server = subprocess.Popen([kdeps, "lsp"], stdin=subprocess.PIPE, stdout=subprocess.PIPE)


def send(message):
    body = json.dumps({"jsonrpc": "2.0", **message}).encode()
    server.stdin.write(b"Content-Length: %d\r\n\r\n" % len(body) + body)
    server.stdin.flush()


def ask(ident, method, params):
    """The result of a request. Messages of another kind are left out."""
    send({"id": ident, "method": method, "params": params})
    while True:
        length = int(server.stdout.readline().split(b":")[1])
        server.stdout.readline()
        message = json.loads(server.stdout.read(length))
        if message.get("id") == ident:
            return message.get("result")


def file_of(location):
    return location["uri"].rsplit("/", 1)[-1]


ask(1, "initialize", {"capabilities": {}})
send({"method": "textDocument/didOpen", "params": {"textDocument": {**document, "text": text}}})
at = {"textDocument": document, "position": place}
found = ask(2, "textDocument/definition", at)
print("definition: %s:%d" % (file_of(found), found["range"]["start"]["line"] + 1))
print("references: " + " ".join(sorted({file_of(l) for l in ask(3, "textDocument/references", at)})))
print("hover: " + ask(4, "textDocument/hover", at)["contents"]["value"].split("\n")[0])
print("completion: " + " ".join(sorted(i["label"] for i in ask(5, "textDocument/completion", at))))
ask(6, "shutdown", {})
send({"method": "exit"})
server.wait(30)
