# CLAUDE.md: collina-api

Rules for AI coding tools working in this repo. Read `README.md` and `docs/IMPLEMENTATION_PLAN.md` first.

## Architecture (follow exactly)
- Layering: `cmd/main.go → internal/bootstrap → transport/http → usecases → repositories`.
- **Spec-first:** every endpoint starts in `docs/collina-api-openapi-spec-V1.0.0.json`. Run `./generate-code.sh`, then implement the generated `endpoint.ServerInterface` method on `HttpTransport`. Never hand-edit `transport/http/endpoint/`.
- Handlers stay thin: `monitoring.StartTracking` → read body/params → call the usecase → `populateResponse` → `response.ProcessResponse` or `response.HandleError`.
- Usecases return `constant.CommonResponse` and typed errors from `pkg/error_handler`. Put DTOs in `usecases/tob/`.
- Data access goes only through `repositories.DataRepository` (upper/db, MySQL), with one struct per table in `repositories/domain/` and one repository per table in `repositories/mysql/`.
- Admin permissions: declare `x-permission` on the operation, using the values in `constant/permission.go` (which mirrors SRS §5). The API check is the real one.

## Rules
- Use the response envelope documented in README "Response format"; don't invent other shapes.
- Never put secrets in YAML or code. Secret fields are `yaml:"-"` with `env:"COLLINA_..."` tags, and `.env.example` lists every variable.
- Schema changes go in a new numbered migration in `db/migrations/`; never edit an applied migration.
- **No foreign key constraints.** Relationships are plain `*_id` columns with an index where they are queried. Usecases must check that referenced rows exist, and delete or clear dependent rows (what CASCADE / SET NULL used to do) in the same transaction.
- **Launch (phase 1) scope only.** Build only requirements marked Launch in the SRS; later-phase features are not started.
- Store times in UTC (`apptime.Now()`).
- Use "Enquiry", never "quote". Use UK English in messages.
- `gofmt`, `go vet` and `go test ./...` must pass.
- Commit messages carry no AI co-author or attribution lines.
