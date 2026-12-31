package market

import (
	"context"
	"encoding/json"
	"os"
	"testing"
	"time"
)

func TestCalendar(t *testing.T) {
	day := time.Date(2026, 3, 3, 0, 0, 0, 0, india)
	ms := func(h int) int64 { return day.Add(time.Duration(h) * time.Hour).UnixMilli() }
	hours := []session{{"MCX", ms(9), ms(12)}, {"MCX", ms(17), ms(23)}}
	for _, c := range []struct {
		hour, next int
		open       bool
	}{{8, 9, false}, {9, 12, true}, {12, 17, false}, {17, 23, true}, {23, 24, false}} {
		open, next, e := window(time.UnixMilli(ms(c.hour)), hours)
		if e != nil || open != c.open || next.UnixMilli() != ms(c.next) {
			t.Fatal(c)
		}
	}
	if open, _, e := window(day, []session{}); open || e != nil {
		t.Fatal("holiday")
	}
	for _, bad := range [][]session{nil, {{"MCX", ms(12), ms(9)}}} {
		if _, _, e := window(day, bad); e == nil {
			t.Fatal("invalid calendar accepted")
		}
	}
}
func TestPublicMCX(t *testing.T) {
	if os.Getenv("QBIT_PUBLIC_MCX_CHECK") != "1" {
		t.Skip("optional public provider check")
	}
	for _, c := range []struct {
		month     time.Month
		day, hour int
		open      bool
	}{{12, 25, 14, false}, {12, 27, 14, false}, {3, 3, 10, false}, {3, 3, 18, true}, {12, 31, 10, true}} {
		open, _, err := timings(t.Context(), time.Date(2026, c.month, c.day, c.hour, 0, 0, 0, india))
		if err != nil || open != c.open {
			t.Fatal(c, err)
		}
	}
	var all []future
	if fetch(t.Context(), "https://assets.upstox.com/market-quote/instruments/exchange/MCX.json.gz", "", &all) != nil {
		t.Fatal("catalog unavailable")
	}
	active := fronts(all, time.Now())
	if len(active) != 4 {
		t.Fatal("missing contracts", len(active))
	}
	for name, f := range active {
		successor, ok := fronts(all, time.UnixMilli(f.Expiry))[name]
		if !ok || successor.Key == f.Key || successor.Expiry <= f.Expiry {
			t.Fatal("invalid successor", name)
		}
		t.Log(name, "expiry replay passed")
	}
}

// Explicitly opt in. Never send credentials to a test double or print upstream errors.
func TestAuthorizedMCX(t *testing.T) {
	if os.Getenv("QBIT_LIVE_MCX_CHECK") != "1" {
		t.Skip("private market check disabled")
	}
	token := os.Getenv("UPSTOX_ACCESS_TOKEN")
	if token == "" {
		t.Fatal("private market credential unavailable")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 90*time.Second)
	defer cancel()
	open, _, err := timings(ctx, time.Now())
	if err != nil || !open {
		t.Fatal("MCX open session required")
	}
	desk := NewDesk(nil)
	done := make(chan struct{})
	go func() { defer close(done); desk.runMCX(ctx, token) }()
	defer func() { cancel(); <-done }()
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			t.Fatal("no fresh authenticated MCX candle")
		case now := <-tick.C:
			desk.mu.RLock()
			ok := false
			for _, s := range desk.data {
				if s.Provider == "upstox" && s.view(now).State == "live" && len(s.Candles) > 0 {
					ok = true
				}
			}
			desk.mu.RUnlock()
			if ok {
				return
			}
		}
	}
}

func TestStandardContractIdentity(t *testing.T) {
	var contracts []future
	err := json.Unmarshal([]byte(`[
 {"name":"GOLD","underlying_symbol":"GOLDM","instrument_key":"MCX_FO|1","instrument_type":"FUT","segment":"MCX_FO","expiry":100},
 {"name":"GOLD","underlying_symbol":"GOLD","instrument_key":"MCX_FO|2","instrument_type":"FUT","segment":"MCX_FO","expiry":200},
 {"name":"CRUDE OIL","underlying_symbol":"CRUDEOIL","instrument_key":"MCX_FO|3","instrument_type":"FUT","segment":"MCX_FO","expiry":200}]`), &contracts)
	got := fronts(contracts, time.UnixMilli(1))
	if err != nil || got["GOLD"].Key != "MCX_FO|2" || got["CRUDEOIL"].Key != "MCX_FO|3" {
		t.Fatal(got, err)
	}
}
