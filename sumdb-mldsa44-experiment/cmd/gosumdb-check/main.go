// Command gosumdb-check explains and probes the current environment's GOSUMDB
// and GOFIPS140 settings under Go 1.28's sum.golang.org verification rules.
package main

import (
	"crypto/fips140"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

const (
	ed25519Key = "sum.golang.org+033de0ae+Ac4zctda0e5eza+HJyk9SxEdh+s3Ux18htTTAD8OuAn8"
	mlDSA44ID  = "sum.golang.org+c987407f"
	ed25519ID  = "sum.golang.org+033de0ae"
)

func goEnv(name string) string {
	out, err := exec.Command("go", "env", name).Output()
	if err != nil {
		return os.Getenv(name)
	}
	return strings.TrimSpace(string(out))
}

func classify(gosumdb, fipsVer string) (verifies, risk string) {
	v := strings.TrimSpace(gosumdb)
	if v == "off" {
		return "NONE (checksum database disabled)", "HIGH: no transparency log verification for new modules"
	}
	if strings.HasPrefix(fipsVer, "v1.0.") {
		return "Ed25519 ONLY (+033de0ae) — ML-DSA-44 stripped by FIPS v1.0.x", "MEDIUM: Go 1.28 silently drops ML-DSA-44 under GOFIPS140=v1.0.0"
	}
	fields := strings.Fields(v)
	if len(fields) == 0 || fields[0] == "sum.golang.org" {
		return "BOTH ML-DSA-44 (" + mlDSA44ID + ") AND Ed25519 (" + ed25519ID + ")", "LOW: full post-quantum + classical dual verification"
	}
	if strings.HasPrefix(fields[0], ed25519ID) || fields[0] == ed25519Key {
		return "Ed25519 ONLY (" + ed25519ID + ")", "MEDIUM: explicit override drops ML-DSA-44 requirement"
	}
	if strings.HasPrefix(fields[0], mlDSA44ID) {
		return "ML-DSA-44 ONLY (" + mlDSA44ID + ")", "NOTE: GOSUMDB accepts only 1 custom key; Ed25519 is not verified"
	}
	return "Custom single key (" + fields[0] + ")", "CUSTOM: depends on your private sumdb's key algorithm"
}

func main() {
	activeGOSUMDB := goEnv("GOSUMDB")
	activeFIPS := fips140.Version()
	verifies, risk := classify(activeGOSUMDB, activeFIPS)

	fmt.Printf("Runtime:      %s (%s/%s)\n", runtime.Version(), runtime.GOOS, runtime.GOARCH)
	fmt.Printf("GOFIPS140:    %q (active module: %q)\n", goEnv("GOFIPS140"), activeFIPS)
	fmt.Printf("GOSUMDB:      %q\n", activeGOSUMDB)
	fmt.Printf("Verifies:     %s\n", verifies)
	fmt.Printf("Posture:      %s\n\n", risk)

	fmt.Println("=== GOSUMDB Override Matrix (Go 1.28) ===")
	cases := []struct {
		label   string
		gosumdb string
		fips    string
	}{
		{"Default", "sum.golang.org", "v1.26.0"},
		{"Ed25519-only override", ed25519Key, "v1.26.0"},
		{"ML-DSA-44-only override (custom key)", mlDSA44ID + "+<b64>", "v1.26.0"},
		{"Disabled", "off", "v1.26.0"},
		{"FIPS v1.0.x legacy module", "sum.golang.org", "v1.0.0"},
		{"FIPS v1.26.0 (Go 1.28 certified)", "sum.golang.org", "v1.26.0"},
	}
	for _, tc := range cases {
		v, r := classify(tc.gosumdb, tc.fips)
		fmt.Printf("- %-36s | GOSUMDB=%-18s | FIPS=%s\n", tc.label, truncate(tc.gosumdb, 18), tc.fips)
		fmt.Printf("    -> %s\n", v)
		fmt.Printf("    -> %s\n", r)
	}
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max-3] + "..."
}
