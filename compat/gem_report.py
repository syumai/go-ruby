"""Print the checklist for one set of compat/gem_suites.py reports."""
import argparse
import json
from pathlib import Path

from gem_suites import RELEASES, REPORT, passed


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
    if row.get("exit") != 0 and not (row.get("errors") or row.get("failures")):
        return counts + "（異常終了）"
    return counts


def checklist(directory):
    yield "| Gem | link | load |"
    yield "| --- | --- | --- |"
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
        done = len(modes) == 2 and all(r["passed"] and passed(r) for r in modes.values())
        link, load = (format_row(modes.get(m)) for m in ("link", "load"))
        yield f"| [{'x' if done else ' '}] {gem} {tag[1:]} | {link} | {load} |"


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("directory", type=Path, nargs="?", default=REPORT)
    print("\n".join(checklist(parser.parse_args().directory)))
