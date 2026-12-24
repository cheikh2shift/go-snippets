#!/usr/bin/env bash
set -euo pipefail

GO_BIN="${1:-go}"

echo "==> Checking DefaultGODEBUG silent-disable traps with $GO_BIN..."
"$GO_BIN" version

echo ""
echo "1) Building traps/old_gomod (declares go 1.23)..."
(
  cd traps/old_gomod
  "$GO_BIN" build -o old_gomod .
  echo "   DefaultGODEBUG lines:"
  "$GO_BIN" version -m ./old_gomod | grep -E "DefaultGODEBUG|^\s*mod\s" || true
  ./old_gomod
)

echo ""
echo "2) Building traps/explicit_curves (declares go 1.28, overrides CurvePreferences)..."
(
  cd traps/explicit_curves
  "$GO_BIN" build -o explicit_curves .
  echo "   DefaultGODEBUG lines:"
  "$GO_BIN" version -m ./explicit_curves | grep -E "DefaultGODEBUG|^\s*mod\s" || true
  ./explicit_curves
)
