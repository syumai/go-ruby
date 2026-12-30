"""Disconnect while rb_funcall is suspended, then use a replacement VM."""
import os
from pathlib import Path
import select
import socket
import subprocess
import tempfile
import time
import urllib.request

root = Path(__file__).resolve().parents[1]
gruby = root / "bin/gruby"


def exercise(server, data):
    ready = data / "waiting"
    ready.unlink(missing_ok=True)
    proc = subprocess.Popen(
        [server, "-addr", "127.0.0.1:0", "-data-dir", data],
        stdout=subprocess.PIPE, text=True,
    )
    try:
        if not select.select([proc.stdout], [], [], 30)[0]:
            raise TimeoutError("Rack startup")
        addr = proc.stdout.readline().strip()
        host, port = addr.split(":")
        with socket.create_connection((host, int(port)), 10) as client:
            client.sendall(b"GET /wait HTTP/1.1\r\nHost: localhost\r\n\r\n")
            deadline = time.monotonic() + 20
            while not ready.exists():
                if time.monotonic() > deadline:
                    raise TimeoutError("Ruby callback never ran")
                time.sleep(0.02)
        with urllib.request.urlopen("http://" + addr + "/next", timeout=30) as res:
            body = res.read()
            if body != b"42":
                raise RuntimeError(body)
    finally:
        proc.terminate()
        try:
            proc.wait(timeout=10)
        except subprocess.TimeoutExpired:
            proc.kill()
            proc.wait()
            raise
    if proc.returncode:
        raise RuntimeError(proc.returncode)


with tempfile.TemporaryDirectory() as work:
    base = Path(work)
    app = base / "app"
    data = base / "data"
    data.mkdir()
    app.mkdir()
    (app / "gems.txt").write_text("rack 3.2.9 8235c1d08f0c461bedcff4413bbeba888173e5b09e1332ae951c98f0ee460dcc\n")
    (app / "config.ru").write_text("""
require "flags"
run lambda { |env|
  obj = Object.new
  obj.define_singleton_method(:adjust) do |n|
    if env["PATH_INFO"] == "/wait"
      File.write("/data/waiting", "ready")
      loop {}
    end
    n + 1
  end
  [200, {}, [Flags.calculate(obj, 39).to_s]]
}
""")
    sdk = base / "flags"
    subprocess.run([gruby, "ext", "build", "-o", sdk, root / "examples/ext/flags.c"], check=True)
    for mode in ["link", "load"]:
        server = base / mode
        subprocess.run([gruby, "rack", "build", "-ext", sdk, "-o", server, app / "config.ru"],
                       check=True, env=dict(os.environ, GRUBYNATIVE=mode))
        exercise(server, data)
        print("ok", mode, flush=True)
