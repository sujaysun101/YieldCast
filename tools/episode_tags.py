"""Episode tag suggester from title/description keywords."""

TAG_KEYWORDS = {
    "ai": {"ai", "llm", "model", "neural", "gpt"},
    "startups": {"startup", "founder", "fundraising", "venture", "seed"},
    "hardware": {"hardware", "chip", "robot", "drone", "sensor"},
    "careers": {"career", "job", "hiring", "interview", "resume"},
    "finance": {"finance", "investing", "stocks", "budget", "money"},
}

def suggest_tags(title, description="", max_tags=3):
    text = (title + " " + description).lower()
    words = {w.strip(".,!?;:()") for w in text.split()}
    scored = []
    for tag, keywords in TAG_KEYWORDS.items():
        hits = len(words & keywords)
        if hits:
            scored.append((tag, hits))
    scored.sort(key=lambda pair: (-pair[1], pair[0]))
    return [tag for tag, _ in scored[:max_tags]]

def tag_counts(episodes):
    counts = {}
    for title, description in episodes:
        for tag in suggest_tags(title, description, max_tags=len(TAG_KEYWORDS)):
            counts[tag] = counts.get(tag, 0) + 1
    return dict(sorted(counts.items()))
