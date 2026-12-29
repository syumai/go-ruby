"""Record standalone and CLI measurements alongside compatibility results."""
import json
import os
from pathlib import Path
import platform
import subprocess
import tempfile
import time

root = Path(__file__).resolve().parents[1]
gruby = root / "bin/gruby"


def measure(args):
    start = time.monotonic()
    proc = subprocess.Popen(args, stdout=subprocess.DEVNULL)
    _, status, usage = os.wait4(proc.pid, 0)
    proc.returncode = os.waitstatus_to_exitcode(status)
    if proc.returncode:
        raise subprocess.CalledProcessError(proc.returncode, args)
    return dict(seconds=time.monotonic() - start,
                peak_bytes=usage.ru_maxrss * (1 if platform.system() == "Darwin" else 1024))


def collect(work):
    app = work / "hello"
    os.environ["GRUBY_GEM_CACHE"] = str(work / "gems")
    script = root / "examples/hello/hello.rb"
    results = dict(revision=subprocess.check_output(["git", "rev-parse", "HEAD"], text=True).strip(),
                   machine=platform.machine(), system=platform.system(),
                   go=subprocess.check_output(["go", "version"], text=True).strip(),
                   cli_bytes=gruby.stat().st_size)
    results["empty_gem_cache"] = measure([gruby, "run", script])
    os.environ["GRUBY_OFFLINE"] = "1"
    results["warm_gem_cache"] = [measure([gruby, "run", script]) for _ in range(3)]
    results["build"] = measure([gruby, "build", "-o", app, script])
    results["binary_bytes"] = app.stat().st_size
    results["standalone"] = [measure([app]) for _ in range(3)]
    for mode in ("link", "load"):
        os.environ["GRUBYNATIVE"] = mode
        exe = work / mode
        measure([gruby, "build", "-ext", root / "examples/ext/demo.c",
                 "-ext", root / "examples/ext/flags.c", "-o", exe, root / "bench/sdk.rb"])
        results[mode] = subprocess.check_output([exe], text=True).splitlines()
    return results


if __name__ == "__main__":
    with tempfile.TemporaryDirectory() as tmp:
        print(json.dumps(collect(Path(tmp)), indent=2))
