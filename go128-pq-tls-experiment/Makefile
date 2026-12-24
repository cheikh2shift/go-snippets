.PHONY: certs build run bench traps clean all

GO ?= go1.28rc1 
GO_PREV ?=

all: certs build run

certs:
	@chmod +x scripts/*.sh
	./scripts/gen_certs.sh certs $(GO)

build:
	@mkdir -p bin
	$(GO) build -o bin/server ./cmd/server
	$(GO) build -o bin/client ./cmd/client
	$(GO) build -o bin/gencert-mldsa ./cmd/gencert-mldsa
	$(GO) build -o bin/bench ./cmd/bench

run: certs build
	./scripts/run_experiments.sh

bench: certs build
	./scripts/run_benchmarks.sh $(GO) $(GO_PREV)

traps:
	./scripts/check_binary_godebug.sh $(GO)

clean:
	rm -rf bin certs results traps/old_gomod/old_gomod traps/explicit_curves/explicit_curves
