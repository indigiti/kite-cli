package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"time"
)

// Read-only broker calculators; only validated option orders are accepted.
func (a *app) calculate(ctx context.Context, req obj) (any, error) {
	mode := str(req["mode"])
	if !oneOf(mode, "charges", "basket") {
		return nil, errors.New("Unsupported calculation")
	}
	orders := array(req["orders"])
	if len(orders) < 1 || len(orders) > 20 {
		return nil, errors.New("Select 1–20 orders")
	}
	if _, e := a.cat.load(ctx, a.cli); e != nil {
		return nil, e
	}
	clean := []obj{}
	for _, v := range orders {
		o := object(v)
		if _, e := orderArgs(o, a.cat.lookup(kOf(o))); e != nil {
			return nil, e
		}
		p := obj{"variety": "regular"}
		for _, k := range []string{"exchange", "tradingsymbol", "transaction_type", "product", "order_type", "quantity"} {
			p[k] = o[k]
		}
		p["price"] = 0
		p["trigger_price"] = 0
		if str(o["order_type"]) != "MARKET" {
			p["price"] = o["price"]
		}
		if str(o["order_type"]) == "SL" {
			p["trigger_price"] = o["trigger_price"]
		}
		clean = append(clean, p)
	}
	b, e := json.Marshal(clean)
	if e != nil {
		return nil, e
	}
	args := []string{"margins", mode, "--input-json", string(b)}
	if mode == "basket" {
		args = append(args, "--consider-positions")
	}
	return a.cli.run(ctx, args...)
}

// Archive only today's broker fills. Account-specific directory; never merge accounts.
func (a *app) history(ctx context.Context, capture bool) (any, error) {
	a.historyMu.Lock()
	defer a.historyMu.Unlock()
	profile, e := a.cli.run(ctx, "user", "profile")
	if e != nil {
		return nil, e
	}
	account := str(object(profile)["user_id"])
	if account == "" {
		return nil, errors.New("Account identity unavailable")
	}
	hash := sha256.Sum256([]byte(account))
	dir := filepath.Join(a.root, "trade-history", hex.EncodeToString(hash[:]))
	if e = os.MkdirAll(dir, 0700); e != nil {
		return nil, e
	}
	day := time.Now().In(ist).Format("2006-01-02")
	if capture {
		v, e := a.cli.run(ctx, "orders", "trades")
		if e != nil {
			return nil, e
		}
		if array(v) == nil {
			return nil, errors.New("Unexpected trade book response")
		}
		again, e := a.cli.run(ctx, "user", "profile")
		if e != nil || str(object(again)["user_id"]) != account {
			return nil, errors.New("Account changed during archive")
		}
		if time.Now().In(ist).Format("2006-01-02") != day {
			return nil, errors.New("Trading date changed during archive")
		}
		p := filepath.Join(dir, day+".json")
		b, e := json.Marshal(obj{"date": day, "captured_at": time.Now().Format(time.RFC3339), "trades": v})
		if e != nil {
			return nil, e
		}
		f, e := os.CreateTemp(dir, "capture-*.tmp")
		if e != nil {
			return nil, e
		}
		defer os.Remove(f.Name())
		_, e = f.Write(b)
		if e == nil {
			e = f.Sync()
		}
		ce := f.Close()
		if e != nil {
			return nil, e
		}
		if ce != nil {
			return nil, ce
		}
		if e = os.Rename(f.Name(), p); e != nil {
			return nil, e
		}
	}
	files, e := os.ReadDir(dir)
	if e != nil {
		return nil, e
	}
	days := []obj{}
	for _, f := range files {
		n := f.Name()
		if f.IsDir() || len(n) != 15 || !expiryRE.MatchString(n[:10]) || n[10:] != ".json" {
			continue
		}
		b, e := os.ReadFile(filepath.Join(dir, n))
		if e != nil {
			return nil, e
		}
		v, e := decode(b)
		if e != nil {
			return nil, e
		}
		if array(object(v)["trades"]) == nil {
			return nil, errors.New("Invalid archived trades")
		}
		days = append(days, object(v))
	}
	sort.Slice(days, func(i, j int) bool { return str(days[i]["date"]) > str(days[j]["date"]) })
	return days, nil
}
