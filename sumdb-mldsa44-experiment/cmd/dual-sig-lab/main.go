// Command dual-sig-lab simulates Go 1.28's dual-signature verification policy
// for sum.golang.org (commit 9fcc512f24):
//   - Both ML-DSA-44 (0x06) and Ed25519 (0x01) signatures must verify.
//   - Single-signature remote responses are rejected without persisting cache.
//   - Stale cached /latest or /lookup/ missing the newer ML-DSA-44 signature
//     trigger a fresh lookup instead of a hard failure, while keeping the
//     oldest (Ed25519) key responsible for consistency checks and disk writes.
//
// Uses only the Go standard library (crypto/ed25519 + crypto/mldsa) so it runs
// completely offline.
package main

import (
	"crypto/ed25519"
	"crypto/mldsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"strings"
)

const (
	algEd25519   = 0x01
	algMLDSA44   = 0x06
	dbOrigin     = "sum.example.com"
	sigLineStart = "\u2014 " // em-dash + space, per signed-note format
)

type noteSig struct {
	name    string
	keyHash uint32
	rawSig  []byte
}

type signedTreeHead struct {
	text string // origin\ntreeSize\nrootHash\n
	sigs []noteSig
}

func keyHash(name string, algByte byte, pubKey []byte) uint32 {
	h := sha256.New()
	fmt.Fprintf(h, "%s\n", name)
	h.Write([]byte{algByte})
	h.Write(pubKey)
	return binary.BigEndian.Uint32(h.Sum(nil))
}

type verifier struct {
	name   string
	hash   uint32
	alg    byte
	verify func(msg, sig []byte) error
}

func (v verifier) id() string {
	return fmt.Sprintf("%s+%08x", v.name, v.hash)
}

func signDual(text string, edPriv ed25519.PrivateKey, edHash uint32, mlPriv *mldsa.PrivateKey, mlHash uint32, includeEd, includeML bool) signedTreeHead {
	st := signedTreeHead{text: text}
	if includeML {
		// In sumdb/note (alg 0x06), ML-DSA-44 signs a C2SP cosignature/v1 body
		// bound to the checkpoint (origin, size, root hash) + timestamp.
		// Here we sign the checkpoint text directly with crypto/mldsa to demonstrate
		// the dual-key verification contract using stdlib only.
		sig, err := mlPriv.SignDeterministic([]byte(text), &mldsa.Options{})
		if err != nil {
			panic(err)
		}
		st.sigs = append(st.sigs, noteSig{name: dbOrigin, keyHash: mlHash, rawSig: sig})
	}
	if includeEd {
		sig := ed25519.Sign(edPriv, []byte(text))
		st.sigs = append(st.sigs, noteSig{name: dbOrigin, keyHash: edHash, rawSig: sig})
	}
	return st
}

// verifyAll mirrors Go 1.28's lookupSumDB loop:
// verifiers are ordered newest -> oldest, and EVERY verifier must succeed.
func verifyAll(st signedTreeHead, verifiers []verifier) error {
	if len(verifiers) == 0 {
		return errors.New("no checksum database verifiers configured")
	}
	for _, v := range verifiers {
		var matched *noteSig
		for i := range st.sigs {
			if st.sigs[i].name == v.name && st.sigs[i].keyHash == v.hash {
				matched = &st.sigs[i]
				break
			}
		}
		if matched == nil {
			return fmt.Errorf("using key %s: reading tree note: note signature missing", v.id())
		}
		if err := v.verify([]byte(st.text), matched.rawSig); err != nil {
			return fmt.Errorf("using key %s: reading tree note: invalid signature (%w)", v.id(), err)
		}
	}
	return nil
}

// checkCacheRead mirrors dbClient.ReadConfig / dbClient.ReadCache in Go 1.28:
// newest keys treat a missing signature in cached state as a cache miss (refresh),
// whereas the oldest key treats failure as a hard error.
func checkCacheRead(st signedTreeHead, verifiers []verifier) string {
	var actions []string
	for i, v := range verifiers {
		isOldest := i == len(verifiers)-1
		var matched *noteSig
		for j := range st.sigs {
			if st.sigs[j].name == v.name && st.sigs[j].keyHash == v.hash {
				matched = &st.sigs[j]
				break
			}
		}
		if matched == nil {
			if !isOldest {
				actions = append(actions, fmt.Sprintf("%s: missing sig in cache -> treat as CACHE MISS (refetch from SumDB)", v.id()))
				continue
			}
			actions = append(actions, fmt.Sprintf("%s: missing sig in cache -> HARD FAILURE (oldest key)", v.id()))
			return strings.Join(actions, "; ")
		}
		if err := v.verify([]byte(st.text), matched.rawSig); err != nil {
			actions = append(actions, fmt.Sprintf("%s: BAD SIG -> HARD FAILURE (%v)", v.id(), err))
			return strings.Join(actions, "; ")
		}
		actions = append(actions, fmt.Sprintf("%s: OK", v.id()))
	}
	return strings.Join(actions, "; ")
}

func formatNoteSize(st signedTreeHead) int {
	var b strings.Builder
	b.WriteString(st.text)
	b.WriteString("\n")
	for _, s := range st.sigs {
		payload := make([]byte, 4+len(s.rawSig))
		binary.BigEndian.PutUint32(payload[:4], s.keyHash)
		copy(payload[4:], s.rawSig)
		fmt.Fprintf(&b, "%s%s %s\n", sigLineStart, s.name, base64.StdEncoding.EncodeToString(payload))
	}
	return b.Len()
}

func main() {
	edPub, edPriv, err := ed25519.GenerateKey(nil)
	if err != nil {
		panic(err)
	}
	mlPriv, err := mldsa.GenerateKey(mldsa.MLDSA44())
	if err != nil {
		panic(err)
	}
	mlPub := mlPriv.PublicKey()

	edHash := keyHash(dbOrigin, algEd25519, edPub)
	mlHash := keyHash(dbOrigin, algMLDSA44, mlPub.Bytes())

	mlVerifier := verifier{
		name: dbOrigin,
		hash: mlHash,
		alg:  algMLDSA44,
		verify: func(msg, sig []byte) error {
			return mldsa.Verify(mlPub, msg, sig, &mldsa.Options{})
		},
	}
	edVerifier := verifier{
		name: dbOrigin,
		hash: edHash,
		alg:  algEd25519,
		verify: func(msg, sig []byte) error {
			if !ed25519.Verify(edPub, msg, sig) {
				return errors.New("ed25519 verification failed")
			}
			return nil
		},
	}

	// Order matters in Go 1.28: ML-DSA-44 (newest) first, Ed25519 (oldest) last.
	go128Verifiers := []verifier{mlVerifier, edVerifier}
	edOnlyOverride := []verifier{edVerifier}

	checkpoint := fmt.Sprintf("%s\n42000000\n%s\n", dbOrigin, base64.StdEncoding.EncodeToString(sha256.New().Sum(nil)))

	fmt.Printf("Generated ephemeral test keys for %s:\n", dbOrigin)
	fmt.Printf("  ML-DSA-44: %s (%d B pubkey, %d B sig)\n", mlVerifier.id(), mldsa.MLDSA44().PublicKeySize(), mldsa.MLDSA44().SignatureSize())
	fmt.Printf("  Ed25519:   %s (%d B pubkey, %d B sig)\n\n", edVerifier.id(), ed25519.PublicKeySize, ed25519.SignatureSize)

	scenarios := []struct {
		name      string
		note      signedTreeHead
		verifiers []verifier
		wantOK    bool
	}{
		{
			name:      "1. Go 1.28 default + BOTH signatures (happy path)",
			note:      signDual(checkpoint, edPriv, edHash, mlPriv, mlHash, true, true),
			verifiers: go128Verifiers,
			wantOK:    true,
		},
		{
			name:      "2. Go 1.28 default + Ed25519 ONLY (rejected!)",
			note:      signDual(checkpoint, edPriv, edHash, mlPriv, mlHash, true, false),
			verifiers: go128Verifiers,
			wantOK:    false,
		},
		{
			name:      "3. Go 1.28 default + ML-DSA-44 ONLY (rejected!)",
			note:      signDual(checkpoint, edPriv, edHash, mlPriv, mlHash, false, true),
			verifiers: go128Verifiers,
			wantOK:    false,
		},
		{
			name:      "4. Go 1.28 default + tampered ML-DSA-44 signature (rejected!)",
			note: func() signedTreeHead {
				st := signDual(checkpoint, edPriv, edHash, mlPriv, mlHash, true, true)
				st.sigs[0].rawSig[0] ^= 0x01 // flip 1 bit in ML-DSA-44 sig
				return st
			}(),
			verifiers: go128Verifiers,
			wantOK:    false,
		},
		{
			name:      "5. Ed25519-only GOSUMDB override + Ed25519 ONLY (accepted, PQ skipped)",
			note:      signDual(checkpoint, edPriv, edHash, mlPriv, mlHash, true, false),
			verifiers: edOnlyOverride,
			wantOK:    true,
		},
	}

	fmt.Println("=== Remote Response Verification (cmd/go lookupSumDB) ===")
	for _, sc := range scenarios {
		err := verifyAll(sc.note, sc.verifiers)
		gotOK := err == nil
		status := "PASS"
		if gotOK != sc.wantOK {
			status = "UNEXPECTED"
		}
		fmt.Printf("[%s] %s\n", status, sc.name)
		fmt.Printf("       Wire note size: %d bytes\n", formatNoteSize(sc.note))
		if err != nil {
			fmt.Printf("       Result: REJECTED -> %v\n", err)
		} else {
			fmt.Printf("       Result: ACCEPTED (%d/%d required signatures verified)\n", len(sc.verifiers), len(sc.verifiers))
		}
	}

	fmt.Println("\n=== Stale Cache Upgrade Path (old toolchain -> Go 1.28) ===")
	staleEdOnly := signDual(checkpoint, edPriv, edHash, mlPriv, mlHash, true, false)
	freshDual := signDual(checkpoint, edPriv, edHash, mlPriv, mlHash, true, true)
	fmt.Printf("  Cached Ed25519-only /latest: %s\n", checkCacheRead(staleEdOnly, go128Verifiers))
	fmt.Printf("  After refetch (dual-signed): %s\n", checkCacheRead(freshDual, go128Verifiers))
}
