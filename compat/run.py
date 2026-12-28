"""Run each compatibility case in a new gruby VM with verified gem sources."""

import argparse
import json
import subprocess
import tempfile
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path
from time import monotonic

here = Path(__file__).resolve().parent
binary = here.parent / "bin/gruby"
reports = here.parent / "bin/compat"
cases = {p.stem: p for p in sorted((here / "cases").glob("*.rb"))}
parser = argparse.ArgumentParser()
parser.add_argument("names", nargs="*")
parser.add_argument("--jobs", type=int, default=2)
args = parser.parse_args()
required = set((here / "required.txt").read_text().split())
if missing := required - cases.keys():
    parser.error(f"missing cases: {sorted(missing)}")
names = args.names or list(cases)
if not names or set(names) - cases.keys() or len(set(names)) != len(names):
    parser.error("expected unique case names from compat/cases")
reports.mkdir(parents=True, exist_ok=True)
summary = reports / "results.json"
summary.unlink(missing_ok=True)
setup = """
$LOAD_PATH.unshift(*Dir["/vendor/*/lib"], *Dir["/vendor/concurrent-ruby-*/lib/concurrent-ruby"])
require 'rubygems'
"""


def run(name):
    start = monotonic()
    marker = f"completed {name}"
    source = setup + cases[name].read_text() + f'\nputs "{marker}"'
    try:
        result = subprocess.run(
            [binary, "-root", root, "-e", source],
            stdout=subprocess.PIPE,
            stderr=subprocess.STDOUT,
            timeout=90,
            check=False,
        )
        log = result.stdout.decode(errors="replace")
        ok = result.returncode == 0 and marker in log.splitlines()
    except subprocess.TimeoutExpired as exc:
        log = (exc.stdout or b"").decode(errors="replace") + "\ntimeout"
        ok = False
    (reports / f"{name}.log").write_text(log)
    print("PASS" if ok else "FAIL", name, flush=True)
    if not ok:
        print(log[:1500], flush=True)
    return {"case": name, "passed": ok, "seconds": round(monotonic() - start, 3)}


with tempfile.TemporaryDirectory() as root:
    subprocess.run(
        [binary, "gem", "install", "-dir", Path(root) / "vendor", here / "gems.txt"],
        check=True,
    )
    with ThreadPoolExecutor(args.jobs) as pool:
        rows = list(pool.map(run, names))
summary.write_text(json.dumps(rows, indent=2) + "\n")
failed = [row["case"] for row in rows if not row["passed"]]
print(f"{len(rows) - len(failed)}/{len(rows)} passed")
if failed:
    raise SystemExit("Failed: " + ", ".join(failed))
