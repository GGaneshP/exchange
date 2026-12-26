// Package config validates the development-only runtime configuration.
package config

import (
	"context"
	"errors"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Config struct {
	Addr, RedisURL string
	Origins        []string
	Pool           *pgxpool.Config
}

func get(name, fallback string) string {
	if v, ok := os.LookupEnv(name); ok {
		return v
	}
	return fallback
}

func isLocal(host string) bool {
	return host == "localhost" || host == "127.0.0.1" || host == "::1" || host == "postgres" || host == "redis"
}

var projectRef = regexp.MustCompile("^[a-z0-9]{20}$")

// Use the session pooler with the dedicated health role. Never log the URL.
func validateDatabase(u *url.URL, ref string) error {
	options, err := url.ParseQuery(u.RawQuery)
	if err != nil || u.Fragment != "" {
		return errors.New("invalid database options")
	}
	for key, values := range options {
		if len(values) != 1 || (key != "sslmode" && key != "sslrootcert") {
			return errors.New("unsupported database option")
		}
	}
	host := strings.ToLower(u.Hostname())
	if !isLocal(host) && options.Get("sslmode") != "verify-full" {
		return errors.New("remote PostgreSQL requires sslmode=verify-full")
	}
	pooler := strings.HasSuffix(host, ".pooler.supabase.com")
	if ref != "" || pooler || strings.HasSuffix(host, ".supabase.co") {
		password, _ := u.User.Password()
		if !projectRef.MatchString(ref) || !pooler || strings.Contains(host, ",") ||
			u.Port() != "5432" || u.Path != "/postgres" || password == "" ||
			u.User.Username() != "qbit_health."+ref {
			return errors.New("expected project-scoped Supabase health role and session pooler")
		}
	}
	return nil
}

func validateConnections(databaseURL, redisURL string) error {
	ref := get("SUPABASE_PROJECT_REF", "")
	if ref != "" && databaseURL == "" {
		return errors.New("Supabase requires database configuration")
	}
	if databaseURL != "" {
		u, err := url.Parse(databaseURL)
		if err != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") || u.Hostname() == "" {
			return errors.New("DATABASE_URL must be a PostgreSQL URL")
		}
		if err := validateDatabase(u, ref); err != nil {
			return err
		}
	}
	return validateRedis(redisURL)
}

func validateRedis(redisURL string) error {
	if redisURL != "" {
		u, err := url.Parse(redisURL)
		if err != nil || (u.Scheme != "redis" && u.Scheme != "rediss") || u.Hostname() == "" {
			return errors.New("REDIS_URL must be a Redis URL")
		}
		if !isLocal(u.Hostname()) && u.Scheme != "rediss" {
			return errors.New("remote Redis requires TLS")
		}
	}
	return nil
}

const sessionHost = "aws-1-eu-central-1.pooler.supabase.com"

// Keep the runtime password out of the connection string and parser errors.
func databasePool(dsn, redisURL string) (*pgxpool.Config, error) {
	password := os.Getenv("DB_PASSWORD")
	ref := os.Getenv("SUPABASE_PROJECT_REF")
	if password != "" {
		if dsn != "" || !projectRef.MatchString(ref) {
			return nil, errors.New("DB_PASSWORD requires SUPABASE_PROJECT_REF and an empty DATABASE_URL")
		}
		dsn = "postgresql://postgres." + ref + "@" + sessionHost + ":5432/postgres?sslmode=verify-full"
		if err := validateRedis(redisURL); err != nil {
			return nil, err
		}
	} else if err := validateConnections(dsn, redisURL); err != nil {
		return nil, err
	}
	if dsn == "" {
		return nil, nil
	}
	pool, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, errors.New("invalid database configuration")
	}
	pool.MaxConns = 5
	pool.ConnConfig.ConnectTimeout = 3 * time.Second
	if password != "" {
		c := pool.ConnConfig
		if c.Host != sessionHost || c.Port != 5432 || c.Database != "postgres" || c.User != "postgres."+ref ||
			c.TLSConfig == nil || c.TLSConfig.InsecureSkipVerify || c.TLSConfig.ServerName != sessionHost || len(c.Fallbacks) != 0 {
			return nil, errors.New("invalid shared pooler configuration")
		}
		c.Password = password
		pool.AfterConnect = func(ctx context.Context, conn *pgx.Conn) error {
			_, err := conn.Exec(ctx, "SET default_transaction_read_only = on")
			return err
		}
	}
	return pool, nil
}

func Load() (Config, error) {
	// A flag can disable the preview, but cannot enable any live operation.
	for _, name := range []string{
		"QBIT_REAL_MONEY_ENABLED", "LIVE_TRADING_ENABLED", "REAL_DEPOSITS_ENABLED",
		"REAL_WITHDRAWALS_ENABLED", "EXTERNAL_ORDER_ROUTING_ENABLED",
		"OPTIONS_TRADING_ENABLED", "OPTION_CHAIN_ENABLED",
		"BINANCE_ENABLED", "UPSTOX_ENABLED", "AI_ENABLED", "OTP_ENABLED",
	} {
		if strings.ToLower(strings.TrimSpace(get(name, "false"))) != "false" {
			return Config{}, errors.New(name + " must be false during Phase 1")
		}
	}
	if get("QBIT_MODE", "sandbox") != "sandbox" || get("MARKET_DATA_MODE", "synthetic") != "synthetic" ||
		get("APP_ENV", "development") != "development" {
		return Config{}, errors.New("Phase 1 supports development sandbox with synthetic data only")
	}
	databaseURL, redisURL := get("DATABASE_URL", ""), get("REDIS_URL", "redis://localhost:6379")
	pool, err := databasePool(databaseURL, redisURL)
	if err != nil {
		return Config{}, err
	}
	return Config{
		Addr:     get("HTTP_ADDR", ":8080"),
		Pool:     pool,
		RedisURL: redisURL,
		Origins:  strings.Split(get("CORS_ORIGINS", "http://localhost:3000,http://localhost:3001,http://localhost:3002"), ","),
	}, nil
}
