"""Prepare generated rubywasm2go files in a new directory after make sync."""

import hashlib
import shutil
import sys
from pathlib import Path

source = Path("bin/.runtime-build/internal/internal/wasm2go")
if not (source / "data.bin.gz").is_file():
    raise SystemExit("run make sync first")
out = Path(sys.argv[1])
out.mkdir()
old = b"github.com/syumai/go-ruby/internal/internal/wasm2go"
new = b"github.com/syumai/rubywasm2go"

# Rewrite both regular imports and //go:linkname symbol references.
for file in source.rglob("*"):
    if file.is_file():
        dest = out / file.relative_to(source)
        dest.parent.mkdir(parents=True, exist_ok=True)
        data = file.read_bytes()
        dest.write_bytes(data.replace(old, new) if file.suffix == ".go" else data)
for name in [
    "LICENSE-RUBY",
    "LICENSE-BSDL",
    "LICENSE.wasmify",
    "LICENSE.wasm2go",
    "ruby.sha256",
]:
    shutil.copyfile(name, out / name)
shutil.copyfile("LICENSE", out / "LICENSE-MIT")
shutil.copytree(
    "licenses", out / "licenses", ignore=shutil.ignore_patterns("go", "nio4r.md")
)
files = sorted(p for p in out.rglob("*") if p.is_file())
with (out / "ruby_wasm2go.sha256").open("w") as stream:
    for path in files:
        digest = hashlib.sha256(path.read_bytes()).hexdigest()
        print(digest, path.relative_to(out).as_posix(), sep="  ", file=stream)
