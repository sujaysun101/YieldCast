"""Timestamped thesis brief validator and Markdown/JSON exporter for Cask."""

from __future__ import annotations

import json
import re
from dataclasses import dataclass, asdict
from typing import Iterable

_TS_RE = re.compile(r"^(?:(\d{1,2}):)?(\d{1,2}):(\d{2})$")


def parse_timestamp(ts: str) -> int:
    """Convert MM:SS or HH:MM:SS to total seconds."""
    m = _TS_RE.match(ts.strip())
    if not m:
        raise ValueError(f"invalid timestamp format: {ts!r}")
    hours = int(m.group(1) or 0)
    minutes = int(m.group(2))
    seconds = int(m.group(3))
    if minutes >= 60 or seconds >= 60:
        raise ValueError(f"timestamp out of range: {ts!r}")
    return hours * 3600 + minutes * 60 + seconds


@dataclass(frozen=True)
class ThesisClaim:
    timestamp: str
    speaker: str
    claim: str
    evidence_quote: str


def validate_brief(claims: Iterable[ThesisClaim], duration_seconds: int) -> list[str]:
    """Validate monotonicity, episode bounds, and non-empty quote grounding."""
    if duration_seconds <= 0:
        raise ValueError("duration_seconds must be positive")
    errors: list[str] = []
    prev_sec = -1
    for idx, c in enumerate(claims):
        try:
            sec = parse_timestamp(c.timestamp)
        except ValueError as exc:
            errors.append(f"claim[{idx}]: {exc}")
            continue
        if sec > duration_seconds:
            errors.append(f"claim[{idx}]: timestamp {c.timestamp} exceeds episode duration")
        if sec < prev_sec:
            errors.append(f"claim[{idx}]: timestamp {c.timestamp} is out of chronological order")
        if not c.speaker.strip():
            errors.append(f"claim[{idx}]: missing speaker")
        if not c.claim.strip():
            errors.append(f"claim[{idx}]: missing claim text")
        if not c.evidence_quote.strip():
            errors.append(f"claim[{idx}]: missing transcript evidence_quote")
        prev_sec = sec
    return errors


def export_markdown(title: str, claims: Iterable[ThesisClaim]) -> str:
    lines = [f"# {title}", ""]
    for c in claims:
        lines.append(f"- **`[{c.timestamp}]` {c.speaker}**: {c.claim}")
        lines.append(f"  > {c.evidence_quote}")
    return "\n".join(lines) + "\n"


def export_json(title: str, claims: Iterable[ThesisClaim]) -> str:
    return json.dumps({"title": title, "claims": [asdict(c) for c in claims]}, indent=2)
