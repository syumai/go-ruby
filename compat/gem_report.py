"""Print the checklist for one set of compat/gem_suites.py reports."""
import argparse
import csv
import json
import re
from pathlib import Path

from gem_suites import RELEASES, REPORT, loaded_all, native_entry, passed, summary


def abnormal_exit(row):
    # The aggregate exit code is the first nonzero status. An ordinary test
    # failure in one VM must not hide a later VM crash after its summary.
    return (row.get("exit") not in (0, 1)
            or (row["exit"] == 1 and not (row.get("failures") or row.get("errors")))
            or any(abnormal_exit(batch) for batch in row.get("batches", [])))


def format_row(row):
    if not row:
        return "未実行"
    if not row.get("native"):
        return "ネイティブ経路未確認"
    if "tests" not in row:
        return "集計前に停止"
    counts = " / ".join(str(row.get(k, 0)) for k in
                        ("tests", "failures", "errors", "skipped", "pending"))
    if "summarized_files" in row and row["summarized_files"] != row["files"]:
        return counts + f"（{row['summarized_files']}/{row['files']} ファイル集計）"
    if not row.get("loaded_all"):
        return counts + "（読込未完了）"
    if abnormal_exit(row):
        return counts + "（異常終了）"
    return counts


def read_reports(directory):
    for gem, (_, tag, _, sha, count) in RELEASES.items():
        path = directory / (gem + ".json")
        modes = {}
        if path.exists():
            for row in json.loads(path.read_text()):
                mode = row["mode"]
                if (row["gem"] != gem or row["version"] != tag[1:] or
                        row["sha256"] != sha or row["files"] != int(count) or
                        mode not in ("link", "load") or mode in modes):
                    raise ValueError(f"inconsistent report: {path}")
                modes[mode] = row
        yield gem, tag[1:], modes


def checklist(directory):
    yield "| Gem | link | load |"
    yield "| --- | --- | --- |"
    for gem, version, modes in read_reports(directory):
        done = len(modes) == 2 and all(r["passed"] and passed(r) for r in modes.values())
        link, load = (format_row(modes.get(m)) for m in ("link", "load"))
        yield f"| [{'x' if done else ' '}] {gem} {version} | {link} | {load} |"


def audit_run(row, text, pattern, platform=None):
    """Reconcile each native VM's raw output with the stored report."""
    gem = row["gem"]
    if "error" in row or abnormal_exit(row):
        raise ValueError("incomplete run or abnormal exit")
    if gem == "rbs" or (gem == "sqlite3" and "batches" in row):
        batches = row.get("batches", [])
        paths = [p for batch in batches for p in batch["paths"]]
        chunks = re.split(r"^BATCH ", text, flags=re.M)[1:]
        if (len(paths) != row["files"] or len(set(paths)) != len(paths)
                or row.get("summarized_files") != len(paths) or len(chunks) != len(batches)):
            raise ValueError("incomplete or duplicate suite batches")
        for batch, chunk in zip(batches, chunks):
            names, _, output = chunk.partition("\n")
            if names != " ".join(batch["paths"]):
                raise ValueError("suite batch paths disagree")
            audit_vm(row, batch, output, pattern, len(batch["paths"]), platform)
        for key in ("tests", "assertions", "failures", "errors", "pending", "skipped"):
            if key == "pending" and gem == "sqlite3":
                continue
            if sum(b[key] for b in batches) != row.get(key):
                raise ValueError(f"{gem} {key} total disagrees")
    else:
        audit_vm(row, row, text, pattern, row["files"], platform)
    if not row.get("native") or not row.get("loaded_all") or row.get("passed") != passed(row):
        raise ValueError("invalid suite status")
    if gem == "sqlite3":
        verbose_cases(gem, text, row)
    if gem == "ffi" and text.splitlines().count("testfunc() called") != 1:
        raise ValueError("missing or repeated FFI extension call")
    if gem == "ffi" and not all(token in text for token in (
            "UPSTREAM_NATIVE ffi __bound_call /", "Verified prebuilt FFI fixture ",
            "UPSTREAM_FFI_GC enabled")):
        raise ValueError("missing FFI fixture or GC evidence")
    if gem == "nio4r" and "UPSTREAM_NATIVE nio4r TLS /" not in text:
        raise ValueError("missing native TLS evidence")


def audit_vm(row, vm, text, pattern, count, platform=None):
    if platform and re.findall(r"^UPSTREAM_PLATFORM (.*)$", text, re.M) != [platform]:
        raise ValueError(f"expected exactly one VM platform marker for {platform}")
    gem, mode = row["gem"], row["mode"]
    marker = f'UPSTREAM {gem} {row["version"]} {mode} {count} '
    if (not vm.get("native") or not vm.get("loaded_all") or "error" in vm
            or not native_entry(text, gem, marker)
            or not loaded_all(text, gem, mode, count, pattern)):
        raise ValueError("missing native entry or incomplete file load")
    counts = summary(text)
    if not counts or any(vm.get(k) != v for k, v in counts.items()):
        raise ValueError("test summary disagrees with report")


def audit(directory, platform=None):
    for gem, _, modes in read_reports(directory):
        try:
            build = (directory / f"{gem}.buildlog").read_text(errors="replace")
            evidence = re.findall(r"^Verified " + re.escape(gem) +
                                  r" upstream sources: ([1-9]\d*) unchanged files$", build, re.M)
            if gem == "ffi" and not re.search(
                    r"^Verified FFI companion embed\.c [a-f0-9]{64} embed_test\.so [a-f0-9]{64}$", build, re.M):
                raise ValueError("missing FFI extension source verification")
            if len(evidence) != 1:
                raise ValueError("expected one upstream source verification")
        except (OSError, ValueError) as error:
            yield f"{gem}: {error}"
        for mode in ("link", "load"):
            try:
                text = (directory / f"{gem}.{mode}.log").read_text(errors="replace")
                audit_run(modes[mode], text, RELEASES[gem][2], platform)
            except (OSError, ValueError, KeyError) as error:
                yield f"{gem} {mode}: {error}"


def regressions(directory, baseline):
    """Compare each mode to the last reviewed table without granting a pass."""
    for gem, version, modes in read_reports(directory):
        key = f"{gem} {version}"
        rows = re.findall(r"^\| \[([x ])\] " + re.escape(key) +
                          r" \| ([^|\n]+) \| ([^|\n]+) \|$", baseline, re.M)
        if len(rows) != 1:
            yield f"{key}: missing or ambiguous baseline"
            continue
        checked, link, load = rows[0]
        for mode, cell in (("link", link), ("load", load)):
            label = f"{key} {mode}"
            row = modes.get(mode)
            if not row or not row.get("native") or "tests" not in row or "error" in row:
                yield f"{label}: missing native result"
                continue
            if checked == "x" and not (row.get("passed") and passed(row)):
                yield f"{label}: previously passed"
            match = re.fullmatch(r"(\d+) / (\d+) / (\d+) / (\d+) / (\d+)(（読込未完了）)?", cell)
            if not match:
                yield f"{label}: invalid baseline counts"
                continue
            if not match[6] and not row.get("loaded_all"):
                yield f"{label}: incomplete suite"
            if abnormal_exit(row):
                yield f"{label}: abnormal exit"
            for index, field in enumerate(("tests", "failures", "errors", "skipped", "pending"), 1):
                old, new = int(match[index]), row.get(field, 0)
                if (new < old if field == "tests" else new > old):
                    yield f"{label}: {field} {old} -> {new}"


def verbose_cases(gem, text, row):
    """Parse individual results and reconcile them with the framework summary."""
    cases = {}
    suite = None
    for line in text.splitlines():
        if gem == "openssl":
            group = re.fullmatch(r"\s*(OpenSSL::[\w:]+):\s*", line)
            if group:
                suite = group[1]
            case = re.match(r"\s+(test_.+?):\s*([.FEOP])(?:$|:)", line)
            if not case:
                continue
            if not suite:
                raise ValueError("test outside a Test::Unit suite")
            name = f"{suite}#{case[1]}"
        elif gem in ("bootsnap", "sqlite3", "nokogiri"):
            case = re.fullmatch(r"(.+#.+?) = [0-9.]+ s = ([.FES])", line)
            if not case:
                continue
            name = case[1]
        else:
            raise ValueError(f"no verbose parser for {gem}")
        if name in cases:
            raise ValueError(f"duplicate example {name}")
        cases[name] = case[2]
    outcomes = list(cases.values())
    counts = dict(tests=len(cases), failures=outcomes.count("F"), errors=outcomes.count("E"),
                  pending=outcomes.count("P"), skipped=outcomes.count("S") + outcomes.count("O"))
    if not cases or any(row.get(k, 0) != v for k, v in counts.items()):
        raise ValueError(f"verbose results disagree with summary {counts}")
    return cases


def compare_cases(before, after):
    for name, status in sorted(before.items()):
        if name not in after:
            yield f"missing {name}"
        elif status == "." and after[name] != ".":
            yield f"previously passed {name} -> {after[name]}"


def unit_problems(text, row):
    """Test::Unit names failures, errors, omissions and pending cases."""
    cases = {}
    for line in text.splitlines():
        case = re.match(r"^(Error|Failure): (.+?\([\w:]+\))(?::|$)", line)
        if not case:
            case = re.match(r"^(Omission|Pending): .*\[([^\[]+\([\w:]+\))\]$", line)
        if not case:
            continue
        if case[2] in cases:
            raise ValueError(f"duplicate example {case[2]}")
        cases[case[2]] = case[1]
    names = dict(failures="Failure", errors="Error", skipped="Omission", pending="Pending")
    counts = {k: list(cases.values()).count(v) for k, v in names.items()}
    if not row.get("tests") or any(row.get(k, 0) != v for k, v in counts.items()):
        raise ValueError(f"Test::Unit results disagree with summary {counts}")
    return cases


def minitest_problems(text, row):
    """Minitest names failures and errors but omits ordinary skips."""
    cases = {}
    for match in re.finditer(r"^ *\d+\) (Error|Failure):\n([^\n]+)", text, re.M):
        name = match[2].split(" [/test/")[0].removesuffix(":")
        if name in cases:
            raise ValueError(f"duplicate example {name}")
        cases[name] = match[1]
    counts = {key: list(cases.values()).count(kind)
              for key, kind in (("failures", "Failure"), ("errors", "Error"))}
    if not row.get("tests") or any(row.get(k, 0) != v for k, v in counts.items()):
        raise ValueError(f"Minitest results disagree with summary {counts}")
    return cases


def rspec_problems(text, row):
    """Read example descriptions from the progress formatter's summary."""
    cases = {}
    section = None
    for line in text.splitlines():
        if line.startswith("Pending:"):
            section = "Pending"
        elif line == "Failures:":
            section = "Failure"
        elif line.startswith("Finished in "):
            section = None
        elif section and (match := re.fullmatch(r"  +\d+\) (.+)", line)):
            if match[1] in cases:
                raise ValueError(f"duplicate example {match[1]}")
            cases[match[1]] = section
    if (not row.get("tests") or row.get("errors")
            or list(cases.values()).count("Failure") != row["failures"]
            or list(cases.values()).count("Pending") != row.get("pending", 0)):
        raise ValueError("RSpec results disagree with summary")
    return cases


def unresolved_cases(gem, text, row):
    """Require one named diagnostic per non-passing result, including skips."""
    cases = {}
    if gem in ("sqlite3", "bootsnap", "nokogiri"):
        for match in re.finditer(r"^ *\d+\) (Skipped|Error|Failure):\n(.+)\n(.+)", text, re.M):
            name = match[2].split(" [/test/")[0].removesuffix(":")
            if name in cases:
                raise ValueError(f"duplicate example {name}")
            cases[name] = (match[1], match[3].strip())
    elif RELEASES[gem][2].startswith("spec/"):
        for name, status in rspec_problems(text, row).items():
            detail = re.search(r"^  +\d+\) " + re.escape(name) + r"\n(.+)", text, re.M)
            cases[name] = (status, detail[1].strip(" #") if detail else "")
    else:
        lines = text.splitlines()
        for name, status in unit_problems(text, row).items():
            prefix = status + ": "
            suffix = "[" + name + "]"
            message = next(line[len(prefix):] for line in lines if line.startswith(prefix)
                           and (line.endswith(suffix) or line[len(prefix):].startswith(name + ":")))
            cases[name] = (status, message.removesuffix(suffix).removeprefix(name + ":").strip())
    keys = {"Failure": "failures", "Error": "errors", "Skipped": "skipped",
            "Omission": "skipped", "Pending": "pending"}
    totals = dict.fromkeys(keys.values(), 0)
    for status, reason in cases.values():
        if not reason:
            raise ValueError(f"missing {status} diagnostic")
        totals[keys[status]] += 1
    if not row.get("tests") or any(row.get(k, 0) != n for k, n in totals.items()):
        raise ValueError(f"incomplete diagnostics for {gem}: {totals}")
    return cases


def export_unresolved(directory, output):
    rows = []
    for gem, _, modes in read_reports(directory):
        for mode in ("link", "load"):
            log = (directory / f"{gem}.{mode}.log").read_text(errors="replace")
            cases = unresolved_cases(gem, log, modes[mode])
            rows.extend((gem, mode, name, *cases[name]) for name in sorted(cases))
    with output.open("w", newline="") as stream:
        writer = csv.writer(stream, lineterminator="\n")
        writer.writerow(("gem", "mode", "case", "status", "reason"))
        writer.writerows(rows)


def case_regressions(directory, previous):
    verbose = ("bootsnap", "openssl")

    def read(root, gem, mode, legacy=False):
        modes = next(m for g, _, m in read_reports(root) if g == gem)
        row = modes.get(mode)
        if not row or not row.get("native") or not row.get("loaded_all") or abnormal_exit(row):
            raise ValueError(f"incomplete native result in {root}")
        log = (root / f"{gem}.{mode}.log").read_text(errors="replace")
        if gem in verbose or (gem in ("sqlite3", "nokogiri") and not legacy):
            return verbose_cases(gem, log, row)
        if gem in ("nokogiri", "sqlite3"):
            return minitest_problems(log, row)
        if RELEASES[gem][2].startswith("spec/"):
            return rspec_problems(log, row)
        return unit_problems(log, row)

    for gem in RELEASES:
        if gem not in verbose and not any((root / f"{gem}.json").exists() for root in (directory, previous)):
            continue
        current = {}
        for mode in ("link", "load"):
            try:
                current[mode] = read(directory, gem, mode)
                # Older Minitest logs only identify failures and errors.
                legacy = False
                if gem in ("sqlite3", "nokogiri"):
                    log = (previous / f"{gem}.{mode}.log").read_text(errors="replace")
                    legacy = ("UPSTREAM_NATIVE sqlite3 " not in log if gem == "sqlite3"
                              else "Run options: --verbose" not in log)
                before = read(previous, gem, mode, legacy)
            except (OSError, ValueError) as error:
                yield f"{gem} {mode}: {error}"
                continue
            if legacy:
                for name, outcome in sorted(current[mode].items()):
                    if outcome in ("F", "E") and name not in before:
                        yield f"{gem} {mode}: new {outcome} for {name}"
                continue
            if gem not in verbose and gem not in ("sqlite3", "nokogiri"):
                for name in sorted(current[mode].keys() - before.keys()):
                    yield f"{gem} {mode}: new {current[mode][name]} for {name}"
                continue
            for problem in compare_cases(before, current[mode]):
                yield f"{gem} {mode}: {problem}"
        if len(current) == 2:
            for name in sorted(current["link"].keys() | current["load"].keys()):
                if current["link"].get(name) != current["load"].get(name):
                    yield f"{gem} link/load mismatch: {name}"


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("directory", type=Path, nargs="?", default=REPORT)
    parser.add_argument("--audit", action="store_true",
                        help="verify source checks and native VM logs for every pinned gem and mode")
    parser.add_argument("--compare", action="store_true", help="check for regressions against the published table")
    parser.add_argument("--compare-cases", type=Path, metavar="PREVIOUS",
                        help="compare verbose results and named problems across upstream suites")
    parser.add_argument("--platform", choices=("wasm32-wasi", "wasm64-wasi"),
                        help="audit every VM, including each RBS batch, against this guest platform")
    parser.add_argument("--unresolved", type=Path, metavar="CSV",
                        help="audit all modes and export named non-passing cases and reasons")
    args = parser.parse_args()
    print("\n".join(checklist(args.directory)))
    problems = []
    if args.compare:
        path = Path(__file__).resolve().parents[1] / "docs/rails-c-extensions.md"
        problems = list(regressions(args.directory, path.read_text()))
    if args.audit or args.platform or args.unresolved:
        problems.extend(audit(args.directory, args.platform))
    if args.compare_cases:
        problems.extend(case_regressions(args.directory, args.compare_cases))
    if problems:
        raise SystemExit("\n".join(problems))
    if args.unresolved:
        export_unresolved(args.directory, args.unresolved)
