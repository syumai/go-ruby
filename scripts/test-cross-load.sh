#!/bin/sh
# Use a local Linux toolchain image to compile the SDK for the Docker CPU.
# Only the temporary SDK working directory is sent to the compiler.
set -eu
gruby="$PWD/bin/gruby"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
cp examples/ext/demo.c examples/ext/LICENSE examples/ext/main.rb "$work/"
cd "$work"
export GOOS=linux GRUBY_TARGET_LIBC=glibc GRUBYNATIVE=load
GOARCH=$(docker image inspect golang:1.25-bookworm --format '{{.Architecture}}')
export GOARCH
for name in gcc ld objcopy; do
  cat >"$name" <<'DRIVER'
#!/bin/sh
set -eu
output=$(mktemp)
trap 'unlink "$output"' EXIT
COPYFILE_DISABLE=1 tar --format=ustar -cf - . | docker run -i --rm --network none --pull never golang:1.25-bookworm \
  sh -ec 'mkdir /tmp/sdk; cd /tmp/sdk; tar xf -; "$@" >&2; set -- ./*.o; if test -f module.so; then set -- "$@" module.so; fi; tar cf - "$@"' \
  sh "${0##*/}" "$@" >"$output"
tar xf "$output"
DRIVER
  chmod +x "$name"
done
export CC="$work/gcc" GRUBY_LD="$work/ld" GRUBY_OBJCOPY="$work/objcopy"
"$gruby" ext build -o demo.grubyext demo.c
unset CC GRUBY_LD GRUBY_OBJCOPY
"$gruby" build -o app -ext demo.grubyext main.rb
docker run --rm --network none --pull never -i golang:1.25-bookworm sh -eu <<'BUILD' | tar xf -
cd /tmp
mkdir -p runtime/licenses
arch=$(gcc -print-multiarch)
loader=$(readelf -l /bin/echo | sed -n 's/.*interpreter: \([^]]*\)].*/\1/p')
cp -L "$loader" runtime/
for lib in libc.so.6 libm.so.6 libpthread.so.0 libdl.so.2; do
  cp -L "/lib/$arch/$lib" runtime/
done
cp /usr/share/doc/libc6/copyright runtime/licenses/libc6
tar cf - runtime
BUILD
tag="gruby-cross:pid-$$"
"$gruby" oci -runtime runtime -tag "$tag" app
docker load -i image.tar
trap 'docker image rm "$tag" >/dev/null; rm -rf "$work"' EXIT
docker run --rm --network none --pull never "$tag" licenses -strict >/dev/null
result=$(docker run --rm --network none --pull never "$tag")
test "$result" = 42
echo "ok $GOOS/$GOARCH $result"
