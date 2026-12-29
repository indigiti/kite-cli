package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"time"
)

type plan struct {
	action  string
	account string
	args    []string
	request obj
	before  obj
	created time.Time
}

func orderArgs(o, contract obj) ([]string, error) {
	e, s, side, product, kind := str(o["exchange"]), str(o["tradingsymbol"]), str(o["transaction_type"]), str(o["product"]), str(o["order_type"])
	if !oneOf(e, "NFO", "BFO") || !symRE.MatchString(s) || !oneOf(side, "BUY", "SELL") || !oneOf(product, "MIS", "NRML") || !oneOf(kind, "LIMIT", "MARKET", "SL") {
		return nil, errors.New("Unsupported option order parameters")
	}
	if contract == nil || kOf(contract) != e+":"+s || !oneOf(str(contract["instrument_type"]), "CE", "PE") || str(contract["expiry"]) < time.Now().In(ist).Format("2006-01-02") {
		return nil, errors.New("Selected contract missing or expired")
	}
	qty, lot, tick := num(o["quantity"]), num(contract["lot_size"]), num(contract["tick_size"])
	if !integer(o["quantity"]) || qty <= 0 || !integer(contract["lot_size"]) || lot <= 0 || math.Mod(qty, lot) != 0 {
		return nil, errors.New("Quantity must be a positive multiple of the broker lot size")
	}
	args := []string{"orders", "place", "--exchange", e, "--tradingsymbol", s, "--transaction-type", side, "--order-type", kind, "--quantity", fmtNum(qty), "--product", product, "--variety", "regular", "--validity", "DAY"}
	if kind == "MARKET" {
		args = append(args, "--market-protection", "-1")
	} else {
		if !validPrice(o["price"], tick) {
			return nil, errors.New("Invalid limit price or tick-size increment")
		}
		args = append(args, "--price", fmtNum(o["price"]))
	}
	if kind == "SL" {
		if !validPrice(o["trigger_price"], tick) {
			return nil, errors.New("Invalid stop-loss trigger price")
		}
		p, t := num(o["price"]), num(o["trigger_price"])
		if (side == "BUY" && p < t) || (side == "SELL" && p > t) {
			return nil, errors.New("Stop-loss limit is on the wrong side of trigger")
		}
		args = append(args, "--trigger-price", fmtNum(t))
	}
	return args, nil
}
func validPrice(v any, tick float64) bool {
	p := num(v)
	return finite(v) && p > 0 && p < 1e9 && !math.IsNaN(tick) && tick > 0 && math.Abs(p/tick-math.Round(p/tick)) < 1e-6
}
func activeOrder(o obj) bool {
	return oneOf(str(o["status"]), "OPEN", "TRIGGER PENDING") && str(o["variety"]) == "regular" && str(o["parent_order_id"]) == ""
}
func terminal(o obj) bool { return oneOf(str(o["status"]), "COMPLETE", "CANCELLED", "REJECTED") }
func pendingQty(o obj) float64 {
	if terminal(o) {
		return 0
	}
	if finite(o["pending_quantity"]) {
		return math.Max(0, num(o["pending_quantity"]))
	}
	if finite(o["quantity"]) && finite(o["filled_quantity"]) {
		q := num(o["quantity"]) - num(o["filled_quantity"])
		if finite(o["cancelled_quantity"]) {
			q -= num(o["cancelled_quantity"])
		}
		return math.Max(0, q)
	}
	return math.NaN()
}
func findOrder(v any, id string) obj {
	for _, x := range array(v) {
		o := object(x)
		if str(o["order_id"]) == id {
			return o
		}
	}
	return nil
}
func findPosition(v any, key string) obj {
	for _, x := range array(object(v)["net"]) {
		o := object(x)
		if pk(o) == key {
			return o
		}
	}
	return nil
}
func sameOrder(a, b obj) bool {
	if a == nil || b == nil {
		return false
	}
	for _, k := range []string{"order_id", "exchange", "tradingsymbol", "product", "transaction_type", "status", "variety", "order_type", "quantity", "filled_quantity", "pending_quantity", "price", "trigger_price"} {
		if fmt.Sprint(a[k]) != fmt.Sprint(b[k]) {
			return false
		}
	}
	return true
}
func (a *app) audit(event string, v any) error {
	f, e := os.OpenFile(filepath.Join(a.root, "execution-audit.jsonl"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	defer f.Close()
	if e = json.NewEncoder(f).Encode(obj{"time": time.Now().Format(time.RFC3339Nano), "event": event, "data": v}); e != nil {
		return e
	}
	return f.Sync()
}
func (a *app) hasUnknown() bool {
	_, e := os.Stat(filepath.Join(a.root, "unknown-order.lock"))
	return a.unknown || !os.IsNotExist(e)
}
func (a *app) markUnknown(p plan) error {
	f, e := os.OpenFile(filepath.Join(a.root, "unknown-order.lock"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	a.unknown = true
	defer f.Close()
	if e = json.NewEncoder(f).Encode(obj{"time": time.Now(), "action": p.action, "account": p.account, "request": p.request}); e != nil {
		return e
	}
	return f.Sync()
}
func (a *app) clearUnknown() error {
	e := os.Remove(filepath.Join(a.root, "unknown-order.lock"))
	if e == nil || os.IsNotExist(e) {
		a.unknown = false
		return nil
	}
	return e
}
func (a *app) positionSafe(ctx context.Context, key string, quantity float64) (obj, error) {
	p, e := a.cli.run(ctx, "portfolio", "positions")
	if e != nil {
		return nil, e
	}
	if array(object(p)["net"]) == nil {
		return nil, errors.New("Invalid positions response")
	}
	pos := findPosition(p, key)
	if pos == nil || !integer(pos["quantity"]) || num(pos["quantity"]) == 0 || quantity > math.Abs(num(pos["quantity"])) {
		return nil, errors.New("Position changed; reload before closing")
	}
	o, e := a.cli.run(ctx, "orders", "list")
	if e != nil {
		return nil, e
	}
	if array(o) == nil {
		return nil, errors.New("Invalid order book")
	}
	for _, x := range array(o) {
		ord := object(x)
		if pk(ord) == key && !terminal(ord) {
			return nil, errors.New("Pending orders exist for this contract/product. Cancel them and verify cancellation before closing the position.")
		}
	}
	if str(pos["product"]) == "NRML" {
		if e := a.activeGTT(ctx, kOf(pos)); e != nil {
			return nil, e
		}
	}
	return pos, nil
}
func (a *app) prepare(ctx context.Context, o obj) (any, error) {
	a.tradeMu.Lock()
	defer a.tradeMu.Unlock()
	return a.prepareLocked(ctx, o)
}
func (a *app) prepareLocked(ctx context.Context, o obj) (any, error) {
	if a.hasUnknown() {
		return nil, errors.New("An earlier order outcome requires review before more trading")
	}
	for k, p := range a.plans {
		if time.Since(p.created) > 30*time.Second {
			delete(a.plans, k)
		}
	}
	if len(a.plans) >= 10 {
		return nil, errors.New("Too many pending confirmations")
	}
	profile, e := a.cli.run(ctx, "user", "profile")
	if e != nil {
		return nil, e
	}
	account := str(object(profile)["user_id"])
	if account == "" {
		return nil, errors.New("Broker account identity unavailable")
	}
	action := str(o["action"])
	p := plan{action: action, account: account, request: o, created: time.Now()}
	var err error
	switch action {
	case "gtt_place":
		p.args, p.request, p.before, err = a.prepareGTT(ctx, o)
		if err != nil {
			return nil, err
		}
	case "gtt_delete":
		p.args, p.request, p.before, err = a.prepareDeleteGTT(ctx, o)
		if err != nil {
			return nil, err
		}
	case "place":
		if _, err = a.cat.load(ctx, a.cli); err != nil {
			return nil, err
		}
		p.args, err = orderArgs(o, a.cat.lookup(kOf(o)))
		if err != nil {
			return nil, err
		}
		if str(o["product"]) == "NRML" {
			if err = a.activeGTT(ctx, kOf(o)); err != nil {
				return nil, err
			}
		}
		p.args = append(p.args, "--tag", "KP"+nonce()[:16])
	case "modify", "cancel":
		id := str(o["order_id"])
		if !idRE.MatchString(id) {
			return nil, errors.New("Invalid order ID")
		}
		book, e := a.cli.run(ctx, "orders", "list")
		if e != nil {
			return nil, e
		}
		ord := findOrder(book, id)
		if !activeOrder(ord) {
			return nil, errors.New("Only regular OPEN or TRIGGER PENDING orders can be changed")
		}
		p.before = ord
		p.args = []string{"orders", action, "--variety", "regular", "--order-id", id}
		p.request = obj{"action": action, "order": ord}
		if action == "modify" {
			if str(ord["product"]) == "NRML" {
				if e := a.activeGTT(ctx, kOf(ord)); e != nil {
					return nil, e
				}
			}
			if !oneOf(str(ord["order_type"]), "LIMIT", "SL") {
				return nil, errors.New("Only limit and stop-limit price/quantity modification is supported")
			}
			if _, e = a.cat.load(ctx, a.cli); e != nil {
				return nil, e
			}
			i := a.cat.lookup(kOf(ord))
			if i == nil {
				return nil, errors.New("Order is not an active option contract")
			}
			qty, lot, filled := num(o["quantity"]), num(i["lot_size"]), num(ord["filled_quantity"])
			if !integer(o["quantity"]) || !finite(ord["filled_quantity"]) || !integer(i["lot_size"]) || lot <= 0 || qty <= filled || math.Mod(qty, lot) != 0 {
				return nil, errors.New("New total quantity must be a valid lot multiple and exceed filled quantity")
			}
			if !validPrice(o["price"], num(i["tick_size"])) {
				return nil, errors.New("Invalid limit price or tick-size increment")
			}
			p.args = append(p.args, "--quantity", fmtNum(qty), "--price", fmtNum(o["price"]))
			p.request["new_quantity"] = qty
			p.request["new_price"] = num(o["price"])
			if str(ord["order_type"]) == "SL" {
				if !validPrice(o["trigger_price"], num(i["tick_size"])) {
					return nil, errors.New("Invalid trigger price")
				}
				price, trig := num(o["price"]), num(o["trigger_price"])
				if str(ord["transaction_type"]) == "BUY" && price < trig || str(ord["transaction_type"]) == "SELL" && price > trig {
					return nil, errors.New("Invalid stop-limit relationship")
				}
				p.args = append(p.args, "--trigger-price", fmtNum(trig))
				p.request["new_trigger"] = trig
			}
		}
	case "exit":
		qty := num(o["quantity"])
		if !integer(o["quantity"]) || qty <= 0 {
			return nil, errors.New("Invalid exit quantity")
		}
		pos, e := a.positionSafe(ctx, pk(o), qty)
		if e != nil {
			return nil, e
		}
		p.before = pos
		side := "SELL"
		if num(pos["quantity"]) < 0 {
			side = "BUY"
		}
		req := obj{"exchange": pos["exchange"], "tradingsymbol": pos["tradingsymbol"], "product": pos["product"], "transaction_type": side, "order_type": str(o["order_type"]), "quantity": qty, "price": o["price"]}
		if !oneOf(str(req["order_type"]), "LIMIT", "MARKET") {
			return nil, errors.New("Exit must be MARKET or LIMIT")
		}
		if _, e = a.cat.load(ctx, a.cli); e != nil {
			return nil, e
		}
		p.args, e = orderArgs(req, a.cat.lookup(kOf(pos)))
		if e != nil {
			return nil, e
		}
		p.args = append(p.args, "--tag", "KP"+nonce()[:16])
		p.request = req
		p.request["action"] = "exit"
		p.request["position_before"] = pos["quantity"]
	default:
		return nil, errors.New("Unknown execution action")
	}
	preview, e := a.cli.run(ctx, append(append([]string{}, p.args...), "--dry-run")...)
	if e != nil {
		return nil, e
	}
	if object(preview)["dry_run"] != true {
		return nil, errors.New("CLI did not return a verified dry-run request")
	}
	token := nonce()
	p.created = time.Now()
	a.plans[token] = p
	return obj{"token": token, "preview": preview, "request": p.request, "expires_seconds": 30}, nil
}
func (a *app) confirm(ctx context.Context, o obj) (any, error) {
	a.tradeMu.Lock()
	defer a.tradeMu.Unlock()
	return a.confirmLocked(ctx, o)
}
func (a *app) confirmLocked(ctx context.Context, o obj) (any, error) {
	if o["confirmed"] != true {
		return nil, errors.New("Explicit confirmation required")
	}
	token := str(o["token"])
	p, ok := a.plans[token]
	delete(a.plans, token)
	if !ok || time.Since(p.created) > 30*time.Second {
		return nil, errors.New("Confirmation expired; prepare a new order")
	}
	if a.hasUnknown() {
		return nil, errors.New("Review unresolved order outcome before trading")
	}
	profile, e := a.cli.run(ctx, "user", "profile")
	if e != nil {
		return nil, e
	}
	if str(object(profile)["user_id"]) != p.account {
		return nil, errors.New("Broker account changed after preview")
	}
	if p.action == "gtt_place" || p.action == "gtt_delete" {
		if e := a.recheckGTT(ctx, p); e != nil {
			return nil, e
		}
	}
	if p.action == "place" && str(p.request["product"]) == "NRML" {
		if e := a.activeGTT(ctx, kOf(p.request)); e != nil {
			return nil, e
		}
	}
	if p.action == "modify" || p.action == "cancel" {
		book, e := a.cli.run(ctx, "orders", "list")
		if e != nil {
			return nil, e
		}
		ord := findOrder(book, str(p.before["order_id"]))
		if p.action == "modify" && str(ord["product"]) == "NRML" {
			if e := a.activeGTT(ctx, kOf(ord)); e != nil {
				return nil, e
			}
		}
		if !sameOrder(ord, p.before) || !activeOrder(ord) {
			return nil, errors.New("Order changed after preview; refresh and review again")
		}
	}
	if p.action == "exit" {
		pos, e := a.positionSafe(ctx, pk(p.before), num(p.request["quantity"]))
		if e != nil {
			return nil, e
		}
		if num(pos["quantity"]) != num(p.before["quantity"]) {
			return nil, errors.New("Position quantity changed; prepare again")
		}
	}
	if e := a.audit("confirmed-intent", p.request); e != nil {
		return nil, fmt.Errorf("Audit log unavailable; no order sent: %w", e)
	}
	if e := a.markUnknown(p); e != nil {
		return nil, fmt.Errorf("Could not record pending submission; no order sent: %w", e)
	}
	// Once explicitly confirmed, do not retry a write, even when the client disconnects.
	v, e := a.cli.run(context.Background(), append(append([]string{}, p.args...), "--confirm")...)
	if e != nil {
		a.audit("submission-unresolved", e.Error())
		return nil, fmt.Errorf("Submission failed or uncertain. Trading locked; review broker orders before retrying: %w", e)
	}
	if p.action == "gtt_place" || p.action == "gtt_delete" {
		return a.finishGTT(p, v)
	}
	id := str(object(v)["order_id"])
	if !idRE.MatchString(id) {
		a.audit("unrecognised-response", v)
		return nil, errors.New("Unknown order outcome: no verified order ID. Review broker order book.")
	}
	if e = a.audit("broker-acknowledged", obj{"order_id": id, "response": v}); e != nil {
		return nil, fmt.Errorf("Broker returned order ID %s; audit failed. Review before further orders.", id)
	}
	history, herr := a.cli.run(context.Background(), "orders", "get", id)
	if herr != nil {
		a.audit("reconciliation-failed", obj{"order_id": id, "error": herr.Error()})
		return obj{"order_id": id, "submitted": true, "verified": false, "status": "Acknowledged, status not verified. Review before further trading.", "locked": true}, nil
	}
	h := array(history)
	if len(h) == 0 || str(object(h[len(h)-1])["order_id"]) != id {
		a.audit("reconciliation-invalid", history)
		return obj{"order_id": id, "submitted": true, "verified": false, "status": "Unverified broker history. Review before further trading.", "locked": true}, nil
	}
	last := object(h[len(h)-1])
	if e = a.audit("reconciled", last); e != nil {
		return nil, fmt.Errorf("Order %s acknowledged; audit failed. Review broker order book.", id)
	}
	if e = a.clearUnknown(); e != nil {
		return nil, fmt.Errorf("Order %s acknowledged; could not release review lock.", id)
	}
	return obj{"order_id": id, "submitted": true, "verified": true, "status": last["status"], "filled_quantity": last["filled_quantity"], "pending_quantity": last["pending_quantity"], "reason": last["status_message"], "locked": false}, nil
}
func (a *app) acknowledge(ctx context.Context, o obj) (any, error) {
	a.tradeMu.Lock()
	defer a.tradeMu.Unlock()
	if o["reviewed"] != true {
		return nil, errors.New("Confirm that you reviewed the current Zerodha order book and positions")
	}
	if !a.hasUnknown() {
		return true, nil
	}
	book, e := a.cli.run(ctx, "orders", "list")
	if e != nil {
		return nil, e
	}
	pos, e := a.cli.run(ctx, "portfolio", "positions")
	if e != nil {
		return nil, e
	}
	if array(book) == nil || array(object(pos)["net"]) == nil {
		return nil, errors.New("Broker state could not be verified")
	}
	if raw, err := os.ReadFile(filepath.Join(a.root, "unknown-order.lock")); err == nil {
		if x, err := decode(raw); err == nil {
			l := object(x)
			if account := str(l["account"]); account != "" {
				p, err := a.cli.run(ctx, "user", "profile")
				if err != nil || str(object(p)["user_id"]) != account {
					return nil, errors.New("Authenticate the original account before unlocking")
				}
			}
			if oneOf(str(l["action"]), "gtt_place", "gtt_delete") {
				g, err := a.cli.run(ctx, "gtt", "list")
				if err != nil || array(g) == nil {
					return nil, errors.New("GTT state could not be verified")
				}
			}
		}
	}
	if e = a.audit("manual-review-acknowledged", obj{"orders_count": len(array(book)), "positions_count": len(array(object(pos)["net"]))}); e != nil {
		return nil, e
	}
	return true, a.clearUnknown()
}

// Avoid command injection by never accepting arbitrary flags, commands, or shell text.
