#!/usr/bin/env bash
set -euo pipefail

RESULTS_DIR="results"
OUT_TSV="$RESULTS_DIR/matrix.tsv"
SERVER_BIN="./bin/server"
CLIENT_BIN="./bin/client"
mkdir -p "$RESULTS_DIR"

if [[ ! -x "$SERVER_BIN" || ! -x "$CLIENT_BIN" ]]; then
  echo "Missing binaries. Run 'make build' first." >&2
  exit 1
fi

printf "scenario\tstatus\ttls_version\tcurve\tcert_profile\tgodebug\tlatency_ms\tdetail\n" > "$OUT_TSV"
printf "%-30s %-6s %-7s %-16s %-15s %-24s %s\n" \
  "SCENARIO" "STATUS" "TLS" "CURVE" "CERT" "GODEBUG" "LAT(ms)"
printf "%s\n" "------------------------------------------------------------------------------------------------------------"

SERVER_PID=""
TMP_READY=""

cleanup() {
  if [[ -n "$SERVER_PID" ]] && kill -0 "$SERVER_PID" 2>/dev/null; then
    kill "$SERVER_PID" 2>/dev/null || true
    wait "$SERVER_PID" 2>/dev/null || true
  fi
  if [[ -n "$TMP_READY" && -f "$TMP_READY" ]]; then
    rm -f "$TMP_READY"
  fi
  SERVER_PID=""
  TMP_READY=""
}
trap cleanup EXIT

run_case() {
  local scenario="$1"
  local cert_profile="$2"
  local s_min="$3"
  local s_max="$4"
  local s_curves="$5"
  local c_godebug="$6"
  local c_curves="${7:-}"

  local cert_dir="certs/$cert_profile"
  if [[ ! -f "$cert_dir/leaf.crt" ]]; then
    printf "%-30s %-6s %-7s %-16s %-15s %-24s %s\n" \
      "$scenario" "SKIP" "-" "-" "$cert_profile" "${c_godebug:-default}" "-"
    printf "%s\tSKIP\t-\t-\t%s\t%s\t-\tmissing cert\n" \
      "$scenario" "$cert_profile" "${c_godebug:-default}" >> "$OUT_TSV"
    return
  fi

  TMP_READY="$(mktemp)"
  local s_args=(-addr "127.0.0.1:0" -cert "$cert_dir/leaf.crt" -key "$cert_dir/leaf.key"
                -min-ver "$s_min" -max-ver "$s_max" -ready-file "$TMP_READY")
  if [[ -n "$s_curves" ]]; then
    s_args+=(-curves "$s_curves")
  fi

  "$SERVER_BIN" "${s_args[@]}" >/dev/null 2>&1 &
  SERVER_PID=$!

  local addr=""
  for _ in $(seq 1 50); do
    if [[ -s "$TMP_READY" ]]; then
      addr="$(tr -d '\r\n' < "$TMP_READY")"
      break
    fi
    sleep 0.05
  done
  if [[ -z "$addr" ]]; then
    echo "Server failed to start for $scenario" >&2
    cleanup
    return
  fi

  local c_args=(-addr "$addr" -ca "$cert_dir/ca.crt" -servername localhost)
  if [[ -n "$c_curves" ]]; then
    c_args+=(-curves "$c_curves")
  fi

  local out=""
  if [[ -n "$c_godebug" ]]; then
    out="$(GODEBUG="$c_godebug" "$CLIENT_BIN" "${c_args[@]}" || true)"
  else
    out="$("$CLIENT_BIN" "${c_args[@]}" || true)"
  fi

  cleanup

  local status tls_ver curve lat detail
  IFS=$'\t' read -r status tls_ver curve lat detail <<< "$out"

  printf "%-30s %-6s %-7s %-16s %-15s %-24s %s\n" \
    "$scenario" "${status:-ERR}" "${tls_ver:--}" "${curve:--}" "$cert_profile" "${c_godebug:-default}" "${lat:--}"
  printf "%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n" \
    "$scenario" "${status:-ERR}" "${tls_ver:--}" "${curve:--}" "$cert_profile" "${c_godebug:-default}" "${lat:--}" "${detail:-}" >> "$OUT_TSV"
}

# --- Part 1: Default 256-bit ECC demotion & key share changes ---
run_case "1_default_pq_server"           "p384" "1.3" "1.3" ""               ""
run_case "2_default_x25519_p256_only"    "p384" "1.3" "1.3" "x25519,p256"    ""
run_case "3_default_x25519_p384_server"  "p384" "1.3" "1.3" "x25519,p384"    ""
run_case "4_demote_off_x25519_p256"      "p384" "1.3" "1.3" "x25519,p256"    "tlsdemote256ecc=0"
run_case "5_default_tls12_p384_pref"     "p384" "1.2" "1.2" "x25519,p384"    ""
run_case "6_explicit_client_curves_trap" "p384" "1.3" "1.3" ""               "" "x25519,p256"

# --- Part 2: Key-exchange policy enforcement (tlskex) ---
run_case "7_tlskex_no256_vs_pq"          "p384" "1.3" "1.3" "x25519mlkem768" "tlskex=no256ecc"
run_case "8_tlskex_no256_vs_p384"        "p384" "1.3" "1.3" "p384"           "tlskex=no256ecc"
run_case "9_tlskex_no256_vs_x25519"      "p384" "1.3" "1.3" "x25519"         "tlskex=no256ecc"
run_case "10_tlskex_no256_vs_p256"       "p384" "1.3" "1.3" "p256"           "tlskex=no256ecc"
run_case "11_tlskex_pq_vs_mlkem"         "p384" "1.3" "1.3" "x25519mlkem768" "tlskex=pq"
run_case "12_tlskex_pq_vs_p384"          "p384" "1.3" "1.3" "p384"           "tlskex=pq"
run_case "13_tlskex_pq_vs_tls12"         "p384" "1.2" "1.2" "p384"           "tlskex=pq"

# --- Part 3: Authentication policy enforcement (tlsauth) ---
run_case "14_tlsauth_no256_vs_p256"      "p256"          "1.3" "1.3" "" "tlsauth=no256ecc"
run_case "15_tlsauth_no256_vs_ed25519"   "ed25519"       "1.3" "1.3" "" "tlsauth=no256ecc"
run_case "16_tlsauth_no256_vs_p256_ca"   "p384-by-p256ca" "1.3" "1.3" "" "tlsauth=no256ecc"
run_case "17_tlsauth_no256_vs_p384"      "p384"          "1.3" "1.3" "" "tlsauth=no256ecc"
run_case "18_tlsauth_no256_vs_p521"      "p521"          "1.3" "1.3" "" "tlsauth=no256ecc"
run_case "19_tlsauth_no256_vs_rsa3072"   "rsa3072"       "1.3" "1.3" "" "tlsauth=no256ecc"
run_case "20_tlsauth_no256_vs_mldsa65"   "mldsa65"       "1.3" "1.3" "" "tlsauth=no256ecc"
run_case "21_tlsauth_pq_vs_p384"         "p384"          "1.3" "1.3" "" "tlsauth=pq"
run_case "22_tlsauth_pq_vs_mldsa65"      "mldsa65"       "1.3" "1.3" "" "tlsauth=pq"

# --- Part 4: signature_algorithms_cert toggle ---
run_case "23_sigalgscert_0_vs_mldsa65"   "mldsa65"       "1.3" "1.3" "" "tlssigalgscert=0"
run_case "24_sigalgscert_1_vs_mldsa65"   "mldsa65"       "1.3" "1.3" "" "tlssigalgscert=1"

echo ""
echo "Saved full TSV results to $OUT_TSV"
