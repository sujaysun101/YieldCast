import unittest

from tools.brief_validator import ThesisClaim, export_markdown, parse_timestamp, validate_brief


class BriefValidatorTests(unittest.TestCase):
    def test_parse_timestamp(self) -> None:
        self.assertEqual(parse_timestamp("02:15"), 135)
        self.assertEqual(parse_timestamp("1:05:30"), 3930)
        with self.assertRaises(ValueError):
            parse_timestamp("02:75")

    def test_valid_brief_and_markdown_export(self) -> None:
        claims = [
            ThesisClaim("01:10", "Host", "Margin expansion drove Q3", "Gross margin rose 400 bps."),
            ThesisClaim("12:45", "Guest", "Distribution beats features", "Channels compound over years."),
        ]
        self.assertEqual(validate_brief(claims, 1800), [])
        md = export_markdown("Episode 42", claims)
        self.assertIn("`[01:10]`", md)
        self.assertIn("Channels compound over years.", md)

    def test_detects_out_of_order_and_missing_quote(self) -> None:
        claims = [
            ThesisClaim("10:00", "Host", "First", "Quote 1"),
            ThesisClaim("05:00", "Guest", "Second", ""),
        ]
        errs = validate_brief(claims, 900)
        self.assertEqual(len(errs), 2)


if __name__ == "__main__":
    unittest.main()
