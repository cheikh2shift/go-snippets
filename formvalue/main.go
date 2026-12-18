package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	srv := newDemoServer(":8080")
	fmt.Println("Listening on http://localhost:8080")
	fmt.Println("Try running ./attack_demo.sh in another terminal.")
	log.Fatal(srv.ListenAndServe())
}

func registerVulnerableRoutes(mux *http.ServeMux) {
	// 1. Silent DoS: only wants ?page=, but FormValue reads multipart bodies too.
	mux.HandleFunc("POST /vulnerable/items", func(w http.ResponseWriter, r *http.Request) {
		cb := &countingBody{rc: r.Body}
		r.Body = cb

		page := r.FormValue("page")
		fmt.Fprintf(w, "vulnerable/items: page=%q body_bytes_read=%d\n", page, cb.BytesRead())
	})

	// 2. Parameter pollution: middleware checks URL query, handler uses FormValue.
	auth := func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Query().Get("tenant") != "alice" {
				http.Error(w, "forbidden: only alice is authorized\n", http.StatusForbidden)
				return
			}
			next(w, r)
		}
	}
	mux.HandleFunc("POST /vulnerable/transfer", auth(func(w http.ResponseWriter, r *http.Request) {
		tenant := r.FormValue("tenant")
		fmt.Fprintf(w, "vulnerable/transfer: auth approved alice, handler acted as tenant=%q\n", tenant)
	}))
}
