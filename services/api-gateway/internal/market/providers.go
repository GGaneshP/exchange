package market

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"github.com/gorilla/websocket"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

var client = &http.Client{Timeout: 12 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

func fetch(ctx context.Context, endpoint, token string, out any) error {
	req, e := http.NewRequestWithContext(ctx, "GET", endpoint, nil)
	if e != nil {
		return invalid
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, e := client.Do(req)
	if e != nil {
		return invalid
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return invalid
	}
	var r io.Reader = res.Body
	if strings.HasSuffix(endpoint, ".gz") && !res.Uncompressed {
		gz, e := gzip.NewReader(r)
		if e != nil {
			return invalid
		}
		defer gz.Close()
		r = gz
	}
	return json.NewDecoder(io.LimitReader(r, 32<<20)).Decode(out)
}
func retry(ctx context.Context, d *Desk, p string, feed func(context.Context)) {
	delay := time.Second
	for ctx.Err() == nil {
		start := time.Now()
		d.status(p, "connecting")
		feed(ctx)
		d.status(p, "offline")
		if time.Since(start) > time.Minute {
			delay = time.Second
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(delay):
		}
		delay = min(delay*2, time.Minute)
	}
}
func stream(ctx context.Context, endpoint string, subscription any, consume func([]byte)) {
	dial := *websocket.DefaultDialer
	dial.HandshakeTimeout = 10 * time.Second
	conn, _, err := dial.DialContext(ctx, endpoint, nil)
	if err != nil {
		return
	}
	defer conn.Close()
	stop := context.AfterFunc(ctx, func() { conn.Close() })
	defer stop()
	conn.SetReadLimit(1 << 20)
	if subscription != nil {
		msg, _ := json.Marshal(subscription)
		conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
		if conn.WriteMessage(websocket.BinaryMessage, msg) != nil {
			return
		}
	}
	renew := func() { conn.SetReadDeadline(time.Now().Add(45 * time.Second)) }
	ping := conn.PingHandler()
	conn.SetPingHandler(func(s string) error { renew(); return ping(s) })
	for ctx.Err() == nil {
		renew()
		_, b, e := conn.ReadMessage()
		if e != nil {
			return
		}
		consume(b)
	}
}
func history(ctx context.Context, contract, token string) []Candle {
	var rows [][]json.RawMessage
	if token == "" {
		if fetch(ctx, "https://data-api.binance.vision/api/v3/klines?symbol="+contract+"&interval=1m&limit=120", "", &rows) != nil {
			return nil
		}
	} else {
		var out struct {
			Data struct{ Candles [][]json.RawMessage }
		}
		if fetch(ctx, "https://api.upstox.com/v3/historical-candle/intraday/"+url.PathEscape(contract)+"/minutes/1", token, &out) != nil {
			return nil
		}
		rows = out.Data.Candles
	}
	var bars []Candle
	for _, r := range rows {
		if len(r) < 6 {
			continue
		}
		value := func(i int) string { return strings.Trim(string(r[i]), "\"") }
		ms, _ := strconv.ParseInt(value(0), 10, 64)
		if token != "" {
			t, e := time.Parse(time.RFC3339, value(0))
			if e != nil {
				continue
			}
			ms = t.UnixMilli()
		}
		bars = append(bars, Candle{ms / 1000, value(1), value(2), value(3), value(4), value(5)})
	}
	return bars
}
func (d *Desk) backfill(ctx context.Context, key, contract, token string) {
	bars := history(ctx, contract, token)
	d.edit(key, func(s *Snapshot) {
		if s.Contract != contract {
			return
		}
		for _, c := range bars {
			if c.Time < s.Updated/1000/60*60 || s.Updated == 0 {
				s.merge([]Candle{c}, time.Now())
			}
		}
	})
}
func (d *Desk) binance(ctx context.Context) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	var names []string
	items, _ := (Mock{"binance"}).Instruments(ctx)
	for _, i := range items {
		pair := strings.ToLower(i.Symbol) + "usdt"
		names = append(names, pair+"@kline_1m", pair+"@depth5")
		go d.backfill(ctx, i.Symbol, i.Symbol+"USDT", "")
	}
	stream(ctx, "wss://data-stream.binance.vision/stream?streams="+strings.Join(names, "/"), nil, func(b []byte) { d.crypto(b, time.Now()) })
}
func (d *Desk) crypto(b []byte, now time.Time) {
	var m struct {
		Stream string
		Data   struct {
			Symbol string `json:"s"`
			Kind   string `json:"e"`
			Event  int64  `json:"E"`
			K      struct {
				Start   int64 `json:"t"`
				End     int64 `json:"T"`
				O, H, C string
				L       string `json:"l"`
				Last    int64  `json:"L"`
				V       string `json:"v"`
				Taker   string `json:"V"`
			}
			Bids, Asks [][2]string
		}
	}
	if json.Unmarshal(b, &m) != nil {
		return
	}
	pair, kind, _ := strings.Cut(m.Stream, "@")
	pair = strings.ToUpper(pair)
	d.edit(strings.TrimSuffix(pair, "USDT"), func(s *Snapshot) {
		if s.Provider != "binance" || s.Contract != pair {
			return
		}
		if kind == "kline_1m" && m.Data.Symbol == pair {
			k := m.Data.K
			if m.Data.Kind != "kline" || m.Data.Event > now.UnixMilli()+2000 {
				return
			}
			s.tick(Candle{k.Start / 1000, k.O, k.H, k.L, k.C, k.V}, min(m.Data.Event, k.End), now)
		} else if kind == "depth5" {
			var levels []Level
			for i := 0; i < min(5, len(m.Data.Bids), len(m.Data.Asks)); i++ {
				bid, ask := m.Data.Bids[i], m.Data.Asks[i]
				levels = append(levels, Level{bid[0], bid[1], ask[0], ask[1]})
			}
			s.book(levels, now)
		}
	})
}
