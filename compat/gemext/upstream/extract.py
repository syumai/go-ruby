"""Stage selected unmodified upstream files from the verified SDK archives."""
import hashlib
import io
import sys
import tarfile
from pathlib import Path

cache, dest = map(Path, sys.argv[1:])
pins = {n: (v, sha) for n, v, sha in (
    line.split() for line in (Path(__file__).resolve().parents[3] / "internal/gruby/native/defaults.lock").read_text().splitlines()
)}
for name, paths in {
    "fast-stemmer": ["test/fast_stemmer_test.rb", "lib/fast_stemmer.rb"],
    "levenshtein": ["test/test.rb"],
    "rdiscount": ["test/rdiscount_test.rb", "test/markdown_test.rb"],
    "murmurhash3": ["test/test_murmur.rb"],
}.items():
    version, digest = pins[name]
    data = (cache / f"{name}-{version}.gem").read_bytes()
    if hashlib.sha256(data).hexdigest() != digest:
        raise ValueError(name)
    with tarfile.open(fileobj=io.BytesIO(data)) as gem, tarfile.open(
        fileobj=gem.extractfile("data.tar.gz")
    ) as files:
        for path in paths:
            dst = dest / name / path
            dst.parent.mkdir(parents=True, exist_ok=True)
            dst.write_bytes(files.extractfile(path).read())
