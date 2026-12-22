// Command inspect-keys decodes and verifies the real sum.golang.org verifier
// keys shipped in Go 1.28 (src/cmd/go/internal/modfetch/key.go), comparing
// the legacy Ed25519 key (0x01) with the post-quantum ML-DSA-44 key (0x06).
package main

import (
	"crypto/ed25519"
	"crypto/mldsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"os"
	"strings"
)

const (
	algEd25519 = 0x01
	algMLDSA44 = 0x06

	// Verbatim keys from Go 1.28 src/cmd/go/internal/modfetch/key.go
	// Order in knownGOSUMDB["sum.golang.org"]: newest (ML-DSA-44) first, oldest (Ed25519) last.
	sumGolangOrgMLDSA44 = "sum.golang.org+c987407f+BjyK38Wvx91l/CPqPVRHgDgf+rabx7zGT36P7NdCmNXM6+rCZk6v9WdNxHntHWHwZAB5lDBTv3uxgOl8mpeDbKX/VXY991yo62slcnoNhfjIR6gT5oxK2KxOwZMDeLPhvh+G0Ny8ehSKrRvZYZ2XNZUvEUmN/jU++vV+/Ts035az2yRTt4s0Io1LKK+tvfQ22T6734wPEDrV1ZcPwQv9kADPjQn/FxUowpn3OMdmQP0IG0rfhZEXCoG84/xd0ayEOl8nldLxfLsPxXbN2QbRKRiDj4A44F+BuaoxAd8WHtt51U7ilFG5QMn23Vgmx2DBnG47TWo2RRCdpWax88SQEmMYJHP1t7n7ktqBNWstR3G90hYoVYuX9cxOcjy+p2aUHTtCAvQ+MKGJX3q5eOnHipOfI7sLCI8IC3QeTwVld5nXqXe/6OH+txkT1OASnZuHQHI81J8HresXzyszoINLcRDPFRUpan9Q1hZFpn0luDhA1x2jmby5Y7Gl7wHM/xACBy3GRI2XRwJQhnaEOLJS6cuAp4SYyjyK835rlHMqfJOx6qm/Qy2TBhaDiyS9r+JH3nKb+xVVn6rGL+38XN7uNVPnjQMKcwv3d5uNuRtuozRUTeEQ1DvVJn18iT6tq8pae6CIQCbu2aIinDD5WaKylu7hy4DZDzZEhZwzzliTsNL2tIdApwTwF/k2D6/Q1KvV/xdxBkMn+Q8vTbX9ls30vdDrqnGDpdlxVY3dNJBNsVzA5PrpSlaSnNBlxS8ZXM1xJA+HYzqHXxY6rVxL3Sd4A83htY3vAPF00JdFqvI7NUMmAyoIE0Bpa0rWlcoW/6+AO30z0B3GGnAMiz/j99ZdfD6bOktFDs+ARSqI22hFe7kUR7lpjYe7dGV/0LlOBODY6d+8zQ/4c1PujCsngXPteB2iyxWiBzcpFIXl+MRSPUC4QWLMuiyz6+6h5ldC0Ojkfoi+Xrrdnywjmfc3IxWVxIioOl6EepIJ8Eu/y4YL2Bw4VlFiJCMeMOboBEQbkf2VI90K+u8CC6KHwg4QPIa3HSChFtvQJemiT9RyiR6bXJLNtY15HhSLsxLCxwgvtcUP5U7i5xiM+f4SrXykb7fCbCKOu9BidtYHsiDKfu6xKnopDSpCP4qv+eo38lfyJx1hqXhwH3Wlp+GAX2tTkFlhcIkhRSwrMN86OFuRMsMhPLVGuVNJM8knVMmIDKrneM5J05H4gCzzFGKg9ybW+3sZGLHw4bCphv4qI+QxE3OqQ7jhtmor4mZi2RVerllNHbGkqeBXUuEYry+ibkhyGT6+VnF11+EIiFq0KJK7JuDQOC/916vHbLQrSAQOG5eci5sb+tUodS3ISLnKCYMVzPbjRYfU2f1N0XrWZGsxb4UXeAm7YVBQMvXiJQY7krMXFURBc+6KuN4/VBNjgjZIj+XhG78EjKni4wLiAn1SGV0AQQyhSrjjkSRu8C3tLmxRKmsqyepm/GAQdAGO6+M43eER2JwDgGQLXGUdF3WZ/ziBkIaTGE2mp84yXdeFjqArBQ8TPtdwwCHyvpx7MuFd2IZRx1K/oFX9JwWOkcE1N7V3tXpKZKwcar715OdvGYKDQlcqz7uZRgjU+LRv4FqEjTmRccsYX52nkhYNXHOYyAdODq1SkFErCYwIpf+HxaJRWDG/ovO8nUnYB6umC/vnJ4KUoFRxFtflXquGP6EwsEQAamWlWXsgvd3vsEkpT7UB+N4TGfL9Z7yLydgU2LaKunwRAtA="
	sumGolangOrgEd25519 = "sum.golang.org+033de0ae+Ac4zctda0e5eza+HJyk9SxEdh+s3Ux18htTTAD8OuAn8"
)

type keyInfo struct {
	label     string
	vkey      string
	position  string
	algName   string
	sigBytes  int
	keyBytes  int
	parseFunc func(raw []byte) error
}

func main() {
	keys := []keyInfo{
		{
			label:    "Post-Quantum (required since Go 1.28, backported to 1.27.5 & 1.26.12)",
			vkey:     sumGolangOrgMLDSA44,
			position: "index 0 (newest — checked FIRST)",
			algName:  "ML-DSA-44 (C2SP checkpoint cosignature)",
			sigBytes: mldsa.MLDSA44().SignatureSize(),
			keyBytes: mldsa.MLDSA44().PublicKeySize(),
			parseFunc: func(raw []byte) error {
				if raw[0] != algMLDSA44 {
					return fmt.Errorf("unexpected alg byte 0x%02x, want 0x%02x", raw[0], algMLDSA44)
				}
				_, err := mldsa.NewPublicKey(mldsa.MLDSA44(), raw[1:])
				return err
			},
		},
		{
			label:    "Classical (in use since Go 1.13)",
			vkey:     sumGolangOrgEd25519,
			position: "index 1 (oldest — checked LAST, owns disk cache writes)",
			algName:  "Ed25519 (standard signed note)",
			sigBytes: ed25519.SignatureSize,
			keyBytes: ed25519.PublicKeySize,
			parseFunc: func(raw []byte) error {
				if raw[0] != algEd25519 {
					return fmt.Errorf("unexpected alg byte 0x%02x, want 0x%02x", raw[0], algEd25519)
				}
				if len(raw[1:]) != ed25519.PublicKeySize {
					return fmt.Errorf("invalid Ed25519 key length %d", len(raw[1:]))
				}
				return nil
			},
		},
	}

	fmt.Println("sum.golang.org built-in verifier keys in Go 1.28:")
	fmt.Println()

	for _, k := range keys {
		parts := strings.SplitN(k.vkey, "+", 3)
		if len(parts) != 3 {
			fmt.Fprintf(os.Stderr, "invalid verifier key format: %s\n", k.vkey)
			os.Exit(1)
		}
		name, hashHex, b64 := parts[0], parts[1], parts[2]
		raw, err := base64.StdEncoding.DecodeString(b64)
		if err != nil {
			fmt.Fprintf(os.Stderr, "base64 decode failed for %s: %v\n", name, err)
			os.Exit(1)
		}
		h := sha256.New()
		fmt.Fprintf(h, "%s\n", name)
		h.Write(raw)
		computed := fmt.Sprintf("%08x", binary.BigEndian.Uint32(h.Sum(nil)))

		parseStatus := "VALID"
		if err := k.parseFunc(raw); err != nil {
			parseStatus = "ERROR: " + err.Error()
		}

		fmt.Printf("[%s]\n", k.label)
		fmt.Printf("  Order:         %s\n", k.position)
		fmt.Printf("  Database name: %s\n", name)
		fmt.Printf("  Algorithm:     %s (alg byte 0x%02x)\n", k.algName, raw[0])
		fmt.Printf("  Key hash:      %s (computed: %s, match: %v)\n", hashHex, computed, hashHex == computed)
		fmt.Printf("  Public key:    %d raw bytes (%d with alg byte, %d base64 chars)\n", k.keyBytes, len(raw), len(b64))
		fmt.Printf("  Signature:     %d raw bytes (%.1fx vs Ed25519)\n", k.sigBytes, float64(k.sigBytes)/float64(ed25519.SignatureSize))
		fmt.Printf("  Stdlib parse:  %s\n", parseStatus)
		fmt.Println()
	}

	fmt.Printf("Size delta per signed tree head (raw):\n")
	fmt.Printf("  Ed25519 only:         %d bytes\n", ed25519.SignatureSize)
	fmt.Printf("  ML-DSA-44 + Ed25519:  %d bytes (+%d bytes, %.1fx)\n",
		ed25519.SignatureSize+mldsa.MLDSA44().SignatureSize(),
		mldsa.MLDSA44().SignatureSize(),
		float64(ed25519.SignatureSize+mldsa.MLDSA44().SignatureSize())/float64(ed25519.SignatureSize))
}
