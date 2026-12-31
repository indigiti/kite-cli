package main

import (
	"bufio"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func fixture(t *testing.T) *app {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("Fixture uses Python shebang on Unix")
	}
	root := t.TempDir()
	t.Setenv("KP_TEST_ROOT", root)
	b, e := os.ReadFile("tests/mock-kite.py")
	if e != nil {
		t.Fatal(e)
	}
	p := filepath.Join(root, "kite")
	if e = os.WriteFile(p, b, 0700); e != nil {
		t.Fatal(e)
	}
	return &app{root: root, cli: cli{path: p}, plans: map[string]plan{}, token: "testtoken", host: "127.0.0.1", stop: make(chan struct{})}
}
func request() obj {
	return obj{"action": "place", "exchange": "NFO", "tradingsymbol": "TEST25300CE", "transaction_type": "BUY", "product": "MIS", "order_type": "LIMIT", "quantity": 75., "price": 100.05}
}
func prep(t *testing.T, a *app, o obj) string {
	t.Helper()
	v, e := a.prepare(context.Background(), o)
	if e != nil {
		t.Fatal(e)
	}
	return str(object(v)["token"])
}
func confirmed(t *testing.T, a *app, token string) obj {
	t.Helper()
	v, e := a.confirm(context.Background(), obj{"token": token, "confirmed": true})
	if e != nil {
		t.Fatal(e)
	}
	return object(v)
}
func writes(t *testing.T, a *app) int {
	t.Helper()
	b, e := os.ReadFile(filepath.Join(a.root, "mock-writes.jsonl"))
	if os.IsNotExist(e) {
		return 0
	}
	if e != nil {
		t.Fatal(e)
	}
	return strings.Count(string(b), "\n")
}
func TestCatalogueChain(t *testing.T) {
	a := fixture(t)
	list, e := a.cat.load(context.Background(), a.cli)
	if e != nil || len(list) != 1 {
		t.Fatalf("catalogue %v %v", list, e)
	}
	v, e := a.chain(context.Background(), obj{"exchange": "NFO", "underlying": "NIFTY", "expiry": list[0]["expiries"].([]string)[0], "strikes": 2})
	if e != nil {
		t.Fatal(e)
	}
	if len(object(v)["rows"].([]obj)) != 5 || num(object(v)["spot_token"]) != 999 {
		t.Fatal(v)
	}
}
func TestConfirmAndReplay(t *testing.T) {
	a := fixture(t)
	token := prep(t, a, request())
	if writes(t, a) != 0 {
		t.Fatal("dry-run wrote")
	}
	if _, e := a.confirm(context.Background(), obj{"token": token}); e == nil {
		t.Fatal("accepted missing confirmation")
	}
	v := confirmed(t, a, token)
	if v["verified"] != true || str(v["order_id"]) != "TEST2" || writes(t, a) != 1 {
		t.Fatal(v)
	}
	if _, e := a.confirm(context.Background(), obj{"token": token, "confirmed": true}); e == nil || writes(t, a) != 1 {
		t.Fatal("replay allowed")
	}
}
func TestInvalidOrder(t *testing.T) {
	a := fixture(t)
	for _, v := range []float64{1, 0, 74, 76} {
		o := request()
		o["quantity"] = v
		if _, e := a.prepare(context.Background(), o); e == nil {
			t.Fatal("invalid quantity", v)
		}
	}
	o := request()
	o["price"] = 100.03
	if _, e := a.prepare(context.Background(), o); e == nil {
		t.Fatal("invalid tick")
	}
	if writes(t, a) != 0 {
		t.Fatal("unexpected write")
	}
}
func TestModifyCancelExit(t *testing.T) {
	a := fixture(t)
	v := confirmed(t, a, prep(t, a, obj{"action": "modify", "order_id": "TEST1", "quantity": 150., "price": 111.05}))
	if v["verified"] != true {
		t.Fatal(v)
	}
	exit := obj{"action": "exit", "exchange": "NFO", "tradingsymbol": "TEST25300CE", "product": "MIS", "quantity": 75., "order_type": "LIMIT", "price": 100.}
	if _, e := a.prepare(context.Background(), exit); e == nil {
		t.Fatal("exit with pending orders allowed")
	}
	v = confirmed(t, a, prep(t, a, obj{"action": "cancel", "order_id": "TEST1"}))
	if v["status"] != "CANCELLED" {
		t.Fatal(v)
	}
	v = confirmed(t, a, prep(t, a, exit))
	if v["verified"] != true || writes(t, a) != 3 {
		t.Fatal(v)
	}
	b, _ := os.ReadFile(filepath.Join(a.root, "mock-writes.jsonl"))
	if !strings.Contains(string(b), `"--transaction-type", "SELL"`) {
		t.Fatal("exit not sell")
	}
}
func TestExpiredAndPersistentLock(t *testing.T) {
	a := fixture(t)
	token := prep(t, a, request())
	p := a.plans[token]
	p.created = time.Now().Add(-31 * time.Second)
	a.plans[token] = p
	if _, e := a.confirm(context.Background(), obj{"token": token, "confirmed": true}); e == nil {
		t.Fatal("expired accepted")
	}
	if e := a.markUnknown(p); e != nil {
		t.Fatal(e)
	}
	a.unknown = false
	if _, e := a.prepare(context.Background(), request()); e == nil {
		t.Fatal("persistent lock ignored")
	}
	if _, e := a.acknowledge(context.Background(), obj{"reviewed": true}); e != nil {
		t.Fatal(e)
	}
	if a.hasUnknown() {
		t.Fatal("lock not cleared")
	}
}
func TestStreamAndAuth(t *testing.T) {
	a := fixture(t)
	h := a.router()
	r := httptest.NewRequest("POST", "http://127.0.0.1/testtoken/api", strings.NewReader(`{"name":"trade_status"}`))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 403 {
		t.Fatal(w.Code)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { r.Host = a.host; h.ServeHTTP(w, r) }))
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, "POST", srv.URL+"/testtoken/stream", strings.NewReader(`{"keys":["NFO:TEST25300CE"]}`))
	req.Header.Set("X-KitePlus", "testtoken")
	res, e := http.DefaultClient.Do(req)
	if e != nil {
		t.Fatal(e)
	}
	defer res.Body.Close()
	sc := bufio.NewScanner(res.Body)
	if !sc.Scan() {
		t.Fatal("no tick", sc.Err())
	}
	var q obj
	if e = json.Unmarshal(sc.Bytes(), &q); e != nil || num(q["instrument_token"]) != 104 || !finite(q["last_price"]) {
		t.Fatal(q, e)
	}
	cancel()
}
