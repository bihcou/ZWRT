#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-2.0-only
"""Convert an OpenAppFilter official text feature library to ZWRT OAF .src.

OpenAppFilter's plaintext feature.cfg (v2.0/v3.0) and decrypted v4.0 payload
use slightly different headers and field syntax from ZWRT's compile-oaf-db.py:

  - ``#class chat 1 聊天`` -> mapped to a ZWRT category and target queue
  - optional ``1101~Name`` -> ``1101 Name``
  - trailing ``:5:1`` metadata stripped
  - colon-chained dictionaries like ``00:73:01:00:02:00`` normalized to ``|``
  - leading/trailing dots trimmed from hosts

The resulting file can be compiled with compile-oaf-db.py (ZOAF v2/v3).
"""

from __future__ import annotations

import argparse
import re
import sys
from pathlib import Path

# Official OpenAppFilter class -> ZWRT unified category / queue target.
CLASS_MAP: dict[str, tuple[str, str]] = {
    "chat": ("社交通讯", "@q2"),
    "game": ("游戏对战", "@game"),
    "video": ("影音流媒", "@q4"),
    "music": ("影音流媒", "@q4"),
    "shopping": ("网页资讯", "@q3"),
    "employee": ("网页资讯", "@q3"),
    "download": ("高速下载", "@bulk"),
    "website": ("网页资讯", "@q3"),
    "web": ("网页资讯", "@q3"),
    "life": ("网页资讯", "@q3"),
    "finance": ("网页资讯", "@q3"),
    "tools": ("系统控制", "@q0"),
    "tool": ("系统控制", "@q0"),
    "system": ("系统控制", "@q0"),
}

SUBSPEC_HEAD_RE = re.compile(r"^\s*(?:tcp(?:[_/]udp)?|udp|any|0|\*)?\s*;")
CLASS_RE = re.compile(r"^#class\s+(\S+)", re.IGNORECASE)
RULE_RE = re.compile(r"^(\d+)(?:\s+|~)([^:\[\]]+?):\s*(.+)$")
COLON_DICT_RE = re.compile(
    r"(?:[0-9a-fA-F]{1,2}:[0-9a-fA-F]{2}:)*[0-9a-fA-F]{1,2}:[0-9a-fA-F]{2}"
)


def split_subspecs(spec: str) -> list[str]:
    """Split comma-joined OAF sub-rules without splitting port/host lists."""
    out: list[str] = []
    start = 0
    semi_cnt = 0
    for idx, ch in enumerate(spec):
        if ch == ";":
            semi_cnt += 1
        elif ch == "," and semi_cnt >= 5:
            rest = spec[idx + 1 :]
            if SUBSPEC_HEAD_RE.match(rest) and rest.count(";") >= 5:
                sub = spec[start:idx].strip()
                if sub:
                    out.append(sub)
                start = idx + 1
                semi_cnt = 0
    tail = spec[start:].strip()
    if tail:
        out.append(tail)
    return out


def normalize_hosts(raw_hosts: str) -> str:
    hosts: list[str] = []
    for raw in raw_hosts.split(","):
        host = raw.strip().strip(".").strip()
        if host:
            hosts.append(host)
    return ",".join(hosts)


def normalize_dict(raw_dict: str) -> str:
    value = raw_dict.strip()
    if value and "|" not in value and COLON_DICT_RE.fullmatch(value):
        parts = value.split(":")
        pairs = [parts[i] + ":" + parts[i + 1] for i in range(0, len(parts), 2)]
        return "|".join(pairs)
    return value


def convert_spec(spec: str) -> str:
    fields = spec.split(";")
    if len(fields) >= 4:
        fields[3] = normalize_hosts(fields[3])
    if len(fields) >= 6:
        fields[5] = normalize_dict(fields[5])
    return ";".join(fields)


def convert_text(text: str, source_name: str) -> tuple[str, int, int]:
    out: list[str] = []
    cur_class = "网页资讯"
    cur_target = "@q3"
    apps = 0
    skipped = 0

    for lineno, raw in enumerate(text.splitlines(), 1):
        line = raw.strip()
        if not line:
            continue
        if line.startswith("#"):
            m = CLASS_RE.match(line)
            if m:
                key = m.group(1).strip().lower()
                if key in CLASS_MAP:
                    cur_class, cur_target = CLASS_MAP[key]
                else:
                    print(
                        f"[import-oaf] {source_name}:{lineno}: unknown class '{key}', "
                        f"using {cur_class} {cur_target}",
                        file=sys.stderr,
                    )
                out.append(f"#class {cur_class} {cur_target}")
            continue

        # Official v4.0 lines may carry trailing metadata after the closing bracket.
        line = re.sub(r"(?<=\]):\d+:\d+\s*$", "", line)
        m = RULE_RE.match(line)
        if not m:
            print(
                f"[import-oaf] {source_name}:{lineno}: unrecognized rule, skipped: {raw[:80]}",
                file=sys.stderr,
            )
            skipped += 1
            continue

        app_id, name, rest = m.group(1), m.group(2).strip(), m.group(3)
        brackets = re.findall(r"\[([^\]]*)\]", rest)
        if not brackets:
            print(
                f"[import-oaf] {source_name}:{lineno}: no feature bracket, skipped: {raw[:80]}",
                file=sys.stderr,
            )
            skipped += 1
            continue

        subs: list[str] = []
        for bracket in brackets:
            for sub in split_subspecs(bracket):
                converted = convert_spec(sub)
                if converted.strip(" ;"):
                    subs.append(converted)
        if not subs:
            skipped += 1
            continue

        out.append(f"{app_id} {name}:[{','.join(subs)}] {cur_target}")
        apps += 1

    return "\n".join(out) + "\n", apps, skipped


def main() -> int:
    ap = argparse.ArgumentParser(
        description="Convert OpenAppFilter official feature.cfg into ZWRT OAF .src"
    )
    ap.add_argument("-i", "--input", required=True, type=Path, help="Official feature.cfg / plaintext payload")
    ap.add_argument("-o", "--output", required=True, type=Path, help="Output ZWRT rules.src")
    args = ap.parse_args()

    text = args.input.read_text(encoding="utf-8", errors="replace")
    converted, apps, skipped = convert_text(text, args.input.name)
    args.output.parent.mkdir(parents=True, exist_ok=True)
    args.output.write_text(converted, encoding="utf-8")
    print(
        f"[import-oaf] wrote {args.output} (apps={apps}, skipped={skipped})"
    )
    return 0


if __name__ == "__main__":
    sys.exit(main())