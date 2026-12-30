"""Compare one compatibility measurement to prior main-branch runs."""
import argparse
import json
import os
from pathlib import Path
import re
from statistics import median
import subprocess
import sys
import tempfile


def metrics(report):
    result = {}
    for name in ("cli_bytes", "binary_bytes"):
        result[name] = report[name]
    for name in ("empty_gem_cache", "warm_gem_cache", "build", "standalone"):
        samples = report[name]
        if isinstance(samples, dict):
            samples = [samples]
        for unit in ("seconds", "peak_bytes"):
            result[f"{name}.{unit}"] = median(sample[unit] for sample in samples)
    for mode in ("link", "load"):
        for line in report.get(mode, []):
            match = re.fullmatch(
                r"([a-zA-Z0-9-]+) [0-9]+ iterations ([0-9.]+) us/call"
                r"(?: ([0-9.]+) Ruby objects/call)?", line
            )
            if not match:
                raise ValueError("unknown native bridge measurement")
            name, elapsed, objects = match.groups()
            result[f"{mode}.{name}.us"] = float(elapsed)
            if objects:
                result[f"{mode}.{name}.objects"] = float(objects)
    return result


def github_history():
    # A rerun should never take a newer run as its baseline.
    current = int(os.environ.get("GITHUB_RUN_ID", 0))
    try:
        runs = json.loads(subprocess.check_output([
            "gh", "run", "list", "--workflow", "compat.yml", "--branch", "main",
            "--event", "push", "--status", "success", "--limit", "10",
            "--json", "databaseId,headSha",
        ], timeout=30))
    except (OSError, subprocess.SubprocessError, ValueError) as exc:
        print("History unavailable", exc, file=sys.stderr)
        return
    for row in runs:
        run = int(row["databaseId"])
        if current and run >= current:
            continue
        with tempfile.TemporaryDirectory() as tmp:
            try:
                subprocess.run(["gh", "run", "download", str(run), "-n", "gruby-compat",
                                "-D", tmp], check=True, timeout=30)
                report = json.loads((Path(tmp) / "performance.json").read_text())
                if report["revision"] == row["headSha"]:
                    yield report
            except (OSError, subprocess.SubprocessError, ValueError, KeyError) as exc:
                print("Skipping unavailable report", run, exc, file=sys.stderr)


def compare(current, history):
    current_values = metrics(current)
    baseline = {}
    fields = ("machine", "system", "go")
    for report in history:
        rev = report["revision"]
        if rev == current["revision"] or rev in baseline:
            continue
        if any(report.get(key) != current[key] for key in fields):
            continue
        try:
            baseline[rev] = metrics(report)
        except (KeyError, TypeError, ValueError):
            continue
        if len(baseline) == 5:
            break
    rows = {}
    for name, value in current_values.items():
        samples = [values[name] for values in baseline.values() if name in values]
        row = rows[name] = dict(value=value, samples=len(samples))
        if len(samples) < 3:
            continue
        center = median(samples)
        spread = median(abs(x - center) for x in samples)
        row.update(median=center, change_pct=100 * (value / center - 1) if center else None,
                   review=value > center + max(0.2 * center, 3 * spread))
    return dict(revision=current["revision"], metrics=rows, history=baseline)


def display(name, value):
    if name.endswith("_bytes"):
        return f"{value / (1 << 20):,.2f} MiB"
    return f"{value:,.4f}" if name.endswith(".seconds") else f"{value:,.2f}"


def markdown(comparison):
    yield "## Performance comparison"
    yield ""
    yield "Previous successful main revisions with matching OS, architecture and Go version"
    yield ""
    yield ", ".join(f"`{sha[:10]}`" for sha in comparison["history"]) or "No matches"
    yield ""
    yield "| Metric | Current | Median | Change | Runs | Review |"
    yield "|---|---:|---:|---:|---:|---|"
    for name, row in comparison["metrics"].items():
        change = row.get("change_pct")
        delta = "—" if change is None else f"{change:+.1f}%"
        center = display(name, row["median"]) if "median" in row else "—"
        flag = "Check" if row.get("review") else ""
        yield (f"| `{name}` | {display(name, row['value'])} | {center} | {delta} | "
               f"{row['samples']} | {flag} |")
    yield ""
    yield ("Review increases above both 20% and three median absolute deviations. "
           "At least three samples are required. These comparisons are advisory.")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("report", type=Path)
    parser.add_argument("history", type=Path, nargs="*")
    parser.add_argument("--github", action="store_true")
    args = parser.parse_args()
    current = json.loads(args.report.read_text())
    history = github_history() if args.github else (json.loads(p.read_text()) for p in args.history)
    comparison = compare(current, history)
    args.report.with_name("trends.json").write_text(json.dumps(comparison, indent=2) + "\n")
    print("\n".join(markdown(comparison)))


if __name__ == "__main__":
    main()
