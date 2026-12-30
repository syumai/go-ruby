RUBY_WASM ?= ../ruby-wasm
GOFLAGS_RUBY ?= $(shell sh flags.sh)
export CGO_ENABLED := 0
.PHONY: build gruby test compat compat-upstream compat-tools bench bench-compare generate sync stdlib bin/optimized

build: gruby
gruby:
	go build $(GOFLAGS_RUBY) -ldflags="-s -w" -o bin/gruby ./cmd/gruby
test:
	go test $(GOFLAGS_RUBY) ./...
ifeq ($(strip $(CASES)),)
compat: compat-rails
endif
compat: gruby
	python3 -B -m unittest discover -s compat
	python3 compat/run.py $(CASES)
compat-tools: gruby
	python3 -B compat/tool_suites.py $(TOOLS)
compat-upstream: gruby
	sh compat/upstream.sh
bench:
	go test $(GOFLAGS_RUBY) -run '^$$' -bench . -benchmem -count=3 .
bin/optimized:
	go build $(GOFLAGS_RUBY) -ldflags="-s -w" -o $@ ./bench
bench-compare:
	sh scripts/compare.sh
generate:
	$(MAKE) -C "$(RUBY_WASM)" generate
	$(MAKE) sync
sync:
	sh scripts/sync.sh "$(RUBY_WASM)"
stdlib:
	cp "$(RUBY_WASM)/ruby-stdlib.zip" internal/stdlib.zip

.PHONY: compat-rails
compat-rails: gruby
	mkdir -p bin/compat
	python3 -B compat/rails/run.py >bin/compat/rails.log 2>&1 || { cat bin/compat/rails.log; exit 1; }
	cat bin/compat/rails.log
