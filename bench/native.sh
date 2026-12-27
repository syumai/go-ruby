set -eu
if [ -n "${NATIVE_RUBY:-}" ]; then exit; fi
work=../ruby-wasm/.wasmify
mkdir -p "$work/native"
if [ ! -f "$work/ruby.tar.xz" ]; then
    curl -fsSL --retry 3 https://cache.ruby-lang.org/pub/ruby/3.4/ruby-3.4.9.tar.xz -o "$work/ruby.tar.xz"
fi
echo "4231c54072601a171faed1699f105985e9971c94cd382b78feb4eb44eec2dd1a  $work/ruby.tar.xz" | shasum -a 256 -c -
if [ ! -x "$work/native/ruby" ]; then
    tar xf "$work/ruby.tar.xz" --strip-components=1 -C "$work/native"
    cd "$work/native"
    ./configure --disable-install-doc --disable-yjit --disable-rjit --without-gmp --with-ext=json,stringio,strscan,date,monitor
    make -j6
fi
