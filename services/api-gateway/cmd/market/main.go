// Separate loopback-only, read-only market data process for the trading preview.
package main

import (
	"context"
	"github.com/GGaneshP/exchange/services/api-gateway/internal/market"
	"github.com/redis/go-redis/v9"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	addr := os.Getenv("REDIS_URL")
	if addr == "" {
		addr = "redis://127.0.0.1:6379"
	}
	opt, e := redis.ParseURL(addr)
	if e != nil {
		log.Fatal("invalid Redis configuration")
	}
	opt.MaxRetries = -1
	opt.DialTimeout = 300 * time.Millisecond
	opt.ReadTimeout = 300 * time.Millisecond
	opt.WriteTimeout = 300 * time.Millisecond
	cache := redis.NewClient(opt)
	defer cache.Close()
	if cache.Ping(ctx).Err() != nil {
		log.Fatal("market cache unavailable")
	}
	desk := market.NewDesk(cache)
	go desk.Run(ctx, os.Getenv("UPSTOX_ACCESS_TOKEN"))
	server := http.Server{Addr: "127.0.0.1:8095", Handler: desk.Handler("http://localhost:3001"), ReadHeaderTimeout: 5 * time.Second}
	go func() { <-ctx.Done(); server.Close() }()
	if e := server.ListenAndServe(); e != nil && e != http.ErrServerClosed {
		log.Fatal("market listener unavailable")
	}
}
