# Collina API: Implementation Plan

Status: **draft for review**. No code has been written yet.
Sources: *Collina – Software Requirements Specification* (SRS) and *Collina – Technical Document* (TD), plus the architecture of `bff-devicehub-ordermanager` (structure only; no code, config, secrets or private libraries are reused).

---

## 1. Decisions taken

| Topic | Decision | Differs from TD? |
|---|---|---|
| Repo | Standalone repo `collina-api` on GitHub (not created yet). Self-contained, so it can move into a monorepo later with `git subtree` plus a module rename | Yes (TD = monorepo) |
| Architecture | Same layering as order manager: `cmd → internal/bootstrap → transport/http → usecases → repositories` | – |
| API style | Spec-first. The OpenAPI file in `docs/` → `oapi-codegen` generates chi server interface, types and embedded spec; kin-openapi validates every request | – |
| Shared lib | Rebuild the needed parts of `grow-common-go-util` **in-repo** under `pkg/` with the same call style (`response.ProcessResponse`, `error_handler.NewNotFoundError`, `logger.From(ctx)` …) | – |
| Database | **MySQL 9.7 LTS through upper/db v4 (mysql adapter)**. LTS, not an Innovation release, in every environment (decided 23 Nov), same as the reference, with `domain/` structs and one repository per table under `repositories/mysql/` | Yes (TD = PostgreSQL + sqlc + pgx) |
| Foreign keys | **No FK constraints.** Relationships are plain `*_id` columns (indexed where queried); usecases check references and do cascade / set-null / restrict inside transactions | Yes (TD implies FKs) |
| Scope | **Launch (phase 1) only.** Later-phase features are not started | – |
| IDs | **UUID primary key only** (`id CHAR(36) DEFAULT (UUID())`), used in URLs and responses | – |
| Admin auth | **Server-side sessions** in an HttpOnly `__Host-` cookie, plugged into the OpenAPI `AuthenticationFunc` hook (cookie security scheme instead of JWT) | – |
| Response format | **Order-manager envelope** `{ data, code, message, resourceId, requestId }` | Yes, so the frontend devs must be told |
| Binaries | One `cmd/main.go` with subcommands: `api`, `worker`, `seed <task>`. One Docker image | Yes (TD = 3 cmd dirs) |
| Config | `config/*.yaml` with **non-secret defaults only**; every key can be overridden by env; secrets come only from env; `.env.example` lists all of them | – |
| Team APIs | **Launch minimum**: auth plus invite-accept only; staff are created by CLI (`seed invite`). Members/invites/roles routes come later | – |
| SEO / redirects admin | **Later**. Launch has the `redirects` table, the migration import and the public lookup route only | – |
| Image storage | **Cloudflare R2** in staging/production; a local `./uploads` folder in dev. Code uses a small `Storage` interface with `local` and `r2` implementations, chosen by config (decided 23 Nov; built in M3) | – |
| Local dev | **No Docker for now**: `go run ./cmd/main.go` against local MySQL and Redis (Homebrew); manual testing with Bruno/Postman. Dockerfile and compose come before staging | – |

---

## 2. Repository structure

```
collina-api/
├─ cmd/
│  └─ main.go                      # parses subcommand → internal.Run(os.Args)
├─ internal/
│  ├─ bootstrap.go                 # RunAPI(), RunWorker(), RunSeed(); shared init (config, logger, db, redis, repos)
│  ├─ model.go
│  └─ seed/                        # superadmin, invite, maintenance on|off, demo data
├─ config/
│  ├─ applicationConfig.go         # typed ApplicationConfig + Load (yaml → env override → validate)
│  ├─ app.yaml                     # service name, port, mode, version, timezone, base URLs, CORS origin
│  ├─ database.yaml                # host, port, db, pool sizes (no password)
│  ├─ redis.yaml
│  ├─ logger.yaml
│  ├─ mail.yaml                    # provider (smtp = Brevo relay), host/port (credentials and sender in env)
│  ├─ storage.yaml                 # R2/MinIO endpoint, bucket, CDN base URL (no keys)
│  └─ security.yaml                # cookie name, session TTLs, rate limits, token TTLs
├─ pkg/                            # in-repo replacement for grow-common-go-util
│  ├─ config/                      # YAML loader + env override
│  ├─ logger/                      # slog wrapper: Base(), From(ctx), With(ctx,l), SetString/SetError…
│  ├─ request/                     # ReadRequestJSONBody, request-id context
│  ├─ response/                    # Response struct, ProcessResponse, HandleError, timing
│  ├─ error_handler/               # typed errors → HTTP status (400/401/403/404/409/422/429/500)
│  ├─ codes/                       # response code constants
│  ├─ database/                    # upper/db mysql session Init/Close (UTC session time zone)
│  ├─ cache/                       # Redis client + helpers (rate limit, cache get/set/del by prefix)
│  ├─ session/                     # session context Put/Get (replaces jwt.GetJWTToken)
│  ├─ monitoring/                  # StartTracking/EndTracking (slog timings; Sentry hook later)
│  ├─ apptime/                     # UTC storage, Asia/Colombo display helpers
│  ├─ password/                    # Argon2id hash/verify + strength rules (FR-AUTH-05)
│  ├─ token/                       # 32-byte random tokens + SHA-256 hashing
│  ├─ mailer/                      # SMTP (Brevo relay, all environments); Resend API as an alternative
│  ├─ storage/                     # S3-compatible client (R2 prod, MinIO local)
│  ├─ queue/                       # asynq client/server wrapper
│  ├─ imaging/                     # govips: WebP variants 320/640/1024/1600
│  ├─ sanitize/                    # bluemonday policy for rich text
│  └─ turnstile/                   # Cloudflare Turnstile verify
├─ constant/
│  ├─ constant.go                  # CommonResponse, SearchResult, statuses, page defaults
│  └─ permission.go                # permission constants + role→permission map (= SRS table)
├─ common/                         # helpers.go, pointer.go, types.go
├─ keys/context.go                 # typed context keys
├─ docs/
│  ├─ collina-api-openapi-spec-V1.0.0.json   # single source of truth; also generates TS types for both frontends
│  └─ IMPLEMENTATION_PLAN.md
├─ transport/http/
│  ├─ endpoint/                    # GENERATED: request-response-gen.go, chi-server-endpoint-gen.go, swagger-spec-gen.go
│  ├─ http-router.go               # chi router, middleware chain, HandlerFromMux
│  ├─ http-route-helper.go         # allowUnknownFields / bypass lists (as in reference)
│  ├─ validation-middleware.go     # OpenAPI validation + request context/logger
│  ├─ session-authenticator.go     # cookie security scheme → load session → put member in ctx
│  ├─ permission-middleware.go     # reads `x-permission` on the matched operation → 403
│  ├─ security-middleware.go       # CSRF header check, security headers, rate limits
│  ├─ http-transport-interface.go  # HttpTransport, Health, populateResponse
│  ├─ auth-http-transport-interface.go
│  ├─ product-http-transport-interface.go
│  ├─ category-http-transport-interface.go
│  ├─ brand-http-transport-interface.go
│  ├─ badge-http-transport-interface.go
│  ├─ image-http-transport-interface.go
│  ├─ enquiry-http-transport-interface.go
│  ├─ setting-http-transport-interface.go
│  └─ public-http-transport-interface.go
├─ usecases/
│  ├─ common.go
│  ├─ auth-usecase.go  product-usecase.go  category-usecase.go  brand-usecase.go
│  ├─ badge-usecase.go image-usecase.go   enquiry-usecase.go   setting-usecase.go
│  ├─ public-catalog-usecase.go  public-enquiry-usecase.go  revalidate-usecase.go
│  └─ tob/                         # DTOs per module (auth.go, product.go, enquiry.go …)
├─ repositories/
│  ├─ bindings.go                  # DataRepository (global, as in reference)
│  ├─ domain/                      # one struct per table, CollectionName()
│  └─ mysql/                       # one repository per table; FindOne/FindAll/FindCount/Create/UpdateOne/DeleteOne + getSession(tx)
├─ jobs/                           # asynq task types + handlers (email, image, revalidate)
├─ templates/email/                # html/template + plain-text versions
├─ db/migrations/                  # golang-migrate SQL (up/down)
├─ tools/migrate-wp/               # WordPress export → import (FR-MIG-01..06), run as `seed import-wp`
├─ generate-code.sh                # pinned oapi-codegen; no per-developer paths
├─ Dockerfile                      # multi-stage, distroless, libvips
├─ docker-compose.yaml             # local: mysql, redis (+ api, worker); email goes to Brevo, images to ./uploads
├─ .env.example  .gitignore  README.md  CLAUDE.md
├─ release-note/
└─ .github/workflows/ci.yaml       # gofmt, go vet, staticcheck, tests, docker build
```

### Request flow (same as reference)
```
chi router
 → middleware.RequestID → CORS (admin origin only, credentials) → security headers
 → OapiRequestValidator (finds route, validates body/params, runs AuthenticationFunc for `session` scheme)
 → permission check (x-permission on the operation vs. member role)
 → CSRF header check on state-changing admin requests
 → HttpTransport.<Operation>  (monitoring.StartTracking, read body, call usecase)
 → Usecase (business rules, repositories.DataRepository.*, queue jobs, cache invalidation)
 → response.ProcessResponse / response.HandleError
```

### OpenAPI conventions
- Security schemes: `session` (apiKey, in: cookie). Public operations use `security: []`.
- Each admin operation declares `x-permission: products.edit` (etc.). The middleware enforces it, so the permission table lives next to the route definition.
- Routes are mounted at `/v1/public/...` and `/v1/admin/...` (TD §5).
- JSON is camelCase (as in reference).

### Response envelope (frontends must be told)
```jsonc
// success
{ "data": {...}, "code": "OK", "message": "OK", "resourceId": "uuid|''", "requestId": "..." }
// list
{ "data": { "result": [...], "total": 123, "page": 1, "perPage": 20 }, "code": "OK", ... }
// error
{ "data": {}, "code": "VALIDATION_FAILED", "message": "...", "requestId": "...", "fields": { "email": "invalid" } }
```
Schema errors → 400 (validator). Business validation → 422 with `fields`. Auth → 401, role → 403, rate limit → 429.

---

## 3. Database (Launch tables only)

MySQL 9.7 LTS, InnoDB, `utf8mb4` / `utf8mb4_0900_ai_ci` (case-insensitive, so emails and slugs compare without `citext`). All tables use `id CHAR(36) PK DEFAULT (UUID())` and `created_at`/`updated_at DATETIME(3)` stored in UTC (the connection forces `time_zone='+00:00'`). Names are snake_case and plural.

| Migration | Tables |
|---|---|
| 0001_access | `members`, `sessions`, `auth_tokens` |
| 0002_media | `images` |
| 0003_catalogue | `categories`, `brands`, `badges`, `products` (+ `FULLTEXT(name, sku, short_description)`), `product_categories`, `product_badges`, `product_specs`, `product_pack_options`, `product_images`, `product_relations` |
| 0004_enquiries | `enquiries` (`number BIGINT AUTO_INCREMENT UNIQUE`, table `AUTO_INCREMENT=1001`), `enquiry_items`, `enquiry_events` |
| 0005_site | `settings` (key / `JSON` value), `redirects` |

Postgres → MySQL substitutions: JSONB → `JSON`; `tsvector` + GIN → `FULLTEXT` index with `MATCH … AGAINST` in boolean mode, plus a `LIKE` fallback on SKU; sequence → `AUTO_INCREMENT` on `enquiries.number` (the UUID stays the PK); enums → `VARCHAR` with `CHECK` constraints, mirrored in `constant/`. golang-migrate runs with the `mysql` driver.

Additions to the TD model:
- `products.updated_by` is needed for "last edited by" (FR-CAT-15).
- `members.failed_logins` is not needed because lockout lives in Redis.
- Category page sections (grades, applications, why-this-product, packaging, FAQ) live in `categories.page_content` JSON. See open question Q3.

Redis keys: sessions are **not** in Redis (MySQL `sessions` table per TD); Redis holds rate limits, login lockout, public API cache (5 min, prefix-invalidated on admin writes), the `maintenance` flag and the asynq queues.

---

## 4. Launch API surface

### Public (`/v1/public`, no auth, cached)
`GET settings` · `GET categories` · `GET categories/{slug}` · `GET products` (q, category, brand, type, dietary, packaging, sort, page) · `GET products/{slug}` · `GET brands` · `GET badges` · `POST enquiries` · `POST contact` · `GET redirects/{path}` · `GET status`

### Admin (`/v1/admin`, session + permission)
| Area | Routes | Permission |
|---|---|---|
| Auth | `POST auth/login`, `POST auth/logout`, `GET auth/me`, `POST auth/forgot`, `POST auth/reset`, `GET auth/token/{token}`, `GET/POST auth/invite/{token}` | public / any member |
| Products | `GET/POST products`, `GET/PATCH/DELETE products/{id}`, `POST products/{id}/duplicate`, `POST products/{id}/archive`, `POST products/bulk` | products.view / products.edit |
| Images | `POST images` (multipart), `PATCH/DELETE images/{id}` | products.edit |
| Categories | `GET/POST categories`, `PATCH/DELETE categories/{id}` | catalogue.* |
| Brands / Badges | `GET/POST brands|badges`, `PATCH/DELETE brands|badges/{id}` | catalogue.* |
| Enquiries | `GET enquiries`, `GET/PATCH enquiries/{id}`, `POST enquiries/{id}/reply`, `POST enquiries/bulk`, `GET enquiries/export.csv` | enquiries.view / .edit / .delete |
| Settings | `GET settings`, `PATCH settings/{group}` | settings.edit |

### CLI (`collina seed …`)
`superadmin` (env `SEED_ADMIN_*`, once only) · `invite --name --email --role` (sends invitation; replaces the Team screens at launch) · `maintenance on|off [--until --message]` · `demo` (local seed data) · `import-wp` (migration).

### Worker tasks (asynq, retry 5× with backoff)
`email:send` (invitation, reset, enquiry alert, acknowledgement, reply) · `image:process` (WebP variants → R2, update `images.variants`) · `site:revalidate` (signed call to Next.js for changed paths/tags).

### Not in Launch (designed for, not built)
Team management routes, dashboard, content/pages, media library, SEO and redirects admin, maintenance admin, activity log, enquiry notes/assignment/deal/source tracking, CSV product import/export, revisions.

---

## 5. Cross-cutting rules

- **Auth:** Argon2id, session token in `__Host-` cookie (HttpOnly, Secure, SameSite=Lax), only the SHA-256 is stored. TTL is 12 h, or 30 days with Remember me, sliding. Logout or reset deletes sessions. A suspended member is rejected on the next request.
- **Lockout:** 5 failed logins per email → 15 min block (Redis); there's a per-IP counter too.
- **Tokens:** invite 72 h, reset 1 h, single use. Resend invalidates the previous token.
- **Last SuperAdmin** can never be removed or demoted; only a SuperAdmin grants SuperAdmin.
- **Public forms:** Turnstile verify → rate limit 5/IP/10 min → validate → one transaction (enquiry + items + `received` event) → queue alert and acknowledgement.
- **Rich text** is sanitised with bluemonday on write.
- **Uploads:** content-sniffed JPG/PNG/WebP, ≤ 5 MB.
- **Cache:** every admin write clears matching Redis prefixes and queues `site:revalidate`.
- **Errors:** every response carries `X-Request-ID`; 5xx never leaks internals.
- **Wording:** "Enquiry" everywhere, never "quote"; UK English in user-facing text.
- **Tests:** every route gets success, validation-failure and permission-denied tests (TD §12), run against MySQL/Redis from docker-compose.

---

## 5a. Sample data first, real data later

Decision (22 Nov): build and demo every feature against a **complete sample dataset**; the client's real catalogue is loaded later (M6) through the **same loader**.

- **Format:** JSON fixtures in `internal/seed/fixtures/` (categories.json, brands.json, badges.json, products.json, members.json, enquiries.json, settings.json, redirects.json). `collina seed demo` loads them idempotently (upsert by slug/email). It refuses to run when `mode=production`.
- **Real data later:** the WordPress export / client spreadsheet is converted into the same fixture format and loaded by the same code (`collina seed import --dir <path>`), so migration doesn't need a second loader.
- **Images:** generated placeholder images go through the real upload pipeline (R2/MinIO + WebP variants), so the image path is tested end to end.

Sample set, sized so every feature and filter has something to show:

| Entity | Sample content | Exercises |
|---|---|---|
| Categories | The 6 SRS categories, each with 2–4 subcategories (e.g. Ceylon Tea → Black / Green / Herbal & Wellness / Gift Packs), hero + card images, and full `page_content` (eyebrow, intro, grades/range cards, applications, why-this-product, packaging & supply, FAQ) | category tree, mega-menu and Home toggles, sort order, category template sections |
| Brands | CinnaCollina, King Thambili, Coko Smiles, Melico, Yenaila, Collina, with logo placeholder, accent colour and sort order | brands row, brand filter, product counts |
| Badges | Certifications: USDA Organic, EU Organic, HACCP, ISO 22000 · Dietary: Vegan, Gluten-free, Non-GMO · Quality: Hand-picked, Single origin, No added sugar | badge groups, "show on cards", dietary filter, usage counts |
| Products | ~30 products using names from the current sites (Uva Tea, BOP, Ceylon Cinnamon Elixir, Coco Smiles, Pure King Coconut, Organic Coconut Milk…). They cover all types (Organic/Conventional/Both); all availability values; published/draft/archived; featured; hidden; multi-category; specs; 1–4 pack options with MOQ and one default; 1–4 images; related products; WhatsApp overrides; and at least 1 Food Ingredients product | listing filters, sort, search, pagination, product detail, bulk/row actions |
| Members | One per role: SuperAdmin (via `seed superadmin`), Admin, Editor, Sales, plus one pending invite and one expired token. Dev-only passwords live in `.env.example`, never in fixtures | login, permissions per role, invite accept, link expired |
| Enquiries | ~20: every status, unread/read, overdue (> 24 h, no reply), multi-product with pack + quantity, sample requests, several countries, 3–4 "General" contact messages, timeline events | enquiry list tabs/filters/search, overdue flag, detail, CSV export |
| Settings | Every group filled (company, branding, website + Home stats, enquiry form options, notifications, contact & social, WhatsApp) | public settings, footer, enquiry form options |
| Redirects | 10–15 entries using the real old URL patterns (`/product/<slug>/`, `/product-category/tea/regional-tea/`, `/fruit-juice/`, `/ceylon-cinnamon-organic-and-conventional/`) | redirect lookup + 301 |

Findings from the current sites (22 Nov crawl) that shape the real migration later: cinnacollina.com has 16 products and cielaan.com has 90 (≈85 tea). The tea subcategories overlap heavily and there are many duplicate tea products. Cinnamon and Food Ingredients have no products, only pages. No product has a SKU, pack options or specifications, so the client must supply them.

---

## 6. Build order

Today is 22 Nov. The demo is 1 Dec and go-live is 31 Dec.

| # | Milestone | Contents | Target |
|---|---|---|---|
| M1 | Foundation | repo, `pkg/*`, config, bootstrap with subcommands, docker-compose (MySQL 9.7 LTS, Redis), migrations 0001–0005, OpenAPI skeleton + codegen, health route, CI | 23–24 Nov |
| M2 | Access | sessions, login/logout/me, lockout, forgot/reset, invite accept, token check, `seed superadmin` / `seed invite`, permission middleware, worker + email templates | 25–26 Nov |
| M3 | Catalogue admin | categories, brands, badges, image pipeline, products CRUD/bulk/duplicate/archive | 27–29 Nov |
| M4 | Public + enquiry submit | all `/public` routes, Redis cache, Turnstile, enquiry/contact POST, alert + acknowledgement emails | 29–30 Nov → **demo 1 Dec** |
| M5 | Enquiries admin + settings | list/detail/status/bulk/reply/timeline/CSV/overdue, settings groups, revalidation | 1–7 Dec |
| M6 | Real data | convert WordPress export + client data into fixtures → `seed import`, category mapping, full redirect list, maintenance CLI | 8–14 Dec |
| M7 | Hardening | test coverage, security headers, rate limits review, backup/restore scripts, staging | 15–21 Dec |

The timeline is tight. M1–M4 before the demo is achievable only if the frontends work against the spec in parallel, so **the OpenAPI spec for M2–M4 should be written first, in M1**, and shared.

---

## 7. Open questions

1. ~~GitHub org/user~~ Resolved: module path is `github.com/OshanDAS/collina-api`.
2. ~~Response envelope~~ Resolved: Oshan tells the frontend devs; the README documents the envelope (the spec does not).
3. ~~Category page content~~ Resolved: stored in `categories.page_content` JSON, filled by the sample fixtures now and by real content later. Whether the admin can edit the richer sections at launch is still a client/Eran question; the backend supports it either way.
4. ~~Email provider~~ Resolved (23 Nov): **Brevo SMTP relay in every environment** (local, staging, production), so dev and prod use the same service. Until the client's domain is verified in Brevo the sender is one verified address; then it becomes `no-reply@<client-domain>` (config only). The Resend provider stays in the code as an alternative.
5. ~~OpenAPI format~~ Resolved: JSON, as in the reference.
6. ~~Pinned tools~~ Resolved: latest stable oapi-codegen v2 and kin-openapi, pinned in `go.mod` / `generate-code.sh` once chosen (verify the pair builds together in M1).
