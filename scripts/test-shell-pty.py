#!/usr/bin/env python3

import errno
import os
import pty
import select
import subprocess
import time
from pathlib import Path


ROOT = Path(__file__).resolve().parent

ENV = os.environ.copy()

for name in (
    "BASH_ENV",
    "ENV",
    "RODLOG_PREVIOUS_BASH_ENV",
    "RODLOG_MACHINE_OUTPUT",
):
    ENV.pop(name, None)

ENV.update({
    "RODLOG_TERMINAL_ACTIVE": "1",
    "RODLOG_TERMINAL_MARKER": "permanent-pty",
    "RODLOG_STEP_PROTOCOL": "1",
    "RODLOG_TEST_SCRIPTS": str(ROOT),
})


def shell_args(shell):
    if shell == "zsh":
        return [shell, "-f", "-c"]

    return [shell, "--noprofile", "--norc", "-c"]


def capture_terminal(shell, command, environment):
    master, slave = pty.openpty()

    process = subprocess.Popen(
        shell_args(shell) + [command],
        stdin=slave,
        stdout=slave,
        stderr=slave,
        env=environment,
    )

    os.close(slave)

    output = bytearray()
    deadline = time.monotonic() + 10

    try:
        while time.monotonic() < deadline:
            ready, _, _ = select.select(
                [master], [], [], 0.2
            )

            if not ready:
                if process.poll() is not None:
                    break

                continue

            try:
                chunk = os.read(master, 65536)

            except OSError as error:
                if error.errno == errno.EIO:
                    break

                raise

            if not chunk:
                break

            output.extend(chunk)

        assert process.wait(timeout=2) == 0, (
            shell,
            repr(output[-500:]),
        )

        return bytes(output)

    finally:
        if process.poll() is None:
            process.kill()
            process.wait()

        os.close(master)


STEP_COMMAND = r'''
source "$RODLOG_TEST_SCRIPTS/rodlog-step-event.sh"
_rodlog_step_result 123456 7
builtin printf 'TERMINAL_OK\n'
'''

MACHINE_COMMAND = r'''
source "$RODLOG_TEST_SCRIPTS/rodlog-context.sh"
source "$RODLOG_TEST_SCRIPTS/rodlog-step-event.sh"
rodlog_context
_rodlog_step_result 123456 7
builtin printf 'MACHINE_OK\n'
'''

RUN_COMMAND = r'''
source "$RODLOG_TEST_SCRIPTS/rodlog-context.sh"
source "$RODLOG_TEST_SCRIPTS/rodlog-step-event.sh"
source "$RODLOG_TEST_SCRIPTS/rodlog-step.sh"
run sh -c "exit $1"
'''


for shell in ("bash", "zsh"):
    output = capture_terminal(
        shell,
        STEP_COMMAND,
        ENV,
    )

    expected = (
        b"\x1b]777;rodlog;permanent-pty;"
        b"cwd;result:123456:7\x07"
    )

    assert expected in output, (
        shell,
        repr(output),
    )

    assert b"TERMINAL_OK" in output
    assert b"read-only variable" not in output

    print("PASS:", shell, "exact PTY event")

    disabled = ENV.copy()
    disabled["RODLOG_MACHINE_OUTPUT"] = "1"

    output = capture_terminal(
        shell,
        MACHINE_COMMAND,
        disabled,
    )

    assert output == b"MACHINE_OK\r\n", (
        shell,
        repr(output),
    )

    print("PASS:", shell, "machine mode on PTY")

    for expected_status in (0, 7, 42):
        result = subprocess.run(
            shell_args(shell) + [
                RUN_COMMAND,
                "rodlog-test",
                str(expected_status),
            ],
            env=ENV,
            capture_output=True,
            timeout=10,
        )

        assert result.returncode == expected_status, (
            shell,
            expected_status,
            result.returncode,
            result.stderr,
        )

        assert b"read-only variable" not in result.stderr

        for stream in (result.stdout, result.stderr):
            assert b"\x1b]777;rodlog;" not in stream

        print(
            "PASS:", shell,
            "exit status", expected_status,
        )

print("PASS: permanent shell PTY regression")
