package market

import (
	"strings"
	"testing"
	"time"
)

func TestTrade(t *testing.T) {
	now := time.UnixMilli(2000)
	raw := `{"e":"trade","s":"BTCUSDT","p":"1.00000001","T":1500}`
	q, err := BinanceTrade([]byte(raw), now, time.Second)
	if err != nil || q.Price != "1.00000001" || q.Provider != "binance" {
		t.Fatal(q, err)
	}
	for _, pair := range [][2]string{{"trade", "depthUpdate"}, {"BTC", "BAD"}, {"1500", "1000"}, {"1500", "2001"}, {"1.00000001", "0.00"}, {"1.00000001", "-1"}, {"1.00000001", "1e8"}} {
		if _, err := BinanceTrade([]byte(strings.ReplaceAll(raw, pair[0], pair[1])), now, time.Second); err == nil {
			t.Fatal(pair)
		}
	}
}
func TestContract(t *testing.T) {
	now := time.UnixMilli(2000)
	raw := []byte(`{"status":"success","data":{"MCX_FO:GOLD":{"instrument_token":"MCX_FO|123","last_price":123.40,"last_trade_time":"1700"}}}`)
	q, err := UpstoxFullQuote(raw, "MCX_FO|123", now, time.Second)
	if err != nil || q.Price != "123.40" || q.Provider != "upstox" {
		t.Fatal(q, err)
	}
	for _, k := range []string{"MCX_FO|124", "NSE_EQ|123", ""} {
		if _, err := UpstoxFullQuote(raw, k, now, time.Second); err == nil {
			t.Fatal(k)
		}
	}
}
