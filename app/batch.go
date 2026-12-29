package main

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"
)

type batchPlan struct {
	kind    string
	plans   []plan
	created time.Time
}

// Bulk exits are restricted to current supported options. No other assets are
// silently touched. Existing conditional triggers must be cancelled first.
func (a *app) optionExits(ctx context.Context) ([]obj, error) {
	if _, e := a.cat.load(ctx, a.cli); e != nil {
		return nil, e
	}
	pv, e := a.cli.run(ctx, "portfolio", "positions")
	if e != nil {
		return nil, e
	}
	positions := array(object(pv)["net"])
	if positions == nil {
		return nil, errors.New("Invalid broker positions")
	}
	ov, e := a.cli.run(ctx, "orders", "list")
	if e != nil {
		return nil, e
	}
	orders := array(ov)
	if orders == nil {
		return nil, errors.New("Invalid broker order book")
	}
	gv, e := a.cli.run(ctx, "gtt", "list")
	if e != nil {
		return nil, fmt.Errorf("Cannot verify linked exit triggers: %w", e)
	}
	gtts := array(gv)
	if gtts == nil {
		return nil, errors.New("Invalid GTT response; bulk exit blocked")
	}
	// Pending entry orders on currently flat contracts also have to be cleared.
	for _, v := range orders {
		o := object(v)
		if terminal(o) {
			continue
		}
		if oneOf(str(o["exchange"]), "NFO", "BFO") {
			return nil, fmt.Errorf("Pending derivative order %s; review cleanup first", str(o["order_id"]))
		}
	}
	for _, v := range gtts {
		g := object(v)
		if str(g["status"]) != "active" {
			continue
		}
		c := object(g["condition"])
		if !qualifiedRE.MatchString(kOf(c)) {
			return nil, errors.New("Invalid active GTT condition; review triggers first")
		}
		if oneOf(str(c["exchange"]), "NFO", "BFO") {
			return nil, fmt.Errorf("Active derivative GTT %s; review cleanup first", gttID(g))
		}
	}
	out := []obj{}
	for _, v := range positions {
		p := object(v)
		if !integer(p["quantity"]) {
			return nil, errors.New("Invalid net quantity")
		}
		qty := num(p["quantity"])
		if qty == 0 {
			continue
		}
		if a.cat.lookup(kOf(p)) == nil || !oneOf(str(p["product"]), "MIS", "NRML") {
			return nil, fmt.Errorf("Open unsupported position %s; review separately before bulk exit", kOf(p))
		}
		for _, v := range orders {
			o := object(v)
			if pk(o) == pk(p) && !terminal(o) {
				return nil, fmt.Errorf("Pending order for %s; cancel and verify first", kOf(p))
			}
		}
		for _, v := range gtts {
			g := object(v)
			c := object(g["condition"])
			if str(g["status"]) == "active" && kOf(c) == kOf(p) {
				return nil, fmt.Errorf("Active GTT for %s; remove and verify first", kOf(p))
			}
		}
		out = append(out, obj{"action": "exit", "exchange": p["exchange"], "tradingsymbol": p["tradingsymbol"], "product": p["product"], "quantity": math.Abs(qty), "order_type": "MARKET"})
	}
	return out, nil
}
func (a *app) prepareBatch(ctx context.Context, o obj) (any, error) {
	a.tradeMu.Lock()
	defer a.tradeMu.Unlock()
	if a.hasUnknown() {
		return nil, errors.New("Review unresolved order outcome first")
	}
	if a.batches == nil {
		a.batches = map[string]batchPlan{}
	}
	for k, b := range a.batches {
		if time.Since(b.created) > 30*time.Second {
			delete(a.batches, k)
		}
	}
	if len(a.batches) >= 3 {
		return nil, errors.New("Too many active batch reviews")
	}
	kind := str(o["kind"])
	requests := []obj{}
	switch kind {
	case "exit_all":
		var e error
		requests, e = a.optionExits(ctx)
		if e != nil {
			return nil, e
		}
	case "clear_pending":
		var e error
		requests, e = a.pendingCleanup(ctx)
		if e != nil {
			return nil, e
		}
	case "basket":
		for _, v := range array(o["orders"]) {
			r := object(v)
			if r == nil {
				return nil, errors.New("Invalid basket leg")
			}
			r["action"] = "place"
			requests = append(requests, r)
		}
	default:
		return nil, errors.New("Unsupported batch action")
	}
	if len(requests) < 1 || len(requests) > 20 {
		return nil, errors.New("Batch must contain 1–20 supported legs")
	}
	b := batchPlan{kind: kind}
	review := []obj{}
	account := ""
	for _, r := range requests {
		v, e := a.prepareLocked(ctx, r)
		if e != nil {
			return nil, e
		}
		m := object(v)
		t := str(m["token"])
		p, ok := a.plans[t]
		delete(a.plans, t)
		if !ok {
			return nil, errors.New("Missing prepared leg")
		}
		if account != "" && p.account != account {
			return nil, errors.New("Account changed during preparation")
		}
		account = p.account
		b.plans = append(b.plans, p)
		review = append(review, obj{"request": p.request, "preview": m["preview"]})
	}
	b.created = time.Now()
	t := nonce()
	a.batches[t] = b
	return obj{"token": t, "kind": kind, "legs": review, "expires_seconds": 30}, nil
}
func (a *app) confirmBatch(ctx context.Context, o obj) (any, error) {
	a.tradeMu.Lock()
	defer a.tradeMu.Unlock()
	if o["confirmed"] != true {
		return nil, errors.New("Explicit batch confirmation required")
	}
	t := str(o["token"])
	b, ok := a.batches[t]
	delete(a.batches, t)
	if !ok || time.Since(b.created) > 30*time.Second {
		return nil, errors.New("Batch confirmation expired")
	}
	if a.hasUnknown() {
		return nil, errors.New("Review unresolved order outcome first")
	}
	if b.kind == "exit_all" {
		fresh, e := a.optionExits(ctx)
		if e != nil {
			return nil, e
		}
		if len(fresh) != len(b.plans) {
			return nil, errors.New("Position set changed; review again")
		}
		for _, p := range b.plans {
			match := false
			for _, r := range fresh {
				if pk(r) == pk(p.before) && num(r["quantity"]) == math.Abs(num(p.before["quantity"])) {
					match = true
				}
			}
			if !match {
				return nil, errors.New("Position quantities changed; review again")
			}
		}
	}
	results := []obj{}
	reason := ""
	attempted := 0
	for i, p := range b.plans {
		if ctx.Err() != nil {
			reason = "Client disconnected; unattempted legs were not sent"
			break
		}
		if a.hasUnknown() {
			reason = "Unresolved order outcome"
			break
		}
		p.created = time.Now()
		single := nonce()
		a.plans[single] = p
		attempted = i + 1
		v, e := a.confirmLocked(ctx, obj{"token": single, "confirmed": true})
		if e != nil {
			reason = e.Error()
			results = append(results, obj{"index": i, "error": reason})
			break
		}
		r := object(v)
		r["index"] = i
		results = append(results, r)
		status := str(r["status"])
		validStatus := oneOf(status, "OPEN", "TRIGGER PENDING", "COMPLETE")
		if b.kind == "clear_pending" {
			if p.action == "cancel" {
				validStatus = status == "CANCELLED"
			} else {
				validStatus = oneOf(status, "deleted", "cancelled")
			}
		}
		if r["verified"] != true || r["locked"] == true || !validStatus {
			reason = "Stopped at unverified, rejected or cancelled leg"
			break
		}
		if b.kind == "exit_all" {
			if status != "COMPLETE" {
				reason = "Exit not yet completely filled; remaining legs not sent. Review actual broker positions."
				break
			}
			pv, e := a.cli.run(ctx, "portfolio", "positions")
			if e != nil || array(object(pv)["net"]) == nil {
				reason = "Unable to verify remaining net position"
				break
			}
			pos := findPosition(pv, pk(p.before))
			if pos != nil && num(pos["quantity"]) != 0 {
				reason = "Residual position remains; review before continuing"
				break
			}
		}
	}
	if reason == "" && b.kind == "exit_all" {
		remaining, e := a.optionExits(ctx)
		if e != nil || len(remaining) > 0 {
			reason = "Broker snapshot changed or positions remain; review actual account"
		}
	}
	if reason == "" && b.kind == "clear_pending" {
		remaining, e := a.pendingCleanup(ctx)
		if e != nil || len(remaining) > 0 {
			reason = "Pending orders or triggers remain; review before closing positions"
		}
	}
	return obj{"kind": b.kind, "results": results, "attempted": attempted, "total": len(b.plans), "stopped_reason": reason, "complete": reason == "" && attempted == len(b.plans)}, nil
}

// Separate, explicitly reviewed cleanup phase. Closing quantities are recalculated
// only after cancellations, so fills that race a cancellation cannot reverse a position.
func (a *app) pendingCleanup(ctx context.Context) ([]obj, error) {
	if _, e := a.cat.load(ctx, a.cli); e != nil {
		return nil, e
	}
	ov, e := a.cli.run(ctx, "orders", "list")
	if e != nil {
		return nil, e
	}
	orders := array(ov)
	if orders == nil {
		return nil, errors.New("Invalid order book")
	}
	gv, e := a.cli.run(ctx, "gtt", "list")
	if e != nil {
		return nil, e
	}
	gs := array(gv)
	if gs == nil {
		return nil, errors.New("Invalid trigger list")
	}
	out := []obj{}
	for _, v := range orders {
		o := object(v)
		if terminal(o) || !oneOf(str(o["exchange"]), "NFO", "BFO") {
			continue
		}
		if a.cat.lookup(kOf(o)) == nil || !activeOrder(o) || !idRE.MatchString(str(o["order_id"])) {
			return nil, fmt.Errorf("Unsupported pending derivative order %s; use Kite to review", str(o["order_id"]))
		}
		out = append(out, obj{"action": "cancel", "order_id": o["order_id"]})
	}
	for _, v := range gs {
		g := object(v)
		if str(g["status"]) != "active" {
			continue
		}
		c := object(g["condition"])
		if !qualifiedRE.MatchString(kOf(c)) {
			return nil, errors.New("Invalid active GTT; review in Kite")
		}
		if !oneOf(str(c["exchange"]), "NFO", "BFO") {
			continue
		}
		id := gttID(g)
		if a.cat.lookup(kOf(c)) == nil || id == "" {
			return nil, errors.New("Unsupported active derivative GTT; review in Kite")
		}
		out = append(out, obj{"action": "gtt_delete", "trigger_id": id})
	}
	return out, nil
}
