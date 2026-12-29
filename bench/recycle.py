"""Compare recycling strategies on an executable serving GET /."""
import http.client
import os
import platform
import socket
import statistics
import subprocess
import sys
import time

for policy in ("0", "1"):
    proc = subprocess.Popen([sys.argv[1], "-addr", "127.0.0.1:0",
                             "-workers", "1", "-max-requests", "20",
                             "-max-inflight", "1", "-prewarm", policy,
                             "-shutdown-timeout", "1"],
                            stdout=subprocess.PIPE, text=True)
    try:
        addr = proc.stdout.readline().strip()
        client = http.client.HTTPConnection(addr, timeout=30)
        samples = []
        for _ in range(201):
            start = time.perf_counter()
            client.request("GET", "/")
            res = client.getresponse()
            res.read()
            assert res.status == 200
            samples.append((time.perf_counter() - start) * 1000)
        client.close()
        # Interrupt a slow upload. A second client must be rejected before
        # it can consume a worker, and SIGTERM must close the first socket.
        host, port = addr.split(":")
        with socket.create_connection((host, int(port)), timeout=5) as sock:
            sock.sendall(b"POST / HTTP/1.1\r\nHost: localhost\r\nContent-Length: 50\r\nExpect: 100-continue\r\n\r\n")
            assert b"100 Continue" in sock.recv(512)
            client.request("GET", "/")
            assert client.getresponse().status == 503
            client.close()
            start = time.perf_counter()
            proc.terminate()
            sock.recv(512)
    finally:
        proc.terminate()
        _, status, usage = os.wait4(proc.pid, 0)
        proc.returncode = os.waitstatus_to_exitcode(status)
    assert proc.returncode == 0
    rss = usage.ru_maxrss / (1024 ** (2 if platform.system() == "Darwin" else 1))
    print("prewarm", policy, "p50_ms", round(statistics.median(samples), 3),
          "p99_ms", round(sorted(samples)[198], 3), "peak_MiB", round(rss, 1),
          "shutdown_s", round(time.perf_counter() - start, 2))
