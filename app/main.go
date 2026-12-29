package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"crypto/subtle"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"math"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed ui/*
var assets embed.FS

type obj = map[string]any

var ist = time.FixedZone("IST", 19800)
var symRE = regexp.MustCompile(`^[A-Z0-9][A-Z0-9&_.\- ]{0,79}$`)
var idRE = regexp.MustCompile(`^[0-9A-Za-z]{1,64}$`)
var expiryRE = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
var qualifiedRE = regexp.MustCompile(`^(NSE|BSE|NFO|BFO|MCX|CDS|BCD):[A-Z0-9][A-Z0-9&_.\- ]{0,79}$`)

func str(v any) string { s, _ := v.(string); return s }
func num(v any) float64 {
	switch x := v.(type) {
	case float64:
		return x
	case int:
		return float64(x)
	case json.Number:
		f, e := x.Float64()
		if e == nil {
			return f
		}
	}
	return math.NaN()
}
func integer(v any) bool {
	n := num(v)
	return !math.IsNaN(n) && !math.IsInf(n, 0) && n == math.Trunc(n) && math.Abs(n) <= 1e9
}
func finite(v any) bool            { n := num(v); return !math.IsNaN(n) && !math.IsInf(n, 0) }
func object(v any) obj             { x, _ := v.(map[string]any); return x }
func array(v any) []any            { x, _ := v.([]any); return x }
func decode(b []byte) (any, error) { var v any; err := json.Unmarshal(b, &v); return v, err }
func nonce() string {
	b := make([]byte, 20)
	if _, e := rand.Read(b); e != nil {
		panic(e)
	}
	return hex.EncodeToString(b)
}
func fmtNum(v any) string { return strconv.FormatFloat(num(v), 'f', -1, 64) }
func oneOf(s string, choices ...string) bool {
	for _, x := range choices {
		if s == x {
			return true
		}
	}
	return false
}
func kOf(o obj) string       { return str(o["exchange"]) + ":" + str(o["tradingsymbol"]) }
func pk(o obj) string        { return kOf(o) + "|" + str(o["product"]) }
func withoutNull(a any) bool { return a != nil }

// Only a fixed allowlist of commands is exposed; no shell or arbitrary command endpoint.
type cli struct{ path string }

func (c cli) run(ctx context.Context, args ...string) (any, error) {
	if c.path == "" {
		return nil, errors.New("Official Kite CLI not found")
	}
	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, c.path, append([]string{"--json"}, args...)...)
	hide(cmd)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	if ctx.Err() != nil {
		return nil, fmt.Errorf("CLI request timed out: %w", ctx.Err())
	}
	if err != nil {
		msg := strings.TrimSpace(stderr.String())
		if v, e := decode(stdout.Bytes()); e == nil {
			if er := object(object(v)["error"]); er != nil {
				msg = str(er["message"])
				if str(er["outcome"]) == "unknown" {
					msg = "UNKNOWN OUTCOME: " + msg
				}
			}
		}
		if msg == "" {
			msg = err.Error()
		}
		return nil, fmt.Errorf("CLI: %s", msg)
	}
	v, e := decode(stdout.Bytes())
	if e != nil {
		return nil, fmt.Errorf("CLI returned invalid JSON: %w", e)
	}
	if er := object(object(v)["error"]); er != nil {
		return nil, fmt.Errorf("CLI: %s", str(er["message"]))
	}
	return v, nil
}
func cliPath() string {
	if p, e := exec.LookPath("kite.exe"); e == nil {
		return p
	}
	if p, e := exec.LookPath("kite"); e == nil {
		return p
	}
	home, _ := os.UserHomeDir()
	local := os.Getenv("LOCALAPPDATA")
	for _, p := range []string{filepath.Join(home, ".local", "bin", "kite.exe"), filepath.Join(home, "bin", "kite.exe"), filepath.Join(local, "Programs", "Kite", "kite.exe"), filepath.Join(local, "kite", "bin", "kite.exe"), filepath.Join(local, "Kite", "kite.exe"), filepath.Join(local, "Microsoft", "WinGet", "Links", "kite.exe"), filepath.Join(home, ".cargo", "bin", "kite.exe")} {
		if st, e := os.Stat(p); e == nil && !st.IsDir() {
			return p
		}
	}
	return ""
}

type catalogue struct {
	mu    sync.Mutex
	day   string
	list  []obj
	byKey map[string]obj
}

func rowsOf(v any) ([]any, error) {
	if a := array(v); a != nil {
		return a, nil
	}
	m := object(v)
	for _, k := range []string{"instruments", "data", "rows", "records"} {
		if a := array(m[k]); a != nil {
			return a, nil
		}
		if m2 := object(m[k]); m2 != nil {
			for _, k2 := range []string{"instruments", "rows", "records"} {
				if a := array(m2[k2]); a != nil {
					return a, nil
				}
			}
		}
	}
	return nil, errors.New("Unrecognised instrument catalogue format")
}
func category(n string) string {
	if oneOf(n, "NIFTY", "BANKNIFTY", "FINNIFTY", "MIDCPNIFTY", "NIFTYNXT50", "SENSEX", "BANKEX", "SENSEX50") {
		return "Index"
	}
	return "Stock"
}
func buildCatalogue(a []any, day string) ([]obj, map[string]obj) {
	by := map[string]obj{}
	groups := map[string]map[string]bool{}
	for _, v := range a {
		o := object(v)
		e, n, t, x, s := str(o["exchange"]), str(o["name"]), str(o["instrument_type"]), str(o["expiry"]), str(o["tradingsymbol"])
		if !oneOf(e, "NFO", "BFO") || !oneOf(t, "CE", "PE") || !symRE.MatchString(n) || !symRE.MatchString(s) || !expiryRE.MatchString(x) || x < day || !finite(o["strike"]) || !integer(o["lot_size"]) || num(o["lot_size"]) <= 0 || !finite(o["tick_size"]) || num(o["tick_size"]) <= 0 {
			continue
		}
		by[e+":"+s] = o
		k := e + ":" + n
		if groups[k] == nil {
			groups[k] = map[string]bool{}
		}
		groups[k][x] = true
	}
	out := []obj{}
	for k, v := range groups {
		p := strings.SplitN(k, ":", 2)
		dates := []string{}
		for x := range v {
			dates = append(dates, x)
		}
		sort.Strings(dates)
		out = append(out, obj{"name": p[1], "exchange": p[0], "category": category(p[1]), "expiries": dates})
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a["category"] != b["category"] {
			return a["category"] == "Index"
		}
		return str(a["name"])+str(a["exchange"]) < str(b["name"])+str(b["exchange"])
	})
	return out, by
}
func (c *catalogue) load(ctx context.Context, k cli) ([]obj, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	day := time.Now().In(ist).Format("2006-01-02")
	if c.day == day && len(c.list) > 0 {
		return c.list, nil
	}
	f, e := os.CreateTemp("", "kiteplus-instruments-*.json")
	if e != nil {
		return nil, e
	}
	p := f.Name()
	f.Close()
	defer os.Remove(p)
	ctx, cancel := context.WithTimeout(ctx, 120*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, k.path, "market", "instruments", "--out", p)
	hide(cmd)
	out, e := cmd.CombinedOutput()
	if e != nil {
		return nil, fmt.Errorf("Catalogue export: %v: %s", e, strings.TrimSpace(string(out)))
	}
	b, e := os.ReadFile(p)
	if e != nil {
		return nil, e
	}
	v, e := decode(b)
	if e != nil {
		return nil, e
	}
	a, e := rowsOf(v)
	if e != nil {
		return nil, e
	}
	list, by := buildCatalogue(a, day)
	if len(list) == 0 {
		return nil, errors.New("No active options in instrument catalogue")
	}
	c.day, c.list, c.byKey = day, list, by
	return list, nil
}
func (c *catalogue) lookup(k string) obj { c.mu.Lock(); defer c.mu.Unlock(); return c.byKey[k] }
func spotKey(e, n string) string {
	switch n {
	case "NIFTY":
		return "NSE:NIFTY 50"
	case "BANKNIFTY":
		return "NSE:NIFTY BANK"
	case "FINNIFTY":
		return "NSE:NIFTY FIN SERVICE"
	case "MIDCPNIFTY":
		return "NSE:NIFTY MID SELECT"
	case "NIFTYNXT50":
		return "NSE:NIFTY NEXT 50"
	case "SENSEX":
		return "BSE:SENSEX"
	case "BANKEX":
		return "BSE:BANKEX"
	case "SENSEX50":
		return "BSE:SENSEX50"
	}
	if e == "BFO" {
		return "BSE:" + n
	}
	return "NSE:" + n
}
func chainRows(by map[string]obj, e, n, x string, spot float64, r int) ([]obj, error) {
	strikes := map[float64]obj{}
	for _, v := range by {
		if str(v["exchange"]) != e || str(v["name"]) != n || str(v["expiry"]) != x {
			continue
		}
		s := num(v["strike"])
		if strikes[s] == nil {
			strikes[s] = obj{"strike": s}
		}
		l := strings.ToLower(str(v["instrument_type"]))
		if old := strikes[s][l]; old != nil {
			return nil, errors.New("Ambiguous option contract in catalogue")
		}
		strikes[s][l] = obj{"instrument": v}
	}
	a := []float64{}
	for s := range strikes {
		a = append(a, s)
	}
	sort.Float64s(a)
	if len(a) == 0 {
		return nil, errors.New("No contracts match exchange and expiry")
	}
	atm := 0
	for i, s := range a {
		if math.Abs(s-spot) < math.Abs(a[atm]-spot) {
			atm = i
		}
	}
	out := []obj{}
	for i := max(0, atm-r); i < min(len(a), atm+r+1); i++ {
		v := strikes[a[i]]
		v["atm"] = i == atm
		out = append(out, v)
	}
	return out, nil
}

type app struct {
	root, token, host string
	windowTitle       string
	cli               cli
	cat               catalogue
	mu                sync.Mutex
	loginState        int
	lastBeat          time.Time
	stop              chan struct{}
	once              sync.Once
	quoteMu           sync.Mutex
	lastQuote         time.Time
	historyMu         sync.Mutex
	tradeMu           sync.Mutex
	plans             map[string]plan
	batches           map[string]batchPlan
	unknown           bool
}

func (a *app) quote(ctx context.Context, keys ...string) (obj, error) {
	a.quoteMu.Lock()
	defer a.quoteMu.Unlock()
	if d := time.Second - time.Since(a.lastQuote); d > 0 {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(d):
		}
	}
	a.lastQuote = time.Now()
	v, e := a.cli.run(ctx, append([]string{"market", "quote"}, keys...)...)
	return object(v), e
}
func (a *app) chain(ctx context.Context, o obj) (any, error) {
	e, n, x := str(o["exchange"]), str(o["underlying"]), str(o["expiry"])
	r := int(num(o["strikes"]))
	if !oneOf(e, "NFO", "BFO") || !symRE.MatchString(n) || !expiryRE.MatchString(x) || r < 0 || r > 25 {
		return nil, errors.New("Invalid chain selection")
	}
	if _, err := a.cat.load(ctx, a.cli); err != nil {
		return nil, err
	}
	sk := spotKey(e, n)
	v, err := a.cli.run(ctx, "market", "ltp", sk)
	if err != nil {
		return nil, err
	}
	spot := object(object(v)[sk])["last_price"]
	if !finite(spot) || num(spot) <= 0 {
		return nil, errors.New("Underlying quote unavailable")
	}
	a.cat.mu.Lock()
	rows, err := chainRows(a.cat.byKey, e, n, x, num(spot), r)
	a.cat.mu.Unlock()
	if err != nil {
		return nil, err
	}
	keys := []string{sk}
	for _, row := range rows {
		for _, l := range []string{"ce", "pe"} {
			if leg := object(row[l]); leg != nil {
				keys = append(keys, kOf(object(leg["instrument"])))
			}
		}
	}
	q, err := a.quote(ctx, keys...)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		for _, l := range []string{"ce", "pe"} {
			if leg := object(row[l]); leg != nil {
				leg["quote"] = q[kOf(object(leg["instrument"]))]
			}
		}
	}
	return obj{"rows": rows, "spot": spot, "spot_key": sk, "spot_token": object(q[sk])["instrument_token"], "expiry": x}, nil
}
func (a *app) prefs(name string, save bool, o obj) (any, error) {
	p := filepath.Join(a.root, name)
	if save {
		b, e := json.Marshal(o)
		if e != nil {
			return nil, e
		}
		if e = os.WriteFile(p, b, 0600); e != nil {
			return nil, e
		}
		return true, nil
	}
	b, e := os.ReadFile(p)
	if os.IsNotExist(e) {
		return obj{}, nil
	}
	if e != nil {
		return nil, e
	}
	return decode(b)
}
func (a *app) read(ctx context.Context, o obj) (any, error) {
	switch str(o["kind"]) {
	case "session":
		return a.cli.run(ctx, "user", "profile")
	case "orders":
		return a.cli.run(ctx, "orders", "list")
	case "gtt":
		return a.cli.run(ctx, "gtt", "list")
	case "positions":
		return a.cli.run(ctx, "portfolio", "positions")
	case "margins":
		return a.cli.run(ctx, "user", "margins")
	case "catalogue":
		return a.cat.load(ctx, a.cli)
	case "chain":
		return a.chain(ctx, o)
	case "depth":
		k := kOf(o)
		if !qualifiedRE.MatchString(k) {
			return nil, errors.New("Invalid instrument")
		}
		return a.quote(ctx, k)
	default:
		return nil, errors.New("Unknown read request")
	}
}
func (a *app) login() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.loginState == 1 {
		return nil
	}
	if a.cli.path == "" {
		return errors.New("Official CLI missing")
	}
	wait, e := startLoginProcess(a.cli.path)
	if e != nil {
		return e
	}
	a.loginState = 1
	go func() {
		e := wait()
		a.mu.Lock()
		defer a.mu.Unlock()
		a.loginState = 2
		if e != nil {
			a.loginState = 3
		}
	}()
	return nil
}
func (a *app) invoke(ctx context.Context, name string, o obj) (any, error) {
	switch name {
	case "setup":
		a.mu.Lock()
		p := cliPath()
		a.cli.path = p
		a.mu.Unlock()
		if p == "" {
			return nil, errors.New("Official Kite CLI missing. Use Install official CLI, then retry setup.")
		}
		cmd := exec.CommandContext(ctx, p, "--version")
		hide(cmd)
		b, e := cmd.CombinedOutput()
		if e != nil {
			return nil, fmt.Errorf("CLI version check: %v", e)
		}
		return strings.TrimSpace(string(b)), nil
	case "login":
		return true, a.login()
	case "login_status":
		a.mu.Lock()
		defer a.mu.Unlock()
		return a.loginState, nil
	case "read":
		return a.read(ctx, o)
	case "appearance_get":
		return a.prefs("appearance.json", false, o)
	case "appearance_save":
		return a.prefs("appearance.json", true, o)
	case "instrument_get":
		return a.prefs("instruments-prefs.json", false, o)
	case "instrument_save":
		return a.prefs("instruments-prefs.json", true, o)
	case "pin_status":
		return pinStatus(), nil
	case "pin":
		return true, pinWindow(a.windowTitle, o["on"] == true)
	case "fit_window":
		return true, fitWindow(a.windowTitle)
	case "close_app":
		go func() { time.Sleep(250 * time.Millisecond); a.once.Do(func() { close(a.stop) }) }()
		return true, nil
	case "batch_prepare":
		return a.prepareBatch(ctx, o)
	case "batch_confirm":
		return a.confirmBatch(ctx, o)
	case "calculate":
		return a.calculate(ctx, o)
	case "trade_history":
		return a.history(ctx, o["capture"] == true)
	case "trade_prepare":
		return a.prepare(ctx, o)
	case "trade_confirm":
		return a.confirm(ctx, o)
	case "trade_acknowledge":
		return a.acknowledge(ctx, o)
	case "trade_status":
		a.tradeMu.Lock()
		defer a.tradeMu.Unlock()
		return obj{"unknown": a.hasUnknown()}, nil
	default:
		return nil, errors.New("Unknown action")
	}
}
func (a *app) authorized(r *http.Request) bool {
	return r.Host == a.host && subtle.ConstantTimeCompare([]byte(r.Header.Get("X-KitePlus")), []byte(a.token)) == 1 && r.Method == http.MethodPost
}
func (a *app) router() http.Handler {
	mux := http.NewServeMux()
	prefix := "/" + a.token + "/"
	ui, _ := fs.Sub(assets, "ui")
	files := http.FileServer(http.FS(ui))
	mux.HandleFunc(prefix+"api", func(w http.ResponseWriter, r *http.Request) {
		if !a.authorized(r) {
			http.Error(w, "Forbidden", 403)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		var req struct {
			Name string `json:"name"`
			Args obj    `json:"args"`
		}
		if e := json.NewDecoder(r.Body).Decode(&req); e != nil {
			http.Error(w, "Invalid request", 400)
			return
		}
		v, e := a.invoke(r.Context(), req.Name, req.Args)
		if e != nil {
			json.NewEncoder(w).Encode(obj{"error": e.Error()})
			return
		}
		json.NewEncoder(w).Encode(obj{"data": v})
	})
	mux.HandleFunc(prefix+"heartbeat", func(w http.ResponseWriter, r *http.Request) {
		if !a.authorized(r) {
			http.Error(w, "Forbidden", 403)
			return
		}
		a.mu.Lock()
		a.lastBeat = time.Now()
		a.mu.Unlock()
		w.WriteHeader(204)
	})
	mux.HandleFunc(prefix+"stream", a.stream)
	mux.HandleFunc(prefix, func(w http.ResponseWriter, r *http.Request) {
		if r.Host != a.host || r.Method != http.MethodGet {
			http.Error(w, "Forbidden", 403)
			return
		}
		http.StripPrefix(prefix, files).ServeHTTP(w, r)
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; script-src 'self'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
		mux.ServeHTTP(w, r)
	})
}
func (a *app) stream(w http.ResponseWriter, r *http.Request) {
	if !a.authorized(r) {
		http.Error(w, "Forbidden", 403)
		return
	}
	if a.cli.path == "" {
		http.Error(w, "CLI missing", 503)
		return
	}
	var o struct {
		Keys []string `json:"keys"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, 65536)
	if json.NewDecoder(r.Body).Decode(&o) != nil || len(o.Keys) == 0 || len(o.Keys) > 256 {
		http.Error(w, "Invalid subscription", 400)
		return
	}
	seen := map[string]bool{}
	keys := []string{}
	for _, k := range o.Keys {
		if !qualifiedRE.MatchString(k) {
			http.Error(w, "Invalid subscription symbol", 400)
			return
		}
		if !seen[k] {
			keys = append(keys, k)
			seen[k] = true
		}
	}
	args := append([]string{"--json", "stream", "ticks"}, keys...)
	args = append(args, "--mode", "full", "--limit", "0", "--timeout-seconds", "1800")
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	cmd := exec.CommandContext(ctx, a.cli.path, args...)
	hide(cmd)
	out, e := cmd.StdoutPipe()
	if e != nil {
		http.Error(w, e.Error(), 500)
		return
	}
	cmd.Stderr = io.Discard
	if e = cmd.Start(); e != nil {
		http.Error(w, e.Error(), 500)
		return
	}
	defer func() { cancel(); cmd.Wait() }()
	w.Header().Set("Content-Type", "application/x-ndjson")
	f, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming unavailable", 500)
		return
	}
	w.WriteHeader(200)
	f.Flush()
	sc := bufio.NewScanner(out)
	sc.Buffer(make([]byte, 8192), 1024*1024)
	for sc.Scan() {
		b := sc.Bytes()
		if !json.Valid(b) {
			continue
		}
		if _, e = w.Write(b); e != nil {
			return
		}
		if _, e = w.Write([]byte("\n")); e != nil {
			return
		}
		f.Flush()
	}
}
func main() {
	enableDPI()
	defer releaseAwake()
	root := filepath.Join(os.Getenv("LOCALAPPDATA"), "KitePlus")
	if os.Getenv("LOCALAPPDATA") == "" {
		h, _ := os.UserHomeDir()
		root = filepath.Join(h, ".kiteplus")
	}
	if e := os.MkdirAll(root, 0700); e != nil {
		showError(e.Error())
		return
	}
	f, e := os.OpenFile(filepath.Join(root, "livestream-startup.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if e == nil {
		defer f.Close()
		log.SetOutput(f)
	}
	a := &app{root: root, token: nonce(), cli: cli{path: cliPath()}, stop: make(chan struct{}), plans: map[string]plan{}, lastBeat: time.Now()}
	if _, e := os.Stat(filepath.Join(root, "unknown-order.lock")); e == nil {
		a.unknown = true
	}
	ln, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		showError(e.Error())
		return
	}
	a.host = ln.Addr().String()
	srv := &http.Server{Handler: a.router(), ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 8192}
	go func() {
		if e := srv.Serve(ln); e != nil && e != http.ErrServerClosed {
			log.Print(e)
			a.once.Do(func() { close(a.stop) })
		}
	}()
	tag := nonce()[:12]
	a.windowTitle = "KitePlus Pro X · " + tag
	url := "http://" + a.host + "/" + a.token + "/#" + tag
	if e := launch(url, root, a.token); e != nil {
		showError(e.Error())
		return
	}
	startupFit(a.windowTitle, a.stop)
	log.Print("LiveStream application started")
	tick := time.NewTicker(15 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-a.stop:
			closeWindow(a.windowTitle)
			srv.Close()
			return
		case <-tick.C:
			a.mu.Lock()
			elapsed := time.Since(a.lastBeat)
			a.mu.Unlock()
			if elapsed > 90*time.Second {
				srv.Close()
				return
			}
		}
	}
}
