# Collina API

Go backend for the Collina B2B export catalogue: it serves the public website (Next.js) and the admin panel (React).
One REST API. `/v1/public/*` routes are read-only and need no auth. `/v1/admin/*` routes need a session cookie and a role permission.

Stack: Go · chi · oapi-codegen (spec-first) · kin-openapi validation · upper/db · MySQL 9.7 LTS · Redis · asynq (background jobs).

---

## Local setup

**Prerequisites:** Go (see `go.mod`), **MySQL 9.7 LTS** running locally (the same version as production), Redis (`brew install redis && brew services start redis`), and a Brevo account for email (the same service in every environment).

1. **Create the database and user.** Run this once in DBeaver or the `mysql` CLI as root, and choose your own password:
   ```sql
   CREATE DATABASE collina CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci;
   CREATE USER 'collina'@'localhost' IDENTIFIED BY 'choose-a-password';
   GRANT ALL PRIVILEGES ON collina.* TO 'collina'@'localhost';
   ```
2. **Add your secrets:**
   ```bash
   cp .env.example .env      # then set COLLINA_DB_PASSWORD=choose-a-password
   ```
   For email, also set `COLLINA_SMTP_USER`, `COLLINA_SMTP_PASSWORD` (Brevo → SMTP & API → SMTP) and `COLLINA_MAIL_FROM_ADDRESS` (a sender verified in Brevo).
   Emails sent locally are real: send invites and resets only to inboxes you own.
3. **Create the tables:**
   ```bash
   go run ./cmd/main.go migrate up
   ```
4. **Start the API:**
   ```bash
   go run ./cmd/main.go          # http://localhost:8080
   curl localhost:8080/health
   ```
5. **Start the worker** (sends emails) in a second terminal:
   ```bash
   go run ./cmd/main.go worker
   ```
6. **Create the first Super Admin** (once): set `SEED_ADMIN_NAME`, `SEED_ADMIN_EMAIL` and `SEED_ADMIN_PASSWORD` in `.env`, then:
   ```bash
   go run ./cmd/main.go seed superadmin
   ```

## Commands

| Command | What it does |
|---|---|
| `go run ./cmd/main.go` / `… api` | Start the HTTP API |
| `go run ./cmd/main.go worker` | Run background jobs (emails); needs Redis |
| `go run ./cmd/main.go seed superadmin` | Create the first Super Admin from `SEED_ADMIN_*` (runs once) |
| `go run ./cmd/main.go seed invite --name N --email E --role R` | Invite a staff member (`admin`, `editor` or `sales`); prints the link and queues the email |
| `go run ./cmd/main.go migrate up` | Apply all pending migrations |
| `go run ./cmd/main.go migrate down [n]` | Roll back the last `n` migrations (default 1) |
| `go run ./cmd/main.go migrate version` | Show the current migration version |
| `go run ./cmd/main.go migrate force <v>` | Clear a "dirty" state after fixing a failed migration |
| `go run ./cmd/main.go help` | List commands |
| `./generate-code.sh` | Regenerate `transport/http/endpoint` from the OpenAPI spec |
| `go test ./...` | Run the tests |

More `seed` tasks (demo data, maintenance) arrive with their milestones.

## Testing the API

- **Bruno:** open the `api-collection/` folder as a collection and select the `local` environment.
- **Postman:** import `http://localhost:8080/openapi.json` (served when `expose_spec: true`; always off in production).

---

## Response format

> **Frontend developers:** this API uses the envelope below. It is **not** the `{ data, meta }` / `{ error: {...} }` shape described in the Technical Document.

Every response, success or error, has the same top-level shape. All keys are camelCase.

```jsonc
// success: 200 / 201
{
  "data": { ... },             // the payload (object or list wrapper, see below)
  "code": "OK",                // machine-readable result code
  "message": "OK",             // human-readable message
  "resourceId": "uuid",        // only when the request targets or creates one resource
  "requestId": "c0a8…/abc-01"  // also in the X-Request-Id header; quote it when reporting a bug
}

// list endpoints: data is a page wrapper
{
  "data": { "result": [ ... ], "total": 134, "page": 1, "perPage": 20 },
  "code": "OK", "message": "OK", "requestId": "…"
}

// error: 4xx / 5xx
{
  "data": {},
  "code": "VALIDATION_FAILED",
  "message": "Please check the highlighted fields",
  "requestId": "…",
  "fields": { "email": "Enter a valid email address" }   // 422 only
}
```

| HTTP | `code` | When |
|---|---|---|
| 400 | `API_ROUTE_FAILED` / `BAD_REQUEST` | Request doesn't match the spec, or the body isn't valid JSON |
| 401 | `UNAUTHORIZED` | Not signed in, or the session expired |
| 403 | `FORBIDDEN` | Signed in, but the role lacks permission |
| 404 | `NOT_FOUND` | Unknown route or resource |
| 409 | `CONFLICT` | Duplicate (e.g. slug or SKU already used) |
| 422 | `VALIDATION_FAILED` | Business rule failed; see `fields` |
| 429 | `TOO_MANY_REQUESTS` | Rate limit or login lockout |
| 500 | `INTERNAL_ERROR` | Server error. The message is always generic; use `requestId` to find the log |
| 503 | `SERVICE_DEGRADED` | `/health` only: MySQL or Redis is down |
| 401 | `INVALID_CREDENTIALS` | Login: wrong email or password, or the account is suspended |
| 403 | `CSRF_FAILED` | State-changing admin request without the `X-CSRF-Token` header |
| 404 | `LINK_EXPIRED` | Invite/reset link is invalid, used or expired: show the Link Expired screen |

429 responses carry a `Retry-After` header (seconds).

Lists accept `page` (default 1) and `perPage` (default 20, max 100).
Times are ISO-8601 UTC. IDs are UUID strings.

---

## Admin authentication (for the admin panel developers)

- **Session cookie.** `POST /v1/admin/auth/login`, `POST /v1/admin/auth/invite/{token}` and `POST /v1/admin/auth/reset` set an HttpOnly cookie (`__Host-collina_session`). JavaScript can't read it; the browser sends it automatically. Call the API with `credentials: 'include'` (fetch) or `withCredentials: true` (Axios).
- **CSRF header.** Every POST/PUT/PATCH/DELETE under `/v1/admin` (login too) must send `X-CSRF-Token` with any non-empty value, e.g. `X-CSRF-Token: 1`. Set it once on the Axios instance.
- **Who am I.** `GET /v1/admin/auth/me` returns the member and their `permissions` (use them to hide menu items and buttons; the API checks every request anyway).
- **Emailed links** open these admin routes: `/invite/{token}` (Accept Invitation) and `/reset-password/{token}` (Reset Password). On load, call `GET /v1/admin/auth/invite/{token}` or `GET /v1/admin/auth/token/{token}`; a 404 `LINK_EXPIRED` means show the Link Expired screen.
- **Sessions** last 12 hours, or 30 days with "Remember me", and are extended while the member is active. After 5 wrong passwords an email is locked for 15 minutes (429).

## Project structure

```
cmd/main.go                 entry point → internal.Run (subcommands)
internal/                   bootstrap (config → logger → MySQL → Redis → HTTP) and migrate command
config/                     YAML defaults + applicationConfig.go (app-specific settings)
pkg/                        shared libraries: config, logger, request, response, error_handler,
                            codes, database, cache, monitoring, apptime, password, token,
                            mailer, queue
constant/                   CommonResponse, enum values, role → permission table (SRS §5)
common/ keys/               small helpers, typed context keys
docs/                       OpenAPI spec (source of truth) and implementation plan
transport/http/             router, middleware, OpenAPI validation, auth hook, handlers
transport/http/endpoint/    GENERATED from the spec; never edit by hand
usecases/                   business logic per module; usecases/tob = DTOs
repositories/               DataRepository; domain/ = table structs; mysql/ = one repo per table
jobs/                       background job types and handlers (email:send), run by `worker`
templates/email/            branded email templates (HTML + plain text)
db/migrations/              golang-migrate SQL, embedded in the binary
api-collection/             Bruno requests for manual testing
```

**Adding an endpoint:** add it to `docs/collina-api-openapi-spec-V1.0.0.json` → run `./generate-code.sh` → implement the new `HttpTransport` method in `transport/http/<module>-http-transport-interface.go` → put the logic in `usecases/<module>-usecase.go` → add queries in `repositories/mysql/` → add tests and a Bruno request.

## Configuration

- `config/*.yaml` holds **non-secret defaults only**.
- Every value can be overridden by an env var (full list in `.env.example`). Real env vars win over `.env`.
- Secrets (DB/Redis passwords, the Brevo SMTP login and key; later R2 and Turnstile keys) are read **only** from the environment. Their struct fields are tagged `yaml:"-"`, so a value put in YAML is ignored.

## Conventions

- "Enquiry" everywhere, never "quote". UK English in user-facing text.
- All times are stored in UTC and shown in Asia/Colombo time.
- Database changes only via new migration files; never edit an applied one.
- Every route gets tests for success, validation failure and permission denied.
