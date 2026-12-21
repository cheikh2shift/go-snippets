# Guardrails as API: Go 1.28 `go.vet` Files Experiment

Companion experiment for **"Guardrails as API: What .vet Files Change About Library Design"** — testing how Go 1.28 RC1's `GOEXPERIMENT=vetfiles` lets library authors ship custom static analyzers via `go.vet` that run automatically during downstream `go test`.

> **Note:** In Go 1.28 RC1, these files are named **`go.vet`** (not `*.vet`), enabled via `GOEXPERIMENT=vetfiles`, and planned to be on by default in Go 1.29 (`golang/go#82464`).

## Layout

| Path | Purpose |
|---|---|
| `db/go.vet` | Library-owned guardrail using `enable importers example.com/db/internal/check.SQLQuery` |
| `db/db.go` | Tiny API contrasting Tier 1 enforced invariants (`go.vet`) vs. Tier 2 docs-only heuristics (N+1 loop guidance) |
| `db/internal/check/sqlquery.go` | Pure stdlib `go/analysis` analyzer flagging non-constant SQL query arguments (no external dependencies) |
| `app/app.go` | Consumer exercising `GoodQuery`, `ConstantConcatQuery`, `BadQuery`, and `NPlusOneQuery` |
| `app/go.vet.disable-example` | Ready-to-copy consumer override (`disable . "sqlquery"`) for Trial C |
| `run.sh` | Optional helper script that runs Trial A and checks for expected failure |

## Prerequisites

Install Go 1.28 RC1:

```bash
go install golang.org/dl/go1.28rc1@latest
go1.28rc1 download
```

If `go` in your `PATH` is already Go 1.28 RC1, pass `GO_BIN=go` to commands or use `go` directly.

## Trial A — Zero-config catch in `go test`

The consumer module (`app/`) has **no** linter config and **no** `go.vet` file of its own.

```bash
cd app
GOEXPERIMENT=vetfiles go1.28rc1 mod tidy
GOEXPERIMENT=vetfiles go1.28rc1 test -v ./...
```

**What to observe:**
- `go mod tidy` must also be run with `GOEXPERIMENT=vetfiles` so analyzer dependencies stay in sync with `go.sum`.
- `go test` **fails before running `TestQueries`** (even though `BadQuery` is never called in the test!).
- The diagnostic cites both the offending line in `app/app.go` and the dependency's `db/go.vet` file that enabled `"sqlquery"`.
- `NPlusOneQuery` is *not* flagged—illustrating guidance intentionally left in `doc.go`.

Compare with baseline (without the experiment flag):

```bash
go1.28rc1 test -v ./...
```

Without `GOEXPERIMENT=vetfiles`, `TestQueries` passes cleanly.

## Trial B — The SemVer trap (tightening an `importers` rule)

1. In `app/app.go`, fix `BadQuery` (or temporarily comment out the `fmt.Sprintf` call) so `GOEXPERIMENT=vetfiles go1.28rc1 test ./...` passes.
2. In `db/internal/check/sqlquery.go`, uncomment the `TRIAL B` block that rejects constant string concatenation (`+`).
3. Re-run in `app/`:

```bash
GOEXPERIMENT=vetfiles go1.28rc1 test ./...
```

**What to observe:**
- `ConstantConcatQuery`—which previously compiled and passed—now fails downstream `go test` before any test runs.
- Tightening an `enable importers` analyzer in a patch release behaves like a breaking API change in downstream CI.

## Trial C — Coarse directory-level `disable`

There are no inline per-line suppression comments (`//nolint`) for `go.vet` analyzers. Disabling is strictly per-package or per-directory:

```bash
cp app/go.vet.disable-example app/go.vet
cd app
GOEXPERIMENT=vetfiles go1.28rc1 test -v ./...
```

**What to observe:**
- Tests now pass because `disable . "sqlquery"` turns off the analyzer for the entire `app` package.
- Notice the cost: suppressing one edge case also hides `BadQuery` in the same package.
- Clean up afterward: `rm app/go.vet`.

## Trial D — `-exec` fallback & coding agents

- **Custom test runner (`-exec`)**: Running `go test -exec ...` skips custom `go.vet` analyzers and falls back to standard `cmd/vet` (a security boundary so host-side analyzer code doesn't bypass an emulator/VM runner).
- **Agent harness effect**: Because coding agents already invoke `go test` after every edit, try asking an agent to fix `app/app.go` with `GOEXPERIMENT=vetfiles go1.28rc1 test ./...` as its test command—`go.vet` enforces the library's contract inside the edit-test loop automatically.
