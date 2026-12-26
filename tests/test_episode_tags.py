import sys, unittest
sys.path.insert(0, "tools")
from episode_tags import suggest_tags, tag_counts

class T(unittest.TestCase):
    def test_suggest(self):
        self.assertEqual(suggest_tags("How a founder raised a seed round", "venture notes"), ["startups"])
        self.assertEqual(suggest_tags("LLM model talk", "ai and neural nets"), ["ai"])
    def test_tiebreak_and_limit(self):
        tags = suggest_tags("ai startup hardware", "", max_tags=2)
        self.assertEqual(tags, ["ai", "hardware"])
        self.assertEqual(suggest_tags("cooking at home"), [])
    def test_counts(self):
        eps = [("ai models", ""), ("ai chips and a robot", "")]
        self.assertEqual(tag_counts(eps), {"ai": 2, "hardware": 1})

if __name__ == "__main__":
    unittest.main()
