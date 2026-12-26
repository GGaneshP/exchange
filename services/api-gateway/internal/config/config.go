// Package config validates the development-only runtime configuration.
package config

import (
	"errors"
	"net/url"
	"os"
	"strings"
)

type Config struct {
	Addr, DatabaseURL, RedisURL string
	Origins                     []string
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

func validateConnections(databaseURL, redisURL string) error {
	if databaseURL != "" {
		u, err := url.Parse(databaseURL)
		if err != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") || u.Hostname() == "" {
			return errors.New("DATABASE_URL must be a PostgreSQL URL")
		}
		if !isLocal(u.Hostname()) && u.Query().Get("sslmode") != "verify-full" {
			return errors.New("remote PostgreSQL requires sslmode=verify-full")
		}
	}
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
	if err := validateConnections(databaseURL, redisURL); err != nil {
		return Config{}, err
	}
	return Config{
		Addr:        get("HTTP_ADDR", ":8080"),
		DatabaseURL: databaseURL,
		RedisURL:    redisURL,
		Origins:     strings.Split(get("CORS_ORIGINS", "http://localhost:3000,http://localhost:3001,http://localhost:3002"), ","),
	}, nil
}
