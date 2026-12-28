import tempfile
import unittest
from pathlib import Path

from check import compare, read


class CoverageTest(unittest.TestCase):
    def test_regression(self):
        for actual in [{}, {"rack": (99, 1)}, {"rack": (100, 2)}]:
            with (
                self.subTest(actual=actual),
                self.assertRaisesRegex(SystemExit, "rack"),
            ):
                compare({"rack": (100, 1)}, actual)

    def test_invalid_reports(self):
        valid = "| [rack](rack.txt) | 10 | 20 | 0 | 0 | 1 |\n"
        with tempfile.TemporaryDirectory() as root:
            report = Path(root) / "summary.md"
            report.write_text(valid)
            self.assertEqual(read(report), {"rack": (10, 1)})
            for data in [
                "",
                valid * 2,
                valid.replace("20", "0"),
                valid.replace("10", "1"),
                valid.replace("| 0 | 0 |", "| 1 | 0 |"),
                valid.replace("| 0 | 0 |", "| 0 | 1 |"),
            ]:
                report.write_text(data)
                with self.subTest(data=data), self.assertRaises(ValueError):
                    read(report)
