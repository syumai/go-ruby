#!/bin/sh
# Run against a local Debian bookworm toolchain image. No network needed.
set -eu
gruby="$PWD/bin/gruby"
work=$(mktemp -d)
tag="gruby-runtime-test:pid-$$"
trap 'rm -rf "$work"' EXIT
cd "$work"
docker run --rm --network none --pull never -i golang:1.25-bookworm sh -eu <<'BUILD' | tar xf -
cd /tmp
mkdir -p runtime/licenses
gcc -x c - -o app -lm <<'C'
#include <math.h>
#include <stdio.h>
#include <unistd.h>
int main(void) {
    volatile double x = 81;
    if (getuid() != 65532 || sqrt(x) != 9 ||
        access("/usr/share/licenses/libc6", R_OK)) return 1;
    puts("ok");
}
C
arch=$(gcc -print-multiarch)
loader=$(readelf -l app | sed -n 's/.*interpreter: \([^]]*\)].*/\1/p')
cp -L "$loader" /lib/"$arch"/libc.so.6 runtime/
cp /usr/share/doc/libc6/copyright runtime/licenses/libc6
cp -L /lib/"$arch"/libm.so.6 .
tar cf - app runtime libm.so.6
BUILD
reject() {
    if "$gruby" oci -o failed.tar "$@" app 2>error; then exit 1; fi
    test ! -e failed.tar
}
reject
grep -q 'needs -runtime' error
reject -runtime runtime
grep -q 'missing runtime library libm.so.6' error
ln -s ../libm.so.6 runtime/libm.so.6
reject -runtime runtime
grep -q 'unexpected runtime input' error
unlink runtime/libm.so.6
mv libm.so.6 runtime/
"$gruby" oci -tag "$tag" -runtime runtime app
docker load -i image.tar
trap 'docker image rm "$tag" >/dev/null; rm -rf "$work"' EXIT
docker run --rm --pull never --network none "$tag"
