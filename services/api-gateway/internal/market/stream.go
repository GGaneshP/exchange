package market

import (
	"context"
	"encoding/json"
	"log"
	"math/big"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/redis/go-redis/v9"
)

const retention = 120

type Candle struct {
	Time                           int64
	Open, High, Low, Close, Volume string
}
type Level struct{ Bid, BidSize, Ask, AskSize string }
type Snapshot struct {
	Symbol, Provider, Contract, State string
	Expires, Updated, DepthAt         int64
	Candles                           []Candle
	Depth                             []Level
}

func positive(s string) bool { return decimal.MatchString(s) && strings.Trim(s, "0.") != "" }
func compare(a, b string) int {
	x, _ := new(big.Rat).SetString(a)
	y, _ := new(big.Rat).SetString(b)
	return x.Cmp(y)
}
func (c Candle) valid(now int64) bool {
	return c.Time > 0 && c.Time%60 == 0 && c.Time <= now && positive(c.Open) && positive(c.High) && positive(c.Low) && positive(c.Close) && decimal.MatchString(c.Volume) && compare(c.High, c.Open) >= 0 && compare(c.High, c.Close) >= 0 && compare(c.Low, c.Open) <= 0 && compare(c.Low, c.Close) <= 0
}
func (s *Snapshot) merge(bars []Candle, now time.Time) {
	for _, c := range bars {
		if !c.valid(now.Unix()) {
			continue
		}
		i, found := slices.BinarySearchFunc(s.Candles, c.Time, func(a Candle, t int64) int { return int(a.Time - t) })
		if found {
			s.Candles[i] = c
		} else {
			s.Candles = slices.Insert(s.Candles, i, c)
		}
		if len(s.Candles) > retention {
			s.Candles = s.Candles[1:]
		}
	}
}
func (s *Snapshot) tick(bar Candle, ms int64, now time.Time) {
	if ms < s.Updated || ms > now.UnixMilli()+2000 || ms < now.Add(-15*time.Second).UnixMilli() || ms/60000 != bar.Time/60 || !bar.valid(now.Unix()) {
		return
	}
	if n := len(s.Candles); n > 0 && bar.Time < s.Candles[n-1].Time {
		return
	}
	s.merge([]Candle{bar}, now)
	s.Updated = ms
	s.State = "live"
}
func (s *Snapshot) book(levels []Level, now time.Time) {
	if len(levels) == 0 || len(levels) > 5 {
		return
	}
	for _, l := range levels {
		if !positive(l.Bid) || !positive(l.Ask) || !positive(l.BidSize) || !positive(l.AskSize) || compare(l.Bid, l.Ask) >= 0 {
			return
		}
	}
	s.Depth = levels
	s.DepthAt = now.UnixMilli()
}
func (s Snapshot) view(now time.Time) Snapshot {
	if s.Expires > 0 && s.Expires <= now.UnixMilli() {
		s.State = "expired"
	}
	if s.State == "live" && (now.UnixMilli()-s.Updated >= 15000 || s.Updated > now.UnixMilli()+2000) {
		s.State = "stale"
	}
	if s.State != "live" || now.UnixMilli()-s.DepthAt >= 15000 {
		s.Depth = nil
	}
	return s
}

// Desk has one upstream writer per provider. Downstream clients share immutable frames.
type Desk struct {
	mu     sync.RWMutex
	data   map[string]*Snapshot
	frames map[string][]byte
	cache  *redis.Client
}

func NewDesk(cache *redis.Client) *Desk {
	d := &Desk{data: map[string]*Snapshot{}, frames: map[string][]byte{}, cache: cache}
	for _, p := range []string{"binance", "upstox"} {
		list, _ := (Mock{p}).Instruments(context.Background())
		for _, i := range list {
			s := &Snapshot{Symbol: i.Symbol, Provider: p, State: "offline"}
			if p == "binance" {
				s.Contract = i.Symbol + "USDT"
			}
			d.data[i.Symbol] = s
		}
	}
	return d
}
func (d *Desk) edit(key string, f func(*Snapshot)) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if s := d.data[key]; s != nil {
		f(s)
	}
}
func (d *Desk) status(provider, state string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	for _, s := range d.data {
		if s.Provider == provider {
			s.State = state
			s.Depth = nil
		}
	}
}

const prefix = "qbit:market:v1:"

func (d *Desk) restore(ctx context.Context) {
	if d.cache == nil {
		return
	}
	for k, s := range d.data {
		b, e := d.cache.Get(ctx, prefix+k).Bytes()
		var old Snapshot
		if e == nil && json.Unmarshal(b, &old) == nil && old.Symbol == k && old.Provider == s.Provider && ((s.Contract != "" && old.Contract == s.Contract) || (s.Provider == "upstox" && mcx.MatchString(old.Contract) && old.Expires > time.Now().UnixMilli())) && len(old.Candles) <= retention {
			s.Contract = old.Contract
			s.Expires = old.Expires
			s.merge(old.Candles, time.Now())
		}
	}
}
func (d *Desk) publish(now time.Time) map[string][]byte {
	d.mu.Lock()
	defer d.mu.Unlock()
	frames := map[string][]byte{}
	for k, s := range d.data {
		frames[k], _ = json.Marshal(s.view(now))
	}
	d.frames = frames
	return frames
}
func (d *Desk) save(ctx context.Context, frames map[string][]byte) error {
	pipe := d.cache.Pipeline()
	for k, b := range frames {
		pipe.Set(ctx, prefix+k, b, 2*time.Minute)
	}
	_, err := pipe.Exec(ctx)
	return err
}
func (d *Desk) Run(ctx context.Context, token string) {
	d.restore(ctx)
	go retry(ctx, d, "binance", d.binance)
	if token != "" {
		go retry(ctx, d, "upstox", func(c context.Context) { d.upstox(c, token) })
	}
	t := time.NewTicker(time.Second)
	defer t.Stop()
	failed := false
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-t.C:
			frames := d.publish(now)
			if d.cache != nil {
				down := d.save(ctx, frames) != nil
				if down != failed {
					log.Printf("market cache unavailable=%t", down)
					failed = down
				}
			}
		}
	}
}
func (d *Desk) Handler(origin string) http.Handler {
	mux := http.NewServeMux()
	u := websocket.Upgrader{CheckOrigin: func(r *http.Request) bool {
		return origin != "" && origin != "null" && r.Header.Get("Origin") == origin
	}}
	mux.HandleFunc("GET /markets/{symbol}", func(w http.ResponseWriter, r *http.Request) {
		k := r.PathValue("symbol")
		d.mu.RLock()
		_, ok := d.data[k]
		d.mu.RUnlock()
		if !ok {
			http.NotFound(w, r)
			return
		}
		conn, e := u.Upgrade(w, r, nil)
		if e != nil {
			return
		}
		defer conn.Close()
		conn.SetReadLimit(128)
		done := make(chan struct{})
		go func() { defer close(done); _, _, _ = conn.ReadMessage() }()
		t := time.NewTicker(time.Second)
		defer t.Stop()
		for {
			d.mu.RLock()
			b := d.frames[k]
			d.mu.RUnlock()
			conn.SetWriteDeadline(time.Now().Add(3 * time.Second))
			if len(b) > 0 && conn.WriteMessage(websocket.TextMessage, b) != nil {
				return
			}
			select {
			case <-done:
				return
			case <-t.C:
			}
		}
	})
	return mux
}
