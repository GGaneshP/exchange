package config

import (
	"context"
	"crypto/tls"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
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
	t.Setenv("DB_PASSWORD", "")
	t.Setenv("SUPABASE_PROJECT_REF", "")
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

func TestSharedSessionPassword(t *testing.T) {
	const ref = "abcdefghijklmnopqrst"
	const fixture = "test@:/?%# +"
	t.Setenv("SUPABASE_PROJECT_REF", ref)
	t.Setenv("DB_PASSWORD", fixture)
	t.Setenv("DATABASE_URL", "")
	t.Setenv("REDIS_URL", "redis://localhost:6379")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	pool := cfg.Pool
	c := pool.ConnConfig
	if c.Password != fixture || strings.Contains(pool.ConnString(), "test") || c.User != "postgres."+ref || c.Host != sessionHost ||
		c.Port != 5432 || c.Database != "postgres" || pool.MaxConns != 5 || pool.AfterConnect == nil ||
		c.TLSConfig == nil || c.TLSConfig.InsecureSkipVerify || c.TLSConfig.ServerName != sessionHost || len(c.Fallbacks) > 0 {
		t.Fatal("unexpected session pool settings")
	}
	for _, pair := range [][2]string{{"DB_PASSWORD", ""}, {"SUPABASE_PROJECT_REF", ""}, {"SUPABASE_PROJECT_REF", "invalid@host"}, {"DATABASE_URL", "postgresql://localhost/db"}, {"REDIS_URL", "redis://remote.example"}} {
		t.Run(pair[0], func(t *testing.T) {
			t.Setenv(pair[0], pair[1])
			if _, err := Load(); err == nil || strings.Contains(err.Error(), fixture) {
				t.Fatal("invalid settings accepted or password exposed")
			}
		})
	}
}

// Opt-in only. Never print pgx connection errors or server details.
func TestDatabasePoolReuse(t *testing.T) {
	if os.Getenv("QBIT_VERIFY_POOL") != "1" {
		t.Skip("requires a development database")
	}
	cfg, err := Load()
	if err != nil || cfg.Pool == nil {
		t.Fatal("database configuration unavailable")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	pool, err := pgxpool.NewWithConfig(ctx, cfg.Pool)
	if err != nil {
		t.Fatal("pool creation failed")
	}
	defer pool.Close()
	for i := 0; i < 2; i++ {
		conn, err := pool.Acquire(ctx)
		if err != nil {
			t.Fatal("database connection failed")
		}
		pg := conn.Conn().PgConn()
		state := pg.Conn()
		var readOnly string
		err = conn.QueryRow(ctx, "SHOW transaction_read_only").Scan(&readOnly)
		conn.Release()
		if err != nil || readOnly != "on" {
			t.Fatal("read-only session check failed")
		}
		if os.Getenv("DB_PASSWORD") != "" {
			tlsConn, ok := state.(*tls.Conn)
			if !ok || len(tlsConn.ConnectionState().VerifiedChains) == 0 {
				t.Fatal("TLS verification missing")
			}
		}
	}
	if pool.Stat().NewConnsCount() != 1 || pool.Stat().AcquireCount() != 2 {
		t.Fatal("expected both acquisitions to reuse one session")
	}
}
