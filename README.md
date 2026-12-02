# Eneba Marketplace

A full-stack digital goods marketplace developed for the **Eneba Internship Assignment 2027**. The application is an unofficial, Eneba-inspired demonstration of browsing, comparing and purchasing digital products using simulated payments.

**[Live application](https://eneba-web-aj1s.onrender.com)** · [Source code](https://github.com/madushamjayarathne-cmd/eneba-marketplace) · [Engineering decisions](docs/DECISIONS.md) · [Test report](docs/TEST_REPORT.md) · [AI conversation logs](docs/ai-logs/)

> The application is deployed on Render's free tier. The initial request after inactivity may be slow because the services need to wake up. All products, sellers, prices and digital keys are fictional demo data. No real payment or digital entitlement is provided. This project is not affiliated with or endorsed by Eneba.

## Contents

- [Features](#features)
- [Technology stack](#technology-stack)
- [Architecture](#architecture)
- [Database design](#database-design)
- [Local setup](#local-setup)
- [Environment variables](#environment-variables)
- [API reference](#api-reference)
- [Checkout and security](#checkout-and-security)
- [Testing](#testing)
- [Render deployment](#render-deployment)
- [Engineering decisions and lessons](#engineering-decisions-and-lessons)
- [AI-assisted development](#ai-assisted-development)
- [Known limitations](#known-limitations)

## Features

| Area | Implementation |
| --- | --- |
| Homepage | Database-driven promotional banners, best sellers, daily deals and editor's picks. The frontend renders content returned by the API. |
| Store | Browse games, gift cards and subscriptions; filter by platform, region, product type and price; sort and paginate results. |
| Search | Global product-name search with partial matching and PostgreSQL trigram-based typo tolerance. |
| Product details | Product information, seller ratings, competing offers, prices and stock availability. |
| Shopping cart | Add and remove offers, adjust quantities and review totals before checkout. |
| Authentication | Registration, login, logout, protected routes and account settings. |
| Checkout | Simulated card payment, server-side price calculation, transactional order creation and digital key allocation. |
| Orders | Order history and access to purchased demo digital keys, restricted to the order owner. |
| User interface | Responsive React SPA with an Eneba-inspired visual style and reusable components. |

The initial catalog contains 28 fictional products (21 games, four gift cards and three subscriptions), five sellers and four homepage blocks. Inventory varies by offer; Summit Breakers is seeded as an out-of-stock example.

### Try the purchase journey

1. Open the live application and create a demo account using a non-sensitive email and password.
2. Search for **Ember Tides**, open its product page and select an available seller offer.
3. Add the offer to the cart, sign in if prompted and proceed to checkout.
4. Complete the simulated payment. The backend accepts the sandbox token `tok_test_approved`; no real payment details are needed.
5. Open the order confirmation or order history and view the allocated demo key.

If the selected offer is sold out, choose another in-stock offer. Demo keys are not redeemable on any external platform.

## Technology stack

| Layer | Technologies |
| --- | --- |
| Frontend | React, TypeScript, Vite, Tailwind CSS, React Router, TanStack Query, Tabler Icons |
| Backend | Go, Gin, GORM, REST/JSON |
| Data | PostgreSQL, `pg_trgm`, `citext`, versioned SQL migrations |
| Authentication and security | JWT, HttpOnly cookies, bcrypt, AES-256-GCM, same-origin write protection |
| Testing | Go test, Testify, Vitest, React Testing Library, Playwright |
| Infrastructure | Docker, Docker Compose, Nginx, Render |
| Source control | Git and GitHub |

## Architecture

The backend is organized as a modular monolith. HTTP handling, business rules, persistence and infrastructure are separated without introducing distributed business-service complexity. The frontend is a separate SPA; Nginx serves its production build and proxies API requests.

```mermaid
flowchart TD
    Browser[Customer browser] -->|HTTPS| Web[Render: eneba-web / Nginx]
    Web --> SPA[React SPA static assets]
    Web -->|HTTPS / API reverse proxy| API[Render: eneba-api / Go + Gin]
    API --> Service[Business logic and validation]
    Service --> Store[Persistence / GORM]
    Store --> DB[(Render PostgreSQL)]
    API --> Platform[Authentication and key encryption]
```

In development, Vite forwards `/api` and `/healthz` to the local Go server. In production, Nginx forwards those requests to the configured backend. The browser continues to use relative, same-origin API URLs.

### Backend organization

| Layer | Responsibility |
| --- | --- |
| `internal/httpapi` | Gin routes, HTTP handlers, request/response DTOs and middleware |
| `internal/service` | Business logic and validation, independent of HTTP and GORM |
| `internal/store` | PostgreSQL queries, persistence and transactions |
| `internal/platform` | Database connectivity, migration support and security infrastructure |
| `internal/config` | Environment configuration and validation |
| `internal/seed` | Reproducible fictional catalog and homepage data |
| `internal/testutil` | Dedicated test database setup and fixtures |

### Repository layout

```text
eneba-marketplace/
├── backend/
│   ├── cmd/                 # server, migrate, seed entrypoints
│   ├── internal/            # application layers and tests
│   ├── migrations/          # embedded SQL migrations
│   ├── Dockerfile
│   └── start.sh
├── frontend/                # React application and browser tests
│   ├── src/
│   ├── e2e/
│   ├── Dockerfile
│   └── nginx.conf.template
├── docker/postgres/initdb/  # local test database initialization
├── docs/                    # decisions, test report and AI logs
├── scripts/                 # AI conversation log exporter
├── .env.example
├── compose.yaml
├── render.yaml
└── README.md
```

## Database design

PostgreSQL is the source of truth for marketplace products, sellers, inventory, customer accounts and completed orders. Prices are represented as integer cents to avoid floating-point rounding in financial calculations.

```mermaid
erDiagram
    PLATFORMS ||--o{ PRODUCTS : categorizes
    REGIONS ||--o{ PRODUCTS : scopes
    PRODUCTS ||--o{ OFFERS : has
    SELLERS ||--o{ OFFERS : lists
    OFFERS ||--o{ DIGITAL_KEYS : holds
    USERS ||--o{ CART_ITEMS : owns
    OFFERS ||--o{ CART_ITEMS : selects
    USERS ||--o{ ORDERS : places
    ORDERS ||--o{ ORDER_ITEMS : contains
    OFFERS ||--o{ ORDER_ITEMS : purchased
    ORDER_ITEMS o|--o{ DIGITAL_KEYS : allocates
    HOMEPAGE_BLOCKS ||--o{ HOMEPAGE_BLOCK_ITEMS : contains
    PRODUCTS o|--o{ HOMEPAGE_BLOCK_ITEMS : references
```

Products may have no platform or region; homepage items may represent banners instead of products. `schema_migrations` tracks migration versions. The diagram shows the main relationships rather than every column or constraint.

- Catalog and offer records support multiple sellers per product.
- Homepage blocks are ordered and configured in the database; product rows can be selected by popularity, discount or curated entries.
- Orders retain product names, seller names and unit-price snapshots at purchase time.
- Digital keys store encrypted values and track availability and allocation.
- SQL migrations create the schema, constraints, indexes and PostgreSQL extensions. Migration `000006_catalog_images` repairs missing, blank or legacy placeholder image URLs for existing demo catalog records.

## Local setup

### Prerequisites

- Go 1.27 or newer, as specified by the original project documentation.
- Node.js and npm compatible with the frontend dependencies (the recorded test environment used Node 24.21.0 and npm 11.19.0).
- Docker with Docker Compose v2.
- Git and OpenSSL for local setup.

### 1. Clone and configure

```sh
git clone https://github.com/madushamjayarathne-cmd/eneba-marketplace.git
cd eneba-marketplace
cp .env.example .env
```

Edit `.env` locally. Set a local PostgreSQL password and use the same value in `POSTGRES_PASSWORD`, `DATABASE_URL` and `TEST_DATABASE_URL` (URL-encode it in connection strings if required). Generate your own application secrets:

```sh
openssl rand -hex 32       # JWT_SECRET
openssl rand -base64 32    # KEY_ENCRYPTION_KEY
```

Set `DATABASE_URL` to the development database `eneba_marketplace` and `TEST_DATABASE_URL` to the separate `eneba_test` database. Never commit the populated `.env` file.

**Keep the encryption key stable for the lifetime of a database.** Existing encrypted keys cannot be decrypted with a newly generated key. The server checks a stored key at startup when available; this is a mismatch safeguard, not a complete integrity audit.

### 2. Start PostgreSQL

From the repository root:

```sh
docker compose up -d --wait postgres
```

The local PostgreSQL container listens on `127.0.0.1:5432`. Its initialization script creates `eneba_test` on first initialization of a new volume. If port 5432 is already occupied by another PostgreSQL instance, stop that instance or adjust the local configuration.

Existing volumes do not rerun initialization scripts. Verify the dedicated test database exists before running integration or browser tests.

### 3. Apply migrations and seed the catalog

```sh
cd backend
set -a; . ../.env; set +a
go mod download
go run ./cmd/migrate up
go run ./cmd/seed
go run ./cmd/migrate version
```

The seed command initializes the fictional catalog, offers, demo keys and homepage blocks. Repeated execution preserves configured image URLs and fills missing default data; it is not a general-purpose inventory replenishment or database synchronization tool.

### 4. Start the API

In the same backend terminal:

```sh
go run ./cmd/server
```

The default local API address is `http://localhost:8080`. In another terminal, confirm the database health check:

```sh
curl -i http://localhost:8080/healthz
```

### 5. Start the frontend

Open a new terminal at the repository root:

```sh
cd frontend
npm ci
npm run dev
```

Open [http://localhost:5173](http://localhost:5173). If the lockfile is unavailable, use `npm install` instead of `npm ci`.

### Stop local services

Stop the Go and Vite processes with Ctrl+C. From the repository root:

```sh
docker compose stop postgres
```

This retains database data. Do not remove the Compose volume or run migration reset against any database containing data you need.

### Optional: full Docker stack

The Compose `full` profile includes migration, API and web services. For a separate disposable verification environment, use a unique Compose project and database name, and ensure the effective connection strings and secrets refer to that environment. Check the resolved configuration locally before starting (do not share its secret values):

```sh
POSTGRES_DB=eneba_stack_verify docker compose -p eneba-stack --profile full config --services
POSTGRES_DB=eneba_stack_verify docker compose -p eneba-stack --profile full up -d --build --wait
```

Stop the local API and any service using conflicting published ports first. The web service is exposed at `http://127.0.0.1:8080`. Stop the verification stack without deleting data using:

```sh
docker compose -p eneba-stack --profile full down
```

## Environment variables

| Variable | Purpose |
| --- | --- |
| `DATABASE_URL` | Application, migration and seed PostgreSQL connection string. |
| `TEST_DATABASE_URL` | Dedicated PostgreSQL test connection. Use `eneba_test`; never use production or development data. |
| `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_DB` | Local Compose database configuration. |
| `JWT_SECRET` | Session token signing secret, at least 32 characters. |
| `KEY_ENCRYPTION_KEY` | Base64-encoded 32-byte AES key; preserve across restarts. |
| `APP_ENV` | Environment mode; use `production` on Render. |
| `PORT` | Listening port; local default 8080, provided by Render in production. |
| `GIN_MODE` | Optional Gin runtime mode; `release` for production. |
| `BACKEND_URL` | Nginx upstream including scheme, e.g. `http://api:8080` locally or `https://YOUR-API.onrender.com` on Render. |
| `BACKEND_HOST` | Matching upstream hostname (and port if needed), without a scheme. |
| `API_PROXY_TARGET` | Optional Vite development proxy override. |

## API reference

REST endpoints are served under `/api/v1` (except `/healthz`). Browser writes use same-origin requests. Session cookies are used for authenticated operations; errors are returned as structured JSON.

| Method | Endpoint | Purpose |
| --- | --- | --- |
| GET | `/healthz` | Database connectivity health check |
| GET | `/api/v1/home/blocks` | Enabled homepage blocks |
| GET | `/api/v1/home/blocks/{key}` | Content for an individual block |
| GET | `/api/v1/products` | Filtered, sorted and paginated catalog |
| GET | `/api/v1/products/{slug}` | Product information |
| GET | `/api/v1/products/{slug}/offers` | Seller offers and availability |
| GET | `/api/v1/search` | Product-name search |
| GET | `/api/v1/platforms` | Platform lookup |
| GET | `/api/v1/regions` | Region lookup |
| POST | `/api/v1/auth/register` | Account registration |
| POST | `/api/v1/auth/login` | Establish authenticated session |
| POST | `/api/v1/auth/logout` | Clear session cookie |
| GET | `/api/v1/auth/me` | Current authenticated account |
| POST | `/api/v1/checkout` | Simulated checkout (authenticated, idempotency header required) |
| GET | `/api/v1/orders` | Current customer's order history |
| GET | `/api/v1/orders/{id}` | Owner-only order details and allocated keys |

The table lists the principal documented endpoints; consult the Gin route definitions for the full current contract, including account updates.

Example catalog and search requests:

```sh
curl 'http://localhost:8080/api/v1/products?platform=pc&sort=price_asc&page=1&page_size=24'
curl 'http://localhost:8080/api/v1/search?q=ember&limit=8'
curl 'http://localhost:8080/api/v1/products/ember-tides/offers'
```

Catalog filters include `platform`, `region`, `kind`, `min_price`, `max_price` (integer cents), `q`, `sort`, `page` and `page_size`. The documented sort options are `popularity`, `price_asc`, `price_desc` and `name_asc`.

## Checkout and security

The critical purchase flow is designed to prevent duplicate order creation and allocation of the same digital key to multiple customers.

```mermaid
sequenceDiagram
    participant U as Customer
    participant A as API
    participant D as PostgreSQL
    U->>A: Checkout + Idempotency-Key
    A->>A: Validate session, request and sandbox payment
    A->>D: Begin transaction / resolve order and stock
    A->>D: Allocate available keys with row locking
    A->>D: Persist order, items and allocations
    alt Successful checkout
        A->>D: Commit
        A-->>U: Order confirmation
        U->>A: Request owned order details
        A-->>U: Allocated demo keys
    else Transaction failure
        A->>D: Roll back
        A-->>U: Structured error
    end
```

The sequence is a conceptual view of the flow, not an exact statement-by-statement trace.

### Engineering safeguards

- **Atomic checkout:** order records and key allocation are committed as one database transaction; failures must not leave partially purchased orders.
- **Concurrency control:** `FOR UPDATE SKIP LOCKED` selects available inventory without letting concurrent checkouts allocate the same key.
- **Idempotency:** an `Idempotency-Key` and per-user uniqueness constraint protect against duplicate order creation during retries.
- **Trusted pricing:** the server reads prices from the database, rather than accepting client-supplied totals.
- **Password protection:** passwords are hashed with bcrypt; session authentication uses signed JWTs in HttpOnly cookies.
- **Cross-site protection:** same-origin write validation and proxy configuration support CSRF protection.
- **Key protection:** AES-256-GCM encrypts demo digital keys at rest; keys are returned only through authorized order details, not the checkout response.
- **Authorization:** access to order details is restricted to the owner; unauthorized cross-user lookups do not expose order contents.

These are application-level safeguards for a demonstration, not a claim of production security certification. Logout clears the cookie; an already issued JWT may remain valid until expiry.

## Testing

Testing covers isolated business rules, PostgreSQL integration, HTTP behavior, React components and the main customer journey. See [the detailed test report](docs/TEST_REPORT.md) for recorded scenarios, coverage and defects.

### Backend

Start the local PostgreSQL service, then run from the repository root:

```sh
cd backend
set -a; . ../.env; set +a
# Ensure TEST_DATABASE_URL refers to eneba_test before continuing.
gofmt -l .
go vet ./...
go build ./...
go test -p 1 ./... -count=1 -v
```

Database tests skip when `TEST_DATABASE_URL` is unset. The updated Go test helper validates the URL and checks the actual database name before migration and seeding. Package-level tests are run serially to limit shared test database interference.

Race detector for checkout and related backend code:

```sh
go test -race -p 1 ./internal/store/... ./internal/httpapi/... ./internal/platform/... -count=1
```

Image persistence regression tests:

```sh
go test -p 1 ./internal/seed ./internal/testutil -v -count=1
```

### Frontend

From the `frontend/` directory:

```sh
npm ci
npm run lint
npm run typecheck
npm run test
npm run test:coverage
npm run build
```

### End-to-end

The Playwright Chromium purchase journey covers registration, login, search, product selection, cart, checkout and order history.

```sh
cd frontend
npx playwright install chromium
npm run test:e2e
```

**Important:** E2E setup resets its test database. Confirm `TEST_DATABASE_URL` is the disposable local `eneba_test` database, not development or production. Do not run E2E and integration suites concurrently against the same test database.

### Recorded test results

The following results are from the repository's test report dated **30 November 2026**, before the December image persistence changes. They are historical measurements, not a fresh run against the final revision.

| Check | Recorded result |
| --- | --- |
| Go tests | 257 passed, 0 failed, 0 skipped |
| Targeted Go race-detector run | 113 passed; no race reported |
| Go vet and formatting | No findings or formatting issues reported |
| Frontend unit/component tests | 44 passed across 10 files |
| Frontend lint, type-check and build | Passed |
| Playwright Chromium purchase journey | 1 passed |
| Frontend statement coverage | 41.17% |

The later catalog repair adds database regression coverage for repeated seeding, image preservation and test database isolation. Its standalone configuration checks passed in the patch preparation environment; the complete post-fix suite has not been independently recorded here. Deployment and corrected image rendering were confirmed during manual verification on 2 December 2026. Consult the current test report or CI output for any subsequent test runs.

## Render deployment

The application uses a Render Blueprint (`render.yaml`) containing three resources:

| Resource | Responsibility |
| --- | --- |
| `eneba-web` | Dockerized React build served by Nginx |
| `eneba-api` | Dockerized Go REST API |
| `eneba-db` | Managed PostgreSQL database |

Public demo: **[https://eneba-web-aj1s.onrender.com](https://eneba-web-aj1s.onrender.com)**.

### Reproduce the deployment

1. Create a Blueprint from the repository and desired branch in the Render dashboard.
2. Configure the backend database connection and required secrets. Generate a fresh encryption key only for a new database; preserve the key for an existing database.
3. Configure `APP_ENV=production` and optionally `GIN_MODE=release` on the API service.
4. After the API service receives its public hostname, set the web service's `BACKEND_URL` to `https://YOUR-API.onrender.com` and `BACKEND_HOST` to `YOUR-API.onrender.com`. Use the actual assigned hostname.
5. Deploy the services and inspect logs. The backend startup script runs migrations, seeds the database and starts the server. Keep both proxy variables configured when synchronizing the Blueprint.
6. Verify `/healthz`, catalog and homepage responses, then exercise registration, login, checkout and order retrieval through the public frontend.

The free-tier configuration uses the public HTTPS backend endpoint instead of relying on private inbound service connectivity. The browser still accesses the API through Nginx on the frontend origin.

For an existing deployment, the migration runner tracks migration versions automatically. Do not manually edit `schema_migrations` or reset the database as part of a routine deployment.

### Production smoke checks

```sh
curl -i --max-time 120 'https://eneba-web-aj1s.onrender.com/api/v1/products'
curl --max-time 120 'https://eneba-web-aj1s.onrender.com/api/v1/home/blocks/hero_banners'
```

Also confirm that the API service's own `/healthz` returns HTTP 200. Cold starts may require a retry. The catalog response should contain the configured `image_url` values, and the browser must actually load those assets.

## Engineering decisions and lessons

### Choosing Go and a modular monolith

Go was selected as the backend technology for this assignment, providing an opportunity to apply prior backend engineering experience in a different language. Gin supplies HTTP routing, GORM handles persistence, and explicit SQL is used where database behavior matters. A modular monolith keeps the implementation manageable for the assignment's scope while preserving clear application boundaries.

### PostgreSQL-based search

PostgreSQL's `pg_trgm` extension provides similarity matching for imperfect product names. This avoids a separate search service for a small catalog and keeps search close to the data. A larger production catalog could require dedicated search infrastructure and more extensive ranking evaluation.

### Render reverse proxy troubleshooting

The initial deployment encountered 502 responses when the web service used an unsuitable internal backend address or missing upstream configuration. Configuring the public HTTPS backend URL and the matching Host value resolved the reported connectivity issue without introducing cross-origin requests from the SPA.

### Catalog image persistence

During deployment testing, manually configured image URLs reverted to placeholder values. The previous seeder replaced product images during upserts and rebuilt homepage items. The repair introduces explicit image specifications, preserves existing non-placeholder URLs, avoids unnecessary deletion of homepage items and adds migration `000006` to update legacy image records. It also introduces regression tests for reseeding and safeguards in the Go test database helper.

The data repair updates image fields without resetting customer records, orders or encrypted keys. Existing custom images take precedence over defaults. The original seed inventory algorithm is retained; reseeding is not a full synchronization or concurrency redesign.

Additional design trade-offs are recorded in [docs/DECISIONS.md](docs/DECISIONS.md).

## AI-assisted development

AI and agentic coding were used throughout the assignment, including planning, Go and React implementation, reviewing code, generating test cases, troubleshooting deployment and repairing catalog image persistence. Development involved iterating on AI-generated suggestions, inspecting code changes, running tests and checking the deployed application.

The assignment requires complete conversation records containing user prompts and assistant responses. The project includes an exporter for Copilot CLI session events and a [directory for AI conversation logs](docs/ai-logs/). The final submission should include the relevant complete sessions from all AI tools used, including deployment troubleshooting and subsequent ChatGPT discussions not captured by Copilot.

For a specific Copilot session, export from the repository root:

```sh
python3 scripts/export_ai_log.py \
  --events "$HOME/.copilot/session-state/SESSION_ID/events.jsonl" \
  --out docs/ai-logs/session-export.md \
  --label "Development session"
```

Replace `SESSION_ID` with the actual session identifier and use a distinct filename for each session. Run `python3 scripts/export_ai_log.py --help` for supported options. Review logs before publishing: redact credentials, tokens, private personal data and other sensitive values while keeping the substantive prompts and responses intact. Do not publish unredacted secrets. Supply any additional chat exports or conversation links with the submission email.

## Known limitations

- **Demo scope:** fictional catalog, simulated payments and non-redeemable keys. No real payment processing, seller onboarding, tax processing, refund system or commercial fulfillment is claimed.
- **Hosting:** free Render web services may sleep when idle; the free PostgreSQL database has a limited lifetime. Confirm the current expiry date in the Render dashboard. Hosting is not intended for continuous production availability.
- **Assets:** product and banner artwork is currently referenced through third-party image URLs. Commercial game artwork does not represent the fictional products and its public display rights are not established by this project. Replace unlicensed or misleading artwork with original or appropriately licensed assets before public distribution. External links can also become unavailable.
- **Testing:** frontend page-level coverage is partial, the recorded browser journey uses Chromium only, and the final post-repair automated suite should be rerun and documented. No comprehensive load or security audit is claimed.
- **Inventory and data:** demo stock is finite; sold-out offers are expected. Database seeding is intended to initialize and preserve demo data, not simulate a full seller inventory management system.

## Author

Madusha Jayarathne — Eneba Internship Assignment 2027.
