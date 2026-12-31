package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
)

func triggerID(v any) string {
	if s := str(v); idRE.MatchString(s) {
		return s
	}
	if integer(v) && num(v) > 0 {
		return fmtNum(v)
	}
	return ""
}
func gttID(g obj) string {
	if s := triggerID(g["id"]); s != "" {
		return s
	}
	return triggerID(g["trigger_id"])
}
func (a *app) activeGTT(ctx context.Context, k string) error {
	v, e := a.cli.run(ctx, "gtt", "list")
	if e != nil {
		return fmt.Errorf("Cannot verify active linked triggers: %w", e)
	}
	gs := array(v)
	if gs == nil {
		return errors.New("Invalid GTT list; position changes blocked")
	}
	for _, v := range gs {
		g := object(v)
		if str(g["status"]) != "active" {
			continue
		}
		c := object(g["condition"])
		if !qualifiedRE.MatchString(kOf(c)) {
			return errors.New("Invalid active GTT condition; review broker GTTs")
		}
		if kOf(c) == k {
			return errors.New("Active GTT for this contract; delete or reconcile it before changing the position")
		}
	}
	return nil
}
func (a *app) gttQuote(ctx context.Context, k string) (float64, error) {
	q, e := a.quote(ctx, k)
	if e != nil {
		return 0, e
	}
	p := num(object(q[k])["last_price"])
	if math.IsNaN(p) || math.IsInf(p, 0) || p <= 0 {
		return 0, errors.New("Current option price unavailable")
	}
	return p, nil
}
func (a *app) prepareGTT(ctx context.Context, o obj) ([]string, obj, obj, error) {
	if str(o["product"]) != "NRML" || !oneOf(str(o["exchange"]), "NFO", "BFO") {
		return nil, nil, nil, errors.New("Linked GTT exit requires eligible NRML options")
	}
	if !integer(o["quantity"]) || num(o["quantity"]) <= 0 {
		return nil, nil, nil, errors.New("Invalid GTT quantity")
	}
	qty := num(o["quantity"])
	pos, e := a.positionSafe(ctx, pk(o), qty)
	if e != nil {
		return nil, nil, nil, e
	}
	if math.Abs(num(pos["quantity"])) != qty {
		return nil, nil, nil, errors.New("Linked exit must match the full current net quantity")
	}
	if _, e = a.cat.load(ctx, a.cli); e != nil {
		return nil, nil, nil, e
	}
	i := a.cat.lookup(kOf(pos))
	if i == nil {
		return nil, nil, nil, errors.New("Expired or unsupported option")
	}
	tick, lot := num(i["tick_size"]), num(i["lot_size"])
	if !integer(i["lot_size"]) || lot <= 0 || math.Mod(qty, lot) != 0 {
		return nil, nil, nil, errors.New("Invalid lot quantity")
	}
	for _, k := range []string{"stop_trigger", "stop_price", "target_trigger", "target_price"} {
		if !validPrice(o[k], tick) {
			return nil, nil, nil, fmt.Errorf("Invalid tick price: %s", k)
		}
	}
	st, sp, tt, tp := num(o["stop_trigger"]), num(o["stop_price"]), num(o["target_trigger"]), num(o["target_price"])
	ltp, e := a.gttQuote(ctx, kOf(pos))
	if e != nil {
		return nil, nil, nil, e
	}
	side := "SELL"
	triggers := []float64{st, tt}
	prices := []float64{sp, tp}
	if num(pos["quantity"]) > 0 {
		if !(st < ltp && ltp < tt && sp <= st && tp <= tt) {
			return nil, nil, nil, errors.New("Long position: stop below LTP, target above LTP; sell limit prices cannot exceed their triggers")
		}
	} else {
		side = "BUY"
		if !(tt < ltp && ltp < st && sp >= st && tp >= tt) {
			return nil, nil, nil, errors.New("Short position: target below LTP, stop above LTP; buy limit prices cannot be below their triggers")
		}
		triggers = []float64{tt, st}
		prices = []float64{tp, sp}
	}
	cond := obj{"exchange": pos["exchange"], "tradingsymbol": pos["tradingsymbol"], "trigger_values": triggers, "last_price": ltp}
	legs := []obj{}
	for _, price := range prices {
		legs = append(legs, obj{"exchange": pos["exchange"], "tradingsymbol": pos["tradingsymbol"], "transaction_type": side, "quantity": qty, "order_type": "LIMIT", "product": "NRML", "price": price})
	}
	c, _ := json.Marshal(cond)
	l, _ := json.Marshal(legs)
	req := obj{"action": "gtt_place", "exchange": pos["exchange"], "tradingsymbol": pos["tradingsymbol"], "product": "NRML", "transaction_type": side, "order_type": "LIMIT", "quantity": qty, "stop_trigger": st, "stop_price": sp, "target_trigger": tt, "target_price": tp, "reference_ltp": ltp, "position_before": pos["quantity"]}
	return []string{"gtt", "place", "--type", "two-leg", "--condition-json", string(c), "--orders-json", string(l)}, req, pos, nil
}
func (a *app) prepareDeleteGTT(ctx context.Context, o obj) ([]string, obj, obj, error) {
	id := triggerID(o["trigger_id"])
	if id == "" {
		return nil, nil, nil, errors.New("Invalid trigger ID")
	}
	v, e := a.cli.run(ctx, "gtt", "get", id)
	if e != nil {
		return nil, nil, nil, e
	}
	g := object(v)
	c := object(g["condition"])
	if gttID(g) != id || str(g["status"]) != "active" || !qualifiedRE.MatchString(kOf(c)) {
		return nil, nil, nil, errors.New("GTT changed or unavailable; refresh list")
	}
	return []string{"gtt", "delete", "--trigger-id", id}, obj{"action": "gtt_delete", "trigger_id": id, "exchange": c["exchange"], "tradingsymbol": c["tradingsymbol"], "trigger": g}, g, nil
}
func sameGTT(a, b obj) bool {
	if a == nil || b == nil || gttID(a) != gttID(b) || str(a["status"]) != str(b["status"]) {
		return false
	}
	for _, k := range []string{"condition", "orders"} {
		x, _ := json.Marshal(a[k])
		y, _ := json.Marshal(b[k])
		if string(x) != string(y) {
			return false
		}
	}
	return true
}
func (a *app) recheckGTT(ctx context.Context, p plan) error {
	if p.action == "gtt_delete" {
		v, e := a.cli.run(ctx, "gtt", "get", str(p.request["trigger_id"]))
		if e != nil {
			return e
		}
		if !sameGTT(object(v), p.before) {
			return errors.New("Trigger changed after review")
		}
		return nil
	}
	pos, e := a.positionSafe(ctx, pk(p.before), num(p.request["quantity"]))
	if e != nil {
		return e
	}
	if num(pos["quantity"]) != num(p.before["quantity"]) {
		return errors.New("Position changed after GTT review")
	}
	ltp, e := a.gttQuote(ctx, kOf(pos))
	if e != nil {
		return e
	}
	lo, hi := math.Min(num(p.request["stop_trigger"]), num(p.request["target_trigger"])), math.Max(num(p.request["stop_trigger"]), num(p.request["target_trigger"]))
	if !(lo < ltp && ltp < hi) {
		return errors.New("Price crossed a reviewed trigger; prepare a new GTT")
	}
	return nil
}
func (a *app) finishGTT(p plan, v any) (any, error) {
	id := gttID(object(v))
	if id == "" {
		a.audit("gtt-unrecognised-response", v)
		return nil, errors.New("GTT outcome uncertain; no verified trigger ID")
	}
	if p.action == "gtt_delete" && id != str(p.request["trigger_id"]) {
		return nil, errors.New("Unexpected trigger ID; review GTTs")
	}
	if e := a.audit("gtt-acknowledged", obj{"trigger_id": id, "response": v}); e != nil {
		return nil, e
	}
	g, e := a.cli.run(context.Background(), "gtt", "get", id)
	if e != nil || gttID(object(g)) != id {
		return obj{"trigger_id": id, "verified": false, "locked": true, "status": "Acknowledged; GTT status not verified"}, nil
	}
	status := str(object(g)["status"])
	if p.action == "gtt_place" && status != "active" || p.action == "gtt_delete" && !oneOf(status, "deleted", "cancelled") {
		a.audit("gtt-reconcile-unexpected", g)
		return obj{"trigger_id": id, "verified": false, "locked": true, "status": status}, nil
	}
	if e = a.audit("gtt-reconciled", g); e != nil {
		return nil, e
	}
	if e = a.clearUnknown(); e != nil {
		return nil, e
	}
	return obj{"trigger_id": id, "verified": true, "locked": false, "status": status}, nil
}
