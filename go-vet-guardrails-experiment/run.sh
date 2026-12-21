#!/usr/bin/env bash
set -euo pipefail

GO_BIN="${GO_BIN:-go1.28rc1}"
ROOT="$(cd "$(dirname "$0")" && pwd)"

if ! command -v "$GO_BIN" >/dev/null 2>&1; then
  echo "error: '$GO_BIN' not found." >&2
  echo "Install Go 1.28 RC1 with:" >&2
  echo "  go install golang.org/dl/go1.28rc1@latest && go1.28rc1 download" >&2
  echo "Or pass GO_BIN=go if your default go toolchain is 1.28 RC1." >&2
  exit 1
fi

echo "==> Go version"
"$GO_BIN" version

echo ""
echo "==> Library tests (example.com/db)"
(cd "$ROOT/db" && GOEXPERIMENT=vetfiles "$GO_BIN" mod tidy && GOEXPERIMENT=vetfiles "$GO_BIN" test -v ./...)

echo ""
echo "==> Consumer Trial A WITH GOEXPERIMENT=vetfiles (expected to FAIL before running tests)"
if (cd "$ROOT/app" && GOEXPERIMENT=vetfiles "$GO_BIN" mod tidy && GOEXPERIMENT=vetfiles "$GO_BIN" test -v ./...); then
  echo "WARNING: expected Trial A to fail with a sqlquery diagnostic." >&2
  exit 1
else
  echo "OK: Trial A failed as expected (go.vet caught BadQuery)."
fi

echo ""
echo "==> Consumer baseline WITHOUT GOEXPERIMENT=vetfiles (expected to PASS)"
(cd "$ROOT/app" && "$GO_BIN" test -v ./...)

echo ""
echo "Done. See README.md for Trials B (SemVer trap), C (disable . \"sqlquery\"), and D (-exec/agents)."
