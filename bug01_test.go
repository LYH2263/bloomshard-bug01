package bloomshard_test

import (
	"context"
	"testing"
)

func TestBug01_InsertNoOp(t *testing.T) {
	f := newFilter(t)
	mustInsert(t, f, "s1", "alpha")
	ok, err := f.Contains(context.Background(), "s1", []byte("alpha"))
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("insert did not set membership")
	}
}
