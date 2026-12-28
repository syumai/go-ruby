"""Run upstream RubyGems and Bundler unit files against the embedded libraries."""

import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import tarfile
import tempfile

ROOT = Path(__file__).resolve().parents[1]
TOOLS = ROOT / "compat/tools"
REPORT = ROOT / "bin/tools"
GRUBY = ROOT / "bin/gruby"
SOURCE = "ruby-4.1.0"
DIGEST = "8376efd7f7bc01d7ab3af91da06f84eac2116092a06f1d01123eef4c0aba0236"
SUITES = {"rubygems": ("test/rubygems", 518), "bundler": ("spec/bundler/bundler", 438)}


def verify(path):
    if hashlib.sha256(path.read_bytes()).hexdigest() != DIGEST:
        raise ValueError(f"CRuby SHA-256 mismatch: {path}")


def prepare(root):
    archive = ROOT / "bin/tool-cache" / (SOURCE + ".tar.xz")
    if not archive.exists():
        if os.getenv("GRUBY_OFFLINE") == "1":
            raise SystemExit(f"offline cache miss: {archive}")
        archive.parent.mkdir(parents=True, exist_ok=True)
        with tempfile.TemporaryDirectory(dir=archive.parent) as tmp:
            download = Path(tmp) / archive.name
            subprocess.run([
                "curl", "-fSL", "--retry", "3", "--max-time", "180",
                "https://cache.ruby-lang.org/pub/ruby/4.1/" + archive.name,
                "-o", download,
            ], check=True)
            verify(download)
            download.replace(archive)
    verify(archive)
    # Copy only regular test files. Never import lib/ from the source release.
    with tarfile.open(archive, "r|xz") as tar:
        for item in tar:
            name = item.name.removeprefix(SOURCE + "/")
            if item.isfile() and name.startswith(("test/rubygems/", "spec/bundler/")):
                if ".." in Path(name).parts:
                    raise ValueError(name)
                dest = root / name
                dest.parent.mkdir(parents=True, exist_ok=True)
                with tar.extractfile(item) as src, dest.open("wb") as out:
                    shutil.copyfileobj(src, out)
    subprocess.run([GRUBY, "gem", "install", "-dir", root / "vendor",
                    TOOLS / "gems.txt"], check=True)


def check(name, log):
    if name == "rubygems":
        pattern = (r"^(\d+) tests, ([1-9]\d*) assertions, 0 failures, 0 errors, "
                   r"(\d+) pendings, 0 omissions, \d+ notifications$")
    else:
        pattern = r"^(\d+) examples, 0 failures$"
    matches = list(re.finditer(pattern, log, re.M))
    if len(matches) != 1:
        raise ValueError("missing or failing test summary")
    match = matches[0]
    count = int(match[1])
    if count < SUITES[name][1]:
        raise ValueError(f"coverage dropped to {count} tests")
    pending = 0
    if name == "rubygems":
        pending = int(match[3])
        allowed = "Pending: test_add_file_signer(TestGemPackageTarWriter): openssl is missing"
        if pending and (pending != 1 or allowed not in log.splitlines()):
            raise ValueError("unexpected pending test")
    return {"tests": count, "pending": pending, "summary": match[0]}


def run(root, name, extra):
    directory, _ = SUITES[name]
    files = (TOOLS / f"{name}.txt").read_text().split() + extra
    log = ""
    row = {"tool": name, "files": files, "passed": False}
    try:
        if not files or len(set(files)) != len(files):
            raise ValueError("empty or duplicate file selection")
        for file in files:
            if (not re.fullmatch(r"[\w/-]+\.rb", file) or file.startswith("/")
                    or not (root / directory / file).is_file()):
                raise ValueError(f"invalid test file: {file}")
        result = subprocess.run(
            [GRUBY, "-root", root, TOOLS / f"{name}.rb",
             *(f"/{directory}/{f}" for f in files)],
            stdout=subprocess.PIPE, stderr=subprocess.STDOUT, timeout=180,
        )
        log = result.stdout.decode(errors="replace")
        if result.returncode:
            raise ValueError(f"gruby exited {result.returncode}")
        row.update(check(name, log))
        if extra and row["tests"] <= SUITES[name][1]:
            raise ValueError("extra files added no tests above the baseline")
        row["passed"] = True
    except subprocess.TimeoutExpired as exc:
        log = (exc.stdout or b"").decode(errors="replace")
        row["error"] = "timeout after 180s"
    except ValueError as exc:
        row["error"] = str(exc)
    (REPORT / f"{name}.log").write_text(log)
    print(name, row.get("summary") or row["error"], flush=True)
    return row


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("suite", nargs="?", choices=SUITES)
    parser.add_argument("--extra", action="append", default=[], metavar="FILE")
    args = parser.parse_args()
    if args.extra and not args.suite:
        parser.error("select a suite with --extra")
    REPORT.mkdir(parents=True, exist_ok=True)
    summary = REPORT / "results.json"
    summary.unlink(missing_ok=True)
    names = [args.suite] if args.suite else list(SUITES)
    for name in SUITES:
        (REPORT / f"{name}.log").unlink(missing_ok=True)
    with tempfile.TemporaryDirectory() as tmp:
        root = Path(tmp)
        prepare(root)
        rows = [run(root, name, args.extra) for name in names]
    summary.write_text(json.dumps(rows, indent=2) + "\n")
    if not all(row["passed"] for row in rows):
        raise SystemExit(f"See {REPORT} for failures")


if __name__ == "__main__":
    main()
