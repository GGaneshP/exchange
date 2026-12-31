package market

import (
	"encoding/json"
	"errors"
	"regexp"
	"strings"
	"time"
)

// Quote retains the provider's exact decimal representation. ExchangeTime
// is the last trade time, not the local receipt time.
type Quote struct {
	Provider, Instrument, Price string
	ExchangeTime                time.Time
}

var (
	invalid = errors.New("invalid market quote")
	decimal = regexp.MustCompile(`^[0-9]{1,18}(\.[0-9]{1,18})?$`)
	mcx     = regexp.MustCompile(`^MCX_FO\|[0-9]{1,18}$`)
)

func quote(provider, key, price string, ms int64, now time.Time, ttl time.Duration) (Quote, error) {
	t := time.UnixMilli(ms).UTC()
	if ms <= 0 || ttl <= 0 || t.After(now) || now.Sub(t) >= ttl || !decimal.MatchString(price) || strings.Trim(price, "0.") == "" {
		return Quote{}, invalid
	}
	return Quote{provider, key, price, t}, nil
}

// BinanceTrade accepts a single raw spot trade stream event.
func BinanceTrade(raw []byte, now time.Time, ttl time.Duration) (Quote, error) {
	var e struct {
		Event     string `json:"e"`
		Symbol    string `json:"s"`
		Price     string `json:"p"`
		TradeTime int64  `json:"T"`
	}
	if json.Unmarshal(raw, &e) != nil || e.Event != "trade" {
		return Quote{}, invalid
	}
	switch e.Symbol {
	case "BTCUSDT", "ETHUSDT", "SOLUSDT", "XRPUSDT", "BNBUSDT":
		return quote("binance", e.Symbol, e.Price, e.TradeTime, now, ttl)
	}
	return Quote{}, invalid
}

// UpstoxFullQuote reads one requested contract from a V2 full market quote response.
// The caller must select an approved active contract before requesting data.
func UpstoxFullQuote(raw []byte, key string, now time.Time, ttl time.Duration) (Quote, error) {
	var r struct {
		Status string `json:"status"`
		Data   map[string]struct {
			Key   string          `json:"instrument_token"`
			Price json.RawMessage `json:"last_price"`
			Time  int64           `json:"last_trade_time,string"`
		} `json:"data"`
	}
	if !mcx.MatchString(key) || json.Unmarshal(raw, &r) != nil || r.Status != "success" || len(r.Data) != 1 {
		return Quote{}, invalid
	}
	for _, v := range r.Data {
		if v.Key == key {
			return quote("upstox", key, string(v.Price), v.Time, now, ttl)
		}
	}
	return Quote{}, invalid
}
