package main

import (
	"crypto/tls"
	"fmt"
)

func main() {
	// Trap: explicitly setting CurvePreferences removes X25519MLKEM768
	// unless you include tls.X25519MLKEM768 yourself.
	cfg := &tls.Config{
		CurvePreferences: []tls.CurveID{tls.X25519, tls.CurveP256},
	}
	fmt.Printf("CurvePreferences explicitly set to: %v (X25519MLKEM768 DROPPED!)\n", cfg.CurvePreferences)
}
