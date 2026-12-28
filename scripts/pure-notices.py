"""Collect additional module notices from the verified purego module cache."""
from pathlib import Path
import shutil
import subprocess

root = Path("_purego")
cache = Path(subprocess.check_output(["go", "env", "GOMODCACHE"], text=True).strip())
for line in (root / "profile.mod").read_text().splitlines():
    parts = line.split()
    if len(parts) < 2 or not parts[1].startswith("v"):
        continue
    name = "@".join(parts[:2])
    if (Path("licenses/go") / name).is_dir():
        continue
    out = root / "licenses/go" / name
    out.mkdir(parents=True, exist_ok=True)
    for file in (cache / name).iterdir():
        if file.is_file() and file.name.upper().startswith(("LICENSE", "COPYING", "NOTICE", "PATENTS", "DISTRIBUTION")):
            shutil.copyfile(file, out / file.name)
    if not any(out.iterdir()):
        raise RuntimeError(name)
