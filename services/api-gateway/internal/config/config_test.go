package config

import "testing"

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
