"""Exercise real ZLE Enter and bracketed paste in an isolated PTY."""
import errno
import os
import pathlib
import pty
import select
import signal
import tempfile
import time

hook = pathlib.Path(__file__).resolve().with_name("rodlog-zle.zsh")
with tempfile.TemporaryDirectory() as home:
    root = pathlib.Path(home)
    bin_dir = root / "bin"
    bin_dir.mkdir()
    for name in ("rodlog", "rodtui"):
        stub = bin_dir / name
        stub.write_text("#!/bin/sh\nprintf '%s\\n' invoked >> \"$HOME/recovery.log\"\nexit 17\n")
        stub.chmod(0o755)
    env = dict(os.environ, HOME=home, ZDOTDIR=home, TERM="xterm-256color",
               PATH=str(bin_dir) + ":" + os.environ["PATH"], RODLOG_TEST_HOOK=str(hook))
    pid, fd = pty.fork()
    if pid == 0:
        os.execvpe("zsh", ["zsh", "-fi"], env)

    data = bytearray()

    def until(marker):
        deadline = time.monotonic() + 10
        while time.monotonic() < deadline:
            if marker in data:
                del data[:data.index(marker) + len(marker)]
                return
            if select.select([fd], [], [], 0.1)[0]:
                try:
                    data.extend(os.read(fd, 65536))
                except OSError as exc:
                    if exc.errno == errno.EIO:
                        break
                    raise
        raise AssertionError((marker, bytes(data)))

    def send(command):
        os.write(fd, command)

    try:
        send(b'PROMPT="ZLE_TEST> "; RPROMPT=; bindkey -e; source "$RODLOG_TEST_HOOK"; rodlog-enable-enter-recovery; rodlog-enable-enter-recovery; printf "READY_%s\\n" OK\r')
        until(b"READY_OK\r\n")
        # Wait for ZLE bracketed paste mode, not an echoed prompt assignment.
        until(b"\x1b[?2004h")
        send(b"printf 'ENTER_%s\\n' OK\r")
        until(b"ENTER_OK\r\n")
        until(b"\x1b[?2004h")
        send(b"\x1b[200~printf 'PASTE_%s\\n' OK | cat\n(printf 'SUB_%s\\n' OK)\x1b[201~\r")
        until(b"SUB_OK\r\n")
        until(b"\x1b[?2004h")
        send(b"\x1b[200~cat <<EOF\nHEREDOC_OK\nEOF\x1b[201~\r")
        until(b"HEREDOC_OK\r\n")
        until(b"\x1b[?2004h")
        send(b"printf 'AFTER_%s\\n' OK\r")
        until(b"AFTER_OK\r\n")
        assert not (root / "recovery.log").exists()
        until(b"\x1b[?2004h")
        send(b"rehash\r")
        until(b"\x1b[?2004h")
        send(b"rodlog_nonexistent_test_command\r")
        until(b"command preserved.")
        assert (root / "recovery.log").read_text().splitlines() == ["invoked"]
        send(b"\x15printf 'CANCEL_%s\\n' OK\r")
        until(b"CANCEL_OK\r\n")
        print("ZLE PTY checks passed")
    finally:
        os.close(fd)
        try:
            os.kill(pid, signal.SIGKILL)
        except ProcessLookupError:
            pass
        os.waitpid(pid, 0)
