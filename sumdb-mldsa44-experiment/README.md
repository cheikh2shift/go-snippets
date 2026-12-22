# ML-DSA-44 Is Now Required for `sum.golang.org` — Go 1.28rc1 Experiment

A hands-on, zero-dependency experiment exploring the post-quantum supply-chain change introduced in Go 1.28rc1 (and backported to Go 1.27.5 and Go 1.26.12): **`cmd/go` now requires *both* an ML-DSA-44 signature and an Ed25519 signature** when verifying `sum.golang.org` responses.

## Prerequisites

Install Go 1.28rc1 alongside your existing Go toolchain:

```bash
go install golang.org/dl/go1.28rc1@latest
go1.28rc1 download
go1.28rc1 version
```

No external Go module downloads are required for the offline experiments (`cmd/...` use only the Go 1.28 standard library, including `crypto/mldsa` and `crypto/fips140`).

## Quick Start

```bash
chmod +x run.sh live/check_live_sumdb.sh
./run.sh
```

Or run individual targets with `make`:

```bash
make keys      # Experiment 1: decode & verify real sum.golang.org keys
make dual-sig  # Experiment 2: dual-signature enforcement & stale-cache lab
make gosumdb   # Experiment 3: GOSUMDB overrides & GOFIPS140 matrix
make live      # Experiment 4 (network): live check against sum.golang.org
```

## What Each Experiment Demonstrates

1. **`cmd/inspect-keys` — The two built-in `sum.golang.org` keys**
   - Decodes the real verifier keys shipped in Go 1.28's `src/cmd/go/internal/modfetch/key.go`:
     - **Index 0 (checked first):** ML-DSA-44 (`sum.golang.org+c987407f`), algorithm byte `0x06`, 1,312-byte public key, 2,420-byte signature.
     - **Index 1 (checked last):** Ed25519 (`sum.golang.org+033de0ae`), algorithm byte `0x01`, 32-byte public key, 64-byte signature.
   - Recomputes each key's 4-byte SHA-256 hash (`sha256(name + "\n" + algByte + pubKey)[:4]`) and parses both with the Go standard library.

2. **`cmd/dual-sig-lab` — Both signatures, not one (plus stale-cache upgrade)**
   - Generates ephemeral Ed25519 + ML-DSA-44 keys and runs Go 1.28's sequential verification rules:
     - **Both signatures valid** → `ACCEPTED`.
     - **Ed25519 only** → `REJECTED` (missing ML-DSA-44 signature).
     - **ML-DSA-44 only** → `REJECTED` (missing Ed25519 signature).
     - **Tampered ML-DSA-44 signature (1 bit flipped)** → `REJECTED`.
     - **Ed25519-only `GOSUMDB` override + Ed25519-only response** → `ACCEPTED` (post-quantum protection dropped).
   - Demonstrates why **key order matters** during upgrades: a stale cached `/latest` or `/lookup/` written by an older Go toolchain lacks the ML-DSA-44 signature. Go 1.28 treats a missing signature for the newer key as a **cache miss** (refetching from `sum.golang.org`), while keeping the oldest key (Ed25519) responsible for tree consistency checks and on-disk cache writes.

3. **`cmd/gosumdb-check` — What `GOSUMDB` overrides mean**
   - Inspects your active `GOSUMDB` and `GOFIPS140` environment values and prints a comparison matrix:
     - `GOSUMDB=sum.golang.org` (default): enforces **both** ML-DSA-44 and Ed25519.
     - `GOSUMDB=sum.golang.org+033de0ae+Ac4zctda0e5eza+HJyk9SxEdh+s3Ux18htTTAD8OuAn8`: explicitly restores **Ed25519-only** verification.
     - `GOSUMDB=off`: disables checksum database verification completely.
     - `GOFIPS140=v1.0.0`: silently strips the ML-DSA-44 key because Go Cryptographic Module v1.0.x does not include ML-DSA (Go 1.28's `GOFIPS140=certified` selects v1.26.0, CMVP #5581, which does).
   - Notes the current toolchain limitation: `GOSUMDB` accepts only a single custom verifier key; dual-key verification currently applies to `knownGOSUMDB` entries.

4. **`live/check_live_sumdb.sh` — Optional live test**
   - Fetches `https://sum.golang.org/latest` and prints both signature lines and total byte size.
   - Runs isolated `go get golang.org/x/text@v0.21.0` commands under default `GOSUMDB`, the Ed25519-only override, `GOSUMDB=off`, and `GOFIPS140=v1.0.0`.
   - Uses a temporary `GOMODCACHE` under `/tmp` and cleans up automatically on exit.

## References

- Go 1.28 Release Notes: https://go.dev/doc/go1.28
- Go Blog — *Go, 256-bit ECC, and Post-Quantum Cryptography*: https://go.dev/blog/go-256ecc-pqc
- Go `cmd/go` commit (`9fcc512f24`): *require ML-DSA signature alongside Ed25519 for sum.golang.org*
- `golang.org/x/mod` commit (`5c51706e5d`): *sumdb/note: support ML-DSA-44 checkpoint cosignatures* (signature type `0x06`, C2SP `tlog-checkpoint` / `tlog-cosignature`)
