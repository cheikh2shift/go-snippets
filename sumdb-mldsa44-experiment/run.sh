#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")"

if [[ -n "${GO:-}" ]]; then
  GO_BIN="$GO"
elif command -v go1.28rc1 >/dev/null 2>&1; then
  GO_BIN="go1.28rc1"
elif command -v go >/dev/null 2>&1; then
  GO_BIN="go"
else
  echo "Error: Go toolchain not found. Install Go 1.28rc1 with:" >&2
  echo "  go install golang.org/dl/go1.28rc1@latest && go1.28rc1 download" >&2
  exit 1
fi

echo "================================================================"
echo " Go 1.28rc1 Experiment: ML-DSA-44 Required for sum.golang.org"
echo "================================================================"
echo "Toolchain: $($GO_BIN version)"
echo ""

echo "--- [1/3] Inspecting built-in sum.golang.org keys ---"
"$GO_BIN" run ./cmd/inspect-keys
echo ""

echo "--- [2/3] Running dual-signature & stale-cache simulation ---"
"$GO_BIN" run ./cmd/dual-sig-lab
echo ""

echo "--- [3/3] Checking GOSUMDB overrides & GOFIPS140 behavior ---"
"$GO_BIN" run ./cmd/gosumdb-check
echo ""

if [[ "${RUN_LIVE:-0}" == "1" ]]; then
  echo "--- [LIVE] Checking live sum.golang.org ---"
  GO="$GO_BIN" bash ./live/check_live_sumdb.sh
else
  echo "Tip: Run live verification against sum.golang.org with:"
  echo "  RUN_LIVE=1 ./run.sh"
fi
