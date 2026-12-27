"""One line request, one inspected value. Time the same round trip on all hosts."""

import csv
import hashlib
import io
import os
import platform
import statistics as st
import subprocess as sp
import tarfile
import time
import urllib.request
from pathlib import Path

os.chdir(Path(__file__).parent)
work = Path(".work")
work.mkdir(exist_ok=True)
native = os.getenv("NATIVE_RUBY", "../../ruby-wasm/.wasmify/native41/ruby")
# Load the identical gem source into each VM before warm measurements.
gem = work / "semantic-1.6.1.gem"
if not gem.exists():
    gem.write_bytes(
        urllib.request.urlopen(
            "https://rubygems.org/downloads/" + gem.name, timeout=45
        ).read()
    )
if (
    hashlib.sha256(gem.read_bytes()).hexdigest()
    != "3cdbb48f59198ebb782a3fdfb87b559e0822a311610db153bae22777a7d0c163"
):
    raise ValueError("semantic gem digest")
with tarfile.open(gem) as archive:
    data = archive.extractfile("data.tar.gz").read()
with tarfile.open(fileobj=io.BytesIO(data)) as contents:
    source = contents.extractfile("lib/semantic/version.rb").read().hex()
engines = {
    "native": [native, "--disable=gems", "native.rb"],
    "node": ["node", "--no-warnings", "worker.mjs"],
    "metered": ["node", "--no-warnings", "worker.mjs", "--metered"],
    "go": ["../bin/worker"],
    "go-mixed": ["../bin/optimized"],
}
cases = {
    "eval": "6*7",
    "semver": 'Array.new(200){|i| Semantic::Version.new("1.#{(i*31)%101}.#{i}")}.max.to_s',
    "sum": "(1..10000).reduce(0){|a,i|a+i*i}",
    "sort": "Array.new(2000){|i| (i*7919)%2017}.sort[999]",
    "regexp": '("abc123 xyz456 "*500).scan(/[a-z]+(\\d+)/).flatten.sum(&:to_i)',
    "hash": "Array.new(3000){|i|i%100}.tally.values.sum",
    "recursive": "def fib(n); n<2 ? n : fib(n-1)+fib(n-2); end; fib(14)",
}


def rpc(proc, expr):
    t = time.perf_counter_ns()
    proc.stdin.write(expr + "\n")
    proc.stdin.flush()
    result = proc.stdout.readline().strip()
    elapsed = time.perf_counter_ns() - t
    if not result:
        raise RuntimeError(proc.args)
    return result, elapsed


def start(cmd):
    return sp.Popen(cmd, stdin=sp.PIPE, stdout=sp.PIPE, text=True)


def stop(p):
    p.stdin.close()
    if p.wait(timeout=10):
        raise RuntimeError(p.args)


expected = {}
rows = []


def add(kind, engine, name, i, value, elapsed):
    if value != expected.setdefault(name, value):
        raise ValueError((engine, name, value, expected[name]))
    rows.append((kind, engine, name, i, value, elapsed))


for i in range(7):
    names = list(engines)
    for name in names[i % len(names) :] + names[: i % len(names)]:
        t = time.perf_counter_ns()
        p = start(engines[name])
        val, _ = rpc(p, cases["eval"])
        elapsed = time.perf_counter_ns() - t
        stop(p)
        add("cold", name, "eval", i, val, elapsed)
procs = {k: start(v) for k, v in engines.items()}
try:
    for name, p in procs.items():
        if rpc(p, "RUBY_VERSION")[0] != '"4.1.0"':
            raise ValueError(name)
        if (
            rpc(p, f"""eval(['{source}'].pack('H*')); Semantic::Version.name""")[0]
            != '"Semantic::Version"'
        ):
            raise ValueError(name)
    for case, expr in cases.items():
        for i in range(-5, 21):
            names = list(procs)
            for name in names[i % len(names) :] + names[: i % len(names)]:
                value, elapsed = rpc(procs[name], expr)
                if i >= 0:
                    add("warm", name, case, i, value, elapsed)
finally:
    for proc in procs.values():
        stop(proc)
with (work / "raw.csv").open("w") as f:
    w = csv.writer(f, lineterminator="\n")
    w.writerow(["mode", "engine", "case", "iteration", "output", "ns"])
    w.writerows(rows)
with (work / "results.md").open("w") as f:
    print("# CRuby 4.1.0, median milliseconds per request\n", file=f)
    print(
        platform.platform(),
        sp.check_output(["go", "version"], text=True).strip(),
        sp.check_output(["node", "-v"], text=True).strip(),
        file=f,
    )
    print(
        "\n| Case | " + " | ".join(engines) + " |\n|---|" + "---:|" * len(engines),
        file=f,
    )
    for label in ["cold"] + list(cases):
        values = []
        for engine in engines:
            times = [
                ns / 1e6
                for mode, k, c, _, _, ns in rows
                if k == engine and (mode if mode == "cold" else c) == label
            ]
            values.append(f"{st.median(times):.4f}")
        print("| " + label + " | " + " | ".join(values) + " |", file=f)
    print(
        "\nWasm SHA-256 `"
        + hashlib.sha256(Path("../../ruby-wasm/ruby.wasm").read_bytes()).hexdigest()
        + "`",
        file=f,
    )
print((work / "results.md").read_text())
