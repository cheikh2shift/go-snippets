# Experiment 30: Post-Quantum TLS Defaults in Go 1.28 and What They Break

This self-contained lab reproduces the **256-bit ECC tightening**, **new `GODEBUG` enforcement knobs**, **interoperability traps**, and **ML-KEM / ML-DSA / SHA-3 performance changes** landing in **Go 1.28** (with key TLS defaults backported to **Go 1.26.12** and **Go 1.27.5**).

References:
- [Go, 256-bit ECC, and Post-Quantum Cryptography](https://go.dev/blog/go-256ecc-pqc) (Dec 17, 2026)
- [Go 1.28 Draft Release Notes](https://go.dev/doc/go1.28)
- [Go, Backwards Compatibility, and GODEBUG](https://go.dev/doc/godebug)
- [Go Issue #84037 — `signature_algorithms_cert` & OpenSSL 3.5 ML-DSA interop](https://github.com/golang/go/issues/84037)

## What changed in Go 1.28 (and 1.27.5 / 1.26.12)

1. **Default TLS 1.3 key shares & curve ordering (`tlsdemote256ecc`)**
   - Clients negotiating TLS 1.3 now send **only `X25519MLKEM768` and `P-384`** key shares (no longer standalone `X25519` or `P-256`).
   - Clients and TLS 1.3 servers prefer **`P-384` and `P-521` over `X25519` and `P-256`**.
   - Opt out with `GODEBUG=tlsdemote256ecc=0`.
   - Reported client CPU cost per handshake vs. prior default (from the Go blog):
     - PQ-capable server: **+26%–33%**
     - Other TLS 1.3 servers: **+110%–147%**
     - TLS 1.2 servers: **+129%–175%**
2. **Opt-in strict enforcement knobs**
   - `tlskex=no256ecc` — disables standalone `X25519` and `P-256` key exchanges (keeps hybrids like `X25519MLKEM768`).
   - `tlskex=pq` — requires post-quantum key exchange and TLS 1.3.
   - `tlsauth=no256ecc` — rejects `P-256` and `Ed25519` keys across the **entire verified chain** (allows RSA, `P-384`, `P-521`, ML-DSA).
   - `tlsauth=pq` — requires **ML-DSA across the entire verified chain** (not supported in Go 1.26).
3. **`signature_algorithms_cert` removed by default**
   - Go 1.28 stops sending `signature_algorithms_cert` because middleboxes rejected it when it contained ML-DSA. Use `GODEBUG=tlssigalgscert=1` to re-enable (without ML-DSA).
   - See `scripts/run_experiments.sh` for optional OpenSSL `s_server` interop testing when OpenSSL 3.5+ is installed.
4. **Silent-disable traps**
   - `go < 1.24` in `go.mod` silently sets `DefaultGODEBUG=tlsmlkem=0` (disabling `X25519MLKEM768`).
   - Setting `tls.Config.CurvePreferences` overrides Go's defaults and can drop `X25519MLKEM768`.
5. **Speedups & supply-chain hardening**
   - Go 1.28 optimizes **ML-KEM**, **ML-DSA**, and **SHA-3**, and verifies an **ML-DSA-44** signature alongside Ed25519 for `sum.golang.org`.
   - `GOFIPS140=certified` selects FIPS 140-3 Go Cryptographic Module `v1.26.0` (CMVP #5581) with ML-DSA support.

## Prerequisites

- **Go 1.28 RC** (or **Go 1.27.5+**; if your `go` is 1.27.x, change `go 1.28` in `go.mod` to `go 1.27` before building):
  ```bash
  go install golang.org/dl/go1.28rc1@latest
  go1.28rc1 download
  export GO=go1.28rc1
  ```
- **OpenSSL 3.x** (any version generates the classical P-256, P-384, P-521, Ed25519, and RSA-3072 certificates; **OpenSSL 3.5+** enables optional `s_server` ML-DSA interop).
- Standard Unix tools: `bash`, `awk`, `make`.

## Quick Start

```bash
# 1. Generate all test CAs and leaf certificates (classical via OpenSSL + ML-DSA-65 via Go)
make certs GO=${GO:-go}

# 2. Build server, client, bench, and ML-DSA cert generator
make build GO=${GO:-go}

# 3. Run the full compatibility & failure matrix
make run GO=${GO:-go}

# 4. Run ML-KEM / ML-DSA / SHA-3 + TLS handshake benchmarks
#    (Optionally compare against an older Go toolchain with GO_PREV=go1.27.5)
make bench GO=${GO:-go} GO_PREV=${GO_PREV:-}

# 5. Inspect DefaultGODEBUG traps via `go version -m`
make traps GO=${GO:-go}
```

## Certificate Matrix (`scripts/gen_certs.sh`)

| Profile | CA Key | Leaf Key | Purpose |
| --- | --- | --- | --- |
| `p256` | P-384 | P-256 | Passes default; **fails** `tlsauth=no256ecc` and `tlsauth=pq` |
| `ed25519` | P-384 | Ed25519 | Passes default; **fails** `tlsauth=no256ecc` and `tlsauth=pq` |
| `p384-by-p256ca` | P-256 | P-384 | Proves `tlsauth=no256ecc` checks the **entire chain**, not just the leaf |
| `p384` | P-384 | P-384 | Passes `tlsauth=no256ecc`; **fails** `tlsauth=pq` |
| `p521` | P-384 | P-521 | Passes `tlsauth=no256ecc`; **fails** `tlsauth=pq` |
| `rsa3072` | P-384 | RSA-3072 | Passes `tlsauth=no256ecc`; **fails** `tlsauth=pq` |
| `mldsa65` | ML-DSA-65 | ML-DSA-65 | Generated in pure Go (`cmd/gencert-mldsa` using `crypto/mldsa`); passes `tlsauth=pq` |

## Directory Layout

- `scripts/gen_certs.sh` — generates classical chains with OpenSSL and calls `cmd/gencert-mldsa` for ML-DSA-65.
- `scripts/run_experiments.sh` — runs ~20 client/server handshake scenarios covering default tightening, `tlsdemote256ecc=0`, `tlskex=no256ecc`, `tlskex=pq`, `tlsauth=no256ecc`, `tlsauth=pq`, `tlssigalgscert=0|1`, and TLS 1.2 fallback; saves results to `results/matrix.tsv`.
- `scripts/run_benchmarks.sh` — runs `go test -bench` on `crypto/mlkem`, `crypto/mldsa`, and `crypto/sha3`, plus the `bin/bench` TLS handshake harness (`X25519MLKEM768` vs `P-384` vs `X25519` vs TLS 1.2).
- `scripts/check_binary_godebug.sh` — builds `traps/old_gomod` (`go 1.23`) and `traps/explicit_curves` and inspects `go version -m` for `DefaultGODEBUG`.
- `cmd/server`, `cmd/client`, `cmd/bench`, `cmd/gencert-mldsa` — zero-dependency stdlib-only Go binaries.
- `bench/crypto_pq_test.go` — Go microbenchmarks for ML-KEM-768/1024, ML-DSA-44/65/87, SHA3-256/512, and SHAKE256.

## Optional: OpenSSL 3.5+ `signature_algorithms_cert` Repro

If you have OpenSSL 3.5+ installed, you can reproduce the middlebox / `signature_algorithms_cert` behavior from Go issue #84037 against `certs/mldsa65`:

```bash
openssl s_server -accept 18443 -cert certs/mldsa65/leaf.crt -key certs/mldsa65/leaf.key -www &
# Test with default Go 1.28 vs GODEBUG=tlssigalgscert=0 / tlssigalgscert=1
GODEBUG=tlssigalgscert=0 ./bin/client -addr 127.0.0.1:18443 -ca certs/mldsa65/ca.crt
GODEBUG=tlssigalgscert=1 ./bin/client -addr 127.0.0.1:18443 -ca certs/mldsa65/ca.crt
```

## Interpreting `results/matrix.tsv`

Columns: `scenario | status | tls_version | curve | cert_profile | godebug | latency_ms | detail`

Key things to verify on your machine:
- Default Go 1.28 client connecting to a `X25519+P-256`-only TLS 1.3 server negotiates **`CurveP256`** (after a HelloRetryRequest round-trip!) instead of `X25519`.
- Default Go 1.28 client connecting to a `X25519+P-384` TLS 1.3 server negotiates **`CurveP384`**.
- `GODEBUG=tlskex=no256ecc` **breaks** `X25519`-only and `P-256`-only servers while **keeping** `X25519MLKEM768` and `P-384`.
- `GODEBUG=tlskex=pq` **breaks** TLS 1.2 and non-PQ TLS 1.3 servers.
- `GODEBUG=tlsauth=no256ecc` **breaks** `p256`, `ed25519`, and `p384-by-p256ca` while keeping `p384`, `p521`, `rsa3072`, and `mldsa65`.
- `GODEBUG=tlsauth=pq` accepts **only** `mldsa65`.
