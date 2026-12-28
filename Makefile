# Asyncify produces very large functions. Skip costly compiler optimization
# of the generated interpreter when iterating locally.
GOFLAGS_RUBY ?= $(shell sh flags.sh)
RUBY_WASM ?= ../ruby-wasm
.PHONY: build gruby test generate sync
build: gruby
gruby:
	CGO_ENABLED=0 go build $(GOFLAGS_RUBY) -ldflags="-s -w" -o bin/gruby ./cmd/gruby
test:
	CGO_ENABLED=0 go test $(GOFLAGS_RUBY) ./...
generate:
	$(MAKE) -C $(RUBY_WASM) generate
	$(MAKE) sync
sync: stdlib
	test -f $(RUBY_WASM)/build/internal/internal/wasm2go/data.bin.gz
	rm -rf internal/internal/wasm2go
	mkdir -p internal/internal
	cp -R $(RUBY_WASM)/build/internal/internal/wasm2go internal/internal/
	patch -p1 < memfs.patch
	cp $(RUBY_WASM)/build/internal/ruby.go internal/
	cd $(RUBY_WASM) && shasum -a 256 ruby.wasm > $(CURDIR)/ruby.sha256

.PHONY: bench bench-compare
bench:
	CGO_ENABLED=0 go test $(GOFLAGS_RUBY) -run '^$$' -bench . -benchmem -count=3 .
bench-compare:
	bash bench/native.sh
	cd ../ruby-wasm && shasum -a 256 -c ../go-ruby/ruby.sha256 && npm ci
	bash bench/build.sh
	python3 bench/compare.py

.PHONY: stdlib
stdlib:
	cp $(RUBY_WASM)/ruby-stdlib.zip internal/stdlib.zip

.PHONY: bin/optimized
bin/optimized:
	CGO_ENABLED=0 go build $(GOFLAGS_RUBY) -ldflags="-s -w" -o bin/optimized ./bench

.PHONY: compat compat-upstream
compat: gruby
	python3 -B -m unittest discover -s compat
	python3 compat/run.py $(CASES)
compat-upstream: gruby
	sh compat/upstream.sh
