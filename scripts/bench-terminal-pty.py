"""Compare interactive command-to-prompt latency with and without Rodlog."""
import os
import pathlib
import pty
import select
import shutil
import statistics
import subprocess
import tempfile
import time

here = pathlib.Path(__file__).resolve().parent
binary = pathlib.Path(os.environ["RODLOG_BIN"]).resolve()

with tempfile.TemporaryDirectory() as temp:
    root = pathlib.Path(temp)
    (root / ".zshenv").write_text("unsetopt GLOBAL_RCS\n")
    (root / ".zshrc").write_text("PROMPT='bench> '\n")
    env = dict(os.environ, HOME=temp, ZDOTDIR=temp,
               XDG_CONFIG_HOME=str(root / "config"), TERM="xterm-256color")
    for key in list(env):
        if key.startswith("RODLOG_") or key == "NO_COLOR":
            env.pop(key)
    env.update(RODLOG_TERMINAL_BINARY=str(binary), RODLOG_ENTER_RECOVERY="0")
    subprocess.run(["sh", str(here / "install-zsh.sh")], env=env, check=True)

    def measure(enabled):
        child_env = dict(env, RODLOG_TERMINAL=str(int(enabled)))
        pid, fd = pty.fork()
        if pid == 0:
            os.execvpe(shutil.which("zsh"), ["zsh", "-i"], child_env)
        buffer = bytearray()

        def until(needle):
            deadline = time.monotonic() + 10
            while needle not in buffer and time.monotonic() < deadline:
                if select.select([fd], [], [], 0.1)[0]:
                    buffer.extend(os.read(fd, 65536))
            assert needle in buffer, bytes(buffer)
            end = buffer.index(needle) + len(needle)
            del buffer[:end]

        try:
            until(b"bench> ")
            samples = []
            for i in range(35):
                before = time.perf_counter_ns()
                os.write(fd, ("(printf 'ERROR %s\\n' bench_case_" + str(i) + ")\n").encode())
                until(("bench_case_" + str(i) + "\r\n").encode())
                until(b"bench> ")
                if i >= 5:
                    samples.append((time.perf_counter_ns() - before) / 1e6)
            os.write(fd, b"exit\n")
            _, status = os.waitpid(pid, 0)
            pid = 0
            assert os.waitstatus_to_exitcode(status) == 0
            return samples
        finally:
            os.close(fd)
            if pid:
                os.kill(pid, 9)
                os.waitpid(pid, 0)

    for enabled in (False, True):
        samples = measure(enabled)
        p95 = sorted(samples)[int(0.95 * (len(samples) - 1))]
        print(f"PTY {'on' if enabled else 'off'}: n={len(samples)} "
              f"p50={statistics.median(samples):.3f}ms p95={p95:.3f}ms")
