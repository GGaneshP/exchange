package market

import (
	"github.com/gorilla/websocket"
	"github.com/redis/go-redis/v9"
	"google.golang.org/protobuf/encoding/protowire"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func TestStream(t *testing.T) {
	d := NewDesk(nil)
	now := time.Unix(121, 0)
	d.crypto([]byte(`{"stream":"btcusdt@kline_1m","data":{"e":"kline","E":121000,"s":"BTCUSDT","k":{"t":120000,"T":179999,"L":234,"o":"5","c":"6","h":"7","l":"4","v":"3","V":"2"}}}`), now)
	d.crypto([]byte(`{"stream":"btcusdt@depth5","data":{"bids":[["5","1"]],"asks":[["6","2"]]}}`), now)
	d.publish(now)
	s := d.data["BTC"]
	if s.State != "live" || len(s.Depth) != 1 || s.Candles[0].Volume != "3" {
		t.Fatal(s)
	}
	if v := s.view(now.Add(16 * time.Second)); v.State != "stale" || len(v.Depth) != 0 {
		t.Fatal(v)
	}
	srv := httptest.NewServer(d.Handler("http://localhost:3001"))
	defer srv.Close()
	endpoint := "ws" + strings.TrimPrefix(srv.URL, "http") + "/markets/BTC"
	if _, resp, e := websocket.DefaultDialer.Dial(endpoint, nil); e == nil || resp.StatusCode != 403 {
		t.Fatal("unexpected origin allowed")
	}
	c, _, e := websocket.DefaultDialer.Dial(endpoint, http.Header{"Origin": {"http://localhost:3001"}})
	if e != nil {
		t.Fatal(e)
	}
	defer c.Close()
	c.SetReadDeadline(time.Now().Add(2 * time.Second))
	var result Snapshot
	if c.ReadJSON(&result) != nil || result.Contract != "BTCUSDT" || result.State != "live" {
		t.Fatal(result)
	}
}
func TestRollover(t *testing.T) {
	f := []future{{"GOLD", "MCX_FO", "FUT", "MCX_FO|1", 100}, {"GOLD", "MCX_FO", "FUT", "MCX_FO|2", 200}, {"GOLD", "MCX_FO", "CE", "MCX_FO|3", 120}}
	if fronts(f, time.UnixMilli(99))["GOLD"] != f[0] || fronts(f, time.UnixMilli(100))["GOLD"] != f[1] {
		t.Fatal("wrong active contract")
	}
}
func TestFullFeed(t *testing.T) {
	msg := func(n protowire.Number, b []byte) []byte {
		return protowire.AppendBytes(protowire.AppendTag(nil, n, 2), b)
	}
	number := func(n protowire.Number, v uint64) []byte {
		return protowire.AppendVarint(protowire.AppendTag(nil, n, 0), v)
	}
	bar := msg(1, []byte("I1"))
	for i := protowire.Number(2); i <= 5; i++ {
		bar = protowire.AppendFixed64(protowire.AppendTag(bar, i, 1), math.Float64bits(103.25))
	}
	bar = append(bar, number(7, 120000)...)
	full := append(msg(1, number(2, 121000)), msg(4, msg(1, bar))...)
	key := "MCX_FO|12"
	entry := append(msg(1, []byte(key)), msg(2, msg(2, msg(1, full)))...)
	d := NewDesk(nil)
	s := d.data["GOLD"]
	s.Contract = key
	s.Expires = 180000
	d.commodity(msg(2, entry), map[string]string{key: "GOLD"}, time.Unix(121, 0))
	if s.State != "live" || s.Candles[0].Close != "103.25" {
		t.Fatal(s)
	}
}

func TestWarmCache(t *testing.T) {
	addr := os.Getenv("QBIT_TEST_REDIS")
	if addr == "" {
		t.Skip("no disposable Redis supplied")
	}
	if !strings.HasPrefix(addr, "127.0.0.1:") {
		t.Fatal("requires loopback Redis")
	}
	client := redis.NewClient(&redis.Options{Addr: addr, DB: 14})
	defer client.Close()
	ctx := t.Context()
	d := NewDesk(client)
	now := time.Now()
	s := d.data["BTC"]
	s.merge([]Candle{{now.Truncate(time.Minute).Unix(), "4", "5", "3", "4", "2"}}, now)
	s.State = "live"
	s.Updated = now.UnixMilli()
	if err := d.save(ctx, d.publish(now)); err != nil {
		t.Fatal(err)
	}
	if ttl := client.TTL(ctx, prefix+"BTC").Val(); ttl <= 0 || ttl > 2*time.Minute {
		t.Fatal(ttl)
	}
	restored := NewDesk(client)
	restored.restore(ctx)
	if s := restored.data["BTC"]; s.State == "live" || len(s.Candles) != 1 || s.Candles[0].Close != "4" {
		t.Fatal(s)
	}
}
