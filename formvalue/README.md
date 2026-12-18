# Request.Query vs Request.Form: Go 1.28 Security Experiment

Companion experiment for **"Request.Query vs Request.Form: Untangling the Method That Blended Everything" — Why `FormValue` mixing query, post, and multipart was a security footgun.**

Based on the [Go 1.28 draft release notes](https://go.dev/doc/go1.28) and [golang/go#82173](https://github.com/golang/go/issues/82173) (expected February 2027).

## What This Experiment Demonstrates

1. **Silent Resource Exhaustion / DoS (`r.FormValue` reads `r.Body`)**
   A handler expecting only a URL query parameter (`?page=2`) calls `r.FormValue("page")`. An attacker sends a `POST` with `Content-Type: multipart/form-data` and large file parts. `FormValue` silently invokes `ParseMultipartForm(32 << 20)`, which can consume up to **42 MiB of memory** (32 MiB file memory + 10 MiB overhead) and write an **unbounded** amount of temporary file data to disk.
2. **HTTP Parameter Pollution (Auth Bypass)**
   Middleware inspects `r.URL.Query().Get("tenant")` and sees `tenant=alice`. The downstream handler calls `r.FormValue("tenant")`, which prioritizes `POST`/`PUT` body values over URL query parameters and sees `tenant=admin`.
3. **Implicit Multipart Parsing via `r.PostFormValue`**
   Even `r.PostFormValue` implicitly triggers multipart parsing and reads uploaded files unless `Server.DisableImplicitMultipartForm` is enabled.

## Running the Experiment

### 1. Run the automated tests

On **Go 1.26 / 1.27** (reproduces all 3 vulnerabilities):

```bash
go test -v -run TestLegacy
```

On **Go 1.28+** (runs both legacy reproductions and the Go 1.28 fix tests):

```bash
go test -v ./...
```

### 2. Run the live demo server + attack script

```bash
go run .
```

In a second terminal:

```bash
chmod +x attack_demo.sh
./attack_demo.sh
```

> **Note:** Go 1.28 APIs live in files guarded with `//go:build go1.28` (`go128_test.go` and `server_go128.go`) so the project compiles cleanly on both Go < 1.28 and Go 1.28+.
> The `go.mod` specifies `go 1.26` so you can run the vulnerable baseline right now without needing a Go 1.28 toolchain first.

## Go 1.28 APIs Covered

| Area | New API | Purpose |
| --- | --- | --- |
| Query-only access | `r.Query`, `r.ParseQuery()`, `r.QueryValue(key)` | Reads URL query parameters only without touching `r.Body`. |
| Form-only access | `r.ParsePostForm()`, `r.PostForm`, `r.PostFormValue(key)` | Parses `application/x-www-form-urlencoded` body values only (when implicit multipart is disabled). |
| Per-request limits | `r.ParseQueryWithLimits`, `r.ParsePostFormWithLimits`, `r.ParseMultipartFormWithLimits` | Supersedes server defaults with request-specific bounds. |
| Server-wide limits | `Server.QueryLimits`, `Server.PostFormLimits`, `Server.MultipartFormLimits` | Enforces memory, disk (`MaxFileDisk: -1` disables disk spills), part, and header limits. |
| Disable implicit multipart | `Server.DisableImplicitMultipartForm: true` | Prevents `FormValue` and `PostFormValue` from parsing multipart forms or populating `Request.PostForm`. |
