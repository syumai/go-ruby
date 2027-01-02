import io
import json
import subprocess
from unittest.mock import patch
from pathlib import Path
import tempfile
import unittest

from gem_report import checklist, compare_cases, format_row, minitest_problems, unit_problems, regressions, rspec_problems, verbose_cases

from gem_suites import RELEASES, loaded_all, merge_test_pins, native_entry, rbs_batches, run, run_batches, summary


class UpstreamReports(unittest.TestCase):
    def test_unresolved_requires_named_skips_and_counts_by_status(self):
        from gem_report import unresolved_cases
        row = dict(tests=2, skipped=1)
        text = "  1) Skipped:\nSuite#test_one [/test/example.rb:42]:\nrequires feature\n"
        self.assertEqual(unresolved_cases("bootsnap", text, row),
                         {"Suite#test_one": ("Skipped", "requires feature")})
        for invalid in ("", text * 2, text.replace("Skipped", "Failure")):
            with self.assertRaises(ValueError):
                unresolved_cases("bootsnap", invalid, row)

    def test_unresolved_preserves_reasons(self):
        from gem_report import unresolved_cases
        self.assertEqual(unresolved_cases("rbs", "Omission: no VM [test_a(Suite)]\n",
                                          dict(tests=1, skipped=1)),
                         {"test_a(Suite)": ("Omission", "no VM")})
        self.assertEqual(unresolved_cases("msgpack", "Pending:\n  1) example\n     # pending reason\n",
                                          dict(tests=1, failures=0, pending=1)),
                         {"example": ("Pending", "pending reason")})

    def test_ffi_fixture_uses_guest_cpu(self):
        from ffi_fixture import fixture_args
        for cpu in ("wasm32", "wasm64"):
            with patch("subprocess.check_output", return_value=cpu + "-wasi") as probe:
                self.assertEqual(fixture_args("gruby", 30), ["CPU=" + cpu, "OS=wasi"])
                probe.assert_called_once_with(["gruby", "-e", "print RUBY_PLATFORM"],
                                              text=True, timeout=30)
        with patch("subprocess.check_output", return_value="arm64-darwin"):
            with self.assertRaises(ValueError):
                fixture_args("gruby", 30)

    def test_guest_platform_per_vm(self):
        from gem_report import audit_vm
        text = ("UPSTREAM date 3.7.1 link 1 /gruby_entry_test.rb\n"
                "UPSTREAM_LOADED date link 1\n"
                "1 runs, 2 assertions, 0 failures, 0 errors, 0 skips\n")
        row = dict(gem="date", version="3.7.1", mode="link", native=True,
                   loaded_all=True, **summary(text))
        marker = "UPSTREAM_PLATFORM wasm64-wasi\n"
        audit_vm(row, row, marker + text, "*", 1, "wasm64-wasi")
        for prefix in ("", marker * 2, "UPSTREAM_PLATFORM wasm32-wasi\n"):
            with self.assertRaisesRegex(ValueError, "platform"):
                audit_vm(row, row, prefix + text, "*", 1, "wasm64-wasi")

    def test_suite_specific_versions(self):
        with tempfile.TemporaryDirectory() as tmp:
            base, suite = Path(tmp) / "shared", Path(tmp) / "suite"
            base.write_bytes(b"one 1 abc\ntwo 2 def")
            suite.write_bytes(b"one 3 xyz\nthree 1 uvw\n")
            self.assertEqual(merge_test_pins(base, suite), b"one 3 xyz\ntwo 2 def\nthree 1 uvw\n")
            suite.write_bytes(b"one 3 xyz\none 4 uvw\n")
            with self.assertRaisesRegex(ValueError, "duplicate test dependency"):
                merge_test_pins(base, suite)

    def test_ffi_companion_origin(self):
        marker = "UPSTREAM ffi 1.17.4 link 37 "
        entry = "/gruby_entry_abc.rb"
        log = f"{marker}{entry}\nUPSTREAM_NATIVE ffi __bound_call {entry}\n"
        self.assertFalse(native_entry(log, "ffi", marker))
        log += "UPSTREAM_NATIVE ffi EmbedTest.testfunc "
        self.assertFalse(native_entry(log + "/gruby_entry_other.rb", "ffi", marker))
        self.assertTrue(native_entry(log + entry, "ffi", marker))

    def test_failed_build_never_runs_ffi_diagnostics(self):
        with tempfile.TemporaryDirectory() as tmp:
            report = Path(tmp)
            vendor = report / "vendor"
            vendor.mkdir()
            with (patch("gem_suites.REPORT", report),
                  patch("gem_suites.prepare", return_value=("1.17.4", "*.rb", 37)),
                  patch("ffi_fixture.build", return_value="bindings"),
                  patch("gem_suites.isolate_ffi") as diagnose,
                  patch("gem_suites.subprocess.run", side_effect=[
                      None, subprocess.CalledProcessError(1, "link"),
                      subprocess.CalledProcessError(1, "load")])):
                rows = run("ffi", vendor, 60, isolate=True)
            self.assertEqual([r["mode"] for r in rows], ["link", "load"])
            self.assertTrue(all("error" in r and not r["passed"] for r in rows))
            diagnose.assert_not_called()

    def test_minitest_problems(self):
        log = ("  1) Failure:\nTest::XML#test_one [/test/xml.rb:4]:\n"
               "  2) Error:\nTest::Reader#test_two:\n")
        row = dict(tests=3, failures=1, errors=1, skipped=1)
        self.assertEqual(minitest_problems(log, row),
                         {"Test::XML#test_one": "Failure", "Test::Reader#test_two": "Error"})
        with self.assertRaises(ValueError):
            minitest_problems(log + log, row)
        with self.assertRaises(ValueError):
            minitest_problems(log, dict(row, failures=2))

    def test_unit_problems(self):
        log = ("Error: test_file(DirTest): Errno::EBADF: 4\n"
               "Failure: test_case(RBS::Unit):\n"
               "Omission: skipped [test_missing(RBS::Unit)]\n")
        row = dict(tests=10, errors=1, failures=1, skipped=1)
        problems = unit_problems(log, row)
        # Test::Unit also prints the assertion location on a separate line.
        separate = log.replace("test_case(RBS::Unit):", "test_case(RBS::Unit)\n/test/unit.rb:42")
        self.assertEqual(unit_problems(separate, row), problems)
        with self.assertRaisesRegex(ValueError, "disagree"):
            unit_problems(separate.replace("Unit)\n/test", "Unit) suffix\n/test"), row)
        self.assertEqual(problems, {"test_file(DirTest)": "Error",
                                    "test_case(RBS::Unit)": "Failure",
                                    "test_missing(RBS::Unit)": "Omission"})
        with self.assertRaisesRegex(ValueError, "duplicate"):
            unit_problems(log + log, row)
        with self.assertRaisesRegex(ValueError, "disagree"):
            unit_problems(log, dict(row, pending=1))

    def test_nokogiri_nested_suite(self):
        name = "Nokogiri::XML::NodeSet::#[]#test_0001_slice with range"
        log = f"{name} = 0.02 s = S\n"
        self.assertEqual(verbose_cases("nokogiri", log, dict(tests=1, skipped=1)), {name: "S"})
        with self.assertRaises(ValueError):
            verbose_cases("nokogiri", log, dict(tests=2, skipped=1))

    def test_verbose_cases(self):
        log = "OpenSSL::TestCipher: \n  test_1: .: (0.1)\n  test_2: O\n"
        row = dict(tests=2, skipped=1)
        checks = verbose_cases("openssl", log, row)
        self.assertEqual(checks, {"OpenSSL::TestCipher#test_1": ".", "OpenSSL::TestCipher#test_2": "O"})
        with self.assertRaisesRegex(ValueError, "duplicate"):
            verbose_cases("openssl", log + log, row)
        with self.assertRaisesRegex(ValueError, "disagree"):
            verbose_cases("openssl", log, dict(tests=2, errors=1))
        with self.assertRaisesRegex(ValueError, "disagree"):
            verbose_cases("bootsnap", "195 runs", dict(tests=195))

    def test_changed_cases_with_equal_totals(self):
        before = "Cache#test_a = 0.10 s = .\nCache#test_b = 0.11 s = S"
        after = "Cache#test_b = 0.10 s = .\nCache#test_a = 0.11 s = S"
        row = dict(tests=2, skipped=1)
        a = verbose_cases("bootsnap", before, row)
        b = verbose_cases("bootsnap", after, row)
        self.assertEqual(verbose_cases("sqlite3", after, row), b)
        with self.assertRaises(ValueError):
            verbose_cases("sqlite3", after, dict(tests=2, skipped=0))
        self.assertEqual(list(compare_cases(a, b)), ["previously passed Cache#test_a -> S"])
        self.assertEqual(list(compare_cases(a, {"Cache#test_a": "."})), ["missing Cache#test_b"])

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

    def test_rspec_requires_all_files_and_no_load_errors(self):
        args = ("nio4r", "link", 8, "spec/**/*_spec.rb")
        line = "114 examples, 5 failures, 1 pending"
        visited = "UPSTREAM_VISITED nio4r link 8\n"
        self.assertFalse(loaded_all(line, *args))
        self.assertTrue(loaded_all(visited + line, *args))
        self.assertFalse(loaded_all(visited.replace("8", "7") + line, *args))
        self.assertFalse(loaded_all(visited * 2 + line, *args))
        self.assertFalse(loaded_all(visited + "0 examples, 0 failures, 3 errors occurred outside of examples", *args))

    def test_rbs_partition(self):
        special = ["test/stdlib/" + s + "_test.rb" for s in ("CGI-escape", "Encoding", "Ractor", "constants")]
        files = special + [f"test/stdlib/socket/{n}_test.rb" for n in range(17)] + ["test/a_test.rb"]
        batches = list(rbs_batches(files))
        self.assertEqual(sorted(files), sorted(p for batch in batches for p in batch))
        for name in special:
            self.assertIn([name], batches)
        self.assertTrue(all(1 <= len(batch) <= 8 for batch in batches))

    def test_sqlite3_files(self):
        from gem_report import audit_run
        from gem_suites import REQUIRED_BINDINGS
        row = dict(gem="sqlite3", mode="load", version="2.12.0", files=2,
                   max_memory=3 << 30, seed=60866)
        origin = "/gruby_entry_fixture.rb"
        calls = []

        def execute(args, stdout, env, **kwargs):
            calls.append(args[5])
            self.assertEqual(args[6:], ["--verbose", "--seed", "60866"])
            self.assertEqual(env["GRUBY_MAX_MEMORY"], str(3 << 30))
            lines = [f"UPSTREAM_NATIVE sqlite3 {key} {origin}" for key in REQUIRED_BINDINGS["sqlite3"]]
            lines.extend(["UPSTREAM_PLATFORM wasm64-wasi", f"UPSTREAM sqlite3 2.12.0 load 1 {origin}",
                          "UPSTREAM_LOADED sqlite3 load 1", f"X#test_{len(calls)} = 0.01 s = .",
                          "1 runs, 2 assertions, 0 failures, 0 errors, 0 skips"])
            stdout.write(("\n".join(lines) + "\n").encode())
            return subprocess.CompletedProcess(args, 0)

        with tempfile.TemporaryDirectory() as tmp, patch("subprocess.run", execute):
            root = Path(tmp)
            (root / "test").mkdir()
            for f in ["test_b.rb", "test_a.rb"]:
                (root / "test" / f).touch()
            log = io.BytesIO()
            pattern = "test/**/test_*.rb"
            run_batches(row, root, pattern, "app", log, 1)
            self.assertEqual(calls, ["test/test_a.rb", "test/test_b.rb"])
            self.assertTrue(row["passed"])
            text = log.getvalue().decode()
            audit_run(row, text, pattern, "wasm64-wasi")
            with self.assertRaisesRegex(ValueError, "duplicate example"):
                audit_run(row, text.replace("X#test_2", "X#test_1"), pattern, "wasm64-wasi")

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
            for jobs in (1, 2):
                row = dict(gem="rbs", mode="link", version="4.4.1", files=2, max_memory=1 << 30)
                run_batches(row, root, "test/**/*_test.rb", "app", io.BytesIO(), 1, jobs)
                self.assertFalse(row["passed"])
                self.assertFalse(row["loaded_all"])
                self.assertEqual(row["exit"], 124)
                self.assertEqual(row["summarized_files"], 1)
                self.assertEqual(row["tests"], 2)
                self.assertIn("1/2 ファイル集計", format_row(dict(row, native=True)))
                self.assertEqual([b["exit"] for b in row["batches"]], [124, 0])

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

    def test_regression_report(self):
        row = dict(native=True, loaded_all=True, tests=10, failures=1, errors=0,
                   pending=0, skipped=0, exit=1, passed=False)
        baseline = "| [ ] demo 1 | 10 / 1 / 0 / 0 / 0 | 10 / 1 / 0 / 0 / 0 |"
        modes = {"link": row, "load": row.copy()}
        with patch("gem_report.read_reports", return_value=[("demo", "1", modes)]):
            self.assertEqual(list(regressions(None, baseline)), [])
            modes["load"].update(tests=9, failures=2, skipped=1, loaded_all=False)
            self.assertEqual(list(regressions(None, baseline)), [
                "demo 1 load: incomplete suite", "demo 1 load: tests 10 -> 9",
                "demo 1 load: failures 1 -> 2", "demo 1 load: skipped 0 -> 1",
            ])
            del modes["load"]
            self.assertEqual(list(regressions(None, baseline)), ["demo 1 load: missing native result"])

    def test_late_batch_crash_after_summary(self):
        baseline = "| [ ] demo 1 | 10 / 1 / 0 / 0 / 0 | 10 / 1 / 0 / 0 / 0 |"
        row = dict(native=True, loaded_all=True, tests=10, failures=1, exit=1,
                   batches=[dict(exit=1, failures=1), dict(exit=-6, failures=0)])
        self.assertIn("異常終了", format_row(row))
        modes = {"link": row, "load": dict(row, batches=[dict(exit=1, failures=1)])}
        with patch("gem_report.read_reports", return_value=[("demo", "1", modes)]):
            self.assertEqual(list(regressions(None, baseline)), ["demo 1 link: abnormal exit"])

    def test_minitest(self):
        line = "465 runs, 528 assertions, 28 failures, 135 errors, 44 skips"
        self.assertEqual(summary(line), dict(tests=465, assertions=528, failures=28, errors=135, skipped=44))
        self.assertEqual(summary(line + "\n" + line), {})
        self.assertEqual(summary("Loaded suite -e\nStarted\nwasm trap"), {})

    def test_audit_requires_matching_raw_evidence_for_both_modes(self):
        from gem_report import audit
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            rows = []
            for mode in ("link", "load"):
                rows.append(dict(gem="sample", version="1", sha256="abc", files=1, mode=mode,
                                 native=True, loaded_all=True, exit=0, tests=2, assertions=2,
                                 failures=0, errors=0, skipped=1, passed=False))
                (root / f"sample.{mode}.log").write_text(
                    f"UPSTREAM sample 1 {mode} 1 /gruby_entry_extension\n"
                    f"UPSTREAM_LOADED sample {mode} 1\n"
                    "2 runs, 2 assertions, 0 failures, 0 errors, 1 skips\n")
            report = root / "sample.json"
            report.write_text(json.dumps(rows))
            with patch("gem_report.RELEASES", {"sample": ("repo", "v1", "test/*", "abc", "1")}):
                self.assertEqual(len(list(audit(root))), 1)
                (root / "sample.buildlog").write_text("Verified sample upstream sources: 4 unchanged files\n")
                self.assertEqual(list(audit(root)), [])
                rows[0].update(skipped=0, passed=True)
                report.write_text(json.dumps(rows))
                (root / "sample.load.log").write_text((root / "sample.link.log").read_text())
                issues = list(audit(root))
                self.assertEqual(len(issues), 2)
                self.assertIn("summary disagrees", issues[0])
                self.assertIn("missing native entry", issues[1])

    def test_audit_rejects_repeated_rbs_files(self):
        from gem_report import audit_run
        batch = dict(paths=["a.rb"], exit=0)
        row = dict(gem="rbs", mode="link", files=2, summarized_files=2,
                   batches=[batch, batch], exit=0)
        with self.assertRaisesRegex(ValueError, "duplicate suite"):
            audit_run(row, "BATCH a.rb\nBATCH a.rb\n", "test/*")

    def test_native_bindings_share_one_origin(self):
        from gem_suites import native_entry
        marker = "UPSTREAM nokogiri 1.20.0 load 101 "
        origin = "/gruby_entry_" + "a" * 64 + ".rb"
        lines = [marker + origin] + [
            f"UPSTREAM_NATIVE nokogiri {name} {origin}"
            for name in ("document_size", "xpath", "xpath_functions", "stylesheet", "stylesheet_functions",
                         "html5_document", "html5_output", "schema_check", "schema_include", "schema_import")
        ]
        self.assertTrue(native_entry("\n".join(lines), "nokogiri", marker))
        for bad in (lines[:-1], lines + lines[:1], lines + lines[-1:],
                    lines[:-1] + [lines[-1].replace("aa", "bb")]):
            self.assertFalse(native_entry("\n".join(bad), "nokogiri", marker))

    def test_openssl_ec_and_hpke_origins(self):
        from gem_suites import native_entry
        marker = "UPSTREAM openssl 4.1.0 link 36 "
        origin = "/gruby_entry_" + "a" * 64 + ".rb"
        common = [marker + origin] + [
            f"UPSTREAM_NATIVE openssl {name} {origin}"
            for name in ("__crl", "__revoked", "__store_verify", "__pkcs12", "__ocsp", "__ocsp_constants", "__pkcs7", "__pkcs7_constants", "__spki")
        ]
        ec = "__ec_field __ec_point __ec_operation __ec_check __ec_curves"
        both = ec + " __hpke_setup __hpke"
        for version, methods in (("3.0.0", ec), ("3.2.0", both), ("3.10.1", both)):
            lines = common + [f"UPSTREAM_OPENSSL OpenSSL {version} / OpenSSL 3.5.10"]
            binding = f"UPSTREAM_OPENSSL_BINDINGS {methods} {origin}"
            self.assertTrue(native_entry("\n".join(lines + [binding]), "openssl", marker))
            for method in ("__ocsp", "__ocsp_constants", "__pkcs7", "__pkcs7_constants", "__spki"):
                missing = [line for line in lines if f" {method} " not in line]
                self.assertFalse(native_entry("\n".join(missing + [binding]), "openssl", marker))
            for bad in ([], [binding] * 2, [binding.replace("__ec_field ", "")],
                        [binding.replace(origin, "/other.rb")],
                        [binding.replace(methods, both if methods == ec else ec)]):
                self.assertFalse(native_entry("\n".join(lines + bad), "openssl", marker))

        session = f"UPSTREAM_OPENSSL_SESSION __session __tls_events __tls_cache __tls_cached_open __dtls_open {origin}"
        suite = "    OpenSSL::TestDTLS: "
        def has_dtls(*extra):
            return native_entry("\n".join(lines + [binding, *extra]), "openssl", marker)

        self.assertTrue(has_dtls(session, suite))
        self.assertFalse(has_dtls(session))
        self.assertFalse(has_dtls(suite))
        self.assertFalse(has_dtls(session, session, suite))
        self.assertFalse(has_dtls(session.replace("__dtls_open ", ""), suite))
        self.assertFalse(has_dtls(session.replace(origin, "/other.rb"), suite))

    def test_rspec_problems(self):
        log = ("Pending: (expected)\n  1) callback in a fork\n"
               "Failures:\n  1) callback with GC\n     Failure/Error: raise\n"
               "Finished in 1 second\n")
        row = dict(tests=12, failures=1, pending=1, errors=0)
        self.assertEqual(rspec_problems(log, row),
                         {"callback in a fork": "Pending", "callback with GC": "Failure"})
        for invalid in (log + log, log.split("Failures:")[0]):
            with self.assertRaises(ValueError):
                rspec_problems(invalid, row)
        with self.assertRaises(ValueError):
            rspec_problems(log, dict(row, errors=1))

    def test_parallel_modes_use_separate_executables_and_logs(self):
        from threading import Barrier
        built = Barrier(2)

        def command(argv, **options):
            if argv[1] == "ext":
                return
            if argv[1] == "build":
                argv[-1].write_text(options["env"]["GRUBYNATIVE"])
                built.wait(timeout=5)
                return
            binary, name, version, mode, _ = argv
            self.assertEqual(binary.read_text(), mode)
            options["stdout"].write((
                f"UPSTREAM {name} {version} {mode} 1 /gruby_entry_test\n"
                f"UPSTREAM_LOADED {name} {mode} 1\n"
                "1 runs, 2 assertions, 0 failures, 0 errors, 0 skips\n"
            ).encode())
            return subprocess.CompletedProcess(argv, 0)

        with tempfile.TemporaryDirectory() as tmp:
            report = Path(tmp)
            vendor = report / "vendor"
            vendor.mkdir()
            with (patch("gem_suites.REPORT", report),
                  patch("gem_suites.prepare", return_value=("3.7.1", "test/*", 1)),
                  patch("gem_suites.subprocess.run", side_effect=command)):
                rows = run("date", vendor, 60, parallel_modes=True)
            self.assertEqual([r["mode"] for r in rows], ["link", "load"])
            self.assertTrue(all(r["passed"] for r in rows))
