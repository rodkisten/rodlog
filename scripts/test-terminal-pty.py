"""Smoke test for the Linux Zsh PTY transport (no real HOME changes)."""
import errno
import os
import pathlib
import pty
import select
import shutil
import subprocess
import tempfile
import time

here = pathlib.Path(__file__).resolve().parent
with tempfile.TemporaryDirectory() as temp:
    root = pathlib.Path(temp)
    bin_dir = root / "bin"
    bin_dir.mkdir()
    stub = bin_dir / "rodlog"
    real_binary = os.environ.get("RODLOG_BIN")
    if real_binary:
        stub.symlink_to(pathlib.Path(real_binary).resolve())
    else:
        stub.write_text("#!/bin/sh\ncase \"$1:$2\" in terminal-filter:--check) exit 0;; terminal-filter:) cat;; esac\n")
        stub.chmod(0o755)
    env = dict(os.environ, HOME=temp, ZDOTDIR=temp, XDG_CONFIG_HOME=str(root / "config"),
               PATH=str(bin_dir) + ":" + os.environ["PATH"], TERM="xterm-256color")
    for key in ("RODLOG_TERMINAL_ACTIVE", "RODLOG_TERMINAL", "RODLOG_MODE",
                "RODLOG_COLOR", "NO_COLOR", "RODLOG_CONFIG", "RODLOG_TERMINAL_PILL", "RODLOG_TERMINAL_MARKER"):
        env.pop(key, None)
    env["RODLOG_ENTER_RECOVERY"] = "0"
    env["SHELL"] = shutil.which("zsh")
    env["RODLOG_EXPECTED_SHELL"] = env["SHELL"]
    # Disable runner-specific global startup (e.g. compinit prompts) for the
    # isolated test session only; user shell configuration is never changed.
    (root / ".zshenv").write_text('unsetopt GLOBAL_RCS\nprint -r -- startup >> "$HOME/zshenv-invocations"\n')
    (root / ".zshrc").write_text("PROMPT='rodlog-test> '\nprint -r -- STARTUP_MARKER\n")
    subprocess.run(["sh", str(here / "install-zsh.sh")], env=env, check=True)
    pid, master = pty.fork()
    if pid == 0:
        os.execvpe("zsh", ["zsh", "-i"], env)

    output = bytearray()
    def read_until(needle, limit=10):
        deadline = time.monotonic() + limit
        while needle not in output and time.monotonic() < deadline:
            if select.select([master], [], [], 0.1)[0]:
                try:
                    chunk = os.read(master, 65536)
                except OSError as e:
                    if e.errno == errno.EIO:
                        break
                    raise
                if not chunk:
                    break
                output.extend(chunk)
        assert needle in output, bytes(output)

    try:
        read_until(b"rodlog-test>")
        os.write(master, b"[[ -t 0 && -t 1 && -t 2 ]] && printf 'PTY_%s\\n' OK; printf '%s' raw | cat > $HOME/redirected; false; printf 'STATUS_%s\\n' $?\n")
        read_until(b"STATUS_1")
        assert b"PTY_OK" in output
        assert (root / "redirected").read_text() == "raw"
        assert output.count(b"STARTUP_MARKER") == 1
        # No intermediary Zsh -c: only outer interactive shell and PTY child.
        assert (root / "zshenv-invocations").read_text().splitlines() == ["startup", "startup"]
        os.write(master, b'[[ "$SHELL" == "$RODLOG_EXPECTED_SHELL" ]] && printf "SHELL_%s\\n" OK\n')
        read_until(b"SHELL_OK")
        if real_binary:
            os.write(master, b"printf 'ERROR %s\\n' terminal_check; printf 'WARNING %s\\n' second; printf 'xyz_%s\\n' untouched\n")
            read_until(b"xyz_untouched")
            assert b"\x1b[" in output and b"ERROR\x1b[0m terminal_check" in output, bytes(output)
            pill = "⟮ rodlog ⟯".encode()
            assert output.count(pill) == 1, bytes(output)
            assert b";rodlog;" not in output, bytes(output)
            os.write(master, b"printf 'xyz_%s\\n' rawonly\n")
            read_until(b"xyz_rawonly")
            assert output.count(pill) == 1, bytes(output)
            os.write(master, b"printf 'ERROR %s\\n' next_check\n")
            read_until(b"next_check\r\n")
            assert output.count(pill) == 2, bytes(output)
        os.write(master, b"sleep 10\n")
        time.sleep(0.1)
        os.write(master, b"\x03")
        time.sleep(0.1)
        os.write(master, b"printf 'INTERRUPT_%s\\n' $?\n")
        read_until(b"INTERRUPT_130")
        os.write(master, b"exit 7\n")
        deadline = time.monotonic() + 5
        while time.monotonic() < deadline:
            ended, status = os.waitpid(pid, os.WNOHANG)
            if ended:
                assert os.waitstatus_to_exitcode(status) == 7, status
                pid = 0
                break
            time.sleep(0.05)
        assert pid == 0, "terminal exited too slowly"
    finally:
        os.close(master)
        if pid:
            os.kill(pid, 9)
            os.waitpid(pid, 0)
print("PTY transport smoke test passed")
