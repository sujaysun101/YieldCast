import sys; sys.path.insert(0, "tools")
import pytest
from show_notes import Segment, format_timestamp, build_outline, total_runtime, speakers_index

SEGS = [Segment("Deep dive", 3661, "core topic", ("Ana", "Bo")),
        Segment("Intro", 0, "welcome", ("Ana",)),
        Segment("News", 125, "", ("Bo",))]

def test_timestamp():
    assert format_timestamp(0) == "0:00"
    assert format_timestamp(125) == "2:05"
    assert format_timestamp(3661) == "1:01:01"
    with pytest.raises(ValueError):
        format_timestamp(-1)

def test_outline_sorted_and_formatted():
    out = build_outline(SEGS)
    assert out[0] == "0:00 - Intro (Ana): welcome"
    assert out[1] == "2:05 - News (Bo)"
    assert out[2].startswith("1:01:01 - Deep dive")

def test_runtime_and_speakers():
    assert total_runtime(SEGS) == 3661
    assert total_runtime([]) == 0
    assert speakers_index(SEGS) == {"Ana": ["Intro", "Deep dive"], "Bo": ["News", "Deep dive"]}
