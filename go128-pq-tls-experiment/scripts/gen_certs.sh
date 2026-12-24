#!/usr/bin/env bash
set -euo pipefail

OUT_DIR="${1:-certs}"
GO_BIN="${2:-go}"

mkdir -p "$OUT_DIR"

echo "==> Generating classical test CAs and leaf certificates into '$OUT_DIR'..."
openssl version

write_ext() {
  local path="$1"
  cat > "$path" <<'EOF'
basicConstraints=CA:FALSE
keyUsage=digitalSignature,keyEncipherment
extendedKeyUsage=serverAuth,clientAuth
subjectAltName=DNS:localhost,IP:127.0.0.1,IP:::1
EOF
}

gen_ca() {
  local dir="$1" cn="$2" alg="$3" param="$4"
  mkdir -p "$dir"

  case "$alg" in
    ec)
      openssl genpkey -algorithm EC -pkeyopt "ec_paramgen_curve:${param}" -out "$dir/ca.key" >/dev/null
      ;;
    rsa)
      openssl genpkey -algorithm RSA -pkeyopt "rsa_keygen_bits:${param}" -out "$dir/ca.key" >/dev/null
      ;;
    ed25519)
      openssl genpkey -algorithm ED25519 -out "$dir/ca.key" >/dev/null
      ;;
    *)
      echo "Unsupported CA algorithm: $alg" >&2
      exit 1
      ;;
  esac

  openssl req -new -x509 -days 365 -key "$dir/ca.key" -subj "/CN=${cn}" \
    -addext "basicConstraints=critical,CA:TRUE" \
    -addext "keyUsage=critical,keyCertSign,cRLSign" \
    -addext "subjectKeyIdentifier=hash" \
    -out "$dir/ca.crt" >/dev/null 2>&1
  chmod 600 "$dir/ca.key"
}

gen_leaf() {
  local name="$1" ca_dir="$2" alg="$3" param="$4"
  local dir="$OUT_DIR/$name"
  mkdir -p "$dir"
  cp "$ca_dir/ca.crt" "$dir/ca.crt"

  local ext="$dir/leaf.ext"
  write_ext "$ext"

  case "$alg" in
    ec)
      openssl genpkey -algorithm EC -pkeyopt "ec_paramgen_curve:${param}" -out "$dir/leaf.key" >/dev/null
      ;;
    rsa)
      openssl genpkey -algorithm RSA -pkeyopt "rsa_keygen_bits:${param}" -out "$dir/leaf.key" >/dev/null
      ;;
    ed25519)
      openssl genpkey -algorithm ED25519 -out "$dir/leaf.key" >/dev/null
      ;;
    *)
      echo "Unsupported leaf algorithm: $alg" >&2
      exit 1
      ;;
  esac

  openssl req -new -key "$dir/leaf.key" -subj "/CN=localhost" -out "$dir/leaf.csr" >/dev/null 2>&1
  openssl x509 -req -days 365 -in "$dir/leaf.csr" \
    -CA "$ca_dir/ca.crt" -CAkey "$ca_dir/ca.key" -CAcreateserial \
    -out "$dir/leaf.crt" -extfile "$ext" >/dev/null 2>&1

  chmod 600 "$dir/leaf.key"
  rm -f "$dir/leaf.csr" "$ext"
  echo "  [OK] $name (CA: $(basename "$ca_dir"), key: $alg${param:+ $param})"
}

# Create two root CAs:
#  - _ca_p384: passes tlsauth=no256ecc (so only leaf key type decides pass/fail)
#  - _ca_p256: fails tlsauth=no256ecc (proves chain-wide enforcement)
CA_P384="$OUT_DIR/_ca_p384"
CA_P256="$OUT_DIR/_ca_p256"

gen_ca "$CA_P384" "Go128-PQ-Lab P-384 Root CA" ec P-384
gen_ca "$CA_P256" "Go128-PQ-Lab P-256 Root CA" ec P-256

# Leaf certs signed by P-384 CA
gen_leaf "p256"    "$CA_P384" ec      P-256
gen_leaf "p384"    "$CA_P384" ec      P-384
gen_leaf "p521"    "$CA_P384" ec      P-521
gen_leaf "ed25519" "$CA_P384" ed25519 ""
gen_leaf "rsa3072" "$CA_P384" rsa     3072

# Leaf P-384 signed by P-256 CA (chain-enforcement test)
gen_leaf "p384-by-p256ca" "$CA_P256" ec P-384

# Post-quantum ML-DSA-65 chain: pure Go (Go 1.27+/1.28)
if command -v "$GO_BIN" >/dev/null 2>&1 && [[ -f "cmd/gencert-mldsa/main.go" ]]; then
  echo "==> Generating ML-DSA-65 CA and leaf cert using $GO_BIN (crypto/mldsa)..."
  if "$GO_BIN" run ./cmd/gencert-mldsa -out "$OUT_DIR/mldsa65"; then
    echo "  [OK] mldsa65 (CA: ML-DSA-65, leaf: ML-DSA-65)"
  else
    echo "  [WARN] ML-DSA-65 cert generation failed (requires Go 1.27+/1.28 and FIPS module != v1.0.0)."
    echo "         Classical experiments will still run."
  fi
else
  echo "  [SKIP] mldsa65: Go compiler ('$GO_BIN') not found in this environment."
  echo "         Run './scripts/gen_certs.sh $OUT_DIR go1.28rc1' locally after installing Go 1.27+/1.28."
fi

echo "==> Certificate generation complete."
