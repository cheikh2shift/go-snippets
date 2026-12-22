#!/usr/bin/env bash
set -euo pipefail

# Live experiment against https://sum.golang.org (requires internet access).
# Compares:
#   1. Live /latest signature lines from sum.golang.org
#   2. Go 1.28 default verification (requires BOTH ML-DSA-44 and Ed25519)
#   3. Ed25519-only GOSUMDB override (drops ML-DSA-44 requirement)
#   4. GOFIPS140=v1.0.0 (silently strips ML-DSA-44 key from knownGOSUMDB)

GO_BIN="${GO:-$(command -v go1.28rc1 || command -v go)}"
ED25519_OVERRIDE='sum.golang.org+033de0ae+Ac4zctda0e5eza+HJyk9SxEdh+s3Ux18htTTAD8OuAn8'
TEST_MOD='golang.org/x/text@v0.21.0'

TMPDIR_ROOT="$(mktemp -d /tmp/sumdb-mldsa44-live-XXXXXX)"
trap 'rm -rf "$TMPDIR_ROOT"' EXIT

echo "Using: $($GO_BIN version)"
echo ""

echo "=== [1] Fetching live https://sum.golang.org/latest ==="
if command -v curl >/dev/null 2>&1; then
  LATEST="$(curl -fsSL https://sum.golang.org/latest)"
  echo "$LATEST"
  echo ""
  echo "Signature count (lines starting with em-dash):"
  echo "$LATEST" | grep -c '^— ' || true
  echo "Total byte size: $(printf '%s' "$LATEST" | wc -c) bytes"
else
  echo "curl not found; skipping raw /latest inspection."
fi
echo ""

run_case() {
  local label="$1"
  local gosumdb="$2"
  local gofips="$3"
  local work="$TMPDIR_ROOT/$(echo "$label" | tr ' /=' '___')"
  local modcache="$work/modcache"
  mkdir -p "$work/src" "$modcache"

  echo "=== $label ==="
  echo "  GOSUMDB=$gosumdb"
  echo "  GOFIPS140=${gofips:-<default>}"

  (
    cd "$work/src"
    "$GO_BIN" mod init example.com/livecheck >/dev/null 2>&1
    GOMODCACHE="$modcache" GOSUMDB="$gosumdb" GOFIPS140="$gofips" \
      "$GO_BIN" get "$TEST_MOD"
  )

  local latest_file="$modcache/cache/download/sumdb/sum.golang.org/lookup/${TEST_MOD}"
  if [[ -f "$latest_file" ]]; then
    echo "  Cached lookup signatures:"
    grep '^— ' "$latest_file" | awk '{print "    " $1, $2, "(" length($3) " b64 chars)"}'
  else
    echo "  (No sumdb lookup file written — expected when GOSUMDB=off)"
  fi
  echo ""
}

run_case "[2] Go 1.28 default (dual required)" "sum.golang.org" ""
run_case "[3] Ed25519-only GOSUMDB override" "$ED25519_OVERRIDE" ""
run_case "[4] GOSUMDB=off" "off" ""
run_case "[5] GOFIPS140=v1.0.0 (no ML-DSA)" "sum.golang.org" "v1.0.0"

echo "Done! All temporary module caches were isolated under /tmp and cleaned up."
