package main

import (
	"context"
	"testing"
)

func TestProChargesBasket(t *testing.T) {
	a := fixture(t)
	ctx := context.Background()
	for _, mode := range []string{"charges", "basket"} {
		v, e := a.calculate(ctx, obj{"mode": mode, "orders": []any{request()}})
		if e != nil || v == nil {
			t.Fatal(v, e)
		}
	}
	bad := request()
	bad["quantity"] = 74.
	if _, e := a.calculate(ctx, obj{"mode": "charges", "orders": []any{bad}}); e == nil {
		t.Fatal("invalid quantity accepted")
	}
	if writes(t, a) != 0 {
		t.Fatal("read-only calculation wrote orders")
	}
}
func TestProArchive(t *testing.T) {
	a := fixture(t)
	ctx := context.Background()
	for i := 0; i < 2; i++ {
		v, e := a.history(ctx, true)
		if e != nil || len(v.([]obj)) != 1 {
			t.Fatal(v, e)
		}
		if len(array(v.([]obj)[0]["trades"])) != 1 {
			t.Fatal(v)
		}
	}
	if writes(t, a) != 0 {
		t.Fatal("archive wrote orders")
	}
}
