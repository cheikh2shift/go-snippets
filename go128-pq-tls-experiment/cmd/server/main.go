package main

import (
	"crypto/tls"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"strings"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:18443", "listen address")
	certPath := flag.String("cert", "certs/p384/leaf.crt", "TLS certificate PEM path")
	keyPath := flag.String("key", "certs/p384/leaf.key", "TLS private key PEM path")
	curvesFlag := flag.String("curves", "", "comma-separated CurveIDs (empty = Go defaults)")
	minVerFlag := flag.String("min-ver", "1.2", "min TLS version: 1.2 or 1.3")
	maxVerFlag := flag.String("max-ver", "1.3", "max TLS version: 1.2 or 1.3")
	readyFile := flag.String("ready-file", "", "optional file written once listener is bound")
	flag.Parse()

	cert, err := tls.LoadX509KeyPair(*certPath, *keyPath)
	if err != nil {
		log.Fatalf("load keypair (%s, %s): %v", *certPath, *keyPath, err)
	}

	cfg := &tls.Config{
		Certificates: []tls.Certificate{cert},
		MinVersion:   parseTLSVersion(*minVerFlag),
		MaxVersion:   parseTLSVersion(*maxVerFlag),
	}

	if *curvesFlag != "" {
		cfg.CurvePreferences = parseCurves(*curvesFlag)
	}

	ln, err := tls.Listen("tcp", *addr, cfg)
	if err != nil {
		log.Fatalf("listen %s: %v", *addr, err)
	}
	defer ln.Close()

	if *readyFile != "" {
		_ = os.WriteFile(*readyFile, []byte(ln.Addr().String()+"\n"), 0o644)
	}

	for {
		conn, err := ln.Accept()
		if err != nil {
			continue
		}
		go handleConn(conn)
	}
}

func handleConn(conn net.Conn) {
	defer conn.Close()
	tlsConn, ok := conn.(*tls.Conn)
	if !ok {
		return
	}
	if err := tlsConn.Handshake(); err != nil {
		return
	}
	st := tlsConn.ConnectionState()
	_, _ = fmt.Fprintf(tlsConn, "OK version=%s cipher=%s curve=%s\n",
		tlsVersionString(st.Version),
		tls.CipherSuiteName(st.CipherSuite),
		st.CurveID.String(),
	)
	_, _ = io.Copy(io.Discard, tlsConn)
}

func parseTLSVersion(s string) uint16 {
	switch strings.TrimSpace(s) {
	case "1.2":
		return tls.VersionTLS12
	case "1.3":
		return tls.VersionTLS13
	default:
		log.Fatalf("unsupported TLS version: %q (use 1.2 or 1.3)", s)
		return 0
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
			log.Fatalf("unknown curve: %q", part)
		}
	}
	return out
}
