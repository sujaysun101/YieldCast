
"""Episode chapter timestamp validation."""
def parse_ts(ts):
    parts=ts.split(":")
    if len(parts)==2: m,s=parts; return int(m)*60+int(s)
    if len(parts)==3: h,m,s=parts; return int(h)*3600+int(m)*60+int(s)
    raise ValueError(f"bad timestamp: {ts}")
def validate_chapters(chapters):
    problems=[]; prev=-1
    for name,ts in chapters:
        t=parse_ts(ts)
        if t<=prev: problems.append(f"{name}: not after previous chapter")
        prev=t
    return problems
