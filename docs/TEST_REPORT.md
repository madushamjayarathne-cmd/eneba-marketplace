# Test report

Date: 2026-11-30. Scope: backend unit and integration tests, frontend unit and component tests, and the Playwright Chromium purchase journey. Every result below comes from a command run during this pass. Nothing is claimed beyond that.

## Environment

- Go 1.27.4 (darwin/arm64), Node v24.21.0, npm 11.19.0.
- PostgreSQL 17 from `compose.yaml` on port 5432 (`TEST_DATABASE_URL` points at `eneba_test`).
- Vitest 5.1.2, `@vitest/coverage-v8` 5.1.2, `@playwright/test` 1.65.1 (Chromium only).

## Commands executed and results

### Backend (run from `backend/`)

| Command | Result |
| --- | --- |
| `gofmt -l .` | No files listed. |
| `go vet ./...` | No findings. |
| `set -a; . ../.env; set +a; go test -p 1 ./... -count=1 -v -cover` | 255 PASS, 0 FAIL, 0 SKIP (executed in this pass). |

The `.env` file must be loaded so `TEST_DATABASE_URL` points at `eneba_test`. Without it, the database tests skip silently and the httpapi and store packages report 0% coverage.

Why the count is 255, not the earlier 257: the `-v` output counts every `--- PASS` line, including nested subtests. This pass found 78 top-level `Test` functions passing and 255 PASS lines in total. The earlier 257 figure is historical. It was recorded in an earlier pass and cannot be reproduced from the current code. Running the earlier commit `6f90d52` against `eneba_test` in a temporary worktree gave 170 PASS and 36 FAIL. The cause of those 36 failures was not investigated, so the 257 figure is unverified and should not be cited.

Per-package statement coverage (`go test -cover`):

| Package | Coverage |
| --- | --- |
| `internal/config` | 89.7% |
| `internal/httpapi` | 80.4% |
| `internal/platform` | 37.3% |
| `internal/seed` | 13.2% |
| `internal/service` | 93.2% |
| `internal/store` | 44.6% |

Race detector (executed in the final verification pass, 2026-12-02): `go test -race -p 1 ./... -count=1 -v` with `.env` loaded and `TEST_DATABASE_URL` on `eneba_test`: 255 PASS, 0 FAIL, 0 SKIP, 0 `DATA RACE` warnings. All seven packages report `ok`.

The earlier race run (113 PASS) covered only three packages (`store`, `httpapi`, `platform`) and is superseded by this run.

### Frontend (run from `frontend/`)

| Command | Result |
| --- | --- |
| `npx oxlint` (`npm run lint`) | Exit code 0, no findings. |
| `npm run typecheck` (`tsc -b`) | Passed. |
| `npm run test:coverage` (Vitest + V8) | 10 files, 44 tests, all passed. |
| `npm run build` | Passed. |
| `npx playwright test` (Chromium, `eneba_test`) | 1 test passed. |

Re-run on 2026-12-02 in the final verification pass: lint exit 0, typecheck exit 0, 10 files and 44 tests passed, build exit 0, Playwright 1 passed (4.9 s), all against `eneba_test`.

Frontend V8 coverage (`src/**/*.{ts,tsx}`, excluding tests and `main.tsx`), from the final run:

- Statements 41.17%, branches 36.68%, functions 34.43%, lines 39.84%.
- Coverage is low overall because many page components (checkout, register, orders, account settings) have no component tests. New RTL tests cover the cart page, product page navigation, and the order detail confirmation and key copy. Coverage is reported as-is, not padded.

### End-to-end journey

`e2e/purchase-journey.spec.ts` runs against the test database only (`TEST_DATABASE_URL`, enforced by a `*_test` name guard in [playwright.config.ts](../frontend/playwright.config.ts)). Steps: register, log in, search "Ember Tides", open the product, add an offer to the cart, check out with the simulated approved payment, receive a digital key, and see the order in order history. Result: 1 passed (3.8 s). Playwright runs `migrate reset`, `up`, `seed` and then starts the servers, so each run begins from a fresh `eneba_test` database. The reset refuses any database name not ending in `_test`.

Seed idempotence was checked on `eneba_test`: after two `seed` runs the counts were 276 keys, 83 offers, 28 products and 4 blocks, unchanged from before.

## Test scenarios

- **Backend service:** registration and login validation, password rules, checkout pricing and idempotency, catalog filtering and sort, homepage blocks, orders.
- **Backend httpapi:** CSRF and Origin rejection, JSON decoding (unknown fields, trailing data, 64 KB limit), auth 401s, cross-user order access, profile updates.
- **Backend platform:** bcrypt, JWT (expired, wrong secret, `alg none`), AES-GCM key encryption (tampering, wrong key, key length).
- **Backend seed:** key target, offer price, placeholder URLs, bounds across real data.
- **Backend store (integration on `eneba_test`):** repository operations, migrations, pg_trgm search, idempotent checkout, concurrent key allocation (no duplicates).
- **Frontend:** `validateRegistration` (table tests for each rule and the password boundaries) and `RegisterPage` (password mismatch shows a field message and does not submit), cart state, account menu, catalog params, money, safe-next redirects.
- **E2E:** the critical purchase journey above.

## Defects found and fixed

1. **Oversized body with trailing data returned 400 instead of 413.** `decodeJSON` in [middleware.go](../backend/internal/httpapi/middleware.go) checked `*http.MaxBytesError` only on the first decode. A body over 64 KB whose extra bytes came after a valid object returned `400 VALIDATION_ERROR`. The trailing-data check now also returns `413 PAYLOAD_TOO_LARGE`. Found by `TestDecodeJSONBodyRules/body_one_byte_over_64_KiB`.
2. **E2E server refused to start (key mismatch).** The API startup check (`VerifyKeyCipher`) failed because `eneba_test` held keys encrypted with a different key. The integration suite seeds the test DB with the fixed `testutil.TestKey()`, and the seed is idempotent, so whichever key ran first won. Fix: the E2E API uses the same fixed test key in [playwright.config.ts](../frontend/playwright.config.ts). This is a non-production test key. The `.env` key is not used for the test database.
3. **E2E web server blocked by Vite's project lock.** Vite refused to start because the user's dev server holds the project lock. The E2E web server now passes `--bypass-lock`. It uses ports 8081 and 5174, so the dev server is not affected.
4. **E2E locator was ambiguous (test defect, not an app defect).** `getByRole('link', { name: 'Cart, 1 item' })` also matched the new "Go to cart, 1 item" link, because Playwright matches names by substring. The spec now uses `exact: true`. The app behaviour was correct.

## Coverage gaps and limitations

- Frontend page-level coverage is still partial. Checkout loading/success/error, register, account settings, and protected-route redirects have no component tests yet.
- The E2E test writes real rows in `eneba_test`. The Playwright setup resets the database before each run.
- Integration tests and E2E share `eneba_test`. Seeded keys depend on whichever key ran first. Running the E2E suite after integration tests requires the same test key, which the config now enforces.
- Seed tests are pure-function only. The rerun behaviour of `seed.Run` is covered indirectly through the integration setup, not by a dedicated test. `internal/seed` coverage is 13.2%.
- Seed product and banner images are external `placehold.co` URLs. The repository contains no product or banner image files, and the app depends on a third-party host to render them. Re-seeding refreshes product `image_url` on conflict and rebuilds banner rows.
- The E2E journey is Chromium-only, with one worker, and is not run in CI.
- Not verified: visual regression, mobile-viewport E2E, the sign-in return-to-checkout flow end to end, and the real Eneba or Render deployment.

## Next steps

- Add RTL tests for checkout states, cart quantities, and protected-route redirects.
- Render Blueprint validation (`render blueprints validate`) and a live deployment smoke test are pending. They need the user's Render workspace.
- Keep the test-key note in `.env.example` consistent with the E2E config.
