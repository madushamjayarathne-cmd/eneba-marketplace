# Copilot instructions: Eneba marketplace

These are the development standards for this repository. They apply to every change, human or AI-assisted. The architecture and phase plan live in the session planning document; `docs/DECISIONS.md` records the decisions actually taken.

## 1. Purpose and scope

- Eneba Intern Assignment 2027: a marketplace web app with backend-driven homepage blocks, typo-tolerant search, authentication, transactional checkout, and digital key allocation.
- Modular monolith. One Go service serves the REST API and the built React SPA.
- Stack: Go 1.27 with Gin and GORM; PostgreSQL with `pg_trgm`; React, TypeScript, Vite, and Tailwind CSS; Docker and Render free tier.
- Verified local toolchain: go1.27.4 darwin/arm64, node v24.21.0, npm 11.19.0.
- Payments are simulated. No real card data is ever handled.

## 2. Working agreement

- Before every major change, state the proposed approach: files to touch, design choice, and risks.
- After implementation, report:
  - files changed
  - design decisions
  - commands executed
  - actual test results, copied from the output
  - known limitations
  - next step
- Never claim a test, build, or deployment passed unless it was executed and succeeded in this session.
- Do not commit, push, or deploy without explicit user approval. Propose the commit message and file list first.
- Keep `docs/DECISIONS.md` current. Record decisions as they are made, with their status (accepted, pending verification, or superseded). Do not write justifications after the fact that were not the real reasons.
- Each phase ends with its acceptance criteria checked, tests run, and an AI log export via `scripts/export_ai_log.py` (created in Phase 0). Do not close a phase without the export.

## 3. Repository layout

```
cmd/server/          main.go: config load, wiring, HTTP server start
internal/config/     environment configuration, validated at startup
internal/httpapi/    Gin handlers, routes, middleware, request and response DTOs
internal/service/    business rules and transaction orchestration
internal/store/      GORM repositories and raw SQL where needed
internal/platform/   DB connection, crypto helpers, clock, logging setup
migrations/          golang-migrate SQL files, numbered and reversible
frontend/            Vite React TypeScript app with Tailwind
scripts/             export_ai_log.py and other repo tooling
docs/                DECISIONS.md, API and DB notes, ai-logs/
```

- Use `internal/` for everything that must not be imported from outside the module.
- Keep packages small. Do not create a package for a single function.

## 4. Go standards

- Write simple, idiomatic Go. Prefer plain structs and functions over frameworks, generic helpers, or inheritance-style hierarchies.
- Run `gofmt`, `go vet ./...`, and `go test ./...` before reporting a Go change as done.
- Handle every error. Wrap with context: `fmt.Errorf("allocate keys for order %d: %w", id, err)`. Compare with `errors.Is` and `errors.As`. Do not use `_` to ignore errors.
- Define sentinel errors in the service layer (for example `ErrNotFound`, `ErrOutOfStock`, `ErrPaymentDeclined`). The HTTP layer maps them to status codes.
- Accept `context.Context` as the first argument of every function that touches I/O. Pass the request context down to GORM (`db.WithContext(ctx)`).
- Use `log/slog` for logging. Never log passwords, tokens, cookies, key codes, or full request bodies.
- Do not use `panic` for control flow. Do not use package-level mutable state.
- Keep interfaces small and define them where they are consumed. Return concrete types from constructors.
- Avoid unnecessary abstractions: no repository-per-entity base classes, no generic CRUD framework, no DI container, no event bus, no microservices.
- Keep goroutines out of the MVP unless a test needs them. Any goroutine must have a clear stop path.
- Slices share backing arrays; copy when returning internal slices.

## 5. Dependency injection and layering

- Use explicit constructor injection. `cmd/server/main.go` is the only place that wires concrete implementations:

```go
repo := store.NewProductRepository(db)
svc := service.NewCatalogService(repo, clock)
handler := httpapi.NewCatalogHandler(svc)
```

- Each layer depends only on the layer below it:
  - **Handler** (`httpapi`): parses and validates input, calls one service method, maps results and errors to HTTP. No GORM imports, no SQL, no business rules.
  - **Service** (`service`): business rules, authorization decisions, transaction boundaries. Imports repository interfaces, not GORM directly where avoidable.
  - **Store** (`store`): GORM and SQL queries. Returns domain structs and sentinel errors. No HTTP types.
- Do not pass `*gin.Context` into services or stores.
- Do not put business rules in handlers, middleware, or repositories.
- Keep DTOs separate from GORM models. Do not return GORM models directly from handlers.

## 6. Input validation

- Validate every untrusted input on the backend: path params, query params, JSON bodies, headers, and cookies. Frontend validation is for user experience only.
- Use `ShouldBindJSON` with `binding` tags for shape, plus explicit checks for business rules (for example quantity greater than zero and at most the allowed maximum).
- Use allow-lists for sort fields, filter values, and enum-like inputs. Never build SQL with string concatenation from user input. Use GORM placeholders or parameterized raw SQL.
- Limit body size with `http.MaxBytesReader` or a Gin equivalent. Limit pagination size.
- Return consistent error JSON: a stable `code`, a human-readable `message`, and optional `field` details. Do not leak SQL errors or stack traces.

## 7. Money

- Store every monetary amount as integer cents in an `int64` (or `BIGINT` in SQL). Name fields with the `_cents` suffix, for example `price_cents`.
- Never use `float32` or `float64` for money. Never round in the frontend to compute totals.
- Format for display only in the frontend, using `Intl.NumberFormat` with the currency code from the API.
- Currency is a three-letter code stored with each price. Do not mix currencies in one total.

## 8. Authentication and passwords

- Hash passwords with bcrypt (`golang.org/x/crypto/bcrypt`) at a cost of at least 12. Never store or return plaintext passwords or hashes.
- Login errors must be identical for an unknown email and a wrong password. Use a constant-time-equivalent path: still run bcrypt against a dummy hash when the user is not found.
- Sign the session JWT with `JWT_SECRET` from the environment. Set an explicit expiry. Reject tokens with unexpected signing methods.
- Store the JWT only in an `HttpOnly`, `SameSite=Lax` cookie. Set `Secure` when `APP_ENV=production`. The frontend never reads, stores, or sends the token manually (no `localStorage`).
- Protect state-changing routes with `RequireAuth` middleware. It sets the user ID on the request context. Handlers read the user ID from context, never from the request body.
- Do not expose whether an email exists through any other endpoint.

## 9. Orders, ownership, and digital keys

- Every order read and write checks ownership in the service layer: `order.user_id == current_user_id`. A non-owner gets `404`, not `403`, so IDs are not leaked.
- Never expose unallocated digital keys. Key codes are returned only from the order detail endpoint, only for the owning user, and only when the order status is `fulfilled`.
- Key codes are encrypted at rest with AES-256-GCM. The key comes from `KEY_ENCRYPTION_KEY`. Use a fresh random nonce per encryption and store the nonce with the ciphertext.
- Key codes never appear in logs, error messages, list endpoints, the product catalog, or test output. Test fixtures use obviously fake codes.
- Keys are never stored on local disk or in the frontend bundle.

## 10. Checkout and key allocation

- Checkout runs in one database transaction. Any failure rolls back the whole thing: order, payment record, and key allocation.
- Allocate keys with `SELECT ... FOR UPDATE SKIP LOCKED` on available rows, then update their status to `sold` in the same transaction. Key status values are `available`, `reserved`, and `sold`. The `digital_keys_allocation_state` CHECK constraint ties a key's status to its `order_item_id`, so a key cannot be marked allocated without an order link. Duplicate allocation is prevented by the row lock and this constraint. Do not rely on application-level checks alone.
- Idempotency: `UNIQUE(user_id, idempotency_key)` on orders. A repeated `Idempotency-Key` returns the existing order and creates nothing.
- The simulated payment call runs inside the transaction. This is a documented shortcut, recorded in `docs/DECISIONS.md`. Keep it behind a `PaymentProvider` interface so it can move out later.
- Quantity above available stock returns `409` and changes nothing.
- Tests must cover: concurrent buyers for the last key (exactly one wins), declined payment rolling back, and repeated idempotency keys.

## 11. Configuration and secrets

- All configuration comes from environment variables, read once in `internal/config` and validated at startup. The server refuses to start when a required variable is missing.
- Required variables: `DATABASE_URL`, `JWT_SECRET`, `KEY_ENCRYPTION_KEY`, `APP_ENV`. `PORT` is read from the environment with a local default.
- Commit only `.env.example` with placeholder values. `.env` and any real secret file must be in `.gitignore`.
- Never commit credentials, tokens, real emails, phone numbers, or personal data. Seed data uses fictional names and `example.test` addresses.
- Never paste secrets into chat, tests, logs, or docs. If a secret is needed for a command, read it from the environment.

## 12. Frontend standards

- React with TypeScript in `strict` mode. No `any` unless a comment explains why.
- **Never hardcode homepage content or marketplace records in React.** Banners, block titles, block order, products, prices, platforms, and regions come from the API. Hardcoding UI labels and layout is fine.
- Each homepage block loads with its own request and renders inside its own error boundary. One failing block shows an error card in its slot and does not affect other blocks.
- Every data-driven component has three states: loading (skeleton, not a spinner over blank space), error (message and retry), and empty (clear text explaining there is nothing to show).
- Accessibility: semantic HTML, labelled form fields, keyboard operation for menus and search suggestions, visible focus styles, sufficient colour contrast, and `alt` text on images. Target a Lighthouse accessibility score of 90 or higher on the store page.
- Responsive: check layouts at 375, 768, and 1280 px. Use Tailwind mobile-first breakpoints.
- Use the same-origin API under `/api/v1`. Do not add CORS unless the architecture changes.
- Do not copy Eneba logos, licensed fonts, or copyrighted product images. Use placeholder art and Eneba-inspired colours.
- Keep API response types in one module that mirrors `docs/api.md`. Update them together with the backend.

## 13. Testing

- Test behaviour, not implementation. Each test should fail without the change it covers.
- Go: table-driven handler tests with `httptest`, service tests with fakes for repositories, and integration tests against a real PostgreSQL (the Docker Compose database). Use `testify` for assertions.
- Run `go test -race ./...` for changes that touch concurrency or checkout.
- Frontend: React Testing Library for components, including the loading, error, and empty states. Use Playwright for the purchase flow and the homepage block isolation check in Phase 9.
- Run the relevant commands after each phase, and report the exact output:
  - `go vet ./...`
  - `go test ./...`
  - `npm run typecheck`
  - `npm run build`
  - `npm test`
- Do not add tests that only check constants, defaults, or re-exports.

## 14. Deployment

- Build with a multi-stage Dockerfile: Node builds `frontend/dist`, Go builds a static binary with `CGO_ENABLED=0`, and the final image contains only the binary and the static files.
- Migrations run through golang-migrate. Do not rely on GORM AutoMigrate.
- Render free tier: one Web Service and one PostgreSQL instance. Expect cold starts and say so in the README.
- Deploy gates: redeploy and smoke-test the public URL at Phases 0, 3, 4, and 9. A gate fails if `/healthz` or the purchase path does not work on the public URL.
- Deployments require user approval.

## 15. Git and commits

- Commit in small, phase-aligned commits. Commit messages are imperative and describe the change.
- Include this trailer at the end of every commit message:

```
Co-authored-by: Copilot <223556219+Copilot@users.noreply.github.com>
```

- Never rewrite history on `main`. Never use `--no-verify`.

## 16. Documentation and AI log

- `docs/DECISIONS.md`: updated whenever a decision is made or changed.
- `docs/api.md` and `docs/db.md`: updated with any contract or schema change in the same change.
- `README.md`: setup, environment variables, test commands, deployment URL, known shortcuts.
- `docs/ai-logs/`: per-phase exports from `scripts/export_ai_log.py`. Each export is a full snapshot of the session so far, not an increment. Do not edit exported logs by hand. Do not delete them.

## 17. Comments

- Comment only code that needs clarification, such as a non-obvious lock, an invariant, or a security decision.
- Do not restate what the code does.
