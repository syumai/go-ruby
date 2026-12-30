"""Build and exercise Rails in an empty directory with no host Ruby or services."""
from http.client import HTTPConnection
from http.cookies import SimpleCookie
import json
from relay import relay
from pathlib import Path
import re
import selectors
import shutil
import subprocess
import tempfile
import time
from urllib.parse import urlencode

HERE = Path(__file__).resolve().parent
GRUBY = HERE.parents[1] / "bin/gruby"


def check(addr):
    cookies = SimpleCookie()

    def request(path, params=None, status=200):
        conn = HTTPConnection(addr, timeout=90)
        try:
            headers = {"Cookie": cookies.output(header="", sep=";").strip()}
            body = None
            if params:
                headers["Content-Type"] = "application/x-www-form-urlencoded"
                body = urlencode(params)
            conn.request("POST" if params else "GET", path, body, headers)
            res = conn.getresponse()
            for key, value in res.getheaders():
                if key.lower() == "set-cookie":
                    cookies.load(value)
            text = res.read().decode()
            print(path, res.status, flush=True)
            assert res.status == status, text[:1600]
            return text
        finally:
            conn.close()

    assert json.loads(request("/thumbnail"))["dimensions"] == [2, 1]
    form = request("/messages")
    assert "<b>rich</b>" in form and "<script>" not in form
    csrf = re.search(r'name="authenticity_token"[^>]*value="([^"]+)"', form)[1]
    body = "WASI post"
    result = request("/messages", {"body": body, "authenticity_token": csrf}, 201)
    assert json.loads(result)["id"] == 1
    for _ in range(30):
        data = json.loads(request("/messages.json"))
        if data["status"] == "delivered":
            break
        time.sleep(0.3)
    assert data["body"] == data["file"] == data["mail"] == body, data
    assert body not in data["ciphertext"] and data["attempts"] == 2, data
    assert data["subject"] == "Receipt" and data["status"] == "delivered", data
    assert data["text"] == "hello world\n\n1. first\n2. second", data
    assert "<strong>world</strong>" in data["html"], data
    request("/exercise")
    print("PASS Rails engines, storage, mail round trip, scheduled retry and encrypted sessions")


def run():
    with tempfile.TemporaryDirectory() as tmp:
        root = Path(tmp) / "app"
        shutil.copytree(HERE / "app", root)
        shutil.copy2(HERE / "gems.txt", root / "gems.txt")
        server = Path(tmp) / "server"
        subprocess.run([GRUBY, "rack", "build", "-rails", "-jobs", "100", "-cable", "1", "-env", "GRUBY_VARIANTS=1",
                        "-env", "GRUBY_ACTIVE_JOB=wasi", "-o", server,
                        root / "config.ru"], check=True)
        shutil.rmtree(root)
        with tempfile.TemporaryDirectory() as data, relay() as sink:
            url = f"smtp://127.0.0.1:{sink.server_address[1]}"
            for attempt in range(2):
                env = {"PATH": "", "ADDR": "127.0.0.1:0", "TEST_RELAY": url}
                with subprocess.Popen([server, "-data-dir", data, "-smtp", "TEST_RELAY"],
                                      cwd=tmp, env=env, stdout=subprocess.PIPE, text=True) as proc:
                    try:
                        with selectors.DefaultSelector() as sel:
                            sel.register(proc.stdout, selectors.EVENT_READ)
                            assert sel.select(180), "Rails boot timed out"
                        addr = proc.stdout.readline().strip()
                        assert re.fullmatch(r"127\.0\.0\.1:\d+", addr), addr
                        completed = Path(data) / "completed"
                        if attempt == 0:
                            subprocess.run(["go", "run", "./cable", addr], cwd=HERE, check=True)
                            check(addr)
                            assert b"WASI post" in sink.body and b"Subject: Receipt" in sink.body
                            assert not completed.exists()
                        else:
                            for _ in range(150):
                                if completed.exists():
                                    break
                                time.sleep(0.1)
                            assert completed.read_text() == "resumed\n"
                            print("PASS SQLite queue after restart, SMTP relay and image variant")
                        assert list(Path(tmp).iterdir()) == [server]
                    finally:
                        proc.terminate()
                        try:
                            proc.wait(15)
                        except subprocess.TimeoutExpired:
                            proc.kill()


if __name__ == "__main__":
    run()
