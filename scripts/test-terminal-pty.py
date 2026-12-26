"""Smoke test for the Linux Zsh PTY transport (no real HOME changes)."""
import errno
import os
import re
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
        stub.write_text("#!/bin/sh\ncase \"$1:$2\" in terminal-filter:--check-pty-v2) exit 0;; terminal-filter:) cat;; esac\n")
        stub.chmod(0o755)
    # A stale preferred binary must not mask the current binary on PATH.
    legacy = root / ".local/bin/rodlog"
    legacy.parent.mkdir(parents=True)
    legacy.write_text("#!/bin/sh\nexit 2\n")
    legacy.chmod(0o755)
    env = dict(os.environ, HOME=temp, ZDOTDIR=temp, XDG_CONFIG_HOME=str(root / "config"),
               PATH=str(bin_dir) + ":" + os.environ["PATH"], TERM="xterm-256color")
    for key in ("RODLOG_TERMINAL_ACTIVE", "RODLOG_TERMINAL_OWNER", "RODLOG_TERMINAL_BINARY", "RODLOG_TERMINAL", "RODLOG_MODE",
                "RODLOG_COLOR", "NO_COLOR", "RODLOG_CONFIG", "RODLOG_TERMINAL_PILL", "RODLOG_TERMINAL_MARKER"):
        env.pop(key, None)
    # Make the Git rendering contract independent of the checkout.
    links = os.environ.get("RODLOG_TEST_LINKS", "0")
    assert links in ("0", "1"), links
    for key in list(env):
        if key.startswith("GIT_"):
            env.pop(key)
    for key in (
        "RODLOG_MACHINE_OUTPUT",
        "RODLOG_CONTROL_ENABLED",
        "RODLOG_CONTROL_FD",
        "RODLOG_GIT_REMOTE",
        "RODLOG_RECALL_SOCKET",
        "BASH_ENV",
        "ENV",
    ):
        env.pop(key, None)
    env["RODLOG_LINKS"] = links
    if links == "1":
        env["RODLOG_GIT_REMOTE"] = (
            "https://github.com/fixture/rodlog.git"
        )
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
        os.chdir(root)
        os.execvpe("zsh", ["zsh", "-i"], env)

    output = bytearray()
    def read_until(needle, limit=10, start=0):
        deadline = time.monotonic() + limit
        while needle not in output[start:] and time.monotonic() < deadline:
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
        assert needle in output[start:], bytes(output)


    # Do not inject the next command while the previous
    # command still owns the terminal execution window.
    prompt_ready = b"\x1b[?2004h"
    command_start = 0

    def send_command(data):
        global command_start
        read_until(prompt_ready, start=command_start)
        command_start = len(output)
        os.write(master, data)

    try:
        read_until(b"rodlog-test>")
        send_command(b"[[ -t 0 && -t 1 && -t 2 ]] && printf 'PTY_%s\\n' OK; printf '%s' raw | cat > $HOME/redirected; false; printf 'STATUS_%s\\n' $?\n")
        read_until(b"STATUS_1")
        assert b"PTY_OK" in output
        assert (root / "redirected").read_text() == "raw"
        assert output.count(b"STARTUP_MARKER") == 1
        # No intermediary Zsh -c: only outer interactive shell and PTY child.
        assert (root / "zshenv-invocations").read_text().splitlines() == ["startup", "startup"]
        send_command(b'[[ "$SHELL" == "$RODLOG_EXPECTED_SHELL" ]] && printf "SHELL_%s\\n" OK\n')
        read_until(b"SHELL_OK")
        if real_binary:
            send_command(b'[[ "$RODLOG_TERMINAL_OWNER" == $$ ]] && printf "OWNER_%s\\n" OK\n')
            read_until(b"OWNER_OK\r\n")
            send_command(b"printf 'ERROR %s\\n' terminal_check; printf 'WARNING %s\\n' second; printf 'xyz_%s\\n' untouched\n")
            read_until(b"xyz_untouched\r\n")
            read_until(b"rodlog-test>", start=output.index(b"xyz_untouched\r\n"))
            assert b"\x1b[" in output and b"ERROR\x1b[0m terminal_check" in output, bytes(output)
            pill = "⟮ rodlog ⟯".encode()
            assert output.count(pill) == 1, bytes(output)
            assert output.index(pill) > output.index(b"xyz_untouched\r\n"), bytes(output)
            assert b";rodlog;" not in output, bytes(output)
            start = len(output)
            send_command(b"(printf 'On branch %s\\n' mixed_branch; (printf 'ok\\t%s\\t(cached)\\n' example/pkg); printf 'ERROR %s\\n' mixed_error)\n")
            read_until(b"mixed_error\r\n", start=start)
            read_until(b"rodlog-test>", start=output.index(b"mixed_error\r\n", start))
            segment = bytes(output[start:])
            branch_lines = [
                line
                for line in segment.split(b"\r\n")
                if re.sub(
                    rb"\x1b\[[0-?]*[ -/]*[@-~]",
                    b"",
                    line,
                ).startswith(b"On branch ")
            ]
            assert len(branch_lines) == 1, segment
            branch_line = branch_lines[0]

            if links == "1":
                opening = (
                    b"\x1b]8;;"
                    b"https://github.com/fixture/rodlog/tree/mixed_branch"
                    b"\x1b\\"
                )
                closing = b"\x1b]8;;\x1b\\"

                assert opening in branch_line, branch_line
                assert (
                    opening
                    + b"mixed_branch"
                    + closing
                    + b"\x1b[0m"
                ) in branch_line, branch_line

                assert b"\x1b[" in branch_line, branch_line
            else:
                assert (
                    b"On branch mixed_branch\x1b[0m"
                    in branch_line
                ), branch_line
                assert b"\x1b]8;;" not in branch_line, branch_line

            assert b"ok\texample/pkg\t(cached)\x1b[0m" in segment, segment
            assert segment.count(pill) == 1, segment
            assert segment.index(pill) > segment.index(b"mixed_error\r\n"), segment

            send_command(b"printf 'xyz_%s\\n' rawonly\n")
            read_until(b"xyz_rawonly\r\n")
            read_until(b"rodlog-test>", start=output.index(b"xyz_rawonly\r\n"))
            assert output.count(pill) == 2, bytes(output)
            send_command(b"printf 'ERROR %s\\n' next_check\n")
            read_until(b"next_check\r\n")
            read_until(b"rodlog-test>", start=output.index(b"next_check\r\n"))
            assert output.count(pill) == 3, bytes(output)
            # Each command exercises a different descendant while the parent
            # shell retains a single transport. Tokens are assembled at runtime
            # so matching cannot accidentally succeed on echoed command text.
            (root / "nested.sh").write_text(
                "#!/bin/sh\nprintf 'ERROR %s\\n' script_stdout\n"
                "printf 'WARNING %s\\n' script_stderr >&2\nexit 23\n"
            )
            cases = [
                ("( ( printf 'ERROR %s\\n' nested_case ) )", ["nested_case"], 0),
                ("bash -c 'printf \"ERROR %s\\n\" bash_case'", ["bash_case"], 0),
                ("zsh -c 'printf \"WARNING %s\\n\" zsh_case >&2'", ["zsh_case"], 0),
                ("sh \"$HOME/nested.sh\"", ["script_stdout", "script_stderr"], 23),
                ("f() { ( printf 'ERROR %s\\n' function_case ); }; f", ["function_case"], 0),
                ("(printf 'ERROR %s\\n' pipeline_case) | cat", ["pipeline_case"], 0),
                ("setopt pipefail; (exit 19) | cat", [], 19),
                ("unsetopt pipefail; (exit 19) | cat", [], 0),
            ]
            for command, tokens, expected in cases:
                start = len(output)
                send_command((command + "\n").encode())
                for token in tokens:
                    read_until(b"\x1b[0m " + token.encode() + b"\r\n")
                # Each result is unique even if the status repeats.
                suffix = str(start)
                send_command(("printf 'NESTED_STATUS_%s_%s\\n' " + suffix + " $?\n").encode())
                read_until(("NESTED_STATUS_" + suffix + "_" + str(expected) + "\r\n").encode())
                segment = bytes(output[start:])
                assert segment.count(pill) == bool(tokens), segment
                for token in tokens:
                    assert segment.count(b"\x1b[0m " + token.encode() + b"\r\n") == 1, segment
            # Exercise a real Git pull inside the installed Zsh PTY, not a printf.
            git_repo = root / "git-fixture"
            subprocess.run(["git", "init", "-q", "-b", "main", str(git_repo)], check=True, env=env)
            subprocess.run(["git", "-C", str(git_repo), "-c", "user.name=Fixture", "-c",
                            "user.email=fixture@example.invalid", "commit", "--allow-empty", "-qm", "initial"], check=True, env=env)
            git_clone = root / "git-clone"
            subprocess.run(["git", "clone", "-q", str(git_repo), str(git_clone)], check=True, env=env)
            start = len(output)
            send_command(b'git -C "$HOME/git-clone" pull --progress\n')
            read_until(b"Up to date\x1b[0m", start=start)
            read_until(b"rodlog-test>", start=output.index(b"Up to date\x1b[0m", start))
            assert b"Already up to date." in output[start:], bytes(output[start:])
            assert b"Git" in output[start:], bytes(output[start:])
            # Nested interactive shells must emit their own command boundaries.
            start = len(output)
            send_command(b"zsh -i\n")
            read_until(b"rodlog-test>", start=start)
            start = len(output)
            send_command(b'git -C "$HOME/git-clone" pull --progress\n')
            read_until(b"Up to date\x1b[0m", start=start)
            read_until(b"rodlog-test>", start=output.index(b"Up to date\x1b[0m", start))
            send_command(b"exit\n")
            read_until(b"rodlog-test>", start=len(output))
            # Redirected data must not receive ANSI codes or pills.
            send_command(b"(printf 'ERROR %s\\n' raw_file) > $HOME/nested-redirect; printf 'REDIRECT_%s\\n' OK\n")
            read_until(b"REDIRECT_OK\r\n")
            assert (root / "nested-redirect").read_bytes() == b"ERROR raw_file\n"
            # A complete line arrives before its producing subshell exits.
            send_command(b"(printf 'ERROR %s\\n' streaming_case; sleep 2; printf 'DONE_%s\\n' stream)\n")
            read_until(b"\x1b[0m streaming_case\r\n", limit=1.5)
            assert b"DONE_stream\r\n" not in output
            assert pill not in output[output.index(b"streaming_case\r\n"):], bytes(output)
            read_until(b"DONE_stream\r\n")
            read_until(b"rodlog-test>", start=output.index(b"DONE_stream\r\n"))
            assert pill in output[output.index(b"DONE_stream\r\n"):], bytes(output)
        send_command(b"sleep 10\n")
        time.sleep(0.1)
        os.write(master, b"\x03")
        time.sleep(0.1)
        send_command(b"printf 'INTERRUPT_%s\\n' $?\n")
        read_until(b"INTERRUPT_130")
        send_command(b"exit 7\n")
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
