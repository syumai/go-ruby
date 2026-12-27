# Keep compiler optimization for smaller functions. The largest translated
# chunks spend minutes in Go SSA optimization on a cold build.
vm_package=${GRUBY_VM_PACKAGE:-p13}
for file in internal/internal/wasm2go/p*/p*_pure.go; do
    # Extension sets change the position of the interpreter loop.
    case "$file" in */"$vm_package"/"$vm_package"_pure.go) continue ;; esac
    if [ "$(wc -c < "$file")" -gt 1200000 ]; then
        dir=${file%/*}
        echo "-gcflags='github.com/syumai/go-ruby/$dir=-N -l'"
    fi
done
