"""An IMAP server with one mailbox: mock_mail.py PORT DIR.

The inbox is DIR/inbox/N.eml, where N is the id of the email. An APPEND writes
DIR/drafts/N.eml, and each command goes to DIR/imap.log. With DIR/token, a
sign-in needs the token in it (XOAUTH2), and the server takes no password. A
POST to the same port gives that token, as the sign-in server of Microsoft does.
"""
import base64, json, os, re, select, socketserver, sys, time

DIR = sys.argv[2]


def box(name):
    path = os.path.join(DIR, name)
    os.makedirs(path, exist_ok=True)
    return {int(f[:-4]): os.path.join(path, f) for f in os.listdir(path) if f.endswith(".eml")}


class Session(socketserver.StreamRequestHandler):
    def say(self, text):
        self.wfile.write(text.encode() + b"\r\n")

    def token(self):
        try:
            with open(os.path.join(DIR, "token")) as f:
                return f.read().strip()
        except FileNotFoundError:
            return ""

    def give_token(self):
        size = 0
        while line := self.rfile.readline().strip().lower():
            if line.startswith(b"content-length:"):
                size = int(line.split(b":")[1])
        good = b"refresh_token=refresh-1" in self.rfile.read(size)
        body = json.dumps({"access_token": self.token(), "token_type": "Bearer", "expires_in": 3600} if good
                          else {"error": "invalid_grant", "error_description": "AADSTS700082: expired"}).encode()
        self.wfile.write(b"HTTP/1.1 %s\r\nContent-Type: application/json\r\nContent-Length: %d\r\n"
                         b"Connection: close\r\n\r\n%s" % (b"200 OK" if good else b"400 Bad Request", len(body), body))

    def handle(self):
        # An HTTP client speaks first, and a mail program waits for the greeting.
        if select.select([self.connection], [], [], 0.3)[0]:
            self.rfile.readline()
            return self.give_token()
        self.say("* OK ready")
        while line := self.rfile.readline().decode().strip():
            tag, _, cmd = line.partition(" ")
            with open(os.path.join(DIR, "imap.log"), "a") as log:
                log.write(cmd + "\n")
            if cmd == "AUTHENTICATE XOAUTH2":
                self.say("+ ")
                answer = base64.b64decode(self.rfile.readline()).decode()
                if answer != "user=me@outlook.com\x01auth=Bearer %s\x01\x01" % self.token():
                    self.say(tag + " NO AUTHENTICATE failed.")
                    continue
            elif cmd.startswith("LOGIN") and self.token():
                self.say(tag + " NO LOGIN failed.")
                continue
            elif cmd == "CAPABILITY":
                self.say("* CAPABILITY IMAP4rev1 MOVE")
            elif cmd.startswith("LIST"):
                self.say('* LIST (\\Drafts) "/" "Drafts"')
            elif cmd.startswith(("SELECT", "EXAMINE")):
                self.say("* OK [UIDVALIDITY 7] ok")
            elif cmd.startswith("UID SEARCH"):
                self.say("* SEARCH " + " ".join(map(str, sorted(box("inbox")))))
            elif "(UID INTERNALDATE)" in cmd:
                for uid, path in box("inbox").items():
                    self.say('* %d FETCH (UID %d INTERNALDATE "%s")' % (uid, uid, self.came(path)))
            elif cmd.startswith("UID FETCH"):
                uid = int(cmd.split()[2])
                path = box("inbox")[uid]
                with open(path, "rb") as f:
                    data = f.read().replace(b"\r\n", b"\n").replace(b"\n", b"\r\n")
                self.say('* %d FETCH (UID %d FLAGS () INTERNALDATE "%s" BODY[] {%d}' % (
                    uid, uid, self.came(path), len(data)))
                self.wfile.write(data + b")\r\n")
            elif cmd.startswith("APPEND"):
                self.say("+ go")
                data = self.rfile.read(int(re.search(r"\{(\d+)\}$", cmd)[1]))
                self.rfile.readline()
                with open(os.path.join(DIR, "drafts", "%d.eml" % (len(box("drafts")) + 1)), "wb") as f:
                    f.write(data)
            elif cmd == "LOGOUT":
                self.say("* BYE")
            self.say(tag + " OK done")

    @staticmethod
    def came(path):
        return time.strftime("%d-%b-%Y %H:%M:%S +0000", time.gmtime(os.path.getmtime(path)))


class Server(socketserver.ThreadingTCPServer):
    allow_reuse_address = True
    daemon_threads = True


Server(("127.0.0.1", int(sys.argv[1])), Session).serve_forever()
