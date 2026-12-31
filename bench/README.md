# Comparing CRuby hosts

Run `make bench-compare` from go-ruby with ruby-wasm checked out beside
it. Requires Go 1.27.5+, Python 3.9+, Node 22+, npm, curl, shasum, tar and
a host Ruby 3.4+ with development tools and the CRuby native build prerequisites. The script builds CRuby 4.1.0 without
JIT from a verified tarball or uses the executable in NATIVE_RUBY. It checks
the sibling reactor hash and each interpreter's RUBY_VERSION. Run `make bench`
separately for Go heap allocation counts. Guest linear memory and RSS are
not included in those allocation figures.

[Median latency](results/results.md) · [Raw samples](results/raw.csv) ·
[Go allocations](results/allocations.txt)

* **native** is the matching CRuby CLI running a persistent top-level binding.
* **node** runs the WASI reactor on Node's WebAssembly runtime.
* **metered** runs the sandbox-workers adapter on Node with a 64 MiB limit
  and a 1 billion tick budget. It includes the sandbox host and validation.
* **go** uses the translated Go worker with compiler optimizations disabled
  on the generated packages.
* **go-mixed** uses the same worker and flags as the current gruby build.
  Generated chunks over 1,200,000 bytes use -N -l except for p14,
  which contains the interpreter loop Fn10921. The generated package
  index can change after regeneration. [Historical samples](results/before-p11.csv)
  used a smaller build before SQLite and MessagePack were linked, with
  optimization disabled on the old interpreter loop in p11.

Cold measures process launch through the first answer to 6*7, seven
fresh processes per host, excluding shutdown. Warm measures one request
and response over pipes in a persistent worker, including parsing, evaluation,
inspection, host calls, scheduling and IPC. Each workload discards five
warm-ups and records 21 requests per host in rotating order. The harness
rejects inconsistent answers. Timings are elapsed times on one Apple M2 Pro
and include background build activity. The semver workload parses 200
versions and selects the largest using semantic 1.6.1. The harness checks
the gem SHA-256 and evaluates its version.rb on each host before warm-up.
Other workloads use Ruby core operations. See the
[HTTP benchmarks](https://github.com/syumai/go-ruby-examples/blob/main/results/http.txt)
for application measurements.
New measurements stay in bench/.work.

## Compatibility and native bridge measurements

After `make gruby`, run `python3 bench/compat.py` on Linux or macOS.
It uses a fresh download cache, then records three offline runs, a
standalone build and three process launches. The expanded gem cache and
Go build cache may already be warm. RSS covers the measured child process.
The compatibility workflow archives the JSON report with its revision.

[SDK workloads](sdk.rb) time repeated calls inside the guest in link and
load mode. The 1 MiB case swaps two bytes in a borrowed string. The array
case copies 128 elements and the hash case looks up one of 64 keys.

`python3 bench/recycle.py /absolute/path/to/server` needs a Rack binary
returning 200 at GET /. Each run sends 201 sequential requests on one
connection and retires the VM every 20 calls. It also verifies admission
control during an incomplete upload and termination with SIGTERM.

### SDK protocol 8

Local macOS arm64 measurements compare 005285b (protocol 7) with the
packed representation and reusable encoder. Each executable used the
same [guest script](sdk.rb). We rotated the baseline, packed-only and
reusable builds over five rounds per mode. The table reports the median
of each executable's five per-call averages. Allocation counts use
`GC.stat(:total_allocated_objects)` and include Ruby argument construction
and checks. They exclude Go allocations and native buffer sizes.

| Workload | Link µs before → after | Load µs before → after | Ruby objects/call before → after |
|---|---:|---:|---:|
| Integer | 10.71 → 9.96 | 11.05 → 10.85 | 41 → 25 |
| 1 MiB string | 9.36 → 5.18 | 9.71 → 6.45 | 36 → 20 |
| Array copy, 128 integers | 500.00 → 125.92 | 500.53 → 125.78 | 3,623 → 23 |
| Array store, 128 integers | 499.03 → 149.42 | 496.72 → 149.40 | 3,694 → 71 |
| Hash lookup, 64 integer pairs | 349.74 → 119.90 | 348.23 → 118.89 | 2,809 → 96 |
| TypedData | 12.99 → 13.03 | 13.71 → 13.60 | 83 → 51 |

Most of the array speedup came from packing. Reuse reduced allocations
further, but increased the link array-store time from 133.58 to 149.42 µs
compared with packing alone. TypedData latency was essentially unchanged.

### Historical comparisons

The compatibility job downloads up to five earlier successful push reports
from main. It compares only distinct revisions with the same operating
system, architecture and Go version. A run's repeated startup measurements
contribute their median. Changes in the CPU model, host load, network or
build caches can still affect timings. Cold here means an empty gem archive
cache, as described above.

The job summary marks increases exceeding both 20% of the historical median
and three median absolute deviations. This is an advisory threshold. At
least three comparable measurements are required per metric. Older reports
without allocation counts still contribute timing data. The gruby-compat
artifact includes performance.json and trends.json with the baseline
revisions and measurements. Missing or expired artifacts reduce the sample
count.

To reproduce with downloaded reports, list previous files newest first.

```sh
python3 -B bench/trends.py current/performance.json previous/performance.json older/performance.json oldest/performance.json
```

Use `--github` instead of local history files to query Actions with an
authenticated gh CLI. Set GITHUB_RUN_ID to the measured run ID when
replaying an older revision. The JSON comparison is written beside the
current report.
