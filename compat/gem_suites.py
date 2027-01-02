"""Run pinned, unchanged upstream extension tests inside standalone gruby apps."""
import argparse
from concurrent.futures import ThreadPoolExecutor
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import tarfile
import tempfile

ROOT = Path(__file__).resolve().parents[1]
CONFIG = ROOT / "compat/gemext"
REPORT = ROOT / "bin/gemtests"
GRUBY = ROOT / "bin/gruby"
RELEASES = dict((name, rest) for name, *rest in
                (line.split() for line in (CONFIG / "releases.txt").read_text().splitlines()))


REQUIRED_BINDINGS = {
    "ffi": {"__bound_call", "EmbedTest.testfunc"},
    "sqlite3": {"packaged_version", "prepare", "step", "enable_load_extension", "load_extension_internal"},
    "nokogiri": {"document_size", "xpath", "xpath_functions", "stylesheet", "stylesheet_functions", "html5_document", "html5_output", "schema_check", "schema_include", "schema_import"},
    "openssl": {"__crl", "__revoked", "__store_verify", "__pkcs12", "__ocsp", "__ocsp_constants", "__pkcs7", "__pkcs7_constants", "__spki"},
}


def native_entry(text, name, marker):
    """Require each companion binding to come from the same generated module."""
    lines = text.splitlines()
    origins = [line[len(marker):] for line in lines if line.startswith(marker)]
    if len(origins) != 1 or "/gruby_entry_" not in origins[0]:
        return False
    if name == "openssl":
        # Feature selection is based on the headers used at build time.
        # The second version in the log identifies the loaded library.
        versions = re.findall(r"^UPSTREAM_OPENSSL OpenSSL (\d+)\.(\d+)\.", text, re.M)
        if len(versions) != 1:
            return False
        methods = "__ec_field __ec_point __ec_operation __ec_check __ec_curves"
        if tuple(map(int, versions[0])) >= (3, 2):
            methods += " __hpke_setup __hpke"
        bindings = [line for line in lines if line.startswith("UPSTREAM_OPENSSL_BINDINGS ")]
        if bindings != [f"UPSTREAM_OPENSSL_BINDINGS {methods} {origins[0]}"]:
            return False
        sessions = [line for line in lines if line.startswith("UPSTREAM_OPENSSL_SESSION ")]
        dtls = any(line.strip() == "OpenSSL::TestDTLS:" for line in lines)
        if dtls or any("__dtls_open" in line for line in sessions):
            expected = "__session __tls_events __tls_cache __tls_cached_open __dtls_open"
            if not dtls or sessions != [f"UPSTREAM_OPENSSL_SESSION {expected} {origins[0]}"]:
                return False
    if name not in REQUIRED_BINDINGS:
        return True
    prefix = f"UPSTREAM_NATIVE {name} "
    actual = [line for line in lines if line.startswith(prefix)]
    expected = [f"{prefix}{method} {origins[0]}" for method in REQUIRED_BINDINGS[name]]
    return sorted(actual) == sorted(expected)


def prepare(name, root):
    repo, tag, pattern, sha, count = RELEASES[name]
    archive = REPORT / (name + ".tgz")
    if not archive.exists():
        if os.getenv("GRUBY_OFFLINE") == "1":
            raise ValueError(f"offline cache miss: {archive}")
        download = root.parent / "download"
        subprocess.run(["curl", "-fsSL", "--retry", "3", "--max-time", "180",
                        f"https://codeload.github.com/{repo}/tar.gz/refs/tags/{tag}",
                        "-o", download], check=True)
        if hashlib.sha256(download.read_bytes()).hexdigest() != sha:
            raise ValueError(f"unexpected release digest for {name}")
        download.replace(archive)
    if hashlib.sha256(archive.read_bytes()).hexdigest() != sha:
        raise ValueError(f"corrupt archive for {name}")
    # Never import the checkout's lib/ in place of the packaged extension.
    tree = pattern.split("/")[0]
    trees = {tree}
    if name == "rbs":
        trees.update(("schema", "core", "stdlib", "sig", "exe", "README.md"))
    with tarfile.open(archive, "r:gz") as tar:
        for item in tar:
            parts = Path(item.name).parts[1:]
            if not item.isfile() or not parts or parts[0] not in trees:
                continue
            if ".." in parts:
                raise ValueError(item.name)
            path = root.joinpath(*parts)
            path.parent.mkdir(parents=True, exist_ok=True)
            with tar.extractfile(item) as src, path.open("xb") as dest:
                shutil.copyfileobj(src, dest)
    if name in ("bootsnap", "rbs"):
        # The packaged test dependencies are on $LOAD_PATH. Supply a
        # project root so bundler/setup also activates inside Ruby children.
        (root / "Gemfile").write_text('source "https://rubygems.org"\n')
    shutil.copyfile(CONFIG / "upstream.rb", root / "main.rb")
    return tag.removeprefix("v"), pattern, int(count)


def summary(output):
    for pattern, fields in (
        (r"^(\d+) tests, (\d+) assertions, (\d+) failures, (\d+) errors, (\d+) pendings, (\d+) omissions, \d+ notifications$",
         "tests assertions failures errors pending skipped"),
        (r"^(\d+) runs, (\d+) assertions, (\d+) failures, (\d+) errors, (\d+) skips$",
         "tests assertions failures errors skipped"),
        (r"^(\d+) examples?, (\d+) failures?(?:, (\d+) pending)?(?:, (\d+) errors? occurred outside of examples?)?$",
         "tests failures pending errors"),
    ):
        matches = list(re.finditer(pattern, output, re.M))
        if len(matches) == 1:
            return dict(zip(fields.split(), map(int, matches[0].groups("0"))))
    return {}


def loaded_all(output, name, mode, count, pattern):
    # Minitest autorun can print a successful partial summary at exit even
    # after an exception during require. RSpec reports failed loads itself.
    if pattern.startswith("spec/"):
        result = summary(output)
        visited = f"UPSTREAM_VISITED {name} {mode} {count}"
        return (output.splitlines().count(visited) == 1
                and bool(result) and result.get("errors", 0) == 0)
    return output.splitlines().count(f"UPSTREAM_LOADED {name} {mode} {count}") == 1


def passed(row):
    if "batches" in row:
        if (row.get("summarized_files") != row["files"] or not row["batches"]
                or not all(passed(batch) for batch in row["batches"])):
            return False
    return (row.get("native") is True and row.get("loaded_all") is True
            and row.get("exit") == 0 and row.get("tests", 0) > 0
            and row.get("failures") == 0 and row.get("errors") == 0
            and row.get("pending", 0) == 0 and row.get("skipped", 0) == 0
            and ("skipped" in row or "pending" in row))


def rbs_batches(files):
    # Follow RBS's Rakefile isolation for CGI, Encoding and Ractor.
    # Run constants as a main script for its own __END__ payload. Bound
    # retained RBS::Environment instances in each remaining WASI process.
    singles = {"test/stdlib/" + name + "_test.rb"
               for name in ("CGI-escape", "Encoding", "Ractor", "constants")}
    for stdlib in (False, True):
        group = sorted(f for f in files if f.startswith("test/stdlib/") == stdlib
                       and f not in singles)
        for i in range(0, len(group), 8):
            yield group[i:i + 8]
    for path in sorted(singles.intersection(files)):
        yield [path]


def run_batches(row, root, pattern, binary, log, timeout, jobs=1):
    name = row['gem']
    files = sorted(p.relative_to(root).as_posix() for p in root.glob(pattern) if p.is_file())
    batches = list(rbs_batches(files)) if name == "rbs" else [[f] for f in files]
    if len(files) != row["files"] or sorted(f for b in batches for f in b) != files:
        raise ValueError(f"{name} suite file mismatch")
    mode = row["mode"]
    row.update(batches=[], exit=0, native=True, loaded_all=True, summarized_files=0)

    def execute(batch):
        result = dict(paths=batch)
        with tempfile.TemporaryFile() as output:
            try:
                args = [binary, name, row["version"], mode, pattern, *batch]
                if name == "sqlite3":
                    args.append("--verbose")
                    if "seed" in row:
                        args.extend(["--seed", str(row["seed"])])
                proc = subprocess.run(args,
                                      env=dict(os.environ, GRUBY_GUEST_PROCESSES="1",
                                               GRUBY_TCP_ALLOW=",".join(row.get("tcp_allow", [])),
                                               GRUBY_MAX_MEMORY=str(row["max_memory"])),
                                      stdout=output, stderr=subprocess.STDOUT, timeout=timeout)
                result["exit"] = proc.returncode
            except subprocess.TimeoutExpired as exc:
                result.update(exit=124, error=str(exc))
            output.seek(0)
            data = output.read()
        return result, data

    # Independent guest filesystems allow parallel execution. Consume in
    # manifest order so logs and the first nonzero exit stay deterministic.
    with ThreadPoolExecutor(max_workers=jobs) as pool:
        for result, data in pool.map(execute, batches):
            batch = result["paths"]
            log.write(("BATCH " + " ".join(batch) + "\n").encode())
            log.write(data)
            log.flush()
            text = data.decode(errors="replace")
            marker = f'UPSTREAM {name} {row["version"]} {mode} {len(batch)} '
            result["native"] = native_entry(text, name, marker)
            result["loaded_all"] = loaded_all(text, name, mode, len(batch), pattern)
            counts = summary(text)
            result.update(counts)
            if counts and result["loaded_all"]:
                row["summarized_files"] += len(batch)
                for key, value in counts.items():
                    row[key] = row.get(key, 0) + value
            row["native"] &= result["native"]
            row["loaded_all"] &= result["loaded_all"] and bool(counts)
            row["exit"] = row["exit"] or result["exit"]
            row["batches"].append(result)
    row["passed"] = passed(row)


def isolate_ffi(row, root, pattern, binary, timeout):
    """Supplement an aborted full RSpec run. Never replace its result."""
    from concurrent.futures import ThreadPoolExecutor
    files = sorted(p.relative_to(root).as_posix() for p in root.glob(pattern) if p.is_file())
    if len(files) != row["files"]:
        raise ValueError("FFI spec count mismatch")
    mode = row["mode"]
    directory = REPORT / f"ffi.{mode}.files"
    directory.mkdir(exist_ok=True)

    def run_spec(path):
        result = {"path": path}
        target = directory / (path.replace("/", "_") + ".log")
        with target.open("wb") as log:
            try:
                proc = subprocess.run([binary, "ffi", row["version"], mode, pattern, path],
                                      env=dict(os.environ, GRUBY_GUEST_PROCESSES="1",
                                               GRUBY_MAX_MEMORY=str(row["max_memory"])),
                                      stdout=log, stderr=subprocess.STDOUT, timeout=timeout)
                result["exit"] = proc.returncode
            except subprocess.TimeoutExpired as exc:
                result.update(exit=124, error=str(exc))
        text = target.read_text(errors="replace")
        result["native"] = ("UPSTREAM_NATIVE ffi __bound_call /" in text
                            and "Verified prebuilt FFI fixture " in text)
        result["gc_enabled"] = "UPSTREAM_FFI_GC enabled" in text
        result["loaded_all"] = result["gc_enabled"] and loaded_all(text, "ffi", mode, 1, pattern)
        result.update(summary(text))
        result["passed"] = passed(result)
        return result

    with ThreadPoolExecutor(max_workers=3) as pool:
        results = list(pool.map(run_spec, files))
    (directory / "results.json").write_text(json.dumps(results, indent=2) + "\n")


def run(name, vendor, timeout, seed=None, isolate=False, rbs_jobs=1, parallel_modes=False, rbs_network=None,
        max_memory=1 << 30, sqlite3_files=False):
    repo, tag, pattern, digest, count = RELEASES[name]
    rows = [dict(gem=name, version=tag[1:], mode=m, files=int(count), sha256=digest,
                 max_memory=max_memory, guest_uid=int(os.getenv("GRUBY_GUEST_UID") or 0),
                 guest_fork=os.getenv("GRUBY_GUEST_FORK") == "1", passed=False) for m in ("link", "load")]
    with tempfile.TemporaryDirectory(dir=REPORT) as work:
        work = Path(work)
        root = work / "root"
        package = work / "ext.grubyext"
        try:
            # Keep RBS's project Gemfile outside the ancestry of /tmp,
            # where collection commands create independent projects.
            project = root / "project" if name == "rbs" else root
            root.mkdir()
            version, pattern, count = prepare(name, project)
            if project != root:
                (project / "main.rb").rename(root / "main.rb")
            shutil.copytree(vendor, root / "vendor")
            gems = [name + "@" + version]
            if name == "bootsnap":
                # Its static-library load-path test requires Prism inside a fork.
                gems.append("prism@" + RELEASES["prism"][1][1:])
            if name == "nio4r":
                # Its selectable stream specs negotiate TLS 1.2 and 1.3.
                gems.append("openssl@" + RELEASES["openssl"][1][1:])
            if name == "rbs":
                if rbs_network:
                    import ssl
                    certs = re.findall(rb"-----BEGIN CERTIFICATE-----[A-Za-z0-9+/=\r\n]+-----END CERTIFICATE-----",
                                       rbs_network.read_bytes())
                    if not certs:
                        raise ValueError("missing PEM certificates")
                    for cert in certs:
                        ssl.PEM_cert_to_DER_cert(cert.decode("ascii"))
                    (root / "rbs-roots.pem").write_bytes(b"\n".join(certs) + b"\n")
                    for row in rows:
                        row["tcp_allow"] = ["www.ruby-lang.org:80", "www.ruby-lang.org:443", "8.8.8.8:53"]
                import rbs_mirror
                rbs_mirror.stage(root, REPORT)
                # The CLI tests run bundle install in nested temporary projects.
                pins = CONFIG / "rbs-bundle.txt"
                cache = Path(os.getenv("GRUBY_GEM_CACHE") or REPORT / "rbs-gem-cache")
                subprocess.run([GRUBY, "gem", "install", "-gem-home", "-cache", cache,
                                "-dir", root / "bundle-gems", pins], check=True, timeout=timeout)
                # RubyGems queries the source index for packages that should
                # not be activated or installed in the guest gem home.
                catalog = CONFIG / "rbs-catalog.txt"
                subprocess.run([GRUBY, "gem", "install", "-cache", cache,
                                "-dir", work / "catalog", catalog], check=True, timeout=timeout)
                subprocess.run([os.getenv("GRUBY_RUBY") or "ruby", CONFIG / "rbs_index.rb",
                                pins, cache, root, catalog], check=True, timeout=timeout)
                # RBS exercises standard libraries as well as its own parser.
                for dep in ("prism", "io-console", "openssl"):
                    gems.append(dep + "@" + RELEASES[dep][1][1:])
            with (REPORT / f"{name}.buildlog").open("wb") as log:
                build_env = os.environ.copy()
                build_env.pop("GRUBY_FFI_BINDINGS", None)
                if name == "ffi":
                    import ffi_fixture
                    build_env["GRUBY_FFI_BINDINGS"] = ffi_fixture.build(root, CONFIG, log, timeout, GRUBY)
                subprocess.run([GRUBY, "ext", "build", "-o", package, *gems],
                               stdout=log, stderr=subprocess.STDOUT, check=True, timeout=timeout, env=build_env)
        except (OSError, ValueError, subprocess.SubprocessError, tarfile.TarError) as exc:
            for row in rows:
                row["error"] = str(exc)
            return rows

        def execute_mode(row):
            mode = row["mode"]
            binary = work / f"run-{mode}"
            built = False
            path = REPORT / f"{name}.{mode}.log"
            with path.open("wb") as log:
                try:
                    subprocess.run([GRUBY, "build", "-root", root, "-ext", package, "-o", binary],
                                   env=dict(os.environ, GRUBYNATIVE=mode), stdout=log,
                                   stderr=subprocess.STDOUT, check=True, timeout=timeout)
                    built = True
                    if name == "rbs" or (name == "sqlite3" and sqlite3_files):
                        if name == "sqlite3" and seed is not None:
                            row["seed"] = seed
                        run_batches(row, project, pattern, binary, log, timeout, rbs_jobs if name == "rbs" else 1)
                        return
                    args = [binary, name, version, mode, pattern]
                    if name in ("bootsnap", "sqlite3", "nokogiri"):
                        args.append("--verbose")
                    if seed is not None and name in ("sqlite3", "bootsnap", "nokogiri"):
                        args.extend(["--seed", str(seed)])
                        row["seed"] = seed
                    result = subprocess.run(args,
                                            env=dict(os.environ, GRUBY_GUEST_PROCESSES='1',
                                                     GRUBY_MAX_MEMORY=str(row['max_memory'])),
                                            stdout=log, stderr=subprocess.STDOUT, timeout=timeout)
                    row["exit"] = result.returncode
                except (OSError, subprocess.SubprocessError) as exc:
                    row["error"] = str(exc)
            output = path.read_text(errors="replace")
            marker = f"UPSTREAM {name} {version} {mode} {count} "
            row["native"] = native_entry(output, name, marker)
            row["loaded_all"] = loaded_all(output, name, mode, count, pattern)
            row.update(summary(output))
            if name == "nio4r":
                row["native"] &= "UPSTREAM_NATIVE nio4r TLS /" in output
            if name == "ffi":
                row["native"] &= ("UPSTREAM_NATIVE ffi __bound_call /" in output
                                  and "Verified prebuilt FFI fixture " in output
                                  and output.splitlines().count("testfunc() called") == 1)
                row["gc_enabled"] = "UPSTREAM_FFI_GC enabled" in output
                row["loaded_all"] &= row["gc_enabled"]
                if isolate and built:
                    isolate_ffi(row, root, pattern, binary, timeout)
            row["passed"] = passed(row)

        if parallel_modes:
            # Both gruby builds read the same frozen input. Keep executables,
            # guest filesystems and logs independent, and preserve row order.
            with ThreadPoolExecutor(max_workers=2) as pool:
                list(pool.map(execute_mode, rows))
        else:
            for row in rows:
                execute_mode(row)
    return rows


def merge_test_pins(shared, suite):
    """Suite lockfile pins supersede the shared test framework versions."""
    pins = {}
    for path in (shared, suite):
        seen = set()
        for line in path.read_bytes().splitlines():
            if not line.strip():
                continue
            name = line.split()[0]
            if name in seen:
                raise ValueError(f"duplicate test dependency in {path}: {name!r}")
            seen.add(name)
            pins[name] = line
    return b"\n".join(pins.values()) + b"\n"


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("gems", nargs="*")
    parser.add_argument("--timeout", type=int, default=600)
    parser.add_argument("--max-memory", type=int, default=1 << 30,
                        help="linear memory cap per guest in bytes (default 1 GiB)")
    parser.add_argument("--seed", type=int, help="Minitest seed for sqlite3, bootsnap and nokogiri")
    parser.add_argument("--isolate-ffi", action="store_true",
                        help="also run every FFI spec in a separate VM for diagnosis")
    parser.add_argument("--parallel-modes", action="store_true",
                        help="build and run link and load concurrently (RBS jobs apply per mode)")
    parser.add_argument("--sqlite3-files", action="store_true",
                        help="run every sqlite3 test file in its own VM to release large allocations")
    parser.add_argument("--rbs-jobs", type=int, default=1,
                        help="number of independent RBS batch VMs to run concurrently")
    parser.add_argument("--rbs-network", type=Path, metavar="CA_FILE",
                        help="allow the three external RBS TCP endpoints and embed public PEM roots")
    parser.add_argument("--guest-fork", action="store_true",
                        help="enable isolated guest block forks for all selected suites")
    args = parser.parse_args()
    os.environ["GRUBY_GUEST_FORK"] = "1" if args.guest_fork else "0"
    os.environ.pop("GRUBY_TCP_ALLOW", None)
    if args.max_memory <= 0:
        parser.error("--max-memory must be positive")
    if args.rbs_jobs < 1:
        parser.error("--rbs-jobs must be positive")
    names = args.gems or list(RELEASES)
    if set(names) - RELEASES.keys():
        parser.error("unknown gem")
    REPORT.mkdir(parents=True, exist_ok=True)
    rows = []
    with tempfile.TemporaryDirectory(dir=REPORT) as tmp:
        vendor = Path(tmp) / "vendor"
        subprocess.run([GRUBY, "gem", "install", "-dir", vendor,
                        CONFIG / "test-gems.txt"], check=True)
        for name in names:
            dependencies = vendor
            extra = CONFIG / f"{name}-gems.txt"
            if extra.exists():
                manifest = Path(tmp) / f"{name}.txt"
                manifest.write_bytes(merge_test_pins(CONFIG / "test-gems.txt", extra))
                dependencies = Path(tmp) / name
                layout = ["-gem-home"] if name == "rbs" else []
                subprocess.run([GRUBY, "gem", "install", *layout, "-dir", dependencies, manifest], check=True)
            results = run(name, dependencies, args.timeout, args.seed, args.isolate_ffi, args.rbs_jobs, args.parallel_modes, args.rbs_network, args.max_memory, args.sqlite3_files)
            rows.extend(results)
            print(json.dumps(results), flush=True)
            (REPORT / f"{name}.json").write_text(json.dumps(results, indent=2) + "\n")
    if not all(row["passed"] for row in rows):
        raise SystemExit(f"Incomplete upstream suites. See {REPORT}")


if __name__ == "__main__":
    main()
