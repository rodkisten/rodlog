#!/usr/bin/env python3
"""Capture the actual filter output through a sized PTY."""
import argparse
import base64
import hashlib
import errno
import fcntl
import json
import os
import pathlib
import pty
import re
import struct
import subprocess
import termios
from visual_screen import reconstruct

p = argparse.ArgumentParser()
p.add_argument("--binary", default="rodlog")
p.add_argument("--width", type=int, default=60)
p.add_argument("--output", default="/tmp/rodlog-visual")
p.add_argument("fixture")
a = p.parse_args()
out = pathlib.Path(a.output)
out.mkdir(parents=True, exist_ok=True)
master, slave = pty.openpty()
fcntl.ioctl(slave, termios.TIOCSWINSZ, struct.pack("HHHH", 48, a.width, 0, 0))
env = dict(os.environ, TERM="xterm-256color", COLUMNS=str(a.width))
with open(a.fixture, "rb") as source:
    proc = subprocess.Popen([a.binary, "terminal-filter"], stdin=source,
                            stdout=slave, stderr=slave, env=env)
    os.close(slave)
    chunks = []
    try:
        while True:
            try:
                chunk = os.read(master, 65536)
            except OSError as exc:
                if exc.errno == errno.EIO:
                    break
                raise
            if not chunk:
                break
            chunks.append(chunk)
    finally:
        os.close(master)
    code = proc.wait()
raw = b"".join(chunks)
(out / "raw.ansi").write_bytes(raw)
decoded = raw.decode("utf-8", errors="replace")
ansi = re.compile(r"\x1b\[[0-?]*[ -/]*[@-~]")
plain = ansi.sub("", decoded)
screen = reconstruct(decoded, a.width)
(out / "screen.txt").write_text("\n".join(row["text"] for row in screen["rows"]) + "\n")
(out / "screen.json").write_text(json.dumps(screen, ensure_ascii=False, indent=2))
report = {"width": a.width, "exit_code": code,
          "raw_base64": base64.b64encode(raw).decode("ascii"),
          "raw_sha256": hashlib.sha256(raw).hexdigest(),
          "raw_bytes": len(raw),
          "screen_metrics": {key: value for key, value in screen.items() if key != "rows"},
          "stdin_labels": len(re.findall(r"(?m)^\s*STDIN\s*$", plain)),
          "sgr_sequences": len(re.findall(r"\x1b\[[0-9;]*m", decoded)),
          "lines": [{"text": ansi.sub("", line), "ansi": line}
                    for line in decoded.splitlines()]}
(out / "report.json").write_text(json.dumps(report, ensure_ascii=False, indent=2))
print(json.dumps(report, ensure_ascii=False))
raise SystemExit(code)
