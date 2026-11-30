# Eneba marketplace

A digital-goods marketplace built as a modular monolith. A Go API (Gin, GORM, PostgreSQL) serves the REST endpoints under `/api/v1`. A React SPA (Vite, TypeScript, Tailwind CSS) is served by nginx, which proxies `/api` to the API. All products, sellers, and homepage content are fictional and come from seed data. This is an unofficial portfolio demo, and it uses sandbox payments only.

Architecture: [docs/DECISIONS.md](docs/DECISIONS.md) records the decisions. [docs/TEST_REPORT.md](docs/TEST_REPORT.md) records the test results.

## Prerequisites

- Go 1.27 or newer
- Docker with Docker Compose v2 (runs PostgreSQL 17 locally)
- Node.js and npm for the frontend

## Local setup

1. Create `.env` from `.env.example`. Generate the secrets and keep them out of git:

   ```sh
   cp .env.example .env
   # Replace JWT_SECRET with: openssl rand -hex 32
   # Replace KEY_ENCRYPTION_KEY with: openssl rand -base64 32
   # Set POSTGRES_PASSWORD to the same password as in DATABASE_URL
   ```

   `POSTGRES_USER`, `POSTGRES_PASSWORD`, and `POSTGRES_DB` configure the Docker PostgreSQL container. They must match `DATABASE_URL`.

   Keep `KEY_ENCRYPTION_KEY` the same for the life of a database. Seeding encrypts the digital keys with it, and the server decrypts them with it. A different key makes order details fail with a 500 (`decrypt key: ... authentication failed`). Start the server and seed from the same `.env`. If you change the key, drop and recreate the database, then migrate and seed again. On startup the server decrypts one stored key and exits with status 1 if `KEY_ENCRYPTION_KEY` does not match. This catches the usual mistake, but it checks only one row.

2. Start PostgreSQL in Docker. Docker Desktop must be running. The data lives in the named volume `eneba-marketplace_pgdata`, so it survives `docker compose stop` and container recreation. The container listens only on `127.0.0.1:5432`, and the health check waits until the database accepts connections:

   ```sh
   docker compose up -d --wait postgres
   docker compose config --services   # prints: postgres
   ```

   On first start, `docker/postgres/initdb/01-test-database.sh` creates the `eneba_test` database. The init scripts run only when the volume is new. The `pg_trgm` and `citext` extensions are created by the migrations.

   If Homebrew PostgreSQL is installed, stop it first with `brew services stop postgresql@17`. Both clusters use port 5432, so they cannot run together.

3. Migrate and seed. Seeding is idempotent, so rerunning it adds nothing. Run these from `backend/`:

   ```sh
   set -a; . ../.env; set +a
   go run ./cmd/migrate up
   go run ./cmd/seed
   ```

Other migration commands: `go run ./cmd/migrate down 1`, `go run ./cmd/migrate version`.

### Three terminals

After the one-time setup above, start each part in its own terminal from the repository root:

```sh
# Terminal 1: database (skip if it is already running)
docker compose up -d --wait postgres

# Terminal 2: API on http://localhost:8080
cd backend
set -a; . ../.env; set +a
go run ./cmd/server
# In another shell, check it: curl http://localhost:8080/healthz

# Terminal 3: frontend on http://localhost:5173
cd frontend
npm run dev
```

The API must be running before the frontend loads data. Vite proxies `/api` and `/healthz` to it.

To stop the database and keep its data, run `docker compose stop postgres`. Do not run `docker compose down -v`, because `-v` deletes the volume and all data with it.

### Existing database data

The first Docker start creates an empty volume. To restore data from a `pg_dump` of an earlier database, run `docker compose up -d --wait postgres` and then `pg_restore --no-owner --no-privileges` into `eneba_marketplace`. Keep the dump outside the repository, because it contains password hashes and encrypted keys. To return to Homebrew PostgreSQL, run `docker compose stop postgres` and then `brew services start postgresql@17`.

## Tests

Database tests run against `TEST_DATABASE_URL`. They are skipped when it is unset.

```sh
cd backend
set -a; . ../.env; set +a
gofmt -l .
go vet ./...
go test -p 1 ./...
```

`-p 1` runs packages one at a time. The shared test database is seeded under an advisory lock.

Concurrency tests (checkout key allocation) should also run under the race detector:

```sh
go test -race -p 1 ./internal/store/... ./internal/httpapi/... ./internal/platform/...
```

## Frontend

The frontend is in `frontend/` and uses Vite, React, TypeScript, and Tailwind CSS. It was tested with Node 24.21.0 and npm 11.19.0. Install dependencies once:

```sh
cd frontend
npm install
```

With the API running on port 8080, start the dev server. Vite proxies `/api` and `/healthz` to the API, and `API_PROXY_TARGET` overrides the target:

```sh
npm run dev        # http://localhost:5173
```

Checks and build:

```sh
npm run test       # Vitest unit tests
npm run typecheck  # TypeScript, no emit
npm run lint       # oxlint
npm run build      # production bundle in dist/
```

This is an unofficial portfolio demo. All marketplace data comes from the API, and the frontend contains no product, seller, or price data.

## End-to-end tests

The Playwright journey (`frontend/e2e/purchase-journey.spec.ts`) registers a user, buys a key with the sandbox card token, and checks the order history. It runs on Chromium only.

```sh
cd frontend
npx playwright install chromium   # first run only
npm run test:e2e
```

Before it starts, the web server resets `TEST_DATABASE_URL` with `go run ./cmd/migrate reset`, then migrates and seeds it. The reset refuses any database name that does not end in `_test`, so it can never touch `eneba_marketplace`. The E2E run uses the fixed test key from `testutil`, not your `.env` key.

## Docker

The Dockerfiles are `backend/Dockerfile` (a static Go binary on Alpine, running as a non-root user) and `frontend/Dockerfile` (a Vite build served by nginx 1.27). Compose defines the database and, in the `full` profile, the migrate step, the API, and the web container.

```sh
# Database only (the local development setup above)
docker compose up -d --wait postgres

# Full stack. Use a separate project name and database so it does not touch your development data.
POSTGRES_DB=eneba_stack_verify docker compose -p eneba-stack --profile full up -d --build --wait
```

The full stack publishes the web container on `127.0.0.1:8080`, so stop a local API that is running on that port first. Check it with `curl http://127.0.0.1:8080/healthz`, then remove it with `docker compose -p eneba-stack --profile full down -v`. The `-v` removes only that project's volume.

nginx listens on `${PORT}` (default 8080) and reads `BACKEND_URL` and `BACKEND_HOST` at startup. It keeps the CSRF Origin check: a same-site Origin is rewritten to the backend host, and a cross-site write request returns 403.

## Environment variables

Copy `.env.example` to `.env` and replace each placeholder. Never commit `.env`.

| Variable | Used by | Notes |
| --- | --- | --- |
| `DATABASE_URL` | API, migrate, seed | PostgreSQL connection string. |
| `TEST_DATABASE_URL` | Go tests, Playwright | Must point at a database whose name ends in `_test`. |
| `JWT_SECRET` | API | At least 32 characters. `openssl rand -hex 32`. |
| `KEY_ENCRYPTION_KEY` | API, seed | Base64 of 32 bytes (AES-256). `openssl rand -base64 32`. Keep it the same for the life of a database. A mismatch makes the server exit at startup. |
| `APP_ENV` | API | `production` enables production behaviour. |
| `PORT` | API, nginx | Default 8080. Render injects its own value, which is commonly 10000. |
| `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_DB` | Compose | Must match `DATABASE_URL`. |
| `BACKEND_URL` | nginx (container) | Upstream API URL with its scheme, for example `http://api:8080` locally or `https://<api-host>` on Render. |
| `BACKEND_HOST` | nginx (container) | The API's `host[:port]`, used as the Host header. |
| `API_PROXY_TARGET` | Vite dev server | Overrides the proxy target for `npm run dev`. |

## Render deployment (not yet deployed)

`render.yaml` defines a Blueprint with three resources: the `eneba-api` web service (Docker, `/healthz`), the `eneba-web` web service (Docker, nginx), and the `eneba-db` free PostgreSQL database. Deployment is pending. The steps below have not been run on a Render account.

1. In the Render dashboard, choose **New > Blueprint** and select this repository and branch.
2. Enter `KEY_ENCRYPTION_KEY` when prompted. Generate it with `openssl rand -base64 32`, and keep a copy, because the stored keys cannot be decrypted without it. `JWT_SECRET` is generated by Render.
3. Once `eneba-api` has a URL, open `eneba-web` and set `BACKEND_URL` to `https://<eneba-api host>`, then redeploy `eneba-web`. `BACKEND_HOST` is filled in from `eneba-api` automatically.
4. Wait until both services report healthy. The API runs `migrate up`, then `seed`, then the server. Seeding is idempotent, so each restart leaves the data unchanged.
5. Smoke test: open the web URL, search for a product, add an offer to the cart, check out with the test card token `tok_test_approved`, and open the order. The key should appear under the order.

Limitations: the free PostgreSQL database expires after 30 days. Free web services sleep when idle, so the first request after a pause is slow. Render validation (`render blueprints validate`) has not been run, because it needs a Render workspace. The `fromService` `host` value and the managed database's support for `pg_trgm` are not verified. See [docs/DECISIONS.md](docs/DECISIONS.md) for the decisions.

## API

Base path `/api/v1`. Errors use the envelope `{"error":{"code","message","details"}}`. Session state is held in the `eneba_session` HttpOnly cookie. Write requests must be same-origin and send a JSON body.

| Method | Path | Notes |
|--------|------|-------|
| GET | `/healthz` | Database ping. Returns 200 or 503. |
| POST | `/api/v1/auth/register` | `email`, `password` (8 to 72 bytes). Returns 201 and does not sign in. Duplicate email returns 409 `EMAIL_TAKEN`. |
| POST | `/api/v1/auth/login` | Returns 200 and sets the session cookie. Wrong password and unknown email both return 401 `INVALID_CREDENTIALS`. |
| POST | `/api/v1/auth/logout` | Clears the cookie and returns 204. An issued token stays valid until it expires (24h). |
| GET | `/api/v1/auth/me` | Current user. Requires a session. |
| POST | `/api/v1/checkout` | Requires a session and an `Idempotency-Key` header (1 to 128 characters). Body: `items: [{offer_id, quantity}]` and `payment: {method: "card", card_token}`. Returns 201 for a new order and 200 for a replay. Prices come from the database. Unknown fields such as `unit_price_cents` return 400. Responses never include key codes. Test card token `tok_test_approved` succeeds. Any other token returns 402 `PAYMENT_DECLINED`. |
| GET | `/api/v1/orders` | The caller's orders, paginated (`page`, `page_size` max 50). Requires a session. |
| GET | `/api/v1/orders/{id}` | One order with its allocated keys. Requires a session. Other users' orders return 404. |
| GET | `/api/v1/home/blocks` | Enabled homepage blocks, in position order. |
| GET | `/api/v1/home/blocks/{key}` | Items for one block. Unknown keys return 404. |
| GET | `/api/v1/products` | `platform`, `region`, `kind`, `min_price`, `max_price` (cents), `q`, `sort` (`popularity` default, `price_asc`, `price_desc`, `name_asc`), `page`, `page_size` (max 60). |
| GET | `/api/v1/products/{slug}` | Product detail, wrapped as `{"product": {...}}`. |
| GET | `/api/v1/products/{slug}/offers` | Offers sorted by price. `sort` accepts `price_asc` or `price_desc`. Only `in_stock` is exposed, never key counts. |
| GET | `/api/v1/search` | `q` (2 to 100 characters), `limit` (default 8, max 20). Typo-tolerant. |
| GET | `/api/v1/platforms`, `/api/v1/regions` | Lookup lists. |

## Layout

```
cmd/            entrypoints: server, migrate, seed
internal/config     environment loading and validation
internal/platform   database, migrations, AES-GCM key cipher
internal/service    business rules and validation (no HTTP or GORM imports)
internal/store      PostgreSQL access through GORM
internal/httpapi    Gin handlers, DTOs, routes
internal/seed       fictional marketplace data
internal/testutil   shared test database helper
migrations/         versioned SQL (embedded into the binary)
frontend/           React, TypeScript, Vite, and Tailwind SPA
scripts/            export_ai_log.py
docs/               decisions, AI conversation logs
```

## AI conversation log export

Eneba requires the full AI conversation history. The Copilot CLI writes each session to `~/.copilot/session-state/<session-id>/events.jsonl`. The export script converts that file to Markdown without summarizing it.

```sh
python3 scripts/export_ai_log.py --out docs/ai-logs/session-export.md --label "Session"
```

- The export includes every user prompt, assistant response, tool call with its arguments, and tool result in full.
- Secret-looking values are redacted by default. Use `--redact-env NAME` to also redact the exact value of an environment variable, for example a local database password that is typed in a command. Use `--include-reasoning` for model reasoning and `--include-system` for the system prompt. Use `--no-redact` only for a private copy.
- Pass `--events PATH` to choose a specific session. Without it, the most recently modified session is used.
- Review each export for anything sensitive before committing it.
- The committed exports in `docs/ai-logs/` are redacted. Keep a complete, unredacted copy outside the repository and never commit it. It contains the values from `.env`:

```sh
python3 scripts/export_ai_log.py --out ../eneba-private-ai-logs/full-session-unredacted.md --label "Full session (private)" --no-redact --include-reasoning --include-system
```
