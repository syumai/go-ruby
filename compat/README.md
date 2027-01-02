# Testing gruby against Ruby libraries

The [compatibility workflow](../.github/workflows/compat.yml) runs on pushes,
pull requests, manual dispatch and Mondays. Its three jobs report independently.
Download the logs from the workflow run, including when a job fails.

## Individual API cases

From the go-ruby root with Go, Make and Python 3.12+ installed, run

```sh
make compat
make compat CASES="actionview-render mail nokogiri"
GRUBY_OFFLINE=1 make compat
```

The first run downloads the [pinned gems](gems.txt) from RubyGems using
`gruby gem install`. The offline command requires a populated gruby cache.
Each case runs in a fresh process with its own guest filesystem. A nonzero
exit, missing completion line or 90-second timeout fails that case. Other
cases still run. See `bin/compat/results.json` and `bin/compat/<case>.log`.
To adjust concurrency after building, use `python3 compat/run.py --jobs 4`.

Add a file under [cases](cases) and assert a concrete result, including
failure behavior where appropriate. Every Ruby file is discovered automatically.
Add the name without its extension to [required.txt](required.txt) to guard
against accidental deletion. Keep gem dependencies and SHA-256 digests in
gems.txt. Review version changes alongside the affected tests.

These are selected API checks across installed gems, built-in libraries and
guest adapters. The pin count includes dependencies. A passing case does not
certify a whole gem. For example, Mail parses a message offline, pg and mysql2
check errors without a database host, and Active Record uses in-memory SQLite
with its background reaper disabled. Loofah checks read-only fragment queries.
The Nokogiri case checks edits to duplicate siblings, escaping, removal
and copy isolation. Loofah sanitization remains outside this coverage.

## Rails executable

`make compat-rails` builds the [integration fixture](rails/) and runs
HTTP, WebSocket, SMTP and restart checks. The full `make compat` target includes these checks and
CI publishes `bin/compat/rails.log` with the library reports. The fixture explicitly exercises each
engine because `rails/all` can rescue a missing dependency during boot.

## RubyGems and Bundler upstream tests

Run both tool suites, one of them, or a selection with extra files.

```sh
make compat-tools
make compat-tools TOOLS=rubygems
make compat-tools TOOLS=bundler
python3 compat/tool_suites.py rubygems --extra test_gem_resolver_composed_set.rb
GRUBY_OFFLINE=1 make compat-tools
```

The first run needs curl and network access. The [runner](tool_suites.py)
checks the SHA-256 of the CRuby 4.1.0 source release on every run, copies
only test trees to a temporary directory and installs [pinned test
dependencies](tools/gems.txt) with gruby. Offline runs reuse
`bin/tool-cache/` and the gruby gem cache. No host Ruby is required.

Each suite uses a fresh gruby process with the embedded libraries. The runner
loads whole test files without editing them or excluding individual examples.

| Tool | Upstream files | Minimum tests | Harness |
| --- | --- | ---: | --- |
| RubyGems 4.1.4 | [test/rubygems](tools/rubygems.txt) | 518 | [test-unit](tools/rubygems.rb) with the upstream helper |
| Bundler 4.1.4 | [spec/bundler/bundler](tools/bundler.txt) | 438 | [RSpec](tools/bundler.rb) with upstream builders, paths and helpers |

The Bundler harness mounts the embedded library at the path expected by the
specs. It bypasses the full development environment in `spec_helper.rb`.
The selection covers Gemfile evaluation, lockfile parsing and generation,
version selection, package archives, dependencies and resolver behavior.

See `bin/tools/results.json` and the adjacent logs. A missing file, version
mismatch, timeout, nonzero exit, incomplete summary, lower count or new
pending case fails the job. The one allowed upstream pending case is
`TestGemPackageTarWriter#test_add_file_signer`. RubyGems checks for
`OpenSSL::SSL`, which this build lacks.

Use repeated `--extra FILE` arguments relative to the corresponding upstream
directory to probe new files. These runs fail on unsupported behavior too.
For example, `test_gem_util_atomic_file_writer.rb` requires POSIX permission
changes. Other tests outside the baseline use native build subprocesses,
Ractors, RSA signing or live sockets. The guest cannot grant advisory
locks. RubyGems uses its unsupported-lock fallback, so concurrent writes
from multiple processes to a shared gem directory remain unsafe.

To expand CI coverage, add the filename to the tool's list, run the suite
and raise its minimum in `SUITES`. When upgrading CRuby, update the archive
URL, checksum, tool versions and coverage tests together.

## Upstream regression tests

Run `make compat-upstream` with Git, tar and network access. The runner
fetches a [pinned examples revision](upstream.sh) into bin, prepares a fresh
tree, and runs its selected upstream suites using this checkout's gruby.
No sibling checkout or host Ruby is required. Test sources and dependencies
are verified by the examples harness. See
[the suite selection and adapters](https://github.com/syumai/go-ruby-examples/tree/a4d17958b74628ae69ec0aec36bef0d3bee019e1/app).

The same job checks all 39 bcrypt 3.1.22 specs against the embedded C
extension and 62 nio4r 2.7.5 specs. Selector waits use cooperative Fibers.
TCP ByteBuffer specs require sockets and remain outside this selection.

The baseline is the committed report at that revision. Each suite must keep
at least its recorded test count and at most its recorded skips. Missing or
duplicate suites, empty runs, zero assertions, failures and errors fail the
job. Exact assertion counts can vary with the seed. See `bin/suites/README.md`
and the adjacent logs. Review suite selection and skip changes before moving
the revision in upstream.sh. Scheduled runs use the same pins as pull requests.

### Full upstream tests for the 13 explicit native profiles

Run `make gruby` followed by `python3 compat/gem_suites.py` from the project root.
Pass gem names for a targeted run, for example `python3 compat/gem_suites.py date json`.
Use the same build tools and GRUBY_RUBY as the individual native extension tests.

[releases.txt](gemext/releases.txt) pins each test archive, upstream test pattern
and expected file count. The runner embeds the original test or spec tree and
loads the packaged gem in a standalone Wasm CRuby app. It checks the package
version, mode and native entry point before running the upstream tests.
Minitest runs serially on WASI. The `loaded_all` field requires a marker after
all Test::Unit or Minitest files load, or evidence that RSpec visited every expected
file and reported no errors outside examples. The nio4r suite also checks
that ByteBuffer operations and selector backend discovery share the
generated native entry point. It bundles the pinned OpenSSL extension,
checks its TLS binding and runs the TLS 1.2 and 1.3 selector specs.
The OpenSSL runner checks that the BN, TLS, PKey and other native methods
share the same generated entry point. It records the EC bindings and, for
OpenSSL 3.2 or later, HPKE bindings in `UPSTREAM_OPENSSL_BINDINGS`. The
audit checks those names and their origin against the compiled version.
[openssl-gems.txt](gemext/openssl-gems.txt) adds the optional `prime`
dependency so the upstream suite defines `OpenSSL::TestBN#test_prime`.
The runner fails if that test is missing.

For DTLS, use libssl with the OpenSSL 3.2 event API or newer. Check
`UPSTREAM_OPENSSL` for the build and runtime versions and
`UPSTREAM_OPENSSL_SESSION` for `__dtls_open` from the same native entry
as the stream bindings. The DTLS 1.3 test needs libssl 4.1. To test a
second installation, prepend its `lib/pkgconfig` directory to
`PKG_CONFIG_PATH` when running `compat/gem_suites.py` and keep each
run's logs separately. The OpenSSL gem stays pinned to 4.1.0.
Minitest may print a partial summary after a load failure. A missing summary, zero tests, a nonzero exit,
a pending or skipped test, a failure or an error all keep the suite incomplete.

For RBS, install Git on the build host. The [mirror builder](rbs_mirror.py)
fetches six pinned commits of ruby/gem_rbs_collection into
`bin/gemtests/collection-*`, checks the objects with Git and packages them
for guest use. With `GRUBY_OFFLINE=1` a missing collection cache is an error.
The tests can read the collection and create local repositories without
access to host commands or network transport. The pinned mutex_m gem
provides the signatures used by the RBS installer tests.

The RBS runner loads the path dependency `rbs-amber` from the release's
`test/assets/test-gem/amber.gemspec` so the CLI and collection tests can
find the original signature directory. A symlink and gemspec in the
guest gem home keep it discoverable after `Gem.clear_paths`.
The [RBS test pins](gemext/rbs-gems.txt)
select the Minitest, minitest-mock and RSpec versions from the release's
Gemfile.lock. Suite pins take precedence over the shared test manifest
only for that suite. Duplicate names within either manifest are errors.

For the CLI tests, gruby installs [nine locked packages](gemext/rbs-bundle.txt)
into a separate guest gem home. The [index builder](gemext/rbs_index.rb)
reads those verified archives and [two catalog packages](gemext/rbs-catalog.txt)
with the host Ruby. It builds a file mirror with full and latest indexes
and compressed gemspecs. The catalog adds fileutils and rubygems-update
without installing either into the guest gem home. The guest's Bundler
config and `/tmp/.gemrc` point Bundler and RubyGems at `file:///mirror/`.
`Gem.latest_spec_for`, `Gem.latest_version_for` and `Gem.latest_rubygems_version`
therefore query the pinned mirror. These tests do not measure live registry
access or determine the latest public release. The upstream `bundle install`
and `bundle exec` commands, temporary Gemfiles and test sources are unchanged. Warm
`bin/gemtests/rbs-gem-cache` or set `GRUBY_GEM_CACHE` before an offline run.

The RBS and Bootsnap harnesses provide a minimal Gemfile for Bundler setup
in child VMs. RBS runs in `/project` so temporary projects in `/tmp`
cannot accidentally inherit that Gemfile. The harness links `/project/lib`
to the packaged RBS library and exposes pinned vendor directories via RUBYLIB.
RBS installs these pins, including rake, with `gruby gem install -gem-home`
so RubyGems can resolve dependencies and locate scripts under `/vendor`.
It loads Prism, io-console and OpenSSL alongside the parser. Its unit tests
retain a type environment for each library. To fit the guest heap, the runner
starts a fresh process for each group of up to eight files. It separates
standard library tests from parser tests and isolates CGI-escape, Encoding
and Ractor as in the [upstream tasks](https://github.com/ruby/rbs/blob/v4.4.1/Rakefile#L245-L259).
The runner also isolates `test/stdlib/constants_test.rb` because its
`__END__` section is visible to Ruby only as the main script. Single-file
batches use the guest child script loader. Each VM still loads the native
extension and the complete test file before Test::Unit runs.
Every matching path must appear exactly once per mode. The timeout applies
to each process. Use `--rbs-jobs 4` to run four independent VMs at once
when memory permits. The default is one. The runner records results in
the original batch order. Inspect `batches` for paths, exit status and individual counts.
Totals cover only batches with a load marker and a summary. Compare
`summarized_files` with `files` before interpreting partial counts.

For large recursive packing examples the test apps set `GRUBY_MAX_MEMORY=1073741824`
per VM. This is a growth ceiling. Ordinary apps still default to 256 MiB.
Run `python3 compat/gem_report.py` to print a Markdown checklist. Use a
fresh report directory for a single run, since targeted runs only replace
reports for the gems selected.

After a full run, `python3 -B compat/gem_report.py --audit` requires the
upstream source verification in each build log. It checks each mode's raw
logs for native entry points, file loading and test counts, including each
RBS batch. For sqlite3, Nokogiri and OpenSSL it also checks each required
`UPSTREAM_NATIVE` method against the generated entry file for that VM.
This verifies registration. It does not measure how often a test uses the
native method. Keep the `.buildlog`, `.link.log`, `.load.log` and `.json`
files together. A failing suite can pass this consistency check. Use
`--audit --compare --compare-cases PREVIOUS` to also check for regressions.

Use `--unresolved cases.csv` to run the audit and export one row per
non-passing case and mode. This requires verbose Minitest diagnostics.
The export fails if names are duplicated or status totals disagree with
the summary. It preserves the first diagnostic line from each report.

`python3 -B compat/gem_report.py --compare` checks each
mode against the [reviewed counts](../docs/rails-c-extensions.md). It flags
missing results, newly incomplete suites, abnormal exits, fewer tests or
more failures, errors, skips or pending cases. A zero exit from this
comparison only means the counts did not regress. Use the checkboxes and
the exit status of `gem_suites.py` for the full pass criterion. Review
failures individually because unchanged counts can hide different failures.

Nokogiri's pinned test dependencies include rubyzip 2.3.2 from the release
Gemfile so its XML writer is tested against a ZIP output stream. The SQLite
tests use the packaged engine's Ractor declaration when guest processes are
enabled. The upstream checks for a Ractor-safe build and for a build without
Ractor support are mutually exclusive. The runner reports the skipped branch
and retains its status in comparisons.

For OpenSSL, Bootsnap, sqlite3 and Nokogiri, keep the previous JSON reports and verbose logs
and run `python3 -B compat/gem_report.py --compare --compare-cases PREVIOUS`
with that directory. This also checks for missing names, duplicate results,
new failures or skips of previously passing cases, and mismatches between
link and load. The parsed results must agree with each framework's totals.
For sqlite3, a previous log from before the native binding markers only
identifies failures and errors. The same limitation applies to earlier
Nokogiri logs without `--verbose`. Current sqlite3 and Nokogiri logs must be verbose.
Both directories must contain verbose logs for OpenSSL and Bootsnap. For each other
gem present in either directory, keep the matching reports and logs in both.
Test::Unit names failures, errors, omissions and pending cases. RSpec names
failures and pending examples. Minitest without verbose output names only
failures and errors. For these suites the comparison checks newly affected
names and differences between modes. Their logs cannot identify a missing
successful case by name.

For long suites such as BigDecimal, run
`python3 -B compat/gem_suites.py --parallel-modes --timeout 1800 bigdecimal`.
The runner builds the extension once, then builds two executables and tests
them concurrently in independent VMs. Logs stay separate. The default
remains sequential. With RBS, `--rbs-jobs` is per mode, so enabling both
options can double the number of concurrent VMs and their memory use.

To reproduce Minitest ordering in both modes, use the seed printed in the
log, for example `python3 -B compat/gem_suites.py --seed 60866 sqlite3`.
This option applies to sqlite3, bootsnap and nokogiri. It changes execution
order only. The runner records the requested seed in each applicable report.

On Memory64, sqlite3 exercises seven cases that allocate strings larger
than INT_MAX. To isolate each file in a fresh VM, use a reactor built with
a 3 GiB ceiling and run
`python3 -B compat/gem_suites.py --sqlite3-files --max-memory 3221225472 --guest-fork --seed 60866 --parallel-modes --timeout 4500 sqlite3`.
This partitions the complete pinned file list. Each child receives the
same seed. Keep the original single-VM logs in another directory for
comparison. Use `python3 -B compat/gem_report.py --platform wasm64-wasi --compare-cases PREVIOUS`
on the full report directory to check the platform of every VM and
compare the individual sqlite3 case names and outcomes. A single-VM
allocation failure remains a separate result.

Per-mode logs, build logs and per-gem JSON reports are in `bin/gemtests`.
The reports record suite-level native loading. Individual calls can still use
the fallbacks documented in the [extension checklist](../docs/rails-c-extensions.md).

For ffi, the runner runs the pinned fixture's GNUmakefile with a native
compiler on the build machine. Selected objects from that build are
[bound into the extension](../ext/README.md#fixed-ffi-signatures).
The guest uses the upstream MAKE override to invoke a Ruby checker in a
child VM. It verifies the arguments, input file list and SHA-256 hashes of
the inputs and built library before reusing the build. No guest shell or
host make command is provided. The shared library is checked as a build
artifact. Calls use the linked objects. The guest enables the upstream
`FFI_TEST_GC=true` option so the three GC-dependent pointer cleanup
examples run. The runner checks the RSpec exclusion filter and requires
a GC marker in both the combined and individual logs. The suite installs
Fiddle 1.1.9 from a hash-pinned gem for the interop examples. These run
through Fiddle's upstream FFI backend. They do not exercise fiddle.so.

The ffi embedding test also builds the upstream `embed.c` using its own
`extconf.rb`, host mkmf and make. The SDK links `embed.o` into ffi_c and
calls `Init_embed_test` when ffi_c initializes. The child VM sees a
[prebuilt mkmf helper](gemext/ffi/mkmf.rb) and a manifest for this target.
With `GRUBY_GUEST_PROCESSES=1` the bare `make` command checks the saved
Makefile, extension sources and shared library against that manifest.
An input change requires a new trusted build. No recipe runs in the VM.
The test registers its callback with `do_work`, then calls the original
`EmbedTest.testfunc` outside the FFI call stack. The full-run audit requires
the C function's diagnostic, matching entry points and build verification.

RSpec stops before running examples when a spec fails to load. To also
diagnose every pinned ffi file in its own VM, run
`python3 -B compat/gem_suites.py --isolate-ffi ffi`. Per-file logs and
`results.json` are under `bin/gemtests/ffi.{link,load}.files/`. These
extra runs do not alter the combined result, exit status or checklist.

External TCP is disabled during upstream tests by default. To exercise
RBS's live HTTP, HTTPS and DNS connections, supply a public PEM CA bundle
with `python3 -B compat/gem_suites.py --rbs-network /etc/ssl/cert.pem rbs`.
This embeds only certificate blocks and records the grants in each RBS
result. Only RBS receives access to `www.ruby-lang.org:80`,
`www.ruby-lang.org:443` and `8.8.8.8:53`. Results depend on connectivity.
The runner ignores any inherited `GRUBY_TCP_ALLOW`.

Pass `--guest-fork` to enable experimental block forks for every selected
suite. The runner records `guest_fork` in each result. For example,
`python3 -B compat/gem_suites.py --guest-fork --parallel-modes --seed 55924 nokogiri`
runs the unmodified MockServer listener in an isolated guest. The child
accepts guest connections and reports them through a pipe. This does not
grant access to host sockets.
Run `python3 -B compat/gem_suites.py --guest-fork --parallel-modes --seed 60866 ffi`
to include forked callbacks and binary output through `IO.popen("-")`.
Bootsnap also loads the pinned Prism extension in a fork. Run
`python3 -B compat/gem_suites.py --guest-fork --parallel-modes --seed 60866 bootsnap sqlite3`
to exercise exit hooks, worker pipes and SQLite connection disposal.
To include the upstream ownership checks, run
`GRUBY_GUEST_UID=1001 python3 -B compat/gem_suites.py --guest-fork --parallel-modes --seed 60866 bootsnap`.
The report records the numeric guest ID. The cache reader checks ownership
using Bootsnap's C code and still only loads bytecode from its own VM.
See the [fork limitations](../docs/runtime.md).

The suite runner sets `GRUBY_GUEST_PROCESSES=1` on the packaged script.
This enables the experimental `ruby.Config.GuestProcesses` option. Ruby
children run synchronously in fresh Wasm sessions with private copies of the
packaged filesystem and at most two levels of nesting. They inherit no host
descriptors, mounted data, mail callback or database pools. Each VM has its
own memory limit. Native code linked or loaded by the app remains trusted.

For guest Ruby commands via `system`, `spawn`, Open3 or `IO.popen` under
a subdirectory of guest `/tmp`, the child
also receives a copy of the working directory with at most 512 entries,
256 KiB per file and 512 KiB of encoded setup data. Symlinks are copied
without following them. Output redirection is applied in the parent.
The command does not invoke a host shell.

With guest processes enabled, `system("rdoc ...")` and `system("rdoc", ...)`
use the packaged RDoc library in the calling VM so its index is visible on
the guest filesystem. This loads RDoc in the caller and does not isolate
library state. Shell expansion and pipelines are unsupported.

Guest pipes use separate CRuby IO descriptors on an unlinked file in the
private filesystem. Bytes written remain buffered until the descriptors
close. There is no OS pipe capacity or backpressure. Empty reads before
the writer closes can raise EAGAIN. Nonblocking reads can return
`:wait_readable`. Timed Ractor port receives poll the CRuby port without
entering an unsupported WASI thread wait.

This mode supports a subset of Ruby argv, buffered pipe redirection and
one-shot Ractors using retained source and marshalled arguments. Creating
one returns a guest handle. Calling `join`, `value` or selecting the first
of a list of guest handles runs the isolated VM once. Messages sent before
execution are queued by value. No child runs concurrently with its parent.
A child VM
can reconstruct frozen FFI library definitions directly referenced by a
block, including enums, callback signatures, scalar struct layouts and
registered library paths. It resolves bindings against its own SDK. A
shareable function argument can use a named module's Ruby `def self.call`
with retained source. Anonymous scalar records are copied by layout and
bytes. Parent globals, arbitrary methods, closures and native handles
are outside this transfer protocol.

Tasks run cooperatively on join and at selected wait points. A condition
wait releases the guest mutex. A worker calling `Mutex#sleep` releases its
lock and yields. `Thread#wakeup` makes that worker runnable. It reacquires
the mutex before returning, including on timeout. A worker exiting with
explicitly acquired mutexes or recursive monitor locks releases them as
its fiber unwinds. An untimed blocking Queue pop or explicit Mutex lock can
yield to another runnable task. Nonblocking and timed pops use CRuby's own
queue operations. A timed `Kernel.sleep` blocks the VM and yields after it returns.
A timeout cannot preempt another task. There is no parallel scheduling,
shared writable filesystem, general subprocess support, live Ractor messaging
or arbitrary block capture. Passing these tests does not establish parallelism or host terminal support.
