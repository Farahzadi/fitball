# Implementation Plan: Container Deployment, Automated Image Builds and Environment File

**Branch**: `006-container-deployment` | **Date**: 2026-12-20 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `/specs/006-container-deployment/spec.md`

**Note**: This template is filled in by the `/speckit-plan` command; its definition describes the execution workflow.

## Summary

Fitball becomes deployable as one container image. The image holds the static Go server and the built SolidJS SPA, served together on port 8080.

- **Image**: a root `Dockerfile` with Node and Go build stages, cross-compiled on the build platform, producing a `distroless/static:nonroot` runtime image of about 25 MB.
- **Stack**: `compose.yaml` runs the image next to `postgres:19-alpine`, with a named volume.
- **One `.env`**: a single file configures both containers and the local `mise` workflow. It uses the official postgres image's `POSTGRES_*` names, plus an optional `DATABASE_URL` override for external databases.

The server gains what a container needs:

- a `config` package that fails fast and names the missing setting;
- a bounded wait for the database;
- goose migrations at startup, behind a PostgreSQL advisory lock;
- a `/healthz` endpoint that checks the database;
- `healthcheck` and `version` subcommands, because distroless has no shell or curl.

A GitHub Actions workflow runs the Go and Vitest suites, then builds the multi-arch image (`linux/amd64`, `linux/arm64`).

- **Pull requests**: the image is built but not pushed.
- **Merges to `main`**: pushed to GHCR as `main` and `sha-<7>`.
- **`vX.Y.Z` tags**: pushed as `X.Y.Z`, `X.Y` and `latest`.

Publishing uses only `GITHUB_TOKEN`. `docs/deployment.md` documents the operator workflow.

## Technical Context

**Language/Version**: Go 1.27.5 and Node.js 26.15.0 / TypeScript 6.0.3, both unchanged and pinned in `mise.toml`. Dockerfile build stages use the same versions through `ARG GO_VERSION` and `ARG NODE_VERSION`, and a CI check enforces the match.

**Primary Dependencies**:
- Existing: chi v5, pgx/v5, goose/v3 (now via the `Provider` API plus the `goose/v3/lock` Postgres session locker; same module, no new Go dependency), Vite 8, SolidJS 2.
- New tooling, not code dependencies: Docker BuildKit/buildx, Docker Compose v2, and the GitHub Actions `actions/checkout`, `jdx/mise-action`, `docker/setup-buildx-action`, `docker/metadata-action`, `docker/login-action` and `docker/build-push-action`.

**Storage**: PostgreSQL 19 (`postgres:19-alpine` in the stack), with data in the named volume `fitball-db` mounted at `/var/lib/postgresql`. There are no schema changes and no new migrations.

**Testing**:
- Go `testing`: table-driven `config.Load` tests; an `.env.example` coverage test; `OpenWithRetry` with an injected pinger and clock; `/healthz` and `healthcheck` address tests in `cmd/server`; and `internal/migrate` integration tests against `TEST_DATABASE_URL` (idempotence, concurrent `Up`, failing migration names its file).
- Vitest: unchanged.
- CI: the store integration tests now run against a Postgres service container instead of skipping.
- Manual and CI validation per [quickstart.md](quickstart.md).

**Target Platform**: Linux container hosts on `linux/amd64` and `linux/arm64` with Docker or Podman plus Compose v2. CI runs on GitHub-hosted `ubuntu-latest`.

**Project Type**: Web application (Go REST API + SolidJS SPA), plus deployment packaging and CI.

**Performance Goals**:
- The app is reachable within 2 minutes of `docker compose up` (SC-002).
- A published image is available within 15 minutes of a merge or tag (SC-004). The target is under 8 minutes with a warm gha cache, and multi-arch without QEMU keeps arm64 cheap.

**Constraints**:
- The image is under 100 MB per platform (SC-008).
- The image runs as non-root (65532) and contains no shell, toolchain or source (FR-003).
- No secrets in the image, the repository or the logs (SC-007).
- No personal tokens (FR-019).
- `latest` only ever points at a release.
- The local dev defaults (`127.0.0.1:8080`, `frontend/dist`) keep working.

**Scale/Scope**: A single-host deployment. About 12 new or changed files:
- `Dockerfile`, `.dockerignore`, `compose.yaml`, `.env.example`, `.github/workflows/ci.yml`, `docs/deployment.md`, `README.md`;
- `backend/internal/config`, `backend/internal/migrate`;
- changes to `cmd/server`, `cmd/migrate`, `internal/store/postgres.go` and `mise.toml`.

No NEEDS CLARIFICATION items remain. [research.md](research.md) R1–R10 settle every open choice.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

**Initial check (before Phase 0)**: `.specify/memory/constitution.md` is still the unfilled placeholder template. It defines no principles or gates, so no violations are possible. Proceed.

**Post-design re-check (after Phase 1)**: Unchanged.
- The design adds packaging and CI files and two small backend packages (`config`, `migrate`) that follow the existing `cmd → internal` layering.
- It adds no new Go or npm dependencies and no new runtime services beyond the database the app already requires.
- Nothing conflicts with any enforceable rule.

**Gate result**: PASS.

## Project Structure

### Documentation (this feature)

```text
specs/006-container-deployment/
├── plan.md              # This file
├── research.md          # Phase 0: image layout, health check, migrations, DB wait, config, compose, CI, secrets, drift checks, docs
├── data-model.md        # Phase 1: Config fields, image/stack/env-file entities, process lifecycle, CI publish matrix
├── quickstart.md        # Phase 1: automated + manual validation for US1–US3
├── contracts/
│   ├── configuration.md # Every env var: default, required, meaning; error messages
│   ├── runtime.md       # Binary subcommands, /healthz, image properties, compose services and operator commands
│   └── ci.md            # Workflow triggers, permissions, jobs, publish/tag rules
├── checklists/          # From /speckit-specify
└── tasks.md             # Phase 2 (/speckit-tasks, not created here)
```

### Source Code (repository root)

```text
Dockerfile                      # NEW  web (node) → server (go, cross-compiled) → distroless/static:nonroot
.dockerignore                   # NEW  excludes .env*, .git, node_modules, dist, bin, specs, docs, tooling dirs
compose.yaml                    # NEW  db (postgres:19-alpine + fitball-db volume) + app (image/build, healthcheck, restart)
.env.example                    # NEW  every setting, grouped, commented, default or "required"
README.md                       # NEW  short overview → docs/deployment.md + local dev commands
mise.toml                       # CHG  [env] _.file = .env (redacted)
.github/
└── workflows/
    └── ci.yml                  # NEW  backend, frontend, checks → image (build always, push on main/tags)
docs/
└── deployment.md               # NEW  operator guide (FR-026)

backend/
├── cmd/
│   ├── server/
│   │   ├── main.go             # CHG  subcommands serve|migrate|healthcheck|version; config pkg; wait → migrate → serve; /healthz; version/commit ldflags
│   │   └── main_test.go        # CHG  /healthz cases, healthcheck address derivation
│   └── migrate/
│       └── main.go             # CHG  `up` delegates to internal/migrate.Up; reads config pkg
├── internal/
│   ├── config/
│   │   ├── config.go           # NEW  Load(getenv), Keys, DatabaseTarget()
│   │   └── config_test.go      # NEW  defaults, precedence, escaping, error messages, .env.example coverage
│   ├── migrate/
│   │   ├── migrate.go          # NEW  Up(ctx, db) via goose Provider + Postgres session locker
│   │   └── migrate_test.go     # NEW  idempotent, concurrent, failing-migration (TEST_DATABASE_URL)
│   └── store/
│       └── postgres.go         # CHG  OpenWithRetry(ctx, url, timeout) with backoff; Open kept
└── migrations/                 # unchanged (embedded FS reused by internal/migrate)

frontend/                       # unchanged (built inside the image's web stage)
```

**Structure Decision**:
- The existing web-application layout stays as it is: `backend/` (Go module `fitball`, `cmd/` + `internal/`) and `frontend/` (Vite SPA).
- Deployment files sit at the repo root because the image build context needs both `frontend/` and `backend/`, and Compose finds `compose.yaml` and `.env` in the working directory.
- The new backend code is two small `internal/` packages, so `cmd/server` and `cmd/migrate` share config parsing and migration logic instead of duplicating it.

## Complexity Tracking

No Constitution Check violations. Nothing to justify.
