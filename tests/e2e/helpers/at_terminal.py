"""Run a command at a pseudo-terminal and type into it, as a person does.

usage: at_terminal.py SECONDS COMMAND [ARG...] < script

Each line of the script is `WAIT<tab>TYPE`: wait until WAIT is in the new
output, then type TYPE (\\r is Enter, \\x03 is Ctrl+C, \\x1b starts a key
sequence). An empty WAIT types at once. The output goes to stdout, and the
command's exit code is this script's. 124: the time was over.
"""

import fcntl
import os
import pty
import select
import struct
import sys
import termios
import time


def main():
    limit, command = time.time() + float(sys.argv[1]), sys.argv[2:]
    script = [line.rstrip("\n").split("\t", 1) for line in sys.stdin if line.strip()]
    pid, fd = pty.fork()
    if pid == 0:
        os.environ["TERM"] = "xterm"
        os.execvp(command[0], command)
    fcntl.ioctl(fd, termios.TIOCSWINSZ, struct.pack("HHHH", 40, 200, 0, 0))
    seen = b""
    while time.time() < limit:
        while script:
            wait, text = script[0]
            at = seen.find(wait.encode())
            if at < 0:
                break
            seen = seen[at + len(wait.encode()):]
            script.pop(0)
            time.sleep(0.3)  # the prompt prints before it reads
            os.write(fd, text.encode().decode("unicode_escape").encode())
        ready, _, _ = select.select([fd], [], [], 0.1)
        if not ready:
            continue
        try:
            data = os.read(fd, 65536)
        except OSError:  # Linux: the command closed the terminal
            data = b""
        if not data:
            _, status = os.waitpid(pid, 0)
            return os.waitstatus_to_exitcode(status) % 256
        seen += data
        sys.stdout.buffer.write(data)
        sys.stdout.buffer.flush()
    os.kill(pid, 9)
    os.waitpid(pid, 0)
    if script:
        print("\nat_terminal.py: never saw %r" % script[0][0])
    return 124


sys.exit(main())
