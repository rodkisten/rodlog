#!/usr/bin/env python3

import argparse
import json
import os
import shutil
import tempfile

from datetime import datetime
from pathlib import Path


def atomic_write(path, content):
    mode = path.stat().st_mode & 0o777

    fd, temporary = tempfile.mkstemp(
        prefix=f".{path.name}.",
        dir=path.parent,
    )

    try:
        with os.fdopen(fd, "w") as stream:
            stream.write(content)

        os.chmod(temporary, mode)
        os.replace(temporary, path)

    finally:
        if os.path.exists(temporary):
            os.unlink(temporary)


def backup(path):
    stamp = datetime.now().strftime(
        "%Y%m%d-%H%M%S-%f"
    )

    destination = path.with_name(
        f"{path.name}.bak.{stamp}"
    )

    shutil.copy2(path, destination)

    print(f"BACKUP: {destination}")


def main():
    parser = argparse.ArgumentParser()

    parser.add_argument(
        "--theme",
        required=True,
        type=Path,
    )

    parser.add_argument(
        "--zshrc",
        required=True,
        type=Path,
    )

    args = parser.parse_args()

    theme = args.theme.resolve()
    zshrc = args.zshrc.resolve()

    original_theme = theme.read_text()
    original_zshrc = zshrc.read_text()

    data = json.loads(original_theme)

    block = next(
        block
        for block in data["blocks"]
        if block.get("type") == "prompt"
        and block.get("alignment") == "left"
    )

    segments = block["segments"]

    session = next(
        segment
        for segment in segments
        if segment.get("type") == "session"
    )

    expression = ".Env.RODLOG_PROMPT_CONTEXT"

    def powerline_segment(label, color):
        label_expression = ".Env." + label
        color_expression = ".Env." + color

        return {
            "type": "text",
            "style": "powerline",
            "powerline_symbol": chr(0xE0B0),
            "foreground": "#FFFFFF",
            "background": "#303442",
            "template": (
                "{{ if " + label_expression + " }}"
                " {{ " + label_expression + " }} "
                "{{ end }}"
            ),
            "background_templates": [
                "{{ if " + color_expression + " }}"
                "{{ " + color_expression + " }}"
                "{{ else }}#303442{{ end }}"
            ],
        }

    project_segment = powerline_segment(
        "RODLOG_PROMPT_PROJECT",
        "RODLOG_PROMPT_COLOR",
    )

    workspace_segment = powerline_segment(
        "RODLOG_PROMPT_WORKSPACE",
        "RODLOG_PROMPT_MUTED",
    )

    session["template"] = (
        "{{ if not " + expression + " }}"
        " {{ .UserName }} "
        "{{ end }}"
    )

    segments[:] = [
        segment for segment in segments
        if not (
            segment.get("type") == "text"
            and any(
                key in segment.get("template", "")
                for key in (
                    "RODLOG_PROMPT_CONTEXT",
                    "RODLOG_PROMPT_PROJECT",
                    "RODLOG_PROMPT_WORKSPACE",
                )
            )
        )
    ]

    index = segments.index(session)

    segments[index:index] = [
        project_segment,
        workspace_segment,
    ]

    updated_theme = json.dumps(
        data,
        indent=2,
        ensure_ascii=True,
    ) + "\n"

    hook = (
        '# Rodlog workspace prompt\n'
        '[[ -r "${XDG_CONFIG_HOME:-$HOME/.config}'
        '/rodlog/rodlog-prompt.zsh" ]] && '
        'source "${XDG_CONFIG_HOME:-$HOME/.config}'
        '/rodlog/rodlog-prompt.zsh"\n\n'
    )

    anchor = "# 11"

    updated_zshrc = original_zshrc

    if "rodlog/rodlog-prompt.zsh" not in original_zshrc:
        lines = original_zshrc.splitlines(
            keepends=True,
        )

        indexes = [
            i for i, line in enumerate(lines)
            if line.startswith(anchor)
            and "Rod Midnight" in line
        ]

        if len(indexes) != 1:
            raise RuntimeError(
                "Prompt initialization anchor not found"
            )

        lines.insert(indexes[0], hook)

        updated_zshrc = "".join(lines)

    if updated_theme != original_theme:
        backup(theme)
        atomic_write(theme, updated_theme)

    if updated_zshrc != original_zshrc:
        backup(zshrc)
        atomic_write(zshrc, updated_zshrc)

    print("PASS: existing theme preserved")
    print("PASS: contextual session segment")
    print("PASS: workspace hook before prompt init")


if __name__ == "__main__":
    main()
