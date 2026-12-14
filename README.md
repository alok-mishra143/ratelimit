# Distributed Rate Limiter in Go

![Distributed Rate Limiter architecture](ratelimiter-clean.png)

An HTTP rate-limiting middleware backed by Redis. Different routes use
different limiting algorithms, but all decisions are made atomically in
Redis via Lua scripts — so limits stay correct across goroutines and
across server instances sharing the same Redis.

## Algorithms

| Route      | Algorithm     | Limit                  | How it works in Redis                      |
| ---------- | ------------- | ---------------------- | ------------------------------------------ |
| `GET /api/f` | Fixed window  | 5 requests / minute    | `INCR` counter with a TTL set on first hit |
| `GET /api/s` | Sliding window | 5 requests / minute   | Sorted set of timestamps; entries older than the trailing 60s are dropped |
| `GET /api/t` | Token bucket  | Capacity 5, refill 1/min | Hash of remaining tokens + last refill; refills 1 token per minute up to capacity |

The limits above are configured where the limiters are created in
`cmd/server/main.go`.

## Endpoints

| Route        | Limited | Description                          |
| ------------ | ------- | ------------------------------------ |
| `GET /health` | No      | Returns `ok`                         |
| `GET /`       | No      | Lists the available routes           |
| `GET /api/f`  | Yes     | Fixed-window rate limiter            |
| `GET /api/s`  | Yes     | Sliding-window rate limiter          |
| `GET /api/t`  | Yes     | Token-bucket rate limiter            |

## How the middleware works

For every request to a limited route, `internal/middleware.RateLimit`:

1. Keys the limit by client IP (`<prefix>:<route>:<ip>`).
2. Calls the limiter's `Allow(ctx, key)` — implemented as an atomic Lua script in Redis.
3. Sets response headers:
   - `X-RateLimit-Limit` — configured limit
   - `X-RateLimit-Remaining` — requests remaining in the current window/bucket
   - `X-RateLimit-Reset` — window reset time (Unix seconds)
4. If the limit is exceeded, responds `429 Too Many Requests` with a
   `Retry-After` header (seconds until reset, minimum 1).
5. **Fails open:** if Redis errors, the request is served normally
   instead of being blocked.

## Requirements

- Go (see `go.mod` for the exact version)
- A Redis instance reachable at `REDIS_URL`

## Configuration

Copy the example env file and fill it in:

```bash
cp .env.example .env
```

| Variable      | Required | Default | Description                          |
| ------------- | -------- | ------- | ------------------------------------ |
| `REDIS_URL`   | Yes      | —       | Redis URL, e.g. `redis://localhost:6379/0` (use `rediss://` for TLS) |
| `SERVER_PORT` | No       | `8080`  | Port the HTTP server listens on      |

The server exits on startup if `REDIS_URL` is unset or Redis cannot be reached.

## Running

```bash
make run        # go run ./cmd/server (loads .env)
```

Or build a binary:

```bash
make build      # builds bin/server
./bin/server
```

Then try it:

```bash
curl -i http://localhost:8080/health

# 5 requests are allowed, the 6th is rejected with 429:
for i in 1 2 3 4 5 6; do
  curl -s -o /dev/null -w "%{http_code}\n" http://localhost:8080/api/f
done
```

## Project structure

```
.
├── cmd/server/main.go            # wiring: routes + one limiter per route
├── internal/
│   ├── config/config.go          # loads REDIS_URL / SERVER_PORT from .env
│   ├── limiter/
│   │   ├── limiter.go            # Limiter interface + Result
│   │   ├── fixed_window.go       # fixed window (Lua INCR + TTL)
│   │   ├── sliding_window.go     # sliding window (Lua sorted set)
│   │   └── token_bucket.go       # token bucket (Lua hash)
│   ├── middleware/ratelimit.go   # HTTP middleware: headers, 429, fail-open
│   └── redis/client.go           # go-redis client from REDIS_URL (pool 10)
├── .env.example
├── Makefile
└── go.mod
```

## Development

```bash
make test   # go test ./...
make vet    # go vet ./...
make fmt    # gofmt -w cmd internal
make tidy   # go mod tidy
make clean  # remove bin/
```

## Notes

- Clients are identified by the IP in `RemoteAddr`. Behind a reverse
  proxy that will be the proxy's IP — `X-Forwarded-For` is not trusted
  or used.
- All limiter state lives in Redis with TTLs, so idle keys clean
  themselves up.
