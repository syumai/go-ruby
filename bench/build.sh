set -eu
export CGO_ENABLED=0
prefix=github.com/syumai/rubywasm2go
go build -gcflags="$prefix/...=-N -l" -ldflags="-s -w" -o bin/worker ./bench
make bin/optimized
