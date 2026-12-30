# Rails executable compatibility

See [Rails compatibility gaps](../../docs/rails-coverage.md) for missing features and proposed tests.

Run `make compat-rails` from the go-ruby root with Go, Python 3.12+ and
Make. The first build fetches [51 pinned gems](gems.txt). The runner copies
[the application](app/) to a temporary project, builds with
[Rails runtime options](../../docs/packaging.md#rails-runtime-options),
removes the project and launches the executable twice with an empty PATH.
Python runs a loopback SMTP sink and Go drives two WebSocket clients.
No host Ruby, external database or queue server is needed.

| Component | Checks in the executable |
| --- | --- |
| Railties | Production eager loading, autoloaded classes and engine migrations |
| Action Pack and View | Routes, ERB form, cookie session, CSRF token and sanitization |
| Active Record | SQLite schema, encrypted attribute round trip and ciphertext check |
| Active Storage | Disk service attachment, upload, download and PNG resize from 4×2 to 2×1 |
| Action Text | Persisted rich text, list numbering, HTML partial, layout and Trix attachment conversion |
| Active Job | Delayed GlobalID argument, failed first attempt, retry, mail delivery and delayed execution after restart |
| Action Mailer | Test delivery and message receipt at a local SMTP relay |
| Action Cable | Reject a foreign origin, subscribe two clients and broadcast through a channel |
| Action Mailbox | Import the encoded message, route by job, cache the subject and check delivered status |

The app generates fresh keys on boot and uses an in-memory database.
Only the queue and completion marker persist across launches.
Its exception response is for local diagnostics only. These checks cover
one VM per process and the async adapter. They exclude distributed queues,
production SMTP accounts, full image processing and Loofah scrubbers.
The fixture uses pinned Ruby sources and the built-in SQLite
adapter. It does not validate every native extension or arbitrary Gemfile.

The separate upstream suite runner exercises selected Rails tests. The
local Rails 8.1.4.1 run on macOS arm64 covered 3,493 tests and 9,745
assertions across nine groups with no failures, errors or omissions.
The [Hotwire](https://github.com/syumai/go-ruby-examples/tree/main/rails)
and [Mastodon](https://github.com/syumai/go-ruby-examples/tree/main/mastodon)
examples provide additional browser and application checks.
