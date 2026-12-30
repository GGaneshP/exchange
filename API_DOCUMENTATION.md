# Phase 2 account API

[OpenAPI 3.1 specification](docs/openapi.json) covers the account routes. Every mutation requires X-Qbit set to 1 and JSON where a body is needed. Browsers must include credentials and use a configured origin. Native account requests carry a Supabase bearer token. Auth responses never include session tokens in JSON. Registration, resend and forgot-password return generic 202 acknowledgements. Successful reads return JSON objects, with collections in items. Admin operations require AAL2 and current grants. See [session design](docs/AUTHENTICATION.md).

Profile images are base64 PNG or JPEG input up to 512 KB and 512 pixels per side. The server re-encodes as PNG with a 130000-byte output cap. KYC accepts only demo-pass or demo-review and review reasons incomplete or mismatch. No free-form document upload exists.

# Phase 1 API

Base URL: `http://localhost:8080` (local development only).

| Method | Path | Behavior |
|---|---|---|
| GET | /health | 200 liveness |
| GET | /ready | 200 only when PostgreSQL and Redis both respond; otherwise 503 |
| GET | /api/v1/status | sandbox phase, synthetic market mode, execution false |
| GET | /api/v1/config/public | non-sensitive fixed configuration and disabled operational flags |
| GET | /api/v1/instruments | nine instrument catalog entries; synthetic reference price strings |
| OPTIONS | supported paths | 204 CORS preflight |

The Phase 1 financial write lock remains in place. Account routes above are handled separately.

Every request has a generated `X-Request-ID`; failures use
`{"error":"code","request_id":"…"}`. Responses are JSON and no-store.
CORS permits only exact configured origins; credentialed requests are allowed without wildcards.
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

The public configuration field `authentication_available` indicates that a gateway account handler was configured. Use a real authentication flow to check provider connectivity. The six financial and options flags remain false.
