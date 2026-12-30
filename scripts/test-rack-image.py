"""Compare pristine and Rack-preloaded workers and verify replacement state."""
import os
from pathlib import Path
import select
import statistics
import subprocess
import tempfile
import time
import urllib.request


def exercise(server, mode):
    start = time.perf_counter()
    with subprocess.Popen(
        [server, "-addr", "127.0.0.1:0", "-snapshot", str(mode),
         "-workers", "2", "-max-requests", "2"],
        stdout=subprocess.PIPE, text=True,
    ) as proc:
        try:
            if not select.select([proc.stdout], [], [], 60)[0]:
                raise TimeoutError("Rack startup")
            addr = proc.stdout.readline().strip()
            startup = time.perf_counter() - start
            times = []
            seen = set()
            for _ in range(3):
                pair = []
                for index in range(4):
                    start = time.perf_counter()
                    with urllib.request.urlopen("http://" + addr + "/", timeout=30) as res:
                        response = res.read().decode()
                    if index < 2:
                        if seen:
                            times.append(time.perf_counter() - start)
                        pair.append(response)
                    elif response != pair[index - 2]:
                        raise RuntimeError("worker lost file state", response, pair)
                if pair[0] == pair[1] or seen.intersection(pair):
                    raise RuntimeError("duplicated PRNG", pair)
                seen.update(pair)
            print("snapshot", mode, "startup", round(startup, 3),
                  "replacement median", round(statistics.median(times), 3), flush=True)
        finally:
            proc.terminate()
            try:
                proc.wait(timeout=10)
            except subprocess.TimeoutExpired:
                proc.kill()
                raise
    if proc.returncode:
        raise RuntimeError(proc.returncode)


gruby = Path(__file__).resolve().parents[1] / "bin/gruby"
with tempfile.TemporaryDirectory() as work:
    base = Path(work)
    (base / "gems.txt").write_text("rack 3.2.9 8235c1d08f0c461bedcff4413bbeba888173e5b09e1332ae951c98f0ee460dcc\n")
    entry = base / "config.ru"
    entry.write_text("""
raise if File.exist?('/tmp/seed')
File.write('/tmp/seed', rand(1<<128).to_s)
file = File.open('/tmp/seed')
at_exit { file.close }
run ->(env) {
  file.rewind
  [200, {}, [file.read]]
}
""")
    server = base / "server"
    subprocess.run([gruby, "rack", "build", "-snapshot", "2", "-o", server, entry], check=True)
    for mode in [1, 2]:
        exercise(server, mode)
