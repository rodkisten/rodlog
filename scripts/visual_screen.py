"""Conservative screen reconstruction for printable SGR-only captures."""
import re
import unicodedata

SGR = re.compile(r"\x1b\[[0-9;:]*m")

OSC8 = re.compile(r"\x1b\]8;[^;\x1b\x07]*;([^\x1b\x07]*)(?:\x1b\\|\x07)")

def cell_width(char):
    if unicodedata.combining(char) or unicodedata.category(char) in ("Mn", "Me", "Cf"):
        return 0
    return 2 if unicodedata.east_asian_width(char) in ("W", "F") else 1

def reconstruct(text, width):
    if width < 1:
        raise ValueError("width must be positive")
    rows, cells, unsupported = [], [], []
    column, wraps, style = 0, 0, ""
    hyperlink = ""
    def flush():
        nonlocal cells, column
        rows.append({"text": "".join(c["text"] for c in cells),
                     "cells": cells, "width": column})
        cells, column = [], 0
    i = 0
    while i < len(text):
        link = OSC8.match(text, i)
        if link:
            hyperlink = link.group(1)
            i = link.end()
            continue
        match = SGR.match(text, i)
        if match:
            style = "" if match.group() in ("\x1b[m", "\x1b[0m") else style + match.group()
            i = match.end()
            continue
        char = text[i]
        i += 1
        if char == "\r" and text[i:i+1] == "\n":
            continue
        if char == "\n":
            flush()
            continue
        if ord(char) < 32 or ord(char) == 127:
            unsupported.append({"offset": i-1, "code": ord(char)})
            continue
        size = cell_width(char)
        if size and column + size > width:
            flush()
            wraps += 1
        if size == 0 and cells:
            cells[-1]["text"] += char
        else:
            cells.append({"column": column, "text": char, "width": size, "sgr": style, "hyperlink": hyperlink})
        column += size
    if cells:
        flush()
    return {"rows": rows, "physical_rows": len(rows), "implicit_wraps": wraps,
            "unsupported_controls": unsupported, "reliable": not unsupported}
