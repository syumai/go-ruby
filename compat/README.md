# Testing gruby against Ruby libraries

The [compatibility workflow](../.github/workflows/compat.yml) runs on pushes,
pull requests, manual dispatch and Mondays. Its two jobs report independently.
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
Mutable DOM operations and Loofah sanitization are outside this coverage.

## Upstream regression tests

Run `make compat-upstream` with Git, tar and network access. The runner
fetches a [pinned examples revision](upstream.sh) into bin, prepares a fresh
tree, and runs its selected upstream suites using this checkout's gruby.
No sibling checkout or host Ruby is required. Test sources and dependencies
are verified by the examples harness. See
[the suite selection and adapters](https://github.com/syumai/go-ruby-examples/tree/3b61651ff18ffec5ab5d7ed63efc82d4a9c94f1e/app).

The baseline is the committed report at that revision. Each suite must keep
at least its recorded test count and at most its recorded skips. Missing or
duplicate suites, empty runs, zero assertions, failures and errors fail the
job. Exact assertion counts can vary with the seed. See `bin/suites/README.md`
and the adjacent logs. Review suite selection and skip changes before moving
the revision in upstream.sh. Scheduled runs use the same pins as pull requests.
