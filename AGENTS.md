# Repository Guidelines

## Project Structure & Module Organization

Read `README.md` for service context. This repository contains the Go backend; UI, authentication, and infrastructure live elsewhere.

- `cmd/api/`, `cmd/worker/`, and `cmd/manage/`: API service, background-task worker, and database-management entry points.
- `internal/api/`: HTTP/gRPC handlers; `internal/facade/`: business logic; `internal/repo/`: PostgreSQL persistence; `internal/model/`: domain models.
- `internal/client/`, `internal/taskprocessor/`, and `internal/appconf/`: external integrations, background jobs, and configuration.
- `internal/auth/` and `internal/middleware/`: token verification and HTTP middleware (auth, logging, metrics); `internal/web/`: response and error helpers; `internal/pkg/`: internal shared packages (`apperr`, `cache`, `database`, `logging`, `observability`, `td`); `internal/app/`: per-binary assets; `internal/version/`: build version.
- `pkg/`: shared utilities and generated protobuf code; `api/proto/`: protobuf sources.
- `scripts/migrations/`: numbered SQL migration pairs; `test-data/`: manual test fixtures; `api/http/openapi.yaml`: HTTP API spec (source of truth).
- `.github/workflows/` and `.k8s/`: CI and deployment configuration.

## Build, Test, and Development Commands

Use Go 1.27, Docker, and Make. Copy `.example.env` to `.env` and configure local connections before starting.

- `make drunpg` / `make drunredis`: start local dependencies.
- `make migrate`: apply database migrations; `make seed`: load optional sample data.
- `make build` / `make build-mng` / `make build-worker`: compile binaries into `bin/`.
- `make run` / `make run-worker`: start the API or worker from source; `make rollback`: roll back the last migration.
- `make test`: run all default tests with the race detector.
- `make cover`: generate `coverage.out` and print coverage.
- `make lint`: run golangci-lint using `.golangci.yaml`.
- `make generate`: regenerate protobufs, OpenAPI server code (`make generate-openapi`), and mocks.

## Coding Style & Naming Conventions

Use standard Go naming, tab indentation, and configured `gofmt`, `goimports`, and `gci` formatters. Document exported functions and structs. Start comments inside functions with lowercase letters; omit trailing periods. Change the HTTP API spec-first: edit `api/http/openapi.yaml`, run `make generate-openapi`, then implement the generated `ServerInterface` methods (path and query params arrive parsed; decode bodies with `decodeRequest`, respond with `web.Respond` or `respondError`). Request/response models are generated from the spec; add behavior such as validation as methods in hand-written files in `internal/api` (see `validate.go`). Use lowercase filenames such as `get_games.go` and paired `000025_description.up.sql` / `.down.sql` migrations.

Never hand-edit generated files. After protobuf changes, run `make generate-proto` using `buf.yaml` and `buf.gen.yaml`. Extend Makefile generation targets for new mocks. Run `go mod tidy` when dependencies change.

## Testing Guidelines

Use Go's `testing`, Testify, and GoMock. Place `*_test.go` files beside source, use external packages such as `api_test`, and descriptive names such as `Test_GetGames_Success`. Test all exported functions and error paths. Use `t.Context()` and `internal/pkg/td/random.go` for random fixtures. Comment only non-obvious test logic.

Repository tests require Docker and start PostgreSQL on port 5439. `make test-integration` enables live API tests requiring `OPENAI_API_KEY`. Codecov receives CI coverage; no numeric minimum is configured.

For manual API checks, consult `api/http/openapi.yaml` and the [auth API specification](https://github.com/OutOfStack/game-library-auth/blob/main/docs/swagger.json). Existing local test accounts are `aiuser:aiuser__` (user) and `aipublisher:aipublisher` (publisher).

## Commit & Pull Request Guidelines

- No AI attribution: no `Co-Authored-By` trailers in commits, no "Generated with ..." lines in PR descriptions.
- Commit style is Conventional Commits with a scope: `feat(event): ...`, `fix(jetstream): ...`, `ci: ...`. Work goes on a branch and lands through a PR to `main`.
- Keep commit messages and PR descriptions short: a few bullets on what changed. No intro line naming the plan ticket, no "differs from plan" section, no testing summary, no per-test lists, and no repeats of the diff.
- Name branches `<type>/<short-kebab-case-description>`. Use the Conventional Commit type that matches the change, such as `feat/dev-retention-budget` or `fix/consumer-ack-timeout`.
- Before committing, update the docs the change affects in the same commit: `README.md`, `docs/architecture.md`, and this file (commands, invariants, package list).

## Configuration

Follow the documented configuration mechanism in `internal/appconf/`; introduce environment variables only when specified. 
Each binary loads its own struct (`appconf.API`, `Worker`, `Manage`) with `appconf.Load`; every field of these structs 
is a section type with a value-receiver `Validate` method, add a new setting to an existing section or create a section 
with `Validate`. Keep credentials out of commits and document settings in `.example.env`.

## File Review Boundaries

- Do not review or analyze generated documentation (`docs/**`), mocks (`**/mocks/**`, `**/*_mock.go`), or vendored dependencies (`vendor/**`).
- Do not review or analyze generated code matching `**/*.gen.go`, `**/*.pb.go`, or `**/*_grpc.pb.go`.
- Do not read sensitive files: `*.pem`, `*.key`, or `.env`.
