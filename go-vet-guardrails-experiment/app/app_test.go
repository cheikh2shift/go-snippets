package app

import "testing"

func TestQueries(t *testing.T) {
	if _, err := GoodQuery("u_1"); err != nil {
		t.Fatalf("GoodQuery failed: %v", err)
	}
	if _, err := ConstantConcatQuery("u_1"); err != nil {
		t.Fatalf("ConstantConcatQuery failed: %v", err)
	}
	if _, err := NPlusOneQuery([]string{"u_1", "u_2"}); err != nil {
		t.Fatalf("NPlusOneQuery failed: %v", err)
	}
	// Note: BadQuery is intentionally not called or is only checked statically by
	// go.vet — in Trial A, go test fails BEFORE executing this test function.
}
