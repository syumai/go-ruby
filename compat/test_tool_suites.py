import unittest

from tool_suites import check


class ToolResultsTest(unittest.TestCase):
    def test_rubygems(self):
        pending = "Pending: test_add_file_signer(TestGemPackageTarWriter): openssl is missing"
        summary = ("518 tests, 2997 assertions, 0 failures, 0 errors, "
                   "1 pendings, 0 omissions, 0 notifications")
        log = pending + "\n" + summary
        self.assertEqual(check("rubygems", log)["pending"], 1)
        self.assertEqual(check("rubygems", summary.replace("1 pendings", "0 pendings"))["pending"], 0)
        for bad in (summary, log.replace("518", "517"), log.replace("2997", "0"),
                    log.replace("0 errors", "1 errors"), log.replace("0 omissions", "1 omissions"),
                    log.replace("1 pendings", "2 pendings"), log.replace("signer", "other")):
            with self.subTest(log=bad), self.assertRaises(ValueError):
                check("rubygems", bad)

    def test_bundler(self):
        good = "438 examples, 0 failures"
        self.assertEqual(check("bundler", good)["tests"], 438)
        for bad in ("", good + "\n" + good, "437 examples, 0 failures",
                    "438 examples, 1 failure", good + ", 1 pending"):
            with self.subTest(log=bad), self.assertRaises(ValueError):
                check("bundler", bad)
