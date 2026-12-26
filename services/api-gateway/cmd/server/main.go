package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/GGaneshP/exchange/services/api-gateway/internal/config"
	"github.com/GGaneshP/exchange/services/api-gateway/internal/httpapi"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	cfg, err := config.Load()
	if err != nil {
		logger.Error("invalid configuration", "reason", err.Error())
		os.Exit(1)
	}
	ctx := context.Background()
	var deps httpapi.Dependencies
	if cfg.DatabaseURL != "" {
		poolCfg, err := pgxpool.ParseConfig(cfg.DatabaseURL)
		if err != nil {
			logger.Error("invalid database configuration")
			os.Exit(1)
		}
		poolCfg.MaxConns = 5
		poolCfg.ConnConfig.ConnectTimeout = 3 * time.Second
		pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
		if err != nil {
			logger.Error("database pool initialization failed")
			os.Exit(1)
		}
		defer pool.Close()
		deps.Database = pool.Ping
	}
	if cfg.RedisURL != "" {
		opts, err := redis.ParseURL(cfg.RedisURL)
		if err != nil {
			logger.Error("invalid redis configuration")
			os.Exit(1)
		}
		opts.PoolSize = 5
		opts.DialTimeout = 2 * time.Second
		opts.ReadTimeout = 2 * time.Second
		opts.WriteTimeout = 2 * time.Second
		client := redis.NewClient(opts)
		defer client.Close()
		deps.Redis = func(ctx context.Context) error { return client.Ping(ctx).Err() }
	}
	api := httpapi.New(deps, cfg.Origins, logger)
	server := &http.Server{Addr: cfg.Addr, Handler: api, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 10 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 32 << 10}
	stop, done := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer done()
	errCh := make(chan error, 1)
	go func() { logger.Info("sandbox API listening"); errCh <- server.ListenAndServe() }()
	select {
	case err := <-errCh:
		if !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server stopped unexpectedly")
			os.Exit(1)
		}
	case <-stop.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdown); err != nil {
			logger.Error("graceful shutdown timed out")
		}
	}
}
