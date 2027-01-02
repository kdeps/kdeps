"""A real terminal (pty, or ConPTY on Windows) with a shell in it, for scripts that type what a page says."""
import os, re, shutil, sys, threading, time
WIN = sys.platform == "win32"
if WIN:
    from winpty import PtyProcess
    import ctypes, winreg
    # The runner starts a step with Ctrl+C ignored, and each child inherits that. A terminal window does not.
    ctypes.windll.kernel32.SetConsoleCtrlHandler(None, False)
else:
    from ptyprocess import PtyProcessUnicode as PtyProcess
ANSI = re.compile(r"\x1b\][^\x07\x1b]*(?:\x07|\x1b\\)|\x1b\[[0-9;?<>=!]*[ -/]*[@-~]|\x1b[()][A-Z0-9]|\x1b[=>78cM]")
MARK = re.compile(r"<<(\w+)\|(\d+)>>")
INIT = {
    "zsh": "precmd(){ R=$?; N=$((N+1)); }; setopt PROMPT_SUBST; PROMPT='<<$R|$N>> '",
    "bash": "PROMPT_COMMAND='R=$?; N=$((N+1))'; PS1='<<$R|$N>> '",
    "ps": "function prompt { $o=$?; $global:N++; \"<<$o|$($global:N)>> \" }",
}

def user_env():
    """The environment that a new terminal window gets."""
    env = {k: v for k, v in os.environ.items() if k not in ("CI", "GITHUB_ACTIONS") and not k.startswith(("GITHUB_", "RUNNER_", "ACTIONS_"))}
    env["TERM"] = "xterm-256color"
    if sys.platform == "darwin": env["SHELL"] = "/bin/zsh"  # the shell of a Mac user; the runner sets bash
    if WIN:
        # The step runs in Git Bash. kdeps reads these to know the shell, and a PowerShell window has none.
        for k in ("MSYSTEM", "SHELL"): env.pop(k, None)
        parts = []
        for root, key in ((winreg.HKEY_LOCAL_MACHINE, r"SYSTEM\CurrentControlSet\Control\Session Manager\Environment"), (winreg.HKEY_CURRENT_USER, "Environment")):
            with winreg.OpenKey(root, key) as k:
                try: parts.append(winreg.ExpandEnvironmentStrings(winreg.QueryValueEx(k, "Path")[0]))
                except FileNotFoundError: pass
        for k in list(env):
            if k.upper() in ("PATH", "PSMODULEPATH"): del env[k]
        env["Path"] = ";".join(parts)
    return env

def say(m): print(f"\n===== {m} =====", flush=True)

class Term:
    def __init__(self, shell, name, cwd):
        self.kind, argv = {"zsh": ("zsh", ["zsh", "-l", "-i"]), "bash": ("bash", ["bash", "-l", "-i"]),
            "linux": ("bash", ["bash", "-i"]),
            "gitbash": ("bash", [r"C:\Program Files\Git\bin\bash.exe", "-l", "-i"]),
            "pwsh": ("ps", ["pwsh.exe", "-NoLogo"]), "powershell": ("ps", ["powershell.exe", "-NoLogo"])}[shell]
        self.name, self.buf, self.pos, self.n, self.asked = name, "", 0, 0, 0
        argv[0] = shutil.which(argv[0]) or argv[0]
        self.p = PtyProcess.spawn(argv, cwd=cwd, env=user_env(), dimensions=(50, 180))
        threading.Thread(target=self._read, daemon=True).start()
        time.sleep(4 if WIN else 2)
        self.p.write(INIT[self.kind] + "\r")
        self.wait_prompt(60)

    def _read(self):
        while True:
            try: s = self.p.read(4096)
            except Exception: return
            # A program asks the terminal where the cursor is, or its colors: answer as a terminal does.
            if "\x1b[6n" in s: self.p.write("\x1b[1;1R")
            self.buf += s

    def clean(self, s):
        s = re.sub(r"\x1b\[\d+;\d+H", "\n", s)
        s = re.sub(r"\x1b\[(\d*)C", lambda m: " " * int(m[1] or 1), s)
        s = ANSI.sub("", s).replace("\r\n", "\n")
        out = []
        for line in s.split("\n"):
            parts = [x for x in line.split("\r") if x.strip()]
            if len(parts) > 4: parts = parts[:2] + ["..."] + parts[-2:]  # a progress line
            out += parts
        return "\n".join(x.rstrip() for x in out if x.strip())

    def text(self): return self.clean(self.buf[self.pos:])

    def answer(self):
        """Presses Enter at a question, as a newcomer does, and says that there was one."""
        if re.search(r"(\[y/N\]|\[Y/n\]|Enter number \[\d+\]):?$", self.text()[-400:].rstrip()) and len(self.buf) > self.asked + 20:
            time.sleep(.5); print(f"[{self.name}] QUESTION, answered with Enter", flush=True)
            self.asked = len(self.buf); self.p.write("\r")
        elif re.search(r"(trust change|upgrade|installation)\? \[y/n\]$", self.text()[-400:].rstrip()) and len(self.buf) > self.asked + 20:
            print(f"[{self.name}] QUESTION of Homebrew, answered with y", flush=True)
            self.asked = len(self.buf); self.p.write("y\r")

    def wait_prompt(self, timeout):
        t = time.time()
        while time.time() - t < timeout:
            self.answer()
            for m in MARK.finditer(ANSI.sub("", self.buf[self.pos:])):
                if int(m[2]) > self.n:
                    time.sleep(.3); self.n = int(m[2]); self.ok = m[1]; return True
            time.sleep(.1)
        return False

    def type(self, text):
        self.pos = len(self.buf)
        for line in text.rstrip("\n").split("\n"):
            self.p.write(line + "\r"); time.sleep(.3)

    def run(self, text, timeout=180, show=True):
        """Types a command (or a block of a page) and waits for the prompt of its last line."""
        lines, out = [], ""
        for line in text.rstrip("\n").split("\n"):
            lines.append(line)
            if line.endswith(("\\", "`")): continue
            t = time.time(); self.type("\n".join(lines)); lines = []
            done = self.wait_prompt(timeout)
            got = self.text(); out += got + "\n"
            if show: print(f"[{self.name}] {got}\n   -> {'exit ' + str(self.ok) if done else 'NO PROMPT, still running'} after {time.time()-t:.1f} s", flush=True)
            if not done: break
        return out

    def wait_for(self, pattern, timeout):
        t = time.time()
        while time.time() - t < timeout:
            self.answer()
            if re.search(pattern, self.text()): time.sleep(1); return time.time() - t
            time.sleep(.3)
        return None

    def ctrl_c(self, timeout=20):
        t = time.time(); self.pos = len(self.buf); self.p.write("\x03")
        done = self.wait_prompt(timeout)
        print(f"[{self.name}] Ctrl+C: {self.text()}\n   -> {'prompt back' if done else 'NO PROMPT'} after {time.time()-t:.1f} s", flush=True)
        return done
