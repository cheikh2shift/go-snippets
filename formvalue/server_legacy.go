//go:build !go1.28

package main

import (
	"fmt"
	"net/http"
)

func newDemoServer(addr string) *http.Server {
	mux := http.NewServeMux()
	registerVulnerableRoutes(mux)

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Go < 1.28 build: /vulnerable/* routes active. Upgrade to Go 1.28+ to enable /safe/* routes.")
	})

	return &http.Server{
		Addr:    addr,
		Handler: mux,
	}
}
