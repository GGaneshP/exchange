// Package market defines the read-only Phase 1 provider boundary.
package market

import "context"

type Instrument struct {
	Symbol         string `json:"symbol"`
	Name           string `json:"name"`
	Segment        string `json:"segment"`
	Provider       string `json:"provider"`
	ReferencePrice string `json:"reference_price"`
	Currency       string `json:"currency"`
	Synthetic      bool   `json:"synthetic"`
}
type Provider interface {
	Name() string
	Instruments(context.Context) ([]Instrument, error)
}
type Mock struct{ ProviderName string }

func (m Mock) Name() string { return m.ProviderName }
func (m Mock) Instruments(_ context.Context) ([]Instrument, error) {
	all := []Instrument{
		{"BTC", "Bitcoin", "crypto", "binance", "89240.00", "USD", true},
		{"ETH", "Ethereum", "crypto", "binance", "3148.00", "USD", true},
		{"SOL", "Solana", "crypto", "binance", "148.50", "USD", true},
		{"XRP", "XRP", "crypto", "binance", "2.14", "USD", true},
		{"BNB", "BNB", "crypto", "binance", "684.20", "USD", true},
		{"GOLD", "Gold", "commodity", "upstox", "75640.00", "INR", true},
		{"SILVER", "Silver", "commodity", "upstox", "92480.00", "INR", true},
		{"CRUDEOIL", "Crude Oil", "commodity", "upstox", "6180.00", "INR", true},
		{"NATURALGAS", "Natural Gas", "commodity", "upstox", "248.50", "INR", true},
	}
	var result []Instrument
	for _, i := range all {
		if i.Provider == m.Name() {
			result = append(result, i)
		}
	}
	return result, nil
}
