import unittest
from visual_screen import reconstruct

class HyperlinkTest(unittest.TestCase):
    def test_osc8(self):
        result = reconstruct("\x1b]8;;https://example.com\x1b\\main\x1b]8;;\x1b\\\n", 8)
        self.assertTrue(result["reliable"])
        self.assertEqual(result["implicit_wraps"], 0)
        self.assertEqual(result["rows"][0]["text"], "main")
        self.assertEqual(result["rows"][0]["cells"][0]["hyperlink"], "https://example.com")

if __name__ == "__main__":
    unittest.main()
