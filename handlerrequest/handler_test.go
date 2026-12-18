package handlerrequest

import (
	"bytes"
	"context"
	"errors"
	"log"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
)

type ctxKey string

const requestIDKey ctxKey = "request-id"

// TestZZSourceVersionMarker exists only to prove which file go test compiled.
// If this test does not appear in `go test -v` output, you are still running
// the old handler_test.go. Check the path before debugging anything else.
func TestZZSourceVersionMarker(t *testing.T) {
	t.Log("HANDLERREQUEST_SOURCE_V3 — httptest.NewRecorder + explicit s.Handler")
}

// HandleRequest calls s.Handler. The middleware must be installed there, and
// it must pass the *modified* request to the next handler.
func TestHandleRequestRunsMiddleware(t *testing.T) {
	final := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id, _ := r.Context().Value(requestIDKey).(string)
		if id != "req-123" {
			t.Errorf("handler saw context ID = %q, want req-123", id)
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	middleware := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := context.WithValue(r.Context(), requestIDKey, "req-123")
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}

	srv := &http.Server{Handler: middleware(final)}
	req := httptest.NewRequest(http.MethodGet, "/check", nil)
	rec := httptest.NewRecorder()

	if err := srv.HandleRequest(rec, req); err != nil {
		t.Fatalf("HandleRequest error = %v, want nil", err)
	}
	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rec.Code)
	}
	if got := rec.Body.String(); got != "ok" {
		t.Errorf("body = %q, want ok", got)
	}
}

// HandleRequest sets req.server = s, so the no-limit ParseQuery method picks
// up Server.QueryLimits. Three values against MaxValueCount=2 must fail.
func TestHandleRequestAppliesServerQueryLimits(t *testing.T) {
	srv := &http.Server{
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseQuery(); err != nil {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			w.WriteHeader(http.StatusOK)
		}),
		QueryLimits: url.QueryLimits{MaxValueCount: 2},
	}

	req := httptest.NewRequest(http.MethodGet, "/?a=1&b=2&c=3", nil)
	rec := httptest.NewRecorder()

	if err := srv.HandleRequest(rec, req); err != nil {
		t.Fatalf("HandleRequest error = %v", err)
	}
	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400 (3 query values, MaxValueCount=2)", rec.Code)
	}
}

func TestHandleRequestAppliesServerPostFormLimits(t *testing.T) {
	srv := &http.Server{
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParsePostForm(); err != nil {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			w.WriteHeader(http.StatusOK)
		}),
		PostFormLimits: http.PostFormLimits{MaxValueCount: 2},
	}

	req := httptest.NewRequest(http.MethodPost, "/form", strings.NewReader("a=1&b=2&c=3"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()

	if err := srv.HandleRequest(rec, req); err != nil {
		t.Fatalf("HandleRequest error = %v", err)
	}
	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400 (3 form values, MaxValueCount=2)", rec.Code)
	}
}

func TestHandleRequestAppliesServerMultipartLimits(t *testing.T) {
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	for _, k := range []string{"a", "b", "c"} {
		if err := mw.WriteField(k, "1"); err != nil {
			t.Fatal(err)
		}
	}
	if err := mw.Close(); err != nil {
		t.Fatal(err)
	}

	srv := &http.Server{
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseMultipartForm(1 << 20); err != nil {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			w.WriteHeader(http.StatusOK)
		}),
		MultipartFormLimits: multipart.FormLimits{MaxPartCount: 2},
	}

	req := httptest.NewRequest(http.MethodPost, "/upload", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	rec := httptest.NewRecorder()

	if err := srv.HandleRequest(rec, req); err != nil {
		t.Fatalf("HandleRequest error = %v", err)
	}
	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400 (3 multipart fields, MaxPartCount=2)", rec.Code)
	}
}

// Panic is recovered, logged, AND returned as an error. The 500 written
// before the panic stays in the recorder.
func TestHandleRequestRecoversPanicAndReturnsError(t *testing.T) {
	var logs bytes.Buffer
	srv := &http.Server{
		ErrorLog: log.New(&logs, "", 0),
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
			panic("boom")
		}),
	}

	req := httptest.NewRequest(http.MethodGet, "/panic", nil)
	req.RemoteAddr = "192.0.2.1:1234"
	rec := httptest.NewRecorder()

	err := srv.HandleRequest(rec, req)
	if err == nil {
		t.Fatal("HandleRequest error = nil, want panic error")
	}
	if !strings.Contains(err.Error(), "boom") {
		t.Errorf("error = %q, want it to mention boom", err.Error())
	}
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500 written before the panic", rec.Code)
	}
	if !strings.Contains(logs.String(), "panic serving") {
		t.Errorf("log = %q, want a 'panic serving' line", logs.String())
	}
}

// ErrAbortHandler is returned but deliberately NOT logged.
func TestHandleRequestReturnsErrAbortHandler(t *testing.T) {
	var logs bytes.Buffer
	srv := &http.Server{
		ErrorLog: log.New(&logs, "", 0),
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			panic(http.ErrAbortHandler)
		}),
	}

	req := httptest.NewRequest(http.MethodGet, "/abort", nil)
	req.RemoteAddr = "192.0.2.2:1234"
	rec := httptest.NewRecorder()

	err := srv.HandleRequest(rec, req)
	if !errors.Is(err, http.ErrAbortHandler) {
		t.Fatalf("error = %v, want ErrAbortHandler", err)
	}
	if logs.Len() != 0 {
		t.Errorf("log = %q, want empty (ErrAbortHandler is not logged)", logs.String())
	}
}

// OPTIONS * is answered by globalOptionsHandler before s.Handler runs.
func TestHandleRequestGeneralOptionsStar(t *testing.T) {
	srv := &http.Server{
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			t.Error("handler must not run for OPTIONS *")
		}),
	}

	req := &http.Request{
		Method:     http.MethodOptions,
		RequestURI: "*",
		URL:        &url.URL{Path: "*"},
		Header:     make(http.Header),
	}
	rec := httptest.NewRecorder()

	if err := srv.HandleRequest(rec, req); err != nil {
		t.Fatalf("HandleRequest error = %v", err)
	}
	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rec.Code)
	}
	if got := rec.Header().Get("Content-Length"); got != "0" {
		t.Errorf("Content-Length = %q, want 0", got)
	}
}

const defaultMuxPath = "/handle-request-default-mux-probe"

var registerDefaultMux sync.Once

// nil Server.Handler means DefaultServeMux, so a pattern must be registered
// on it for the request to return 200 instead of 404.
func TestHandleRequestNilHandlerUsesDefaultServeMux(t *testing.T) {
	registerDefaultMux.Do(func() {
		http.DefaultServeMux.HandleFunc(defaultMuxPath, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("from default mux"))
		})
	})

	srv := &http.Server{} // Handler is nil
	req := httptest.NewRequest(http.MethodGet, defaultMuxPath, nil)
	rec := httptest.NewRecorder()

	if err := srv.HandleRequest(rec, req); err != nil {
		t.Fatalf("HandleRequest error = %v", err)
	}
	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want 200 from DefaultServeMux", rec.Code)
	}
	if got := rec.Body.String(); got != "from default mux" {
		t.Errorf("body = %q, want from default mux", got)
	}
}
