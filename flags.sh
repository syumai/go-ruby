# Keep compiler optimization for smaller functions. The largest translated
# chunks spend minutes in Go SSA optimization on a cold build.
vm_package=${GRUBY_VM_PACKAGE:-p12}
root=internal/internal/wasm2go
prefix=github.com/syumai/go-ruby/$root
if ! test -d "$root"; then
    prefix=github.com/syumai/rubywasm2go
    root=$(GOWORK=off go list -mod=readonly -f '{{.Dir}}' "$prefix") || exit 1
fi
for file in "$root"/p*/p*_pure.go; do
    # Extension sets change the position of the interpreter loop.
    case "$file" in */"$vm_package"/"$vm_package"_pure.go) continue ;; esac
    dir=${file%/*}
    if [ "$(wc -c < "$file")" -gt 1200000 ] || [ "${dir##*/}" = p7 ] || [ "${dir##*/}" = p8 ]; then
        echo "-gcflags='$prefix/${dir##*/}=-N -l'"
    fi
done
