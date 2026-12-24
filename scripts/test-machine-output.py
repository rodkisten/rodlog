#!/usr/bin/env python3

import errno
import os
import pty
import subprocess
import tempfile
from pathlib import Path

root = Path(__file__).resolve().parent

env = os.environ.copy()

env.pop("RODLOG_MACHINE_OUTPUT", None)
env.pop("RODLOG_PREVIOUS_BASH_ENV", None)

env.update({
    "BASH_ENV": str(root / "rodlog-bash-env.sh"),
    "RODLOG_TERMINAL_ACTIVE": "1",
    "RODLOG_TERMINAL_MARKER": "test-machine-output",
    "RODLOG_STEP_PROTOCOL": "1",
    "RODLOG_CUSTOM_HEADINGS": "1",
    "CDPATH": "",
})

def check(name, command, expected, status=0):
    result = subprocess.run(
        ["bash", "-c", command],
        env=env,
        capture_output=True,
    )

    assert result.returncode == status, (
        name, result.returncode, result.stderr
    )

    assert result.stdout == expected, (
        name, repr(result.stdout), repr(expected)
    )

    assert b"\x1b]777;rodlog;" not in result.stderr, (
        name, repr(result.stderr)
    )

    print("PASS:", name)

check(
    "startup is silent",
    "true",
    b"",
)

check(
    "command substitution",
    'HERE=$(cd /tmp && pwd); printf "%s" "$HERE"',
    b"/tmp",
)

check(
    "nested command substitution",
    'printf "%s" "$(printf "%s" "$(cd /tmp && pwd)")"',
    b"/tmp",
)

check(
    "machine JSON",
    """cd /tmp; printf '{"ok":true}\\n'""",
    b'{"ok":true}\n',
)

check(
    "pipeline",
    "(cd /tmp; pwd) | cat",
    b"/tmp\n",
)

check(
    "combined stdout and stderr",
    '{ cd /tmp; pwd; } 2>&1',
    b"/tmp\n",
)

check(
    "explicit context capture",
    'value=$(rodlog_context); printf "%s" "$value"',
    b"",
)

check(
    "step metadata capture",
    '_rodlog_step_result 1000 0',
    b"",
)

check(
    "heading output",
    'printf "=== TEST ===\\n"',
    b"=== TEST ===\n",
)

check(
    "printf variable assignment",
    'printf -v value "=== TEST ==="; printf "%s" "$value"',
    b"=== TEST ===",
)

check(
    "pushd and popd",
    "pushd /tmp >/dev/null; popd >/dev/null; printf ok",
    b"ok",
)

check(
    "failed directory change preserves status",
    "cd /nonexistent-rodlog-test",
    b"",
    1,
)

with tempfile.TemporaryDirectory() as directory:
    path = Path(directory) / "stdout"

    result = subprocess.run(
        [
            "bash",
            "-c",
            'cd /tmp > "$1"; printf ok',
            "rodlog-test",
            str(path),
        ],
        env=env,
        capture_output=True,
    )

    assert result.returncode == 0
    assert result.stdout == b"ok"
    assert path.read_bytes() == b""

    print("PASS: redirected file")

# Confirm normal terminal metadata is still available.
master, slave = pty.openpty()

process = subprocess.Popen(
    [
        "bash",
        "-c",
        'cd /tmp; printf "TERMINAL_OK\\n"',
    ],
    stdin=slave,
    stdout=slave,
    stderr=slave,
    env=env,
)

os.close(slave)
output = bytearray()

try:
    while True:
        try:
            chunk = os.read(master, 65536)
        except OSError as error:
            if error.errno == errno.EIO:
                break
            raise

        if not chunk:
            break

        output.extend(chunk)
finally:
    os.close(master)

assert process.wait(timeout=10) == 0
assert b"TERMINAL_OK" in output
assert b"\x1b]777;rodlog;" in output

print("PASS: interactive terminal metadata preserved")

print("PASS: machine output transparency suite")
