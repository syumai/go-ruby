set -eu
if [ -n "${NATIVE_RUBY:-}" ]; then exit; fi
work=../ruby-wasm/.wasmify
mkdir -p "$work/native41"
if [ ! -f "$work/ruby-4.1.0.tar.xz" ]; then
    curl -fsSL --retry 3 https://cache.ruby-lang.org/pub/ruby/4.1/ruby-4.1.0.tar.xz -o "$work/ruby-4.1.0.tar.xz"
fi
echo "8376efd7f7bc01d7ab3af91da06f84eac2116092a06f1d01123eef4c0aba0236  $work/ruby-4.1.0.tar.xz" | shasum -a 256 -c -
if [ ! -x "$work/native41/ruby" ]; then
    tar xf "$work/ruby-4.1.0.tar.xz" --strip-components=1 -C "$work/native41"
    cd "$work/native41"
    ./configure --disable-install-doc --disable-yjit --disable-rjit --without-gmp --with-ext=json,stringio,strscan,date
    make no_git=no yes_git=no -j6 ruby
fi
