import io
import json
import subprocess
from unittest.mock import patch
from pathlib import Path
import tempfile
import unittest

from gem_report import checklist, format_row

from gem_suites import RELEASES, loaded_all, rbs_batches, run_rbs, summary


class UpstreamReports(unittest.TestCase):
    def test_release_set(self):
        self.assertEqual(set(RELEASES), set(
            "date bigdecimal json io-console openssl prism rbs msgpack nio4r ffi bootsnap nokogiri sqlite3".split()))
        for repo, tag, pattern, sha, count in RELEASES.values():
            self.assertRegex(sha, r"^[a-f0-9]{64}$")
            self.assertTrue(tag.startswith("v"))
            self.assertGreater(int(count), 0)

    def test_test_unit(self):
        self.assertEqual(summary("9 tests, 6 assertions, 2 failures, 6 errors, 3 pendings, 4 omissions, 0 notifications"),
                         dict(tests=9, assertions=6, failures=2, errors=6, pending=3, skipped=4))

    def test_rspec(self):
        self.assertEqual(summary("12 examples, 1 failure, 2 pending"),
                         dict(tests=12, failures=1, pending=2, errors=0))
        self.assertEqual(summary("0 examples, 0 failures, 3 errors occurred outside of examples")["errors"], 3)

    def test_incomplete_load(self):
        line = "3 runs, 5 assertions, 0 failures, 0 errors, 0 skips"
        args = ("nokogiri", "load", 101, "test/**/test_*.rb")
        self.assertFalse(loaded_all(line, *args))
        self.assertTrue(loaded_all("UPSTREAM_LOADED nokogiri load 101\n" + line, *args))
        self.assertFalse(loaded_all("0 examples, 0 failures, 3 errors occurred outside of examples",
                                    "nio4r", "link", 3, "spec/**/*_spec.rb"))

    def test_rbs_partition(self):
        special = ["test/stdlib/" + s + "_test.rb" for s in ("CGI-escape", "Encoding", "Ractor")]
        files = special + [f"test/stdlib/socket/{n}_test.rb" for n in range(17)] + ["test/a_test.rb"]
        batches = list(rbs_batches(files))
        self.assertEqual(sorted(files), sorted(p for batch in batches for p in batch))
        for name in special:
            self.assertIn([name], batches)
        self.assertTrue(all(1 <= len(batch) <= 8 for batch in batches))

    def test_rbs_incomplete_batch(self):
        def execute(args, stdout, **kwargs):
            if args[-1] == "test/a_test.rb":
                raise subprocess.TimeoutExpired(args, 1)
            stdout.write(b"UPSTREAM rbs 4.4.1 link 1 /gruby_entry_abc.rb\n"
                         b"UPSTREAM_LOADED rbs link 1\n"
                         b"2 tests, 3 assertions, 0 failures, 0 errors, 0 pendings, 0 omissions, 0 notifications\n")
            return subprocess.CompletedProcess(args, 0)

        with tempfile.TemporaryDirectory() as tmp, patch("subprocess.run", execute):
            root = Path(tmp)
            (root / "test/stdlib").mkdir(parents=True)
            (root / "test/a_test.rb").touch()
            (root / "test/stdlib/Encoding_test.rb").touch()
            row = dict(mode="link", version="4.4.1", files=2, max_memory=1 << 30)
            run_rbs(row, root, "test/**/*_test.rb", "app", io.BytesIO(), 1)
            self.assertFalse(row["passed"])
            self.assertFalse(row["loaded_all"])
            self.assertEqual(row["exit"], 124)
            self.assertEqual(row["summarized_files"], 1)
            self.assertEqual(row["tests"], 2)
            self.assertIn("1/2 ファイル集計", format_row(dict(row, native=True)))

    def test_checklist(self):
        self.assertEqual(format_row(None), "未実行")
        self.assertEqual(format_row({"native": True}), "集計前に停止")
        with tempfile.TemporaryDirectory() as tmp:
            directory = Path(tmp)
            path = directory / "date.json"
            _, tag, _, sha, count = RELEASES["date"]
            row = dict(gem="date", version=tag[1:], sha256=sha, files=int(count),
                       mode="link", native=True, loaded_all=True, exit=0, tests=1, passed=True,
                       failures=0, errors=0, skipped=0)
            path.write_text(json.dumps([row]))
            self.assertIn("[ ] date", "\n".join(checklist(directory)))
            path.write_text(json.dumps([row, dict(row, mode="load")]))
            self.assertIn("[x] date", "\n".join(checklist(directory)))
            for change in (dict(skipped=1), dict(pending=1), dict(loaded_all=False),
                           dict(native=False), dict(exit=1), dict(tests=0), dict(errors=1)):
                with self.subTest(change=change):
                    path.write_text(json.dumps([row, dict(row, mode="load", **change)]))
                    self.assertIn("[ ] date", "\n".join(checklist(directory)))
            path.write_text(json.dumps([row, row]))
            with self.assertRaises(ValueError):
                list(checklist(directory))

    def test_minitest(self):
        line = "465 runs, 528 assertions, 28 failures, 135 errors, 44 skips"
        self.assertEqual(summary(line), dict(tests=465, assertions=528, failures=28, errors=135, skipped=44))
        self.assertEqual(summary(line + "\n" + line), {})
        self.assertEqual(summary("Loaded suite -e\nStarted\nwasm trap"), {})
