package main

import (
	"context"
	"testing"
)

func TestBatchBasketReview(t *testing.T) {
	a := fixture(t)
	ctx := context.Background()
	v, e := a.prepareBatch(ctx, obj{"kind": "basket", "orders": []any{request()}})
	if e != nil {
		t.Fatal(e)
	}
	token := str(object(v)["token"])
	if writes(t, a) != 0 {
		t.Fatal("preview wrote")
	}
	if _, e = a.confirmBatch(ctx, obj{"token": token}); e == nil {
		t.Fatal("unconfirmed batch accepted")
	}
	r, e := a.confirmBatch(ctx, obj{"token": token, "confirmed": true})
	if e != nil || object(r)["complete"] != true || writes(t, a) != 1 {
		t.Fatal(r, e)
	}
	if _, e = a.confirmBatch(ctx, obj{"token": token, "confirmed": true}); e == nil {
		t.Fatal("batch replay")
	}
}
func TestBulkExitBlocksConflicts(t *testing.T) {
	a := fixture(t)
	if _, e := a.prepareBatch(context.Background(), obj{"kind": "exit_all"}); e == nil {
		t.Fatal("pending order not blocked")
	}
	if writes(t, a) != 0 {
		t.Fatal("exit preview wrote")
	}
}
func TestBulkExitCompleteMock(t *testing.T) {
	a := fixture(t)
	t.Setenv("KP_TEST_FILL_MARKET", "1")
	ctx := context.Background()
	confirmed(t, a, prep(t, a, obj{"action": "cancel", "order_id": "TEST1"}))
	v, e := a.prepareBatch(ctx, obj{"kind": "exit_all"})
	if e != nil {
		t.Fatal(e)
	}
	r, e := a.confirmBatch(ctx, obj{"token": object(v)["token"], "confirmed": true})
	if e != nil || object(r)["complete"] != true || writes(t, a) != 2 {
		t.Fatal(r, e)
	}
}
func TestBatchCleanupThenExit(t *testing.T) {
	a := fixture(t)
	ctx := context.Background()
	v, e := a.prepareBatch(ctx, obj{"kind": "clear_pending"})
	if e != nil {
		t.Fatal(e)
	}
	r, e := a.confirmBatch(ctx, obj{"token": object(v)["token"], "confirmed": true})
	if e != nil || object(r)["complete"] != true || writes(t, a) != 1 {
		t.Fatal(r, e)
	}
	if _, e := a.prepareBatch(ctx, obj{"kind": "exit_all"}); e != nil {
		t.Fatal(e)
	}
}
