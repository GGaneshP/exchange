# Phase 1 API

Base URL: `http://localhost:8080` (local development only).

| Method | Path | Behavior |
|---|---|---|
| GET | /health | 200 liveness |
| GET | /ready | 200 only when PostgreSQL and Redis both respond; otherwise 503 |
| GET | /api/v1/status | sandbox phase, synthetic market mode, execution false |
| GET | /api/v1/config/public | non-sensitive fixed configuration and disabled operational flags |
| GET | /api/v1/instruments | nine instrument catalog entries; synthetic reference price strings |
| OPTIONS | supported paths | 204 CORS preflight; no write methods |

No customer/admin credentials, tokens, balances, payments, execution, writes,
provider network calls, or external order endpoints exist. Unknown GET routes
return 404; all other methods except OPTIONS return 405.

Every request has a generated `X-Request-ID`; failures use
`{"error":"code","request_id":"…"}`. Responses are JSON and no-store.
CORS permits only exact configured origins; no wildcard/credentialed requests.
The development limiter is 120 requests per minute per peer address,
with a bounded map. It is not a distributed production abuse-control system.
Logs do not contain database URLs, request bodies or query strings.

```json
{"status":"ready","database":"ok","redis":"ok"}
```

Synthetic instrument sample (not a market quote):

```json
{"symbol":"BTC","name":"Bitcoin","segment":"crypto","provider":"binance","reference_price":"89240.00","currency":"USD","synthetic":true}
```

`paper_starting_balance` is a string preview. Public
`paper_trading_enabled:false` correctly means execution is not implemented
even though the example environment records future paper-mode intent.
