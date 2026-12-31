# Phase 3 read-only market service

The Go entry point is in services/api-gateway/cmd/market. Run a single instance per Redis database. It binds only to 127.0.0.1:8095, accepts browser connections from http://localhost:3001 and has no account or order routes. Keep the account gateway's synthetic mode and execution locks unchanged.

## Private development

Start a local Redis instance. From services/api-gateway run `go run ./cmd/market` with REDIS_URL set privately if the default loopback port 6379 is unsuitable. Supply UPSTOX_ACCESS_TOKEN only through the service's secret environment if authorized. Missing credentials leave commodities offline. Restart after rotating a token.

From apps/trading-web run `NEXT_PUBLIC_MARKET_SOCKET=ws://127.0.0.1:8095/markets pnpm dev` in a POSIX shell. Open http://localhost:3001 in that same environment. The public setting contains only the endpoint. For a build, set it before building. Without the setting the original demo chart remains active. This loopback recipe does not expose a private Cloud service to an external phone.

## Data contract

GET /markets/{symbol} upgrades to a WebSocket. Each second the server sends one JSON snapshot containing Symbol, Provider, Contract, Expires, Updated, DepthAt, State, Candles and Depth. Timestamps are Unix milliseconds except candle Time in Unix seconds. Prices and volumes are decimal strings. Treat missing depth as unavailable. Only live frames qualify as current chart data. Never use for execution.

- Binance spot USDT pairs for BTC, ETH, XRP, BNB and SOL use combined one-minute klines and top five levels with REST history.
- Upstox V3 full market feed uses MCX_FO futures only. The nearest unexpired GOLD, SILVER, CRUDEOIL and NATURALGAS contracts are selected from the instrument master. Discovery repeats at expiry, reconnect and at least every six hours while connected. Contract changes clear prior bars. Intraday REST history, I1 bars and five levels are supported. The Upstox timings API gates subscriptions using the Indian trading date and MCX windows, including delayed openings. An unavailable calendar pauses new connections. Segment events can close the feed within a scheduled window. Sparse trades can leave the display stale even during an open session.
- Redis stores up to 120 one-minute candles per symbol under qbit:market:v1: with a two-minute TTL. A restart validates cached candles and never restores live status. A Redis outage after startup leaves in-memory distribution running. Provider frames become stale after 15 seconds. Browser disconnects hide the current price. The historical window may have gaps during outages.
- Local integration tests use QBIT_TEST_REDIS=127.0.0.1:6379 with a disposable Redis database 14. No provider token is required for tests.

Only the trading chart uses the optional provider feed. Catalog and watchlist values are labelled demo. Public redistribution is disabled pending licensing review. No Phase 4 work.

### Provider verification

Run from services/api-gateway. The public check uses historical timing responses and replays expiry against the current catalog. The private check requires an authorized server-side UPSTOX_ACCESS_TOKEN during an open MCX session. It waits up to 90 seconds for a fresh candle. Neither check submits orders.

```sh
QBIT_PUBLIC_MCX_CHECK=1 go test -count=1 -run '^TestPublicMCX$' ./internal/market
QBIT_LIVE_MCX_CHECK=1 go test -count=1 -run '^TestAuthorizedMCX$' ./internal/market
```
