# Rails executable compatibility

Run `make compat-rails` from the go-ruby root with Go, Python 3.12+ and
Make. The first build fetches [51 pinned gems](gems.txt). The runner copies
[the application](app/) to a temporary project, builds with
`gruby rack build -rails -jobs 100`, removes the project and launches
only the executable with an empty PATH. No host Ruby, SMTP, database or
queue server is used.

| Component | Checks in the executable |
| --- | --- |
| Railties | Production eager loading, autoloaded classes and engine migrations |
| Action Pack and View | Routes, ERB form, cookie session, CSRF token and sanitization |
| Active Record | SQLite schema, encrypted attribute round trip and ciphertext check |
| Active Storage | Disk service attachment, upload and download inside the guest |
| Action Text | Persisted rich text, list numbering, HTML partial and layout |
| Active Job | Delayed GlobalID argument, failed first attempt, retry and mail delivery |
| Action Mailer | Compose and deliver through the test delivery method |
| Action Mailbox | Import the encoded message, route by job, cache the subject and check delivered status |

The app generates fresh keys on boot and uses an in-memory database.
Its exception response is for local diagnostics only. The assertions use
one VM and do not cover concurrent queues, durable retries, image variants,
external email or Action Cable WebSocket traffic. The read-only HTML adapter
covers basic fragments and restricts custom tag and attribute lists to its
existing policy. Mutable attachment galleries and Loofah scrubbers remain
unsupported. The fixture uses pinned Ruby sources and the built-in SQLite
adapter. It does not validate every native extension or arbitrary Gemfile.

The separate upstream suite runner exercises selected Rails tests. The
local Rails 8.1.4.1 run on macOS arm64 covered 3,493 tests and 9,745
assertions across nine groups with no failures, errors or omissions.
The [Hotwire](https://github.com/syumai/go-ruby-examples/tree/main/rails)
and [Mastodon](https://github.com/syumai/go-ruby-examples/tree/main/mastodon)
examples provide additional browser and application checks.
