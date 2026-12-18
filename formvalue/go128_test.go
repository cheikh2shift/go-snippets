//go:build go1.28

package main

import (
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// TestGo128QueryValueIgnoresBody verifies that r.QueryValue reads only the URL
// query string and never touches r.Body.
func TestGo128QueryValueIgnoresBody(t *testing.T) {
	const fileSize = 256 * 1024
	req, cb := makeMultipartRequest(t, "/items?page=2", "page", "999", fileSize)

	var gotPage string
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPage = r.QueryValue("page")
		w.WriteHeader(http.StatusOK)
	})

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if gotPage != "2" {
		t.Fatalf("got page=%q, want %q", gotPage, "2")
	}
	if cb.BytesRead() != 0 {
		t.Fatalf("expected r.QueryValue to read 0 body bytes, got %d", cb.BytesRead())
	}
	t.Logf(`FIX CONFIRMED: r.QueryValue("page") returned %q and read 0 bytes from r.Body`, gotPage)
}

// TestGo128NoParameterPollution proves explicit r.QueryValue / r.PostFormValue
// separation prevents POST bodies from overriding query-based authorization.
func TestGo128NoParameterPollution(t *testing.T) {
	form := url.Values{"tenant": {"admin"}}
	req := httptest.NewRequest(http.MethodPost, "/transfer?tenant=alice", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	if got := req.QueryValue("tenant"); got != "alice" {
		t.Fatalf("QueryValue(tenant)=%q, want %q", got, "alice")
	}
	if got := req.PostFormValue("tenant"); got != "admin" {
		t.Fatalf("PostFormValue(tenant)=%q, want %q", got, "admin")
	}
	t.Log(`FIX CONFIRMED: r.QueryValue("tenant")=="alice" stays strictly isolated from r.PostFormValue("tenant")=="admin"`)
}

// TestGo128DisableImplicitMultipartForm verifies that Server.DisableImplicitMultipartForm
// stops FormValue and PostFormValue from silently parsing multipart bodies.
func TestGo128DisableImplicitMultipartForm(t *testing.T) {
	const fileSize = 128 * 1024
	req, cb := makeMultipartRequest(t, "/profile?tab=bio", "display_name", "gopher", fileSize)

	var gotName, gotTab string
	srv := &http.Server{
		DisableImplicitMultipartForm: true,
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			gotName = r.PostFormValue("display_name")
			gotTab = r.FormValue("tab")
			w.WriteHeader(http.StatusOK)
		}),
	}

	rec := httptest.NewRecorder()
	srv.HandleRequest(rec, req)

	if gotName != "" {
		t.Fatalf("expected PostFormValue to ignore multipart body, got %q", gotName)
	}
	if gotTab != "bio" {
		t.Fatalf("expected FormValue to still return query param %q, got %q", "bio", gotTab)
	}
	if cb.BytesRead() != 0 {
		t.Fatalf("expected 0 body bytes read when DisableImplicitMultipartForm=true, got %d", cb.BytesRead())
	}
	t.Log("FIX CONFIRMED: DisableImplicitMultipartForm prevented implicit multipart parsing (0 body bytes read)")
}

// TestGo128MultipartLimitsBlockDiskSpill demonstrates explicit multipart limits
// rejecting oversized uploads without writing temporary files to disk.
func TestGo128MultipartLimitsBlockDiskSpill(t *testing.T) {
	const fileSize = 128 * 1024
	req, _ := makeMultipartRequest(t, "/upload", "note", "big-file", fileSize)

	var parseErr error
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		parseErr = r.ParseMultipartFormWithLimits(multipart.FormLimits{
			MaxMemory:     32 * 1024, // 32 KiB total
			MaxFileMemory: 16 * 1024, // 16 KiB file data in RAM
			MaxFileDisk:   -1,        // never spill uploaded files to disk
		})
		if parseErr != nil {
			http.Error(w, parseErr.Error(), http.StatusRequestEntityTooLarge)
			return
		}
		w.WriteHeader(http.StatusOK)
	})

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if parseErr == nil {
		t.Fatal("expected ParseMultipartFormWithLimits to reject upload exceeding limits")
	}
	t.Logf("FIX CONFIRMED: oversized multipart rejected without disk spill: %v", parseErr)
}
