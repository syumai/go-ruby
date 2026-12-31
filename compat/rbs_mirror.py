"""Stage the pinned upstream collection as loose Git objects for offline guest use."""
import hashlib
import os
from pathlib import Path
import subprocess
import tempfile

URL = "https://github.com/ruby/gem_rbs_collection.git"
# RBS 4.4.1 uses these immutable commits, including older manifest formats.
REVISIONS = (
    "b4d3b346d9657543099a35a1fd20347e75b8c523",
    "41cac76e768cc51485763f92b56d976e8efc96aa",
    "45c7e873ce411dea05d7fd276efc71e57291e993",
    "51880bed87fbc3dc8076fedb5cf798be05148220",
    "9612e5e67697153dcc7464c01115db44d29b1e34",
    "cde6057e7546843ace6420c5783dd945c6ccda54",
)


def stage(root, cache):
    key = hashlib.sha256(URL.encode()).hexdigest()
    repo = cache / ("collection-" + hashlib.sha256("".join(REVISIONS).encode()).hexdigest())
    if not repo.exists():
        if os.getenv("GRUBY_OFFLINE") == "1":
            raise ValueError("offline cache miss: RBS Git collection")
        with tempfile.TemporaryDirectory(dir=cache) as tmp:
            source = Path(tmp) / "source"
            subprocess.run(["git", "init", "--bare", "-q", "--template=", "--object-format=sha1", source], check=True)
            subprocess.run(["git", "-C", source, "fetch", "--no-tags", "--depth=1",
                            URL, *REVISIONS], check=True, timeout=180)
            source.rename(repo)

    # Repack only reachable objects. No checkout, hooks, remote configuration
    # or ambient credentials enter the guest image.
    dest = root / "git-mirrors" / key
    subprocess.run(["git", "init", "--bare", "-q", "--template=", "--object-format=sha1", dest], check=True)
    pack = subprocess.check_output(
        ["git", "-C", repo, "--no-replace-objects", "pack-objects", "--stdout", "--revs"],
        input=("\n".join(REVISIONS) + "\n").encode(), timeout=120)
    subprocess.run(["git", "-C", dest, "unpack-objects", "-q"],
                   input=pack, check=True, timeout=120)
    (dest / "HEAD").write_text(REVISIONS[0] + "\n")
    (dest / "shallow").write_text("\n".join(REVISIONS) + "\n")
    subprocess.run(["git", "-C", dest, "fsck", "--strict", "--no-dangling", *REVISIONS],
                   check=True, timeout=120)
