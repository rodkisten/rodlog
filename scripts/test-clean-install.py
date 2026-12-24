#!/usr/bin/env python3

import os
import subprocess
import tempfile
from pathlib import Path


ROOT = Path(__file__).resolve().parent

REQUIRED = (
    "shell-hook.sh",
    "rodlog-zle.zsh",
    "rodlog-zsh.zsh",
    "rodlog-terminal.zsh",
    "rodlog-capture.sh",
    "rodlog-context.sh",
    "rodlog-recall.zsh",
    "rodlog-step-event.sh",
    "rodlog-step.sh",
    "rodlog-bash-env.sh",
    "rodlog-directory.sh",
    "rodlog-heading.sh",
    "rodlog-bash.sh",
)

with tempfile.TemporaryDirectory() as directory:
    home = Path(directory)

    env = os.environ.copy()

    for key in list(env):
        if key.startswith("RODLOG_"):
            env.pop(key)

    for key in ("BASH_ENV", "ENV"):
        env.pop(key, None)

    env.update({
        "HOME": str(home),
        "ZDOTDIR": str(home),
        "XDG_CONFIG_HOME": str(home / "config"),
        "RODLOG_MACHINE_OUTPUT": "1",
    })

    config = home / "config" / "rodlog"
    rc = home / ".zshrc"

    rc.write_text("# preserved user configuration\n")

    def install():
        result = subprocess.run(
            [
                "sh",
                str(ROOT / "install-zsh.sh"),
            ],
            env=env,
            capture_output=True,
            timeout=30,
        )

        assert result.returncode == 0, result

    def verify_files():
        for name in REQUIRED:
            installed = config / name

            assert installed.is_file(), (
                "missing installed dependency",
                name,
            )

            assert installed.read_bytes() == (
                ROOT / name
            ).read_bytes(), name

    install()
    verify_files()

    print("PASS: clean installation dependency parity")

    original = rc.read_bytes()

    assert b"# preserved user configuration" in original

    install()
    verify_files()

    assert rc.read_bytes() == original

    print("PASS: idempotent installation")

    for name in REQUIRED:
        (config / name).unlink()

    install()
    verify_files()

    print("PASS: missing helper recovery")

    env.update({
        "RODLOG_TEST_CONFIG": str(config),
        "RODLOG_TERMINAL_ACTIVE": "1",
        "RODLOG_TERMINAL_MARKER": "clean-install",
        "RODLOG_STEP_PROTOCOL": "1",
    })

    command = r'''
source "$RODLOG_TEST_CONFIG/rodlog-context.sh"
source "$RODLOG_TEST_CONFIG/rodlog-step-event.sh"
source "$RODLOG_TEST_CONFIG/rodlog-step.sh"

command -v _rodlog_emit >/dev/null || exit 91
command -v rodlog_context >/dev/null || exit 92
command -v _rodlog_step_result >/dev/null || exit 93

rodlog_context /tmp
_rodlog_emit begin
_rodlog_step_result 1000 7
_rodlog_emit end

builtin printf 'SAFE\n'
'''

    for shell in ("bash", "zsh"):
        args = (
            ["zsh", "-f", "-c"]
            if shell == "zsh"
            else ["bash", "--noprofile", "--norc", "-c"]
        )

        result = subprocess.run(
            args + [command],
            env=env,
            capture_output=True,
            timeout=10,
        )

        assert result.returncode == 0, result
        assert result.stdout == b"SAFE\n", result
        assert result.stderr == b"", result

        print(
            "PASS:",
            shell,
            "installed emitter and machine isolation",
        )

print("PASS: clean installer regression")
