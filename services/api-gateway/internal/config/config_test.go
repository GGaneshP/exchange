package config

import (
	"strings"
	"testing"
)

func TestLiveFlagsFailClosed(t *testing.T) {
	for _, key := range []string{"LIVE_TRADING_ENABLED", "REAL_DEPOSITS_ENABLED", "REAL_WITHDRAWALS_ENABLED", "EXTERNAL_ORDER_ROUTING_ENABLED", "QBIT_REAL_MONEY_ENABLED", "BINANCE_ENABLED", "UPSTOX_ENABLED", "OTP_ENABLED", "OPTIONS_TRADING_ENABLED"} {
		t.Run(key, func(t *testing.T) {
			t.Setenv(key, "true")
			if _, err := Load(); err == nil {
				t.Fatal("unsafe flag accepted")
			}
		})
	}
}
func TestSafeDefaults(t *testing.T) {
	if _, err := Load(); err != nil {
		t.Fatal(err)
	}
}

func TestRemoteConnectionsRequireTLS(t *testing.T) {
	for _, test := range []struct {
		db, redis string
		valid     bool
	}{
		{"postgresql://remote.example/db?sslmode=disable", "redis://localhost:6379", false},
		{"postgresql://remote.example/db?sslmode=verify-full", "redis://remote.example:6379", false},
		{"postgresql://remote.example/db?sslmode=verify-full", "rediss://remote.example:6379", true},
		{"postgresql://postgres/db?sslmode=disable", "redis://redis:6379", true},
	} {
		t.Setenv("DATABASE_URL", test.db)
		t.Setenv("REDIS_URL", test.redis)
		_, err := Load()
		if (err == nil) != test.valid {
			t.Fatalf("expected valid=%v", test.valid)
		}
	}
}

func TestSupabaseSessionPool(t *testing.T) {
	const ref = "abcdefghijklmnopqrst"
	const base = "postgresql://qbit_health." + ref + ":fixture@aws-0-region.pooler.supabase.com:5432/postgres?sslmode=verify-full"
	for _, test := range []struct {
		project, dsn string
		valid        bool
	}{
		{ref, base, true},
		{ref, base + "&sslrootcert=/tmp/ca.crt", true},
		{"", base, false},
		{ref, "", false},
		{"zzzzzzzzzzzzzzzzzzzz", base, false},
		{ref, strings.Replace(base, "qbit_health", "postgres", 1), false},
		{ref, strings.Replace(base, "5432", "6543", 1), false},
		{ref, base + "&host=localhost", false},
		{ref, base + "&sslmode=disable", false},
		{ref, strings.Replace(base, "verify-full", "require", 1), false},
		{ref, "postgresql://localhost/db", false},
		{"", "postgresql://localhost/db?host=remote.example", false},
	} {
		t.Setenv("SUPABASE_PROJECT_REF", test.project)
		err := validateConnections(test.dsn, "")
		if (err == nil) != test.valid || (err != nil && strings.Contains(err.Error(), "fixture")) {
			t.Errorf("expected valid=%v and sanitized error", test.valid)
		}
	}
}
