package main

import (
	"context"
	"testing"
)

func TestLinkedGTTLifecycle(t *testing.T) {
	a := fixture(t)
	t.Setenv("KP_TEST_NRML", "1")
	ctx := context.Background()
	r := obj{"action": "gtt_place", "exchange": "NFO", "tradingsymbol": "TEST25300CE", "product": "NRML", "quantity": 75., "stop_trigger": 90., "stop_price": 89.95, "target_trigger": 110., "target_price": 110.}
	tok := prep(t, a, r)
	if writes(t, a) != 0 {
		t.Fatal("GTT preview wrote")
	}
	v := confirmed(t, a, tok)
	if v["verified"] != true || str(v["trigger_id"]) != "123" || writes(t, a) != 1 {
		t.Fatal(v)
	}
	if _, e := a.prepare(ctx, r); e == nil {
		t.Fatal("duplicate active GTT accepted")
	}
	v = confirmed(t, a, prep(t, a, obj{"action": "gtt_delete", "trigger_id": "123"}))
	if v["verified"] != true || str(v["status"]) != "deleted" || writes(t, a) != 2 {
		t.Fatal(v)
	}
}
func TestLinkedGTTRejectsInvalidPrices(t *testing.T) {
	a := fixture(t)
	t.Setenv("KP_TEST_NRML", "1")
	r := obj{"action": "gtt_place", "exchange": "NFO", "tradingsymbol": "TEST25300CE", "product": "NRML", "quantity": 75., "stop_trigger": 101., "stop_price": 100., "target_trigger": 110., "target_price": 110.}
	if _, e := a.prepare(context.Background(), r); e == nil {
		t.Fatal("stop above LTP accepted for long")
	}
	if writes(t, a) != 0 {
		t.Fatal("invalid GTT wrote")
	}
}
