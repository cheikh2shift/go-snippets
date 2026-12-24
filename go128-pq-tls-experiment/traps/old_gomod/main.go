package main

import (
	"crypto/tls"
	"fmt"
	"os"
)

func main() {
	// With `go 1.23` in go.mod, Go compiles DefaultGODEBUG containing tlsmlkem=0,
	// silently disabling X25519MLKEM768 even when built with Go 1.28!
	fmt.Printf("GODEBUG=%q\n", os.Getenv("GODEBUG"))
	fmt.Println("Inspect binary with: go version -m ./old_gomod | grep DefaultGODEBUG")
	_ = &tls.Config{}
}
