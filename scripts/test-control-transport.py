#!/usr/bin/env python3

import os
import subprocess
import tempfile
from pathlib import Path


ROOT = Path(__file__).resolve().parent

ENV = os.environ.copy()

for name in (
    "BASH_ENV",
    "ENV",
    "RODLOG_PREVIOUS_BASH_ENV",
    "RODLOG_MACHINE_OUTPUT",
    "RODLOG_CONTROL_ENABLED",
    "RODLOG_CONTROL_FD",
):
    ENV.pop(name, None)

ENV.update({
    "RODLOG_TERMINAL_ACTIVE": "1",
    "RODLOG_TERMINAL_MARKER": "control-test",
    "RODLOG_TEST_SCRIPTS": str(ROOT),
})

SOURCE = (
    'source "$RODLOG_TEST_SCRIPTS/rodlog-context.sh"; '
)

COMMAND = r'''
rodlog_control_emit cwd L3RtcA==
rodlog_control_emit step TYPECHECK
rodlog_control_emit result 1000:7
builtin printf '{"ok":true}\n'
builtin printf 'diagnostic\n' >&2
'''

EXPECTED_DATA = b'{"ok":true}\n'
EXPECTED_ERROR = b"diagnostic\n"

EXPECTED_CONTROL = (
    b"RLC1;control-test;cwd;L3RtcA==\n"
    b"RLC1;control-test;step;TYPECHECK\n"
    b"RLC1;control-test;result;1000:7\n"
)


def shell_args(shell):
    if shell == "zsh":
        return [shell, "-f", "-c"]

    return [shell, "--noprofile", "--norc", "-c"]


def execute(shell, command, enabled=True, extra=None):
    with tempfile.TemporaryFile() as control:
        fd = control.fileno()

        assert 3 <= fd <= 99, fd

        env = ENV.copy()

        env.update({
            "RODLOG_CONTROL_ENABLED": (
                "1" if enabled else "0"
            ),
            "RODLOG_CONTROL_FD": str(fd),
        })

        if extra:
            env.update(extra)

        result = subprocess.run(
            shell_args(shell) + [SOURCE + command],
            env=env,
            pass_fds=(fd,),
            capture_output=True,
            timeout=10,
        )

        control.seek(0)

        return result, control.read()


def assert_data(result):
    assert result.returncode == 0, result
    assert result.stdout == EXPECTED_DATA, result
    assert result.stderr == EXPECTED_ERROR, result


for shell in ("bash", "zsh"):
    result, control = execute(shell, COMMAND)

    assert_data(result)
    assert control == EXPECTED_CONTROL, control

    print("PASS:", shell, "separate data and control")

    result, control = execute(
        shell,
        COMMAND,
        enabled=False,
    )

    assert_data(result)
    assert control == b"", control

    print("PASS:", shell, "disabled by default")

    result, control = execute(
        shell,
        COMMAND,
        extra={"RODLOG_MACHINE_OUTPUT": "1"},
    )

    assert_data(result)
    assert control == b"", control

    print("PASS:", shell, "machine mode overrides")

    for fd in ("", "0", "1", "2", "abc", "999"):
        result, control = execute(
            shell,
            COMMAND,
            extra={"RODLOG_CONTROL_FD": fd},
        )

        assert_data(result)
        assert control == b"", (fd, control)

    print("PASS:", shell, "invalid descriptors")

    result, control = execute(
        shell,
        COMMAND,
        extra={"RODLOG_TERMINAL_ACTIVE": "0"},
    )

    assert_data(result)
    assert control == b"", control

    print("PASS:", shell, "inactive transport")

    invalid = r'''
rodlog_control_emit unknown value
rodlog_control_emit cwd ''
rodlog_control_emit cwd 'invalid;payload'
rodlog_control_emit cwd $'invalid\npayload'
rodlog_control_emit cwd $'invalid\007payload'
rodlog_control_emit step "$(printf '%03000d' 0)"
(
  rodlog_control_emit cwd L3RtcA==
)
value=$(rodlog_control_emit step BUILD)
builtin printf '%s' "$value"
'''

    result, control = execute(shell, invalid)

    assert result.returncode == 0, result
    assert result.stdout == b"", result
    assert result.stderr == b"", result
    assert control == b"", control

    print("PASS:", shell, "invalid frames and subshells")

    result, control = execute(
        shell,
        COMMAND,
        extra={
            "RODLOG_TERMINAL_MARKER": "bad;marker",
        },
    )

    assert_data(result)
    assert control == b"", control

    print("PASS:", shell, "invalid marker")

    result, control = execute(
        shell,
        r'''
exec 9>&-
RODLOG_CONTROL_FD=9
rodlog_control_emit step BUILD
builtin printf 'SAFE\n'
''',
    )

    assert result.returncode == 0, result
    assert result.stdout == b"SAFE\n", result
    assert result.stderr == b"", result
    assert control == b"", control

    print("PASS:", shell, "closed descriptor is silent")

    result, control = execute(
        shell,
        r'''
rodlog_context /tmp
_rodlog_emit begin
_rodlog_emit end
builtin printf 'SAFE\n'
''',
    )

    assert result.returncode == 0, result
    assert result.stdout == b"SAFE\n", result
    assert result.stderr == b"", result
    assert control == b"", control

    print("PASS:", shell, "automatic hooks unchanged")

print("PASS: independent control transport")
