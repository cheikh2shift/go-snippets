package db_test

import (
	"testing"

	"example.com/db"
)

func TestQuery(t *testing.T) {
	res, err := db.Query("SELECT id FROM users WHERE id = ?", "u_123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(res.Args) != 1 {
		t.Fatalf("got %d args, want 1", len(res.Args))
	}
}
