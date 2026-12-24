#!/usr/bin/env bash
set -euo pipefail

GO_BIN="${1:-go}"
GO_PREV="${2:-}"
RESULTS_DIR="results"
mkdir -p "$RESULTS_DIR"

echo "==> Running crypto microbenchmarks (ML-KEM, ML-DSA, SHA-3) with $GO_BIN..."
"$GO_BIN" version
"$GO_BIN" test -bench=. -benchmem -count=3 ./bench | tee "$RESULTS_DIR/bench_crypto_new.txt"

if [[ -n "$GO_PREV" ]] && command -v "$GO_PREV" >/dev/null 2>&1; then
  echo ""
  echo "==> Running comparison microbenchmarks with $GO_PREV..."
  "$GO_PREV" version
  "$GO_PREV" test -bench=. -benchmem -count=3 ./bench | tee "$RESULTS_DIR/bench_crypto_prev.txt"
  if command -v benchstat >/dev/null 2>&1; then
    echo ""
    echo "==> benchstat comparison (prev -> new):"
    benchstat "$RESULTS_DIR/bench_crypto_prev.txt" "$RESULTS_DIR/bench_crypto_new.txt"
  else
    echo "Tip: install benchstat (go install golang.org/x/perf/cmd/benchstat@latest) to diff prev vs new."
  fi
fi

echo ""
echo "==> Running TLS handshake cost comparison (default vs tlsdemote256ecc=0 vs tlskex=pq)..."
if [[ -x "./bin/bench" && -f "certs/p384/leaf.crt" ]]; then
  echo ""
  ./bin/bench -n 500 | tee "$RESULTS_DIR/bench_tls_default.txt"
  echo ""
  GODEBUG=tlsdemote256ecc=0 ./bin/bench -n 500 | tee "$RESULTS_DIR/bench_tls_demote0.txt"
  echo ""
  GODEBUG=tlskex=pq ./bin/bench -n 500 | tee "$RESULTS_DIR/bench_tls_pq.txt"
  echo ""
  GODEBUG=tlskex=no256ecc,tlsdemote256ecc=0 ./bin/bench -n 500 | tee "$RESULTS_DIR/bench_tls_no256_demote0.txt"
else
  echo "Build binaries and generate certs first (make certs build)."
fi
