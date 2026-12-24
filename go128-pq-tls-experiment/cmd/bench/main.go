package main

import (
	"crypto/tls"
	"crypto/x509"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
	"time"
)

func main() {
	certPath := flag.String("cert", "certs/p384/leaf.crt", "server cert PEM")
	keyPath := flag.String("key", "certs/p384/leaf.key", "server key PEM")
	caPath := flag.String("ca", "certs/p384/ca.crt", "CA cert PEM")
	iters := flag.Int("n", 500, "handshakes per scenario")
	flag.Parse()

	cert, err := tls.LoadX509KeyPair(*certPath, *keyPath)
	if err != nil {
		log.Fatalf("load keypair: %v", err)
	}
	caPEM, err := os.ReadFile(*caPath)
	if err != nil {
		log.Fatalf("read ca: %v", err)
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(caPEM) {
		log.Fatalf("bad ca pem")
	}

	type scenario struct {
		name         string
		serverMin    uint16
		serverMax    uint16
		serverCurves []tls.CurveID
	}

	scenarios := []scenario{
		{"tls13_pq_hybrid", tls.VersionTLS13, tls.VersionTLS13, []tls.CurveID{tls.X25519MLKEM768}},
		{"tls13_p384_only", tls.VersionTLS13, tls.VersionTLS13, []tls.CurveID{tls.CurveP384}},
		{"tls13_x25519_only_hrr", tls.VersionTLS13, tls.VersionTLS13, []tls.CurveID{tls.X25519}},
		{"tls12_p384", tls.VersionTLS12, tls.VersionTLS12, []tls.CurveID{tls.CurveP384}},
		{"tls12_x25519", tls.VersionTLS12, tls.VersionTLS12, []tls.CurveID{tls.X25519}},
	}

	godebug := os.Getenv("GODEBUG")
	if godebug == "" {
		godebug = "(default)"
	}

	fmt.Printf("GODEBUG=%s  N=%d\n", godebug, *iters)
	fmt.Printf("%-24s %-12s %-18s %12s %12s\n", "scenario", "status", "curve", "total_ms", "avg_ms")
	fmt.Println(strings.Repeat("-", 82))

	for _, sc := range scenarios {
		sCfg := &tls.Config{
			Certificates:     []tls.Certificate{cert},
			MinVersion:       sc.serverMin,
			MaxVersion:       sc.serverMax,
			CurvePreferences: sc.serverCurves,
		}
		cCfg := &tls.Config{
			RootCAs:    pool,
			ServerName: "localhost",
			MinVersion: tls.VersionTLS12,
			MaxVersion: tls.VersionTLS13,
		}

		ln, err := tls.Listen("tcp", "127.0.0.1:0", sCfg)
		if err != nil {
			fmt.Printf("%-24s %-12s %-18s %12s %12s\n", sc.name, "ERR_LISTEN", "-", "-", "-")
			continue
		}
		done := make(chan struct{})
		go func() {
			defer close(done)
			for {
				c, err := ln.Accept()
				if err != nil {
					return
				}
				go func(nc net.Conn) {
					defer nc.Close()
					if tc, ok := nc.(*tls.Conn); ok {
						_ = tc.Handshake()
					}
				}(c)
			}
		}()

		var curve string
		var failed bool
		start := time.Now()
		for i := 0; i < *iters; i++ {
			conn, err := tls.Dial("tcp", ln.Addr().String(), cCfg)
			if err != nil {
				failed = true
				curve = err.Error()
				break
			}
			curve = conn.ConnectionState().CurveID.String()
			_ = conn.Close()
		}
		elapsed := float64(time.Since(start).Microseconds()) / 1000.0
		_ = ln.Close()
		<-done

		if failed {
			fmt.Printf("%-24s %-12s %-18s %12s %12s\n", sc.name, "FAIL", trunc(curve, 18), "-", "-")
			continue
		}
		fmt.Printf("%-24s %-12s %-18s %12.1f %12.3f\n", sc.name, "PASS", curve, elapsed, elapsed/float64(*iters))
	}
}

func trunc(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n-3] + "..."
}
