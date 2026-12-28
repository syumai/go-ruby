"""Compare selected upstream test counts against the pinned suite report."""

import re
import sys
from pathlib import Path


def read(path):
    suites = {}
    for line in path.read_text().splitlines():
        if not line.startswith("| ["):
            continue
        match = re.fullmatch(
            r"\| \[([\w-]+)\]\(\1\.txt\) \| (\d+) \| (\d+) \| 0 \| 0 \| (\d+) \|",
            line,
        )
        if not match or match[1] in suites:
            raise ValueError(f"Invalid or failing suite in {path}: {line}")
        name, tests, assertions, skips = match.groups()
        if int(tests) <= int(skips) or not int(assertions):
            raise ValueError(f"No effective coverage for {name}")
        suites[name] = (int(tests), int(skips))
    if not suites:
        raise ValueError(f"No suites in {path}")
    return suites


def compare(baseline, actual):
    problems = []
    for name, (tests, skips) in baseline.items():
        if name not in actual:
            problems.append(f"{name} missing")
            continue
        count, skipped = actual[name]
        if count < tests or skipped > skips:
            problems.append(
                f"{name}: {count} tests (min {tests}), {skipped} skips (max {skips})"
            )
    if problems:
        raise SystemExit("\n".join(problems))
    runs, omissions = zip(*actual.values(), strict=True)
    print(f"{len(actual)} suites, {sum(runs)} tests including {sum(omissions)} skips")


if __name__ == "__main__":
    compare(read(Path(sys.argv[1])), read(Path(sys.argv[2])))
