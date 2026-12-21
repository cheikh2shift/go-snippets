// Package db demonstrates splitting API guidance between executable go.vet
// guardrails and prose documentation in Go 1.28 (GOEXPERIMENT=vetfiles).
//
// # Enforced guardrail (go.vet)
//
// Callers must pass a compile-time constant string as the query argument to
// Query. With GOEXPERIMENT=vetfiles, go test runs the "sqlquery" analyzer on
// every package that transitively imports example.com/db and fails before
// running tests if a non-constant query string is passed.
//
// Consumers who need a package-scoped escape hatch can add:
//
//	disable . "sqlquery"
//
// to a go.vet file in that package's directory.
//
// # Documentation-only guidance (intentionally NOT in go.vet)
//
// Avoid calling Query inside hot loops over large slices of IDs (N+1 queries);
// prefer batching with QueryBatch when issuing roughly 50 or more lookups.
// Because acceptable loop sizes depend on latency budgets and workload shape,
// this heuristic is left out of go.vet to avoid noisy false positives.
package db

import (
	"fmt"
	"strings"
)

// Result represents a minimal query result row set.
type Result struct {
	Query string
	Args  []any
}

// Query executes a SQL statement with bound parameters.
//
// The query string must be a compile-time constant (enforced by the "sqlquery"
// analyzer in go.vet for importers). Dynamic values belong in args.
func Query(query string, args ...any) (Result, error) {
	if strings.TrimSpace(query) == "" {
		return Result{}, fmt.Errorf("db: empty query")
	}
	return Result{Query: query, Args: args}, nil
}

// QueryBatch executes a single query for a batch of IDs.
//
// Prefer QueryBatch over calling Query in a loop when fetching many records.
// This is an architectural recommendation rather than a go.vet rule.
func QueryBatch(query string, ids []string) (Result, error) {
	if strings.TrimSpace(query) == "" {
		return Result{}, fmt.Errorf("db: empty batch query")
	}
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	return Result{Query: query, Args: args}, nil
}
