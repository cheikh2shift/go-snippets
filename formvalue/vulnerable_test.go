package main

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// makeMultipartRequest builds a multipart/form-data POST request containing
// a form field and a file upload of the requested size.
func makeMultipartRequest(t *testing.T, target, fieldName, fieldVal string, fileBytes int) (*http.Request, *countingBody) {
	t.Helper()

	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	if fieldName != "" {
		if err := mw.WriteField(fieldName, fieldVal); err != nil {
			t.Fatalf("WriteField: %v", err)
		}
	}
	fw, err := mw.CreateFormFile("upload", "payload.bin")
	if err != nil {
		t.Fatalf("CreateFormFile: %v", err)
	}
	if _, err := fw.Write(bytes.Repeat([]byte("A"), fileBytes)); err != nil {
		t.Fatalf("Write file: %v", err)
	}
	if err := mw.Close(); err != nil {
		t.Fatalf("Close multipart writer: %v", err)
	}

	cb := &countingBody{rc: io.NopCloser(bytes.NewReader(buf.Bytes()))}
	req := httptest.NewRequest(http.MethodPost, target, cb)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.ContentLength = int64(buf.Len())
	return req, cb
}

// TestLegacyFormValueReadsMultipartBody proves that calling r.FormValue for what
// looks like a URL query parameter silently parses a multipart request body,
// reading the full uploaded file.
func TestLegacyFormValueReadsMultipartBody(t *testing.T) {
	const fileSize = 256 * 1024 // 256 KiB (small for tests; attackers send 100s of MiB)

	req, cb := makeMultipartRequest(t, "/items?page=2", "unused", "value", fileSize)

	var gotPage string
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Developer only wanted ?page=2 from the URL query string.
		gotPage = r.FormValue("page")
		w.WriteHeader(http.StatusOK)
	})

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if gotPage != "2" {
		t.Fatalf("got page=%q, want %q", gotPage, "2")
	}
	if cb.BytesRead() < fileSize {
		t.Fatalf("expected FormValue to silently read multipart body, got %d bytes", cb.BytesRead())
	}
	t.Logf(`VULNERABILITY CONFIRMED: r.FormValue("page") read %d bytes from r.Body while only wanting ?page=2`, cb.BytesRead())
}

// TestLegacyParameterPollutionBypass shows how mixing r.URL.Query() in middleware
// with r.FormValue() in a handler lets a POST body override the authorized tenant.
func TestLegacyParameterPollutionBypass(t *testing.T) {
	authorizedTenant := "alice"

	middleware := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			tenant := r.URL.Query().Get("tenant")
			if tenant != authorizedTenant {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}
			next.ServeHTTP(w, r)
		})
	}

	var handlerSawTenant string
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// FormValue prioritizes POST body values over URL query values.
		handlerSawTenant = r.FormValue("tenant")
		w.WriteHeader(http.StatusOK)
	})

	form := url.Values{"tenant": {"admin"}}
	req := httptest.NewRequest(http.MethodPost, "/transfer?tenant=alice", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	rec := httptest.NewRecorder()
	middleware(handler).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected middleware to pass, got status %d", rec.Code)
	}
	if handlerSawTenant != "admin" {
		t.Fatalf("expected parameter pollution to yield %q, got %q", "admin", handlerSawTenant)
	}
	t.Logf("VULNERABILITY CONFIRMED: middleware approved tenant=%q, handler executed as tenant=%q", authorizedTenant, handlerSawTenant)
}

// TestLegacyPostFormValueTriggersMultipart shows that even r.PostFormValue
// silently triggers multipart parsing and reads uploaded files.
func TestLegacyPostFormValueTriggersMultipart(t *testing.T) {
	const fileSize = 128 * 1024

	req, cb := makeMultipartRequest(t, "/profile", "display_name", "gopher", fileSize)

	var gotName string
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotName = r.PostFormValue("display_name")
		w.WriteHeader(http.StatusOK)
	})

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if gotName != "gopher" {
		t.Fatalf("got display_name=%q, want %q", gotName, "gopher")
	}
	if cb.BytesRead() < fileSize {
		t.Fatalf("expected PostFormValue to read multipart body, got %d bytes", cb.BytesRead())
	}
	t.Logf(`VULNERABILITY CONFIRMED: r.PostFormValue("display_name") read %d bytes of multipart file upload`, cb.BytesRead())
}
