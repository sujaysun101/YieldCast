
import unittest,sys; sys.path.insert(0,"tools")
from chapters import parse_ts, validate_chapters
class T(unittest.TestCase):
 def test_parse(self): self.assertEqual(parse_ts("02:30"),150); self.assertEqual(parse_ts("1:02:03"),3723)
 def test_validate(self):
  self.assertEqual(validate_chapters([("intro","00:00"),("main","05:00")]),[])
  self.assertEqual(len(validate_chapters([("a","05:00"),("b","04:00")])),1)
if __name__=="__main__": unittest.main()
