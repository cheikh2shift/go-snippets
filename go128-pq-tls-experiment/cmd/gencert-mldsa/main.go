package main

import (
	"crypto/mldsa"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"flag"
	"fmt"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"time"
)

func main() {
	outDir := flag.String("out", "certs/mldsa65", "output directory for ML-DSA-65 CA and leaf certs")
	flag.Parse()

	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		fatalf("mkdir %s: %v", *outDir, err)
	}

	caKey, err := mldsa.GenerateKey(mldsa.MLDSA65())
	if err != nil {
		fatalf("generate CA ML-DSA-65 key (ensure Go 1.27+/1.28 and FIPS module != v1.0.0): %v", err)
	}

	now := time.Now().Add(-1 * time.Hour)
	caTmpl := &x509.Certificate{
		SerialNumber:          mustSerial(),
		Subject:               pkix.Name{CommonName: "Go128-PQ-Lab ML-DSA-65 Root CA"},
		NotBefore:             now,
		NotAfter:              now.Add(365 * 24 * time.Hour),
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
		BasicConstraintsValid: true,
		IsCA:                  true,
	}

	caDER, err := x509.CreateCertificate(rand.Reader, caTmpl, caTmpl, caKey.Public(), caKey)
	if err != nil {
		fatalf("create CA cert: %v", err)
	}
	caCert, err := x509.ParseCertificate(caDER)
	if err != nil {
		fatalf("parse CA cert: %v", err)
	}

	leafKey, err := mldsa.GenerateKey(mldsa.MLDSA65())
	if err != nil {
		fatalf("generate leaf ML-DSA-65 key: %v", err)
	}

	leafTmpl := &x509.Certificate{
		SerialNumber: mustSerial(),
		Subject:      pkix.Name{CommonName: "localhost"},
		NotBefore:    now,
		NotAfter:     now.Add(365 * 24 * time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth},
		DNSNames:     []string{"localhost"},
		IPAddresses:  []net.IP{net.ParseIP("127.0.0.1"), net.ParseIP("::1")},
	}

	leafDER, err := x509.CreateCertificate(rand.Reader, leafTmpl, caCert, leafKey.Public(), caKey)
	if err != nil {
		fatalf("create leaf cert: %v", err)
	}

	writePEM(filepath.Join(*outDir, "ca.crt"), "CERTIFICATE", caDER, 0o644)
	writePEM(filepath.Join(*outDir, "leaf.crt"), "CERTIFICATE", leafDER, 0o644)

	caKeyDER, err := x509.MarshalPKCS8PrivateKey(caKey)
	if err != nil {
		fatalf("marshal CA key: %v", err)
	}
	leafKeyDER, err := x509.MarshalPKCS8PrivateKey(leafKey)
	if err != nil {
		fatalf("marshal leaf key: %v", err)
	}

	writePEM(filepath.Join(*outDir, "ca.key"), "PRIVATE KEY", caKeyDER, 0o600)
	writePEM(filepath.Join(*outDir, "leaf.key"), "PRIVATE KEY", leafKeyDER, 0o600)

	fmt.Printf("Generated ML-DSA-65 CA and leaf certs in %s\n", *outDir)
}

func mustSerial() *big.Int {
	limit := new(big.Int).Lsh(big.NewInt(1), 128)
	n, err := rand.Int(rand.Reader, limit)
	if err != nil {
		fatalf("serial: %v", err)
	}
	return n
}

func writePEM(path, blockType string, der []byte, perm os.FileMode) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, perm)
	if err != nil {
		fatalf("open %s: %v", path, err)
	}
	defer f.Close()
	if err := pem.Encode(f, &pem.Block{Type: blockType, Bytes: der}); err != nil {
		fatalf("encode %s: %v", path, err)
	}
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "gencert-mldsa: "+format+"\n", args...)
	os.Exit(1)
}
