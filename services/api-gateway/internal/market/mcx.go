package market

import (
	"context"
	"google.golang.org/protobuf/encoding/protowire"
	"math"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type future struct {
	Name    string `json:"underlying_symbol"`
	Segment string
	Kind    string `json:"instrument_type"`
	Key     string `json:"instrument_key"`
	Expiry  int64
}

func fronts(all []future, now time.Time) map[string]future {
	active := map[string]future{}
	for _, f := range all {
		switch f.Name {
		case "GOLD", "SILVER", "CRUDEOIL", "NATURALGAS":
		default:
			continue
		}
		if f.Kind != "FUT" || f.Segment != "MCX_FO" || !mcx.MatchString(f.Key) || f.Expiry <= now.UnixMilli() {
			continue
		}
		if old, ok := active[f.Name]; !ok || old.Expiry > f.Expiry {
			active[f.Name] = f
		}
	}
	return active
}
func (d *Desk) upstox(ctx context.Context, token string) {
	var all []future
	if fetch(ctx, "https://assets.upstox.com/market-quote/instruments/exchange/MCX.json.gz", "", &all) != nil {
		return
	}
	contracts := fronts(all, time.Now())
	if len(contracts) == 0 {
		return
	}
	var auth struct {
		Data struct {
			URL string `json:"authorized_redirect_uri"`
		}
	}
	if fetch(ctx, "https://api.upstox.com/v3/feed/market-data-feed/authorize", token, &auth) != nil {
		return
	}
	u, e := url.Parse(auth.Data.URL)
	if e != nil || u.Scheme != "wss" || !strings.HasSuffix(u.Hostname(), ".upstox.com") || u.User != nil {
		return
	}
	keys := map[string]string{}
	var ids []string
	until := time.Now().Add(6 * time.Hour)
	for name, f := range contracts {
		keys[f.Key] = name
		ids = append(ids, f.Key)
		if t := time.UnixMilli(f.Expiry); t.Before(until) {
			until = t
		}
		d.edit(name, func(s *Snapshot) {
			if s.Contract != f.Key {
				*s = Snapshot{Provider: "upstox", Symbol: name, Contract: f.Key, Expires: f.Expiry, State: "connecting"}
			}
		})
	}
	ctx, cancel := context.WithDeadline(ctx, until)
	defer cancel()
	for key, name := range keys {
		go d.backfill(ctx, name, key, token)
	}
	sub := map[string]any{"guid": "qbit-mcx", "method": "sub", "data": map[string]any{"mode": "full", "instrumentKeys": ids}}
	stream(ctx, u.String(), sub, func(b []byte) { d.commodity(b, keys, time.Now()) })
}

// Subset of Upstox MarketDataFeed V3. Unknown fields are skipped.
type fields map[protowire.Number][][]byte

func decode(b []byte) fields {
	f := fields{}
	for len(b) > 0 {
		n, t, h := protowire.ConsumeTag(b)
		if h < 0 {
			return nil
		}
		b = b[h:]
		size := protowire.ConsumeFieldValue(n, t, b)
		if size < 0 {
			return nil
		}
		v := b[:size]
		b = b[size:]
		if t == protowire.BytesType {
			v, _ = protowire.ConsumeBytes(v)
		}
		f[n] = append(f[n], v)
	}
	return f
}
func (f fields) get(n protowire.Number) []byte {
	if len(f[n]) != 1 {
		return nil
	}
	return f[n][0]
}
func (f fields) num(n protowire.Number) int64 {
	v, _ := protowire.ConsumeVarint(f.get(n))
	return int64(v)
}
func (f fields) price(n protowire.Number) string {
	v, _ := protowire.ConsumeFixed64(f.get(n))
	return strconv.FormatFloat(math.Float64frombits(v), 'f', -1, 64)
}
func (d *Desk) commodity(b []byte, keys map[string]string, now time.Time) {
	root := decode(b)
	for _, entry := range decode(root.get(4))[1] {
		status := decode(entry)
		if string(status.get(1)) == "MCX_FO" {
			if status.num(2) != 2 {
				d.status("upstox", "closed")
			} else {
				d.status("upstox", "connecting")
			}
		}
	}
	for _, raw := range root[2] {
		entry := decode(raw)
		key := string(entry.get(1))
		name, ok := keys[key]
		if !ok {
			continue
		}
		full := decode(decode(decode(entry.get(2)).get(2)).get(1))
		trade := decode(full.get(1))
		d.edit(name, func(s *Snapshot) {
			if s.Contract != key || s.State == "closed" || s.Expires <= now.UnixMilli() {
				return
			}
			for _, item := range decode(full.get(4))[1] {
				c := decode(item)
				if string(c.get(1)) != "I1" {
					continue
				}
				bar := Candle{c.num(7) / 1000, c.price(2), c.price(3), c.price(4), c.price(5), strconv.FormatInt(c.num(6), 10)}
				s.tick(bar, trade.num(2), now)
			}
			var levels []Level
			for _, item := range decode(full.get(2))[1] {
				l := decode(item)
				levels = append(levels, Level{l.price(2), strconv.FormatInt(l.num(1), 10), l.price(4), strconv.FormatInt(l.num(3), 10)})
			}
			s.book(levels, now)
		})
	}
}
