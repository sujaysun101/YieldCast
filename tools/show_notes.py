"""Show notes outline builder from segments."""
from dataclasses import dataclass

@dataclass
class Segment:
    title: str
    start_seconds: int
    summary: str = ""
    speakers: tuple = ()

def format_timestamp(seconds):
    if seconds < 0:
        raise ValueError("seconds must be >= 0")
    h, rem = divmod(int(seconds), 3600)
    m, s = divmod(rem, 60)
    return f"{h}:{m:02d}:{s:02d}" if h else f"{m}:{s:02d}"

def sorted_segments(segments):
    return sorted(segments, key=lambda s: (s.start_seconds, s.title))

def build_outline(segments):
    lines = []
    for seg in sorted_segments(segments):
        line = f"{format_timestamp(seg.start_seconds)} - {seg.title}"
        if seg.speakers:
            line += f" ({', '.join(seg.speakers)})"
        if seg.summary:
            line += f": {seg.summary}"
        lines.append(line)
    return lines

def total_runtime(segments):
    if not segments:
        return 0
    return max(s.start_seconds for s in segments)

def speakers_index(segments):
    idx = {}
    for seg in sorted_segments(segments):
        for sp in seg.speakers:
            idx.setdefault(sp, []).append(seg.title)
    return {k: idx[k] for k in sorted(idx)}
