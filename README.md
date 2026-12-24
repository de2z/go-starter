# go-starter

![CI](https://github.com/de2z/go-starter/actions/workflows/ci.yml/badge.svg)
![Go](https://img.shields.io/github/go-mod/go-version/de2z/go-starter)
![License](https://img.shields.io/badge/license-MIT-blue)

A production-minded Go API starter with a **framework-agnostic core**. Config, logging, graceful shutdown, health checks, response format, database and migrations are wired up and tested. You start writing features instead of plumbing.

It ships with two HTTP templates, [Gin](https://github.com/gin-gonic/gin) and [Chi](https://github.com/go-chi/chi). Both are built on the same `core/` packages and behave identically: the same JSON format, request IDs, log lines, health checks and error handling. The `core/` packages do not import any HTTP framework.

Use the `gostarter` CLI to create your own project from either template:

```bash
go install github.com/de2z/go-starter/cmd/gostarter@latest
gostarter new -module github.com/you/shop -template chi shop
```

## Features

- **Config from environment**: validated on startup. All errors are reported at once (`errors.Join`). Defaults are safe for production, and required secrets have no default.
- **Structured logging**: `log/slog`, JSON in production and text in development, with one log line per request (method, route, status, duration, bytes). The level follows the status: `INFO` / `WARN` (4xx) / `ERROR` (5xx).
- **Request ID**: an incoming `X-Request-ID` is reused if it is valid, otherwise a new one is generated. The same ID appears in the response header, the error body and the logs.
- **Graceful shutdown**: on SIGINT/SIGTERM the server marks itself not ready, waits a configurable drain delay, lets in-flight requests finish within a timeout, and only then closes the database pool.
- **Health checks**: `/healthz` (liveness) and `/readyz` (readiness: shutdown state plus a database ping with a timeout).
- **Consistent JSON responses**: `{"data": ...}` or `{"error": {...}}` everywhere, including unknown routes (404) and recovered panics (500).
- **Two templates, one core**: pick Gin or Chi with `TEMPLATE=gin|chi`. Framework code stays in `templates/<framework>/`.
- **PostgreSQL**: `pgxpool` with a connection check on startup, a local database via Docker Compose, and SQL migrations with [goose](https://github.com/pressly/goose).
- **Docker**: multi-stage build into a ~19 MB distroless image that runs as non-root. Graceful shutdown also works inside the container.
- **Tooling**: Makefile, golangci-lint v2, and GitHub Actions CI that runs lint, migrations (up → reset → up) and the tests with `-race` against a real Postgres.
- **Project generator**: `gostarter new` writes a clean project with only the chosen template, your module path in every import, and your project name in the config, `.env.example` and CI.

## Create a new project

Install the CLI once:

```bash
go install github.com/de2z/go-starter/cmd/gostarter@latest
```

This puts `gostarter` in `$(go env GOPATH)/bin`, so make sure that directory is on your `PATH`. The starter files are embedded in the binary, so the CLI needs no network access or git when it runs.

Then create a project:

```bash
gostarter new -module github.com/you/shop -template chi shop
cd shop
cp .env.example .env
make db-up
make run
```

| Flag / argument | Default | Description |
|---|---|---|
| `-module` | **required** | Go module path of the new project |
| `-template` | `gin` | `gin` or `chi` |
| `<name>` | **required** | Target directory. Its last element is the project name: lowercase letters, digits and `-` |

Flags must come **before** the name (`gostarter new -template chi shop`, not `gostarter new shop -template chi`). This is how Go's standard `flag` package parses arguments.

What the generated project gets:

- `cmd/api/` and `internal/` from the chosen template, `core/` unchanged. There is no `templates/` directory and no code from the other template.
- Every import rewritten from `github.com/de2z/go-starter/...` to your module path, and `go.mod` renamed.
- A Makefile, Dockerfile and `compose.yaml` that build `./cmd/api` directly, without the `TEMPLATE` switch.
- Your project name as the default `APP_NAME`, and as `DB_NAME` with `-` turned into `_` (`my-shop` → `my_shop`), in `core/config`, `.env.example` and the CI workflow.
- An empty `migrations/` folder: the starter's example migration is not copied, and the CI migration steps are skipped until the first `.sql` file exists.
- Its own short `README.md`.

The target directory must not exist or must be empty. The generator never overwrites files. The other template's dependencies are still listed in `go.mod`. They don't affect the build, and `go mod tidy` removes them.

## Quick start

### Prerequisites

- Go 1.27+
- Docker (with Compose)
- `make` (works from PowerShell or Git Bash)
- goose: `go install github.com/pressly/goose/v3/cmd/goose@latest`
- golangci-lint v2 (optional, for `make lint`): see the [install docs](https://golangci-lint.run/welcome/install/)

### Run

```bash
git clone https://github.com/de2z/go-starter.git
cd go-starter

cp .env.example .env    # development values (text logs, sslmode=disable)
make db-up              # start PostgreSQL
make migrate-up         # apply migrations
make run                # start the API on :9090 (Gin template)
make run TEMPLATE=chi   # or the Chi template
```

Check that it is up:

```bash
curl localhost:9090/healthz
# {"data":{"status":"healthy"}}

curl localhost:9090/readyz
# {"data":{"status":"ready"}}
```

### Run everything in Docker

```bash
cp .env.example .env
make up             # build the API image and start API + PostgreSQL
make migrate-up     # migrations run from the host through the exposed port
curl localhost:9090/readyz
```

The image is built from the Gin template by default. To build the Chi template, pass `TEMPLATE` (Compose forwards it to the Dockerfile as a build argument):

```bash
make up TEMPLATE=chi
```

Inside Compose, the API reaches the database by its service name (`DB_HOST=postgres`). This overrides the `localhost` value from `.env`. The API container waits until PostgreSQL passes its healthcheck before it starts.

## Configuration

All settings come from environment variables. A `.env` file is loaded if it exists. Real environment variables take precedence over it.

The defaults below are meant for **production** (JSON logs, `info` level, TLS to the database). `.env.example` overrides them for local development.

| Variable | Default | Description |
|---|---|---|
| `APP_NAME` | `go-starter` | Added to every log line |
| `APP_ENV` | `development` | `development`, `staging` or `production`. In the Gin template, anything other than `development` enables release mode |
| `HTTP_PORT` | `8080` | Port to listen on (1–65535) |
| `HTTP_READ_TIMEOUT` | `10s` | Max time to read the whole request |
| `HTTP_WRITE_TIMEOUT` | `10s` | Max time to write the response |
| `HTTP_READ_HEADER_TIMEOUT` | `10s` | Max time to read request headers |
| `HTTP_IDLE_TIMEOUT` | `60s` | Keep-alive idle timeout |
| `HTTP_MAX_HEADER_BYTES` | `1048576` | Max request header size |
| `HTTP_TRUSTED_PROXIES` | _(none)_ | Gin only: comma-separated proxy IPs/CIDRs trusted for client IP headers. The Chi template ignores it (see [Gin vs Chi](#gin-vs-chi)) |
| `SHUTDOWN_TIMEOUT` | `15s` | Time allowed for in-flight requests to finish |
| `SHUTDOWN_HARD_PERIOD` | `5s` | Extra wait after a forced shutdown |
| `SHUTDOWN_DRAIN_DELAY` | `0s` | Wait between "not ready" and stopping the listener (set to a few seconds behind a load balancer) |
| `LOG_LEVEL` | `info` | `debug`, `info`, `warn`, `error` |
| `LOG_FORMAT` | `json` | `json` or `text` |
| `DB_HOST` | `localhost` | PostgreSQL host |
| `DB_PORT` | `5432` | PostgreSQL port |
| `DB_NAME` | `go_starter` | Database name |
| `DB_USERNAME` | **required** | Database user |
| `DB_PASSWORD` | **required** | Database password |
| `DB_SSLMODE` | `require` | `disable`, `require`, `verify-ca`, `verify-full` |
| `DB_MAX_CONNS` | `10` | Max connections in the pool (≥ 1) |
| `DB_CONNECT_TIMEOUT` | `5s` | Timeout for connecting and for the startup ping |

## Make commands

| Command | Description |
|---|---|
| `make run` | Run the API (add `TEMPLATE=chi` for the Chi template; default `gin`) |
| `make build` | Build the binary to `bin/api` (also accepts `TEMPLATE`) |
| `make test` | Run all tests (database integration tests run when `.env` has DB credentials) |
| `make vet` | Run `go vet` |
| `make lint` | Run golangci-lint |
| `make tidy` | Run `go mod tidy` |
| `make db-up` | Start PostgreSQL only (use with `make run` for local development) |
| `make up` | Build the image and start API + PostgreSQL in Docker |
| `make db-down` | Stop all containers (data is kept in a volume) |
| `make docker-build` | Build the API image as `go-starter:<template>` (e.g. `go-starter:gin`) |
| `make migrate-status` | Show migration status |
| `make migrate-up` / `make migrate-down` | Apply all / roll back the last migration |
| `make migrate-create name=add_users` | Create a new numbered SQL migration |

## Project structure

```text
.
├── core/                     # framework-agnostic, no HTTP framework imports
│   ├── config/               # load + validate env config
│   ├── database/             # pgxpool connection with startup ping
│   ├── httpserver/           # http.Server with graceful shutdown
│   ├── logger/               # slog setup (json/text) + log level per status
│   ├── requestid/            # generate, validate and carry request IDs in context
│   └── response/             # response envelope + error codes
├── templates/
│   ├── gin/
│   │   ├── cmd/api/          # main: config, database, server lifecycle
│   │   └── internal/
│   │       ├── app/          # wiring: features (modules) and workers
│   │       ├── handler/      # HTTP handlers (health)
│   │       ├── middleware/   # request ID, request logging
│   │       ├── respond/      # Gin helpers that write the standard response
│   │       └── router/       # middleware, 404, 405, panic recovery, feature modules
│   └── chi/                  # same layout, plain net/http handlers
│       ├── cmd/api/
│       └── internal/
│           ├── app/          # wiring: features (modules) and workers
│           ├── handler/
│           ├── middleware/   # request ID, request logging, JSON panic recoverer
│           ├── respond/
│           └── router/       # middleware, 404, 405, panic recovery, feature modules
├── cmd/
│   ├── gostarter/            # the CLI: parses arguments, prints next steps
│   └── internal/generator/   # validation, path mapping, import rewriting, build-file fixups
├── starter.go                # //go:embed of the files a new project gets (an explicit allowlist)
├── migrations/               # goose SQL migrations
├── compose.yaml              # PostgreSQL + API services
├── Dockerfile                # multi-stage build → distroless image
├── Makefile
└── .github/workflows/ci.yml
```

**The rule:** code in `core/` must not import Gin, Chi or any other HTTP framework. Everything framework-specific lives in `templates/<framework>/`. A new framework template only needs its own router, middleware and `respond` helpers. Logic that doesn't depend on the framework (request ID validation, log level per status, the response envelope) lives in `core/` and is shared by both templates.

**Adding a feature:** a feature lives in `internal/<feature>/` and exposes `RegisterRoutes`. It is registered once in `internal/app/app.go`. The router only knows the `Module` interface, so adding a feature never changes `main.go`, the router or the router tests. The generated project's README describes the folder layout.

### Gin vs Chi

Both templates expose the same endpoints and produce the same responses and logs. The differences:

| | Gin | Chi |
|---|---|---|
| Handlers | `func(c *gin.Context)` | standard `http.HandlerFunc` |
| Wrong method on a known path (`POST /healthz`) | 405 `method_not_allowed` | 405 `method_not_allowed` |
| Client IP in logs | `c.ClientIP()`, honours `HTTP_TRUSTED_PROXIES` | `r.RemoteAddr` (the direct peer) |
| Panic recovery | `gin.CustomRecovery` | own `Recoverer` middleware (JSON body; re-panics `http.ErrAbortHandler`) |

Chi has no trusted-proxy setting, and `chi/middleware.RealIP` trusts `X-Forwarded-For` from any client, which lets clients spoof their IP. So the Chi template logs `r.RemoteAddr`. If you deploy it behind a proxy, add IP extraction that only trusts your proxy's addresses.

## API conventions

### Response format

Success:

```json
{ "data": { "status": "ready" } }
```

Error:

```json
{
  "error": {
    "code": "not_found",
    "message": "route not found",
    "request_id": "K7QXJ2M4..."
  }
}
```

Clients should branch on `code`, not on `message`. The message is for humans and may change.

| Code | HTTP status | When |
|---|---|---|
| `bad_request` | 400 | Invalid input |
| `not_found` | 404 | Unknown route or missing resource |
| `method_not_allowed` | 405 | Known path, wrong HTTP method |
| `internal_error` | 500 | Unexpected error or recovered panic |
| `service_unavailable` | 503 | Shutting down, or the database is unreachable |

### Request ID

Send `X-Request-ID` (1–64 chars of `A-Z a-z 0-9 . _ -`) to trace a request end to end. Invalid or missing IDs are replaced with a generated one. The ID is returned in the `X-Request-ID` header and in every error body, and it is logged as `request_id`.

## Design decisions

- **Liveness does not check the database; readiness does.** A failed liveness probe restarts the container. If the database goes down, restarting every API pod doesn't help and only causes a restart loop. Readiness only takes the pod out of the load balancer until the database is back.
- **Readiness turns 503 before the server stops.** On shutdown the app first reports "not ready", waits `SHUTDOWN_DRAIN_DELAY` so the load balancer stops sending traffic, then drains in-flight requests. The database pool is closed last.
- **Migrations are a separate step, not run on startup.** With several instances starting at once, they would race each other. In production, migrations belong in the deploy pipeline.
- **Internal details never reach the client.** Panic values and database errors are logged, but the response only contains a stable code and a generic message.
- **Safe defaults, required secrets.** Defaults target production (JSON logs, `sslmode=require`). `DB_USERNAME` and `DB_PASSWORD` have no default, so a missing secret fails at startup instead of silently using a weak value.
- **The DSN is built with `net/url`.** Passwords containing `@`, `/` or `:` are escaped correctly instead of breaking the connection string.
- **Exec-form `ENTRYPOINT ["/api"]` on distroless, running as non-root.** The binary runs as PID 1 and receives SIGTERM from `docker stop` directly, so the graceful shutdown above also works in containers. With the shell form, the shell would receive the signal instead and Docker would kill the app after 10 seconds. The image has no shell or package manager, and `.env` is excluded from the build context.
- **In Chi, the logger wraps the recoverer.** The middleware order is `RequestID → Logger → Recoverer`. The recoverer writes the 500 response through the logger's response wrapper, so a panicking request is logged as `status=500 level=ERROR`. With the order reversed, the panic would skip the logger and the request would not be logged at all. A router test locks this order in.
- **Fail fast on startup.** The app pings the database before it starts listening. If the database is unreachable, the process exits with a clear error instead of failing on the first request.
- **The CLI embeds an explicit allowlist of files.** `starter.go` names every file and directory a new project gets, instead of embedding the whole repository. That keeps a local `.env` with real credentials out of the binary, and a test fails if `.env` is ever embedded.
- **Build-file fixups fail loudly.** The generator edits the Makefile, Dockerfile, `compose.yaml`, `.env.example`, CI and config defaults through a table of exact text replacements. If a replacement no longer matches (because a starter file changed), generation stops with an error instead of writing a broken project. Tests check every replacement against the real embedded files and assert that no `TEMPLATE` switch or `go-starter` name is left behind.

## Testing

```bash
make test           # unit tests + DB integration tests if .env has credentials
go test ./...       # without .env: integration tests are skipped, not failed
```

Database integration tests use `t.Skip` when `DB_PASSWORD` is not set, so `go test ./...` works on any machine. CI provides a real PostgreSQL service, so those tests always run there, together with:

1. `golangci-lint`
2. migrations: `up` → `reset` → `up` (verifies every Down migration)
3. `go vet` and `go test -race`

The generator has an end-to-end test that generates a Gin and a Chi project from the real embedded files into a temporary directory and runs `go build ./...` and `go vet ./...` inside each one. It takes a few seconds. `go test -short ./...` skips it.

## Roadmap

- [x] Dockerfile (multi-stage) + API service in Compose
- [x] Chi template reusing `core/`
- [x] `gostarter` CLI to generate a new project from a template

## License

MIT. See [LICENSE](LICENSE).
