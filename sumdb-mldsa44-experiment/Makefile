GO ?= $(shell if command -v go1.28rc1 >/dev/null 2>&1; then echo go1.28rc1; else echo go; fi)

.PHONY: all keys dual-sig gosumdb live check-version clean

all: check-version keys dual-sig gosumdb

check-version:
	@echo "==> Using Go toolchain: $$($(GO) version)"

keys:
	@echo ""
	@echo "==> Experiment 1: Inspecting real sum.golang.org verifier keys"
	$(GO) run ./cmd/inspect-keys

dual-sig:
	@echo ""
	@echo "==> Experiment 2: Dual-signature verification & stale-cache lab (both required, not one)"
	$(GO) run ./cmd/dual-sig-lab

gosumdb:
	@echo ""
	@echo "==> Experiment 3: GOSUMDB override semantics & GOFIPS140 matrix"
	$(GO) run ./cmd/gosumdb-check

live:
	@echo ""
	@echo "==> Experiment 4 (Optional, needs network): Live sum.golang.org check"
	GO="$(GO)" bash ./live/check_live_sumdb.sh

clean:
	rm -rf /tmp/sumdb-mldsa44-live-*
