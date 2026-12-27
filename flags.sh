# Keep compiler optimization for smaller functions. The largest translated
# chunks spend minutes in Go SSA optimization on a cold build.
for file in internal/internal/wasm2go/p*/p*_pure.go; do
    # Fn8620 contains the interpreter loop in CRuby 4.1.0.
    case "$file" in */p13/p13_pure.go) continue ;; esac
    if [ "$(wc -c < "$file")" -gt 1200000 ]; then
        dir=${file%/*}
        echo "-gcflags='github.com/syumai/go-ruby/$dir=-N -l'"
    fi
done
