package main

import (
	"crypto/tls"
	"crypto/x509"
	"flag"
	"fmt"
	"net"
	"os"
	"strings"
	"time"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:18443", "target server address")
	caPath := flag.String("ca", "certs/p384/ca.crt", "root CA certificate PEM path")
	serverName := flag.String("servername", "localhost", "TLS SNI server name")
	curvesFlag := flag.String("curves", "", "comma-separated CurveIDs (empty = Go defaults)")
	minVerFlag := flag.String("min-ver", "1.2", "min TLS version: 1.2 or 1.3")
	maxVerFlag := flag.String("max-ver", "1.3", "max TLS version: 1.2 or 1.3")
	timeout := flag.Duration("timeout", 3*time.Second, "handshake timeout")
	flag.Parse()

	caPEM, err := os.ReadFile(*caPath)
	if err != nil {
		fmt.Printf("FAIL\t-\t-\t0.00\tread ca: %v\n", err)
		os.Exit(1)
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(caPEM) {
		fmt.Printf("FAIL\t-\t-\t0.00\tinvalid ca pem\n")
		os.Exit(1)
	}

	cfg := &tls.Config{
		RootCAs:    pool,
		ServerName: *serverName,
		MinVersion: parseTLSVersion(*minVerFlag),
		MaxVersion: parseTLSVersion(*maxVerFlag),
	}
	if *curvesFlag != "" {
		cfg.CurvePreferences = parseCurves(*curvesFlag)
	}

	dialer := &net.Dialer{Timeout: *timeout}
	start := time.Now()
	conn, err := tls.DialWithDialer(dialer, "tcp", *addr, cfg)
	elapsedMs := float64(time.Since(start).Microseconds()) / 1000.0
	if err != nil {
		fmt.Printf("FAIL\t-\t-\t%.2f\t%s\n", elapsedMs, sanitize(err.Error()))
		os.Exit(1)
	}
	defer conn.Close()

	st := conn.ConnectionState()
	sigAlg := "-"
	if len(st.PeerCertificates) > 0 {
		sigAlg = st.PeerCertificates[0].SignatureAlgorithm.String()
	}
	fmt.Printf("PASS\t%s\t%s\t%.2f\tcipher=%s sig=%s\n",
		tlsVersionString(st.Version),
		st.CurveID.String(),
		elapsedMs,
		tls.CipherSuiteName(st.CipherSuite),
		sigAlg,
	)
}

func sanitize(s string) string {
	s = strings.ReplaceAll(s, "\t", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	return s
}

func parseTLSVersion(s string) uint16 {
	switch strings.TrimSpace(s) {
	case "1.2":
		return tls.VersionTLS12
	case "1.3":
		return tls.VersionTLS13
	default:
		panic("unsupported TLS version: " + s)
	}
}

func tlsVersionString(v uint16) string {
	switch v {
	case tls.VersionTLS12:
		return "TLS1.2"
	case tls.VersionTLS13:
		return "TLS1.3"
	default:
		return fmt.Sprintf("0x%x", v)
	}
}

func parseCurves(raw string) []tls.CurveID {
	var out []tls.CurveID
	for _, part := range strings.Split(raw, ",") {
		switch strings.ToLower(strings.TrimSpace(part)) {
		case "x25519":
			out = append(out, tls.X25519)
		case "p256", "p-256", "curvep256":
			out = append(out, tls.CurveP256)
		case "p384", "p-384", "curvep384":
			out = append(out, tls.CurveP384)
		case "p521", "p-521", "curvep521":
			out = append(out, tls.CurveP521)
		case "x25519mlkem768", "mlkem":
			out = append(out, tls.X25519MLKEM768)
		case "":
		default:
			panic("unknown curve: " + part)
		}
	}
	return out
}
