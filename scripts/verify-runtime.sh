#!/bin/sh
# Check the published module against the notices shipped by the standard CLI.
set -eu
module=github.com/syumai/rubywasm2go
go mod download "$module"
dir=$(go list -m -f '{{.Dir}}' "$module")
version=$(go list -m -f '{{.Version}}' "$module")
for file in ruby.sha256 LICENSE-RUBY LICENSE-BSDL LICENSE.wasm2go LICENSE.wasmify; do
    cmp "$dir/$file" "$file"
done
cmp "$dir/LICENSE-MIT" LICENSE
for file in LICENSE DISTRIBUTION.md; do
    cmp "$dir/$file" "licenses/go/$module@$version/$file"
done
find "$dir/licenses" -type f -print | while IFS= read -r file; do
    cmp "$file" "${file#"$dir/"}"
done
(cd "$dir" && shasum -a 256 -c ruby_wasm2go.sha256 >/dev/null)
