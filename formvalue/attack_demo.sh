#!/usr/bin/env bash
set -euo pipefail

BASE_URL="${1:-http://localhost:8080}"
TMPFILE="$(mktemp)"
trap 'rm -f "$TMPFILE"' EXIT

# Generate a 256 KiB dummy upload payload
dd if=/dev/zero of="$TMPFILE" bs=1024 count=256 status=none

echo "=== 1. Silent multipart read via r.FormValue (DoS risk) ==="
curl -s -X POST "${BASE_URL}/vulnerable/items?page=2" \
  -F "upload=@${TMPFILE};filename=payload.bin"

echo
echo "=== 2. Parameter pollution (middleware sees alice, handler sees admin) ==="
curl -s -X POST "${BASE_URL}/vulnerable/transfer?tenant=alice" \
  -H "Content-Type: application/x-www-form-urlencoded" \
  -d "tenant=admin"

echo
echo "=== 3. Go 1.28+ safe routes (requires Go 1.28 server build) ==="
curl -s -X POST "${BASE_URL}/safe/items?page=2" \
  -F "upload=@${TMPFILE};filename=payload.bin" || true
curl -s -X POST "${BASE_URL}/safe/transfer?tenant=alice" \
  -H "Content-Type: application/x-www-form-urlencoded" \
  -d "tenant=admin" || true
