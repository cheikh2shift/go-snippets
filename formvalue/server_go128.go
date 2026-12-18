//go:build go1.28

package main

import (
	"fmt"
	"mime/multipart"
	"net/http"
	"net/url"
)

func newDemoServer(addr string) *http.Server {
	mux := http.NewServeMux()
	registerVulnerableRoutes(mux)

	// 1. Safe query-only access: never reads r.Body.
	mux.HandleFunc("POST /safe/items", func(w http.ResponseWriter, r *http.Request) {
		cb := &countingBody{rc: r.Body}
		r.Body = cb

		page := r.QueryValue("page")
		fmt.Fprintf(w, "safe/items: page=%q body_bytes_read=%d\n", page, cb.BytesRead())
	})

	// 2. Safe separation: both middleware and handler read r.QueryValue.
	auth := func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if r.QueryValue("tenant") != "alice" {
				http.Error(w, "forbidden: only alice is authorized\n", http.StatusForbidden)
				return
			}
			next(w, r)
		}
	}
	mux.HandleFunc("POST /safe/transfer", auth(func(w http.ResponseWriter, r *http.Request) {
		queryTenant := r.QueryValue("tenant")
		bodyTenant := r.PostFormValue("tenant")
		fmt.Fprintf(w, "safe/transfer: query_tenant=%q body_tenant=%q (isolated)\n", queryTenant, bodyTenant)
	}))

	// 3. Explicit multipart upload with strict memory & no-disk-spill limits.
	mux.HandleFunc("POST /safe/upload", func(w http.ResponseWriter, r *http.Request) {
		err := r.ParseMultipartFormWithLimits(multipart.FormLimits{
			MaxMemory:     1 << 20, // 1 MiB total
			MaxFileMemory: 512 << 10,
			MaxFileDisk:   -1,      // never spill to disk
			MaxPartCount:  10,
		})
		if err != nil {
			http.Error(w, fmt.Sprintf("rejected: %v\n", err), http.StatusRequestEntityTooLarge)
			return
		}
		fmt.Fprintf(w, "safe/upload: accepted %d files\n", len(r.MultipartForm.File["upload"]))
	})

	return &http.Server{
		Addr:                         addr,
		Handler:                      mux,
		DisableImplicitMultipartForm: true,
		QueryLimits: url.QueryLimits{
			MaxValueCount: 100,
		},
		PostFormLimits: http.PostFormLimits{
			MaxMemory:     1 << 20,
			MaxValueCount: 100,
		},
		MultipartFormLimits: multipart.FormLimits{
			MaxMemory:     1 << 20,
			MaxFileMemory: 512 << 10,
			MaxFileDisk:   -1,
			MaxPartCount:  20,
		},
	}
}
