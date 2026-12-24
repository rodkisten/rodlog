#!/usr/bin/env python3

import base64
import os
import subprocess
from pathlib import Path

# Reuse the bounded PTY harness without duplicating it.
import runpy

harness = runpy.run_path(
    str(Path(__file__).with_name("test-shell-pty.py"))
)

capture_terminal = harness["capture_terminal"]
environment = harness["ENV"].copy()
environment["RODLOG_TERMINAL_MARKER"] = "emitter-test"

command = r'''
source "$RODLOG_TEST_SCRIPTS/rodlog-context.sh"
_rodlog_emit begin
rodlog_context /tmp/orb
_rodlog_emit cwd "recall:exclude"
_rodlog_emit cwd "result:1000:7"
_rodlog_emit cwd "recall:exit:7"
_rodlog_emit end
'''

prefix = b"\x1b]777;rodlog;emitter-test;"

def frame(value):
    return prefix + value + b"\x07"

expected = b"".join([
    frame(b"begin"),
    frame(b"cwd;" + base64.b64encode(b"/tmp/orb")),
    frame(b"cwd;recall:exclude"),
    frame(b"cwd;result:1000:7"),
    frame(b"cwd;recall:exit:7"),
    frame(b"end"),
])

for shell in ("bash", "zsh"):
    output = capture_terminal(
        shell, command, environment
    )

    assert output == expected, (
        shell, repr(output)
    )

    print("PASS:", shell, "exact event sequence")

    result = subprocess.run(
        [shell, "-c", command],
        env=environment,
        capture_output=True,
        timeout=10,
    )

    assert result.returncode == 0
    assert result.stdout == b""
    assert result.stderr == b""

    print("PASS:", shell, "captured events suppressed")

    invalid = r'''
source "$RODLOG_TEST_SCRIPTS/rodlog-context.sh"
_rodlog_emit unknown
_rodlog_emit begin unexpected
_rodlog_emit cwd $'invalid\007payload'
_rodlog_emit cwd 'invalid;payload'
_rodlog_emit cwd ''
(
  _rodlog_emit begin
  rodlog_context /tmp
)
RODLOG_TERMINAL_MARKER='invalid;marker'
_rodlog_emit begin
builtin printf 'SAFE\n'
'''

    output = capture_terminal(
        shell, invalid, environment
    )

    assert output == b"SAFE\r\n", (
        shell, repr(output)
    )

    print("PASS:", shell, "invalid frames rejected")

print("PASS: centralized metadata emitter")
