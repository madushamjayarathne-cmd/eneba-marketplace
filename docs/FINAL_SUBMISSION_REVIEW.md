# Final submission review: Eneba Internship Assignment 2027

Review date: 2026-12-02 (local). Commit reviewed: `fc3d3c154a97934152a17edae08c94134d39636a` on `main`, which matches `origin/main`.

Results are labelled **executed in this review** or **historical** (from `TEST_REPORT.md`, not re-run here).

## 1. Executive summary

The application is complete, and its checks pass. Backend (including race detector), frontend, build, and E2E all pass against `eneba_test`. The public site responds, and the cross-site write is rejected.

Remaining items, all verified in this pass or documented as limitations:

- **Resolved, Render config:** `GIN_MODE=release` is now under `eneba-api` in [render.yaml](/Users/madushaj/Documents/JobProjects/eneba-marketplace/render.yaml). The live service must still be checked in the Render dashboard.
- **Resolved, AI log:** [docs/ai-logs/phase-3-session-export.md](/Users/madushaj/Documents/JobProjects/eneba-marketplace/docs/ai-logs/phase-3-session-export.md) was regenerated from the current session on 2026-12-02 and reviewed for redaction.
- **Resolved, docs:** the stale header in `render.yaml` is replaced, and `docs/TEST_REPORT.md` has the current results.
- **P2, licensing:** catalog and banner images use Steam CDN game art and Pexels/Unsplash photos. Their usage rights are not verified for public use.

**Verdict: READY WITH LIMITATIONS** (see section 13).

## 2. Assignment compliance matrix

| Requirement | Status | Evidence |
|---|---|---|
| React and TypeScript frontend | PASS | `frontend/` (Vite, React 19, TypeScript), `npm run typecheck` exit 0 |
| Go backend with REST APIs | PASS | `backend/cmd/server`, routes under `/api/v1` in `backend/internal/httpapi` |
| PostgreSQL database | PASS | `backend/migrations/000001`–`000006`; tests run on PostgreSQL |
| Product catalog with filtering, sorting, search, pagination | PARTIAL | Live `/api/v1/products` returns `total: 28`, `page_size`, `offers_count`. Filter and sort coverage was not re-run here (historical tests only) |
| Dynamic, database-driven homepage blocks | PASS | Live `/api/v1/home/blocks` returns 200. Seed defines blocks in `backend/internal/seed`. Frontend has no hardcoded homepage content (rule in `.github/copilot-instructions.md`) |
| Global search with partial names and typos | PASS (historical) | `pg_trgm` plus prefix match, [DECISIONS.md](/Users/madushaj/Documents/JobProjects/eneba-marketplace/docs/DECISIONS.md) D7, D24; `backend/internal/store/catalog_test.go` typo cases |
| Product pages with multiple seller offers | PASS (historical) | `offers_count` in product list; offers in seed data |
| Cart and simulated checkout | PASS | E2E `frontend/e2e/purchase-journey.spec.ts` passed in this review |
| Digital key allocation and delivery | PASS | E2E purchase delivers a key into order history; AES-GCM encryption (D53) |
| Registration, login, protected routes | PASS | E2E registers a user; `RequireAuth` in frontend |
| Order history | PASS | E2E asserts the order appears in history |
| Responsive, Eneba-inspired UI | NOT VERIFIED | No browser check at mobile width in this review |
| GitHub repository | PASS | `https://github.com/madushamjayarathne-cmd/eneba-marketplace`, `main` in sync |
| Public deployment | PARTIAL | `https://eneba-web-aj1s.onrender.com/` returns 200; `/healthz` returns 200; see section 7 |
| Complete AI conversation history | PARTIAL | See section 11 |

## 3. Architecture assessment

- Modular monolith. One Go service serves `/api/v1`. nginx in the web container serves the SPA and proxies `/api` and `/healthz` (`frontend/nginx.conf.template`). This matches D-decisions on the monolith.
- Layering is handlers (`internal/httpapi`), services (`internal/service`), store (`internal/store`), and platform (`internal/platform`). Dependencies are passed through constructors.
- Concern: `backend/start.sh` runs migrations and seed on every container start. This is idempotent (D68), but it means every restart re-runs seed. Acceptable for the free tier and documented.

## 4. Functional verification

Executed in this review: the E2E test above. Historical: tests for search, checkout concurrency and idempotency, and key reservation (`docs/TEST_REPORT.md`).

Not verified in this review: sold-out product behaviour, mobile layout, keyboard navigation, broken images on the live site. The Pexels and Steam URLs were not fetched.

## 5. Actual automated test results (executed in this review)

| Suite | Command | Result |
|---|---|---|
| Backend build | `go build ./...` | exit 0 |
| Backend vet | `go vet ./...` | exit 0 |
| Backend format | `gofmt -l .` | no files listed |
| Backend tests | `go test -p 1 ./... -count=1 -v -cover` with `.env` loaded, `TEST_DATABASE_URL` on `eneba_test` | **255 PASS, 0 FAIL, 0 SKIP** |
| Backend coverage | same run | config 89.7%, httpapi 80.4%, platform 37.3%, seed 72.2%, service 93.2%, store 44.6%, testutil 3.8% |
| Race detector | `go test -race -p 1 ./... -count=1 -v`, same database | **255 PASS, 0 FAIL, 0 SKIP, 0 data races** |
| Frontend lint | `npm run lint` | exit 0 |
| Frontend typecheck | `npm run typecheck` | exit 0 |
| Frontend unit and component tests | `npm run test -- --run` | **10 files, 44 PASS, 0 FAIL** |
| Production build | `npm run build` | exit 0 |
| Dependency audit (prod) | `npm audit --omit=dev` | 0 vulnerabilities |
| E2E | `npm run test:e2e` | **1 PASS, 0 FAIL, 0 SKIP** |

Notes:
- The E2E web server runs `migrate reset`. Its `apiEnv` overrides `DATABASE_URL` with `TEST_DATABASE_URL`, and `migrate reset` refuses names that do not end in `_test` ([backend/cmd/migrate/main.go](/Users/madushaj/Documents/JobProjects/eneba-marketplace/backend/cmd/migrate/main.go)). The development database was not touched.
- The backend count is 255 PASS. The 257 figure in the earlier `TEST_REPORT.md` is historical and cannot be reproduced. Subtests are included in the 255 count. See `TEST_REPORT.md`.

## 6. Security review

- **Passwords:** bcrypt cost 12 (D32, `backend/internal/service/auth.go`).
- **Sessions:** HS256 JWT in an HttpOnly, SameSite=Lax cookie. `Secure` only when `APP_ENV=production` (D33).
- **CSRF:** Origin and `Sec-Fetch-Site` checks (`backend/internal/httpapi/middleware.go`). Live cross-site POST to `/api/v1/auth/login` returns **403** (executed).
- **Keys:** AES-GCM with `KEY_ENCRYPTION_KEY`. Keys are never returned before fulfilment (D48).
- **Checkout:** `FOR UPDATE SKIP LOCKED` and advisory locks (historical tests).
- **Secrets in tracked files:** pattern scan for `JWT_SECRET`, `KEY_ENCRYPTION_KEY`, `POSTGRES_PASSWORD` assignments with values, and token-shaped strings (`gh*_`, `sk-`, private key headers) across tracked files, excluding `docs/ai-logs`, returned **no matches**. `.env` is git-ignored (`.gitignore` line 1).
- **Secrets in AI logs:** the exporter applies regex redaction. Its own source, which is exported in the log, matches the patterns it redacts. Manual review is still required (D31).
- **Not verified:** whether the production `JWT_SECRET` and `KEY_ENCRYPTION_KEY` are strong and unique. They are set in the Render dashboard and were not inspected.
- **Resolved:** `.env.example` had contained the real local development `POSTGRES_PASSWORD` (commit `fc3d3c1`) in the three places that use it. It now holds `CHANGE_ME` placeholders. The local password was rotated in the existing container, and the old value was rejected afterwards. The old value remains in Git history (commits `fc3d3c1`, `7e81a3c`, and the phase-1 log commits `dc4634e`, `bb7d4bc`). History was not rewritten. See D73.

## 7. Deployment verification

Executed non-destructively against the public URL:

| Check | Result |
|---|---|
| `GET /` | 200 |
| `GET /healthz` | 200 |
| `GET /api/v1/products?pageSize=2` | 200, `total: 28` |
| `GET /api/v1/home/blocks` | 200 |
| Cross-site `POST /api/v1/auth/login` with `Origin: https://evil.example` | 403 |

Not performed: registration, checkout or any write on production, as these would create data. The user has not approved them.

Configuration review (`render.yaml`):
- **P1 (resolved in this review):** `GIN_MODE=release` was on `eneba-web`. It is now under `eneba-api` in `render.yaml`. This is a configuration change only, not a redeploy. The live dashboard value must still be confirmed.
- **P2:** the stale header comment on line 1 is replaced.
- `eneba-api` runs `start.sh`, which runs migrate, seed, then the server. `preDeployCommand` is not used because it is unavailable on the free plan.
- Free Postgres expires after 30 days. Free web services sleep when idle, so the first request can be slow.
- `render blueprints validate` was not run (no Render credentials).

## 8. Identified defects and priorities

| ID | Priority | Finding | Location | Status |
|---|---|---|---|---|
| F1 | P1 | `GIN_MODE=release` was on the web service, not the API | `render.yaml` | Resolved: moved to `eneba-api` |
| F2 | P1 | AI log export was stale | `docs/ai-logs/phase-3-session-export.md` | Resolved: regenerated and reviewed |
| F3 | P2 | Stale "Deployment is pending" header | `render.yaml` line 1 | Resolved: header updated |
| F4 | P2 | Backend test count in `TEST_REPORT.md` (257) does not match this run (255) | `docs/TEST_REPORT.md` | Resolved: report updated and the difference explained |
| F5 | P2 | Third-party image licensing not verified | `backend/migrations/000006_catalog_images.up.sql`, `backend/internal/seed/data.go` | Open |
| F6 | P3 | Race tests not re-run in this review | n/a | Resolved: race run passed (255 PASS, 0 races) |

No P0 issues were found. No P1 code defect was found in the executed tests.

## 9. Changes made during this review

- Created this file, then updated it after the fixes below.
- `render.yaml`: `GIN_MODE=release` moved from `eneba-web` to `eneba-api`. The stale "Deployment is pending" header was replaced. No other variables changed.
- `docs/ai-logs/phase-3-session-export.md`: regenerated with `scripts/export_ai_log.py`, with `--redact-env` for `JWT_SECRET`, `KEY_ENCRYPTION_KEY` and `POSTGRES_PASSWORD`.
- `docs/TEST_REPORT.md`: current backend, race, frontend and E2E results.
- No application logic, migrations, production settings or credentials were changed. Nothing was redeployed.

## 10. Known limitations

- Render Blueprint validation was not run (no Render credentials). The live `GIN_MODE` value must be checked in the Render dashboard.
- Free-tier cold starts and 30-day database expiry.
- Third-party images (F5): usage rights are not verified.
- Responsive and keyboard checks were not run in a browser in this review.
- `git diff --check` reports trailing whitespace in verbatim HTTP transcripts inside the AI log. These are captured tool output, and they were kept unchanged to preserve the record.

## 11. AI conversation log completeness

- `docs/ai-logs/phase-3-session-export.md` is generated by `scripts/export_ai_log.py` from `~/.copilot/session-state/e2c3ae64-13c6-4cbf-906f-79592604aa88/events.jsonl`. Final export (2026-12-02 01:28Z): 30 user messages, 1,091 assistant messages, 1,517 tool calls, 1,514 tool results.
- The `## User prompt` heading count is 45. Some headings come from quoted text in tool output, so the count is higher than the number of user messages.
- Redaction review: no literal values of `JWT_SECRET`, `KEY_ENCRYPTION_KEY` or `POSTGRES_PASSWORD` remain. The regex hits that remain are npm version strings such as `fsevents@2.3.3`, the exporter's own regex source, and `CHANGE_ME` placeholders from `.env.example`.
- Other session folders in `~/.copilot/session-state/` belong to unrelated projects. They are not part of this submission.
- Earlier phase logs were consolidated into Git history (commit `6f90d52`).
- Conversations that cannot be exported automatically and must be added manually if they are part of the submission: any ChatGPT or other external chat. None were identified in this review.

## 12. Outstanding submission requirements

1. Confirm `GIN_MODE=release` on the `eneba-api` service in the Render dashboard.
2. Run `render blueprints validate` with a Render workspace, if available.
3. Decide on replacing or licensing third-party images (F5).
4. Add any external AI conversations manually, if they are required.

## 13. Final submission readiness verdict

**READY WITH LIMITATIONS.**

The backend passes in full, including the race detector (255 PASS, 0 FAIL, 0 SKIP). The frontend lint, typecheck, unit tests, build and E2E all pass. All database tests use `eneba_test`. Remaining items are the Render dashboard check, Blueprint validation, and image licensing. These are documented limitations, not blockers.

