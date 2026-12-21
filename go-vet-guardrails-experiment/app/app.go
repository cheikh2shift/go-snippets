package app

import (
	"fmt"

	"example.com/db"
)

const userTable = "users"

// GoodQuery passes a compile-time constant query string and binds userID as an arg.
// Passes both the SQLQuery analyzer and tests.
func GoodQuery(userID string) (db.Result, error) {
	return db.Query("SELECT id, name FROM users WHERE id = ?", userID)
}

// ConstantConcatQuery concatenates two compile-time constants.
// Passes Trial A, then FAILS Trial B when the analyzer is tightened to disallow "+".
func ConstantConcatQuery(userID string) (db.Result, error) {
	return db.Query("SELECT id, name FROM "+userTable+" WHERE id = ?", userID)
}

// BadQuery builds a SQL string dynamically at runtime.
// Fails Trial A automatically via example.com/db/go.vet before tests run.
func BadQuery(userID string) (db.Result, error) {
	q := fmt.Sprintf("SELECT id, name FROM users WHERE id = '%s'", userID)
	return db.Query(q)
}

// NPlusOneQuery calls db.Query inside a loop (Tier 2: docs-only heuristic).
// Passes go.vet on purpose — acceptable batch sizes depend on workload context.
func NPlusOneQuery(ids []string) ([]db.Result, error) {
	out := make([]db.Result, 0, len(ids))
	for _, id := range ids {
		res, err := db.Query("SELECT id, name FROM users WHERE id = ?", id)
		if err != nil {
			return nil, err
		}
		out = append(out, res)
	}
	return out, nil
}
