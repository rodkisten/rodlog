import unittest
from visual_screen import reconstruct

class ScreenTest(unittest.TestCase):
    def test_wrap(self):
        result = reconstruct("\x1b[31mabc界d\x1b[0m\r\n", 4)
        self.assertEqual([r["text"] for r in result["rows"]], ["abc", "界d"])
        self.assertEqual(result["implicit_wraps"], 1)
        self.assertEqual(result["rows"][1]["cells"][0]["sgr"], "\x1b[31m")
    def test_controls(self):
        self.assertFalse(reconstruct("a\rB", 40)["reliable"])
    def test_exact_width(self):
        self.assertEqual(reconstruct("abcd\r\n", 4)["physical_rows"], 1)

if __name__ == "__main__":
    unittest.main()
