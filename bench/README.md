# Comparing CRuby hosts

Run `make bench-compare` from go-ruby with ruby-wasm checked out beside
it. Requires Go 1.25+, Python 3.9+, Node 22+, npm, curl, shasum, tar and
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
  Generated chunks over 1,200,000 bytes use -N -l except for p11.
  A CPU profile of BenchmarkSum attributed 83% of sampled CPU time to
  Fn6925 in p11 before enabling optimization there. The generated package
  index can change when regenerating the interpreter. The 10,000-element
  sum dropped from 60.06 ms to 2.42 ms across these runs.
  [Earlier samples](results/before-p11.csv) used the same go-mixed flags
  with optimization disabled on p11 as well.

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
