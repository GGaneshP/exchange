package httpapi

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func testAPI() *API {
	return New(Dependencies{Database: func(context.Context) error { return nil }, Redis: func(context.Context) error { return nil }}, []string{"http://localhost:3000"}, slog.New(slog.NewTextHandler(io.Discard, nil)))
}
func TestEndpoints(t *testing.T) {
	a := testAPI()
	for _, path := range []string{"/health", "/ready", "/api/v1/status", "/api/v1/config/public", "/api/v1/instruments"} {
		w := httptest.NewRecorder()
		a.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 200 || w.Header().Get("X-Request-ID") == "" {
			t.Fatalf("%s %d", path, w.Code)
		}
	}
	w := httptest.NewRecorder()
	a.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/instruments", nil))
	if strings.Count(w.Body.String(), "\"synthetic\":true") != 9 {
		t.Fatal(w.Body.String())
	}
}
func TestNoWriteRoutes(t *testing.T) {
	a := testAPI()
	for _, path := range []string{"/api/v1/orders", "/api/v1/deposits", "/api/v1/withdrawals", "/api/v1/admin", "/api/v1/config/public"} {
		w := httptest.NewRecorder()
		a.ServeHTTP(w, httptest.NewRequest("POST", path, nil))
		if w.Code != http.StatusMethodNotAllowed {
			t.Fatalf("%s allowed", path)
		}
	}
}
func TestReadinessAndCors(t *testing.T) {
	a := New(Dependencies{}, nil, slog.New(slog.NewTextHandler(io.Discard, nil)))
	w := httptest.NewRecorder()
	a.ServeHTTP(w, httptest.NewRequest("GET", "/ready", nil))
	if w.Code != 503 {
		t.Fatal(w.Code)
	}
	r := httptest.NewRequest("GET", "/health", nil)
	r.Header.Set("Origin", "https://untrusted.example")
	w = httptest.NewRecorder()
	a.ServeHTTP(w, r)
	if w.Code != 403 {
		t.Fatal(w.Code)
	}
}
func TestRateLimit(t *testing.T) {
	a := testAPI()
	a.limit = 1
	for _, want := range []int{200, 429} {
		w := httptest.NewRecorder()
		a.ServeHTTP(w, httptest.NewRequest("GET", "/health", nil))
		if w.Code != want {
			t.Fatal(w.Code)
		}
	}
}

func TestPublicAccountConfiguration(t *testing.T) {
	for _, enabled := range []bool{false, true} {
		a := testAPI()
		if enabled {
			a.deps.Accounts = http.NotFoundHandler()
		}
		w := httptest.NewRecorder()
		a.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/config/public", nil))
		var flags map[string]any
		if json.Unmarshal(w.Body.Bytes(), &flags) != nil || flags["authentication_available"] != enabled {
			t.Fatal("wrong authentication flag")
		}
		for _, name := range []string{"live_trading", "real_deposits", "real_withdrawals", "external_order_routing", "options_trading", "option_chain", "otp"} {
			if flags[name+"_enabled"] != false {
				t.Fatalf("missing or unsafe flag %s", name)
			}
		}
		if !enabled {
			w = httptest.NewRecorder()
			a.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/auth/me", nil))
			if w.Code != 503 {
				t.Fatal("unconfigured accounts must fail closed")
			}
		}
	}
}
