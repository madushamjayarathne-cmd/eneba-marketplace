#!/usr/bin/env python3
"""Export a Copilot CLI session event log (events.jsonl) to a readable Markdown transcript.

Every user message, assistant message, tool call, and tool result is written in
full. Secret-looking values are redacted unless --no-redact is given.
Standard library only.
"""

from __future__ import annotations

import argparse
import datetime as dt
import json
import os
import pathlib
import re
import sys

DEFAULT_SESSION_ROOT = pathlib.Path.home() / ".copilot" / "session-state"

REDACTIONS = [
    (re.compile(r"(postgres(?:ql)?://[^:\s/]+:)[^@\s]+(@)"), r"\1<REDACTED>\2"),
    (re.compile(r"\b(PGPASSWORD=)\S+"), r"\1<REDACTED>"),
    (re.compile(r"\b(PASSWORD\s+)'[^']*'"), r"\1'<REDACTED>'"),
    (
        re.compile(
            r"\b(JWT_SECRET|KEY_ENCRYPTION_KEY|POSTGRES_PASSWORD|DB_PASSWORD|PASSWORD|password|secret|token)"
            r"(\s*[=:]\s*)(['\"]?)[^\s'\"&]+"
        ),
        r"\1\2\3<REDACTED>",
    ),
    (re.compile(r"\b(gh[pousr]_[A-Za-z0-9]{20,}|sk-[A-Za-z0-9]{20,})\b"), "<REDACTED>"),
    (re.compile(r"[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}"), "<REDACTED_EMAIL>"),
    (re.compile(r"/Users/[A-Za-z0-9._-]+"), "~"),
]


def redact(text: str, literals: tuple[str, ...] = ()) -> str:
    for literal in literals:
        text = text.replace(literal, "<REDACTED>")
    for pattern, replacement in REDACTIONS:
        text = pattern.sub(replacement, text)
    return text


def load_events(path: pathlib.Path) -> list[dict]:
    events = []
    with path.open(encoding="utf-8") as handle:
        for line_no, line in enumerate(handle, start=1):
            line = line.strip()
            if not line:
                continue
            try:
                events.append(json.loads(line))
            except json.JSONDecodeError as exc:
                raise SystemExit(f"{path}:{line_no}: invalid JSON: {exc}") from exc
    return events


def fence(body: str, lang: str = "") -> str:
    longest = max((len(m.group(0)) for m in re.finditer(r"`+", body)), default=0)
    marker = "`" * max(3, longest + 1)
    return f"{marker}{lang}\n{body}\n{marker}"


def as_text(value) -> str:
    if value is None:
        return ""
    if isinstance(value, str):
        return value
    return json.dumps(value, ensure_ascii=False, indent=2)


def render(events: list[dict], redact_output: bool, include_system: bool, include_reasoning: bool,
           literals: tuple[str, ...] = ()) -> tuple[str, dict]:
    counts = {"user": 0, "assistant": 0, "tool_calls": 0, "tool_results": 0, "system": 0}
    seen_messages: set[str] = set()
    seen_calls: set[str] = set()
    tool_names: dict[str, str] = {}
    out: list[str] = []

    for event in events:
        kind = event.get("type")
        data = event.get("data") or {}
        stamp = event.get("timestamp", "")

        if kind == "session.start":
            out.append(
                f"- Session ID: `{data.get('sessionId', '')}`\n"
                f"- Copilot CLI version: `{data.get('copilotVersion', '')}`\n"
                f"- Model at start: `{data.get('selectedModel', '')}`\n"
                f"- Working directory: `{(data.get('context') or {}).get('cwd', '')}`\n"
            )
        elif kind == "user.message":
            counts["user"] += 1
            out.append(f"## User prompt {counts['user']} ({stamp})\n\n{data.get('content', '')}\n")
        elif kind == "system.message" and include_system:
            counts["system"] += 1
            out.append(f"## System message ({stamp})\n\n{fence(as_text(data.get('content')))}\n")
        elif kind == "assistant.message":
            message_id = data.get("messageId") or event.get("id")
            if message_id in seen_messages:
                continue
            seen_messages.add(message_id)
            counts["assistant"] += 1
            body = data.get("content") or ""
            section = [f"## Assistant response {counts['assistant']} ({stamp}, model `{data.get('model', '')}`)"]
            if body.strip():
                section.append(body)
            if include_reasoning and data.get("reasoningText"):
                section.append("### Reasoning\n\n" + fence(data["reasoningText"]))
            out.append("\n\n".join(section) + "\n")
        elif kind == "tool.execution_start":
            call_id = data.get("toolCallId")
            if call_id in seen_calls:
                continue
            seen_calls.add(call_id)
            counts["tool_calls"] += 1
            tool_names[call_id] = data.get("toolName", "")
            args = as_text(data.get("arguments"))
            out.append(
                f"### Tool call: `{data.get('toolName', '')}` ({stamp}, id `{call_id}`)\n\n"
                f"{fence(args, 'json')}\n"
            )
        elif kind == "tool.execution_complete":
            counts["tool_results"] += 1
            call_id = data.get("toolCallId")
            result = data.get("result") or {}
            content = result.get("content") if isinstance(result, dict) else result
            if isinstance(result, dict) and result.get("detailedContent"):
                content = result["detailedContent"]
            status = "success" if data.get("success") else "failure"
            out.append(
                f"### Tool result: `{tool_names.get(call_id, '')}` ({stamp}, {status})\n\n"
                f"{fence(as_text(content))}\n"
            )

    text = "\n".join(out)
    if redact_output:
        text = redact(text, literals)
    return text, counts


def build_document(body: str, counts: dict, source: pathlib.Path, label: str) -> str:
    generated = dt.datetime.now(dt.timezone.utc).strftime("%Y-%m-%d %H:%M:%SZ")
    summary = "\n".join(f"- {key.replace('_', ' ')}: {value}" for key, value in counts.items())
    return (
        f"# AI conversation log: {label}\n\n"
        f"Generated {generated} from `{source.name}` by `scripts/export_ai_log.py`.\n\n"
        f"## Export summary\n\n{summary}\n\n"
        f"---\n\n{body}\n"
    )


def default_source() -> pathlib.Path | None:
    candidates = sorted(
        DEFAULT_SESSION_ROOT.glob("*/events.jsonl"), key=lambda p: p.stat().st_mtime, reverse=True
    )
    return candidates[0] if candidates else None


def main(argv: list[str]) -> int:
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument("--events", type=pathlib.Path, default=None,
                        help="Path to events.jsonl. Defaults to the most recently modified session under ~/.copilot/session-state.")
    parser.add_argument("--out", type=pathlib.Path, required=True, help="Markdown file to write.")
    parser.add_argument("--label", default="Eneba marketplace session", help="Heading label, for example 'Phase 1'.")
    parser.add_argument("--include-system", action="store_true", help="Include system prompt messages.")
    parser.add_argument("--include-reasoning", action="store_true", help="Include model reasoning text.")
    parser.add_argument("--no-redact", action="store_true", help="Do not redact secret-looking values. Keep the output private.")
    parser.add_argument("--redact-env", action="append", default=[], metavar="NAME",
                        help="Redact the exact value of environment variable NAME wherever it appears. Repeatable. "
                             "Use this for passwords that the regex rules cannot recognise, such as a bare password typed in a command.")
    args = parser.parse_args(argv)
    literals = tuple(value for name in args.redact_env if (value := os.environ.get(name)))

    source = args.events or default_source()
    if source is None or not source.is_file():
        print("No events.jsonl found. Pass --events PATH.", file=sys.stderr)
        return 1

    events = load_events(source)
    body, counts = render(events, not args.no_redact, args.include_system, args.include_reasoning, literals)
    args.out.parent.mkdir(parents=True, exist_ok=True)
    args.out.write_text(build_document(body, counts, source, args.label), encoding="utf-8")
    print(f"wrote {args.out} from {len(events)} events: {counts}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main(sys.argv[1:]))
