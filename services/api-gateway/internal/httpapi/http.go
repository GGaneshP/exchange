// Package httpapi provides a fail-closed development HTTP API.
package httpapi

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/GGaneshP/exchange/services/api-gateway/internal/market"
)

type Probe func(context.Context) error
type Dependencies struct {
	Database, Redis Probe
	Accounts        http.Handler
}
type API struct {
	deps    Dependencies
	origins map[string]bool
	logger  *slog.Logger
	mu      sync.Mutex
	clients map[string]int
	window  time.Time
	limit   int
}

func New(deps Dependencies, origins []string, logger *slog.Logger) *API {
	allowed := make(map[string]bool)
	for _, origin := range origins {
		if o := strings.TrimSpace(origin); o != "" && o != "*" {
			allowed[o] = true
		}
	}
	return &API{deps: deps, origins: allowed, logger: logger, clients: make(map[string]int), window: time.Now(), limit: 120}
}
func jsonResponse(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
func failure(w http.ResponseWriter, status int, code string) {
	jsonResponse(w, status, map[string]any{"error": code, "request_id": w.Header().Get("X-Request-ID")})
}
func (a *API) allow(remote string) bool {
	host, _, err := net.SplitHostPort(remote)
	if err != nil {
		host = remote
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if time.Since(a.window) >= time.Minute {
		a.window = time.Now()
		a.clients = make(map[string]int)
	}
	if len(a.clients) >= 4096 && a.clients[host] == 0 {
		return false
	}
	a.clients[host]++
	return a.clients[host] <= a.limit
}
func probe(ctx context.Context, p Probe) string {
	if p == nil {
		return "unconfigured"
	}
	if p(ctx) != nil {
		return "unavailable"
	}
	return "ok"
}
func (a *API) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	id := make([]byte, 16)
	if _, err := rand.Read(id); err != nil {
		failure(w, http.StatusInternalServerError, "request_id_failure")
		return
	}
	requestID := hex.EncodeToString(id)
	w.Header().Set("X-Request-ID", requestID)
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	start := time.Now()
	defer func() {
		a.logger.Info("request", "request_id", requestID, "method", r.Method, "duration_ms", time.Since(start).Milliseconds())
	}()
	if origin := r.Header.Get("Origin"); origin != "" {
		w.Header().Add("Vary", "Origin")
		if !a.origins[origin] {
			failure(w, http.StatusForbidden, "origin_not_allowed")
			return
		}
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Access-Control-Allow-Credentials", "true")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Qbit")
		w.Header().Set("Access-Control-Expose-Headers", "X-Request-ID")
	}
	if !a.allow(r.RemoteAddr) {
		failure(w, http.StatusTooManyRequests, "rate_limited")
		return
	}
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	for _, prefix := range []string{"auth/", "profile", "security/", "admin/", "kyc/", "wallet/provisioning-status"} {
		if strings.HasPrefix(r.URL.Path, "/api/v1/"+prefix) {
			if a.deps.Accounts == nil {
				failure(w, 503, "auth_unconfigured")
				return
			}
			a.deps.Accounts.ServeHTTP(w, r)
			return
		}
	}
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET, POST, PATCH, DELETE, OPTIONS")
		failure(w, http.StatusMethodNotAllowed, "sandbox_read_only")
		return
	}
	switch r.URL.Path {
	case "/health":
		jsonResponse(w, 200, map[string]string{"status": "ok", "service": "qbit-api"})
	case "/ready":
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		db, redis := probe(ctx, a.deps.Database), probe(ctx, a.deps.Redis)
		status := 200
		state := "ready"
		if db != "ok" || redis != "ok" {
			status = 503
			state = "not_ready"
		}
		jsonResponse(w, status, map[string]string{"status": state, "database": db, "redis": redis})
	case "/api/v1/status":
		jsonResponse(w, 200, map[string]any{"service": "qbit-api", "phase": 2, "mode": "sandbox", "market_data": "synthetic", "trading_execution": false})
	case "/api/v1/config/public":
		jsonResponse(w, 200, map[string]any{"app_name": "Qbit Exchange", "currency": "INR", "timezone": "Asia/Kolkata", "paper_starting_balance": "100000.00", "market_data_mode": "synthetic", "paper_trading_enabled": false, "live_trading_enabled": false, "real_deposits_enabled": false, "real_withdrawals_enabled": false, "external_order_routing_enabled": false, "options_trading_enabled": false, "otp_enabled": false, "option_chain_enabled": false, "authentication_available": a.deps.Accounts != nil})
	case "/api/v1/instruments":
		var results []market.Instrument
		for _, provider := range []market.Provider{market.Mock{ProviderName: "binance"}, market.Mock{ProviderName: "upstox"}} {
			items, err := provider.Instruments(r.Context())
			if err != nil {
				failure(w, 503, "market_data_unavailable")
				return
			}
			results = append(results, items...)
		}
		jsonResponse(w, 200, map[string]any{"data_mode": "synthetic", "instruments": results})
	default:
		failure(w, http.StatusNotFound, "not_found")
	}
}
