# Laravel Go on Cloudflare Workers

Not deployed: the build is about 9.0 MB gzipped, over the Workers Free plan's 3 MB limit. It ran on a Paid account for the measurements below, then was taken down.

A small [Laravel Go](https://laravel.com/blog/introducing-laravel-for-go) application served by a Cloudflare Worker through [workers-go](https://github.com/syumai/workers-go), the community Go runtime for Workers. It is the Go twin of [laravel-rust-workers-demo](https://github.com/packstub/laravel-rust-workers-demo): same routes, same guestbook, same hourly reset.

A Laravel Go application is an `http.Handler`, and workers-go serves an `http.Handler`, so the Worker is `laravel.New(...)` handed to `workers.ServeNonBlock`. The framework needs a small patch to build for `GOOS=js GOARCH=wasm` and to fit the Workers size limit (below).

## What works

- Routes, route parameters, closures and handler packages (`routes/`, `handlers/`)
- `html/template` views with a layout, embedded in the binary (a Worker has no filesystem)
- The web middleware stack: encrypted cookie sessions, CSRF (419 without a token), flashed status messages
- API routes, JSON, validated input with `r.Validate[T]()` (a redirect with errors and old input for forms, 422 JSON for API clients)
- The health route `/up`, framework 404 pages (HTML and JSON)
- A guestbook at `/guestbook` stored in Cloudflare D1 **through Laravel's own models and query builder** (`model.Query`, `model.Create`, `db.Table(...).Delete`), via a small D1 driver (`d1/`)
- An hourly cron trigger that wipes the guestbook and puts the sample entries back

Not on Workers: Redis, queues and workers, the scheduler, processes, local disks, mail over SMTP, OTLP tracing, `serve`. D1 has no transactions, so `db.Transaction` fails.

## Run it

You need Go 1.27+ and Node.

```sh
npm install
npx wrangler d1 migrations apply DB --local
printf "APP_KEY=base64:%s\nAPP_URL=http://localhost:8787\n" "$(openssl rand -base64 32)" > .dev.vars
npm run dev   # http://localhost:8787, builds first
```

Run the cron by hand with `curl "http://localhost:8787/__scheduled?cron=0+*+*+*+*"`.

Deploy:

```sh
npx wrangler d1 create laravel-go-workers-demo   # put its id in wrangler.toml
npx wrangler d1 migrations apply DB --remote
npx wrangler secret put APP_KEY   # base64:… as above
npx wrangler deploy
```

The build is about 9.0 MB gzipped. That is over the Workers Free plan's 3 MB limit and under the Paid plan's 10 MB, so this demo needs a Workers Paid account.

## How it fits together

| File | What |
| --- | --- |
| `main.go` | The Worker: copies the Worker's vars into the environment, builds the application on the first request or cron run, serves it with workers-go, and runs `guestbook.Reset` on the cron trigger |
| `bootstrap/app.go` | `laravel.Options`: routes, embedded views, the D1 driver |
| `d1/driver.go` | A Laravel `db.Driver` for `DATABASE_URL=d1://DB` (the binding's name) over workers-go's D1 connector, with the SQLite dialect. It writes times as SQLite text and reads `*_at` columns back as times |
| `guestbook/`, `models/entry.go` | The entries: a model and three queries |
| `handlers/`, `resources/views/` | The pages, the form's `StoreEntry` rules and the redirect with a flash message |
| `migrations/` | The D1 schema (`wrangler d1 migrations apply`) |
| `patches/`, `scripts/framework.sh` | The framework patch; the build copies `go.laravel.com` v0.2.0 into `.framework/` and applies it (`replace` in `go.mod`) |

### The patch, in short

`patches/go.laravel.com-v0.2.0-js-wasm.patch`, over [laravel/go-framework](https://github.com/laravel/go-framework) v0.2.0. The framework's tests for the packages it touches still pass on native builds.

- `process`: a `js`/`wasip1` file that refuses to signal processes (only unix and windows existed, so the package didn't compile)
- `.env` and maintenance mode: a file read that fails with "not implemented" counts as no file. Before, a missing `.env` stopped the app, and the unreadable `down` file put every request in maintenance mode (503)
- Size: the OTLP exporter (protobuf) is left out on `js`, and so is every reference to go-redis's concrete clients. `html/template` calls methods by name, so the linker keeps every exported method of every reachable type, and go-redis's `UniversalClient` reached hundreds of Redis commands. On `js` the Redis `Client` is go-redis's `Cmdable`, and a cluster flush lives behind a build tag. The build goes from 12.3 MB to 9.0 MB gzipped

## Compared with the Rust demo

Measured on 2026-12-04, from one client in Moldova to the nearest Cloudflare location, with server-side CPU and wall times taken from `wrangler tail`. Both Workers ran the same routes on the same Paid account.

| | Laravel Rust | Laravel Go |
| --- | --- | --- |
| Upload, raw | 6.9 MB | 41.8 MB |
| Upload, gzipped (the limit counts this) | **2.7 MB**, fits Free | **9.0 MB**, Paid only |
| Cold start, first request CPU | 33–107 ms | 133–253 ms |
| Warm `/greeting`, server CPU p50 | 2 ms | 52 ms |
| Warm `/guestbook` (D1 read), server CPU p50 | 2 ms | 64 ms |
| Warm, client latency p50 (`/greeting`) | 29 ms | 87 ms |
| 25 concurrent, `/greeting` | 759 req/s, no errors | 229 req/s, no errors |
| 25 concurrent, `/guestbook` | 438 req/s, no errors | 123 req/s, 3% 503 (isolates over 128 MB) |

Most of Go's per-request CPU is not Laravel. A bare `net/http` handler in the same Worker, with Laravel skipped, took about as long (22–55 ms). Laravel Go itself added about 3 ms locally. That leaves the Go runtime on `js/wasm` and the workers-go bridge (goroutines woken through JavaScript promises, the response streamed through an `io.Pipe`) running a 40 MB module. Under concurrency a few Go isolates went over the 128 MB memory limit (`exceededMemory` in the tail); the Rust Worker had none.

## License

MIT. Laravel Go and workers-go are MIT as well.
