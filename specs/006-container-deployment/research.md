# Research: Container Deployment, Automated Image Builds and Environment File

Phase 0 of [plan.md](plan.md). Each section settles one open design question. The spec had no NEEDS CLARIFICATION markers; these are the choices the spec left to planning.

## R1. Image layout: one multi-stage Dockerfile, distroless runtime

- **Decision**: One `Dockerfile` at the repo root with three stages.
  1. `web`: `node:26.15.0-alpine` on `$BUILDPLATFORM`. Runs `npm ci` and `npm run build`, producing `frontend/dist`.
  2. `server`: `golang:1.27.5-alpine` on `$BUILDPLATFORM`. Cross-compiles with `CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH`, `-trimpath` and `-ldflags "-s -w -X main.version=… -X main.commit=…"`.
  3. Runtime: `gcr.io/distroless/static-debian13:nonroot`. Copies `/app/fitball` and `/app/web`, runs as UID 65532, sets `ENV HTTP_ADDR=:8080 STATIC_DIR=/app/web`, `EXPOSE 8080`, and has a `HEALTHCHECK` that runs `/app/fitball healthcheck`.
- **Rationale**:
  - The Go server already serves the SPA (`spaHandler`) and the API on one port, so one image covers FR-001.
  - Distroless static has no shell, package manager or toolchain (FR-003). It ships CA certificates and tzdata, which an external TLS database needs. It runs non-root by default.
  - The image should be about 25 MB: a ~15 MB stripped binary, ~1 MB of assets and a ~2 MB base. That is well under the 100 MB target (SC-008).
  - Both build stages run on the build host's architecture, and the runtime stage only copies files, so a multi-arch build needs no QEMU emulation. This keeps arm64 builds fast (FR-018, FR-020).
- **Alternatives considered**:
  - `alpine` runtime: has a shell and `wget` for health checks, but is larger, has more CVE surface and runs as root unless configured. Rejected.
  - `scratch`: no CA certificates, tzdata or passwd entry, so all three would have to be copied in by hand. Distroless gives the same result with less work.
  - Separate nginx container for the SPA: the spec assumes a single image. Rejected.
- **Version pinning**: Build-stage versions are `ARG GO_VERSION` and `ARG NODE_VERSION`, with defaults equal to `mise.toml`. A CI step checks that they still match `mise.toml`, so local, CI and image toolchains cannot drift.

## R2. Health check without a shell: a `healthcheck` subcommand plus `/healthz`

- **Decision**:
  - Add `GET /healthz` (and `HEAD`) to `newApplicationHandler`, ahead of the SPA catch-all. It pings the database with a 2-second timeout. It returns `200 {"status":"ok"}` if the ping succeeds and `503 {"status":"unavailable"}` if it fails.
  - The server binary gains a `healthcheck` subcommand: `fitball healthcheck`. It sends a GET to `http://127.0.0.1:<port from HTTP_ADDR>/healthz` with a 3-second timeout and exits 0 or 1. The Dockerfile `HEALTHCHECK` and the compose healthcheck call it.
- **Rationale**: Distroless has no `curl` or `wget`. Reusing the binary avoids adding a second tool to the image. Checking the database satisfies FR-007: the app reports unhealthy when it cannot reach the database.
- **Alternatives considered**:
  - `/api/v1/health`: chi's JSON middleware stack would also handle it. It is a fine option, but `/healthz` is the convention most monitoring tools and proxies expect, and it keeps the versioned API namespace for product endpoints.
  - A separate liveness probe that skips the database: not needed for a single-host compose stack. Kubernetes is out of scope.

## R3. Migrations at startup, safe under concurrency

- **Decision**:
  - Move the goose logic into a new package, `backend/internal/migrate`, exposing `Up(ctx, *sql.DB) error`.
  - It uses goose's `Provider` API (`goose.NewProvider(goose.DialectPostgres, db, migrations.FS, goose.WithSessionLocker(locker))`). The locker comes from `lock.NewPostgresSessionLocker()`, which takes a PostgreSQL advisory lock for the whole migration run.
  - `cmd/server` calls it after connecting and before `ListenAndServe` when `MIGRATE_ON_START` is true (the default). `cmd/migrate up` uses the same function. `down` stays on goose's existing call path.
- **Rationale**:
  - The migration mechanism stays the same (spec assumption): same embedded files and same `goose_db_version` table.
  - The advisory lock means two instances starting together run migrations one at a time. The second sees nothing pending (FR-005).
  - goose runs each SQL migration in a transaction by default. If one fails, the server returns an error before serving, and the error includes the failing migration's file name (`PartialError.Failed.Source.Path`), which covers FR-004 and its edge case.
- **Alternatives considered**:
  - A one-shot `migrate` service in compose: it adds a service and an ordering dependency, and the spec says migrations happen at app startup with no extra command.
  - An entrypoint shell script: distroless has no shell.
- **Escape hatch**: `MIGRATE_ON_START=false` lets an operator run `fitball migrate` (or `cmd/migrate`) separately, for example against a managed database where the app role has no DDL rights.

## R4. Waiting for the database

- **Decision**: Replace the single `store.Open` with a 10-second timeout with `store.OpenWithRetry(ctx, url, timeout)`. It pings with exponential backoff (250 ms doubling, capped at 5 s) until `DB_CONNECT_TIMEOUT` (default `60s`) runs out. Each failed attempt logs a short line with the host and database name, never the URL. When the time is up, the server exits non-zero with `database not reachable after 60s: <last error>`.
- **Rationale**: This covers FR-006 and the "database not ready yet" edge case. Compose `depends_on: condition: service_healthy` already orders startup for the bundled database. The retry also covers external databases, host reboots, and a database that restarts while the app is down. `restart: unless-stopped` restarts the app if the database never comes up.
- **Alternatives considered**: An infinite retry loop: it hides misconfiguration. A bounded wait plus restart is easier to diagnose.

## R5. Configuration: one `config` package, `.env` shared by compose and local dev

- **Decision**:
  - Add `backend/internal/config` with `Load(getenv func(string) string) (Config, error)`. It is pure, so tests can pass a map. It also exports `Keys`, the list of every variable it reads, which the drift test uses (R9).
  - **Database connection**: if `DATABASE_URL` is set, use it. Otherwise build the URL from `POSTGRES_HOST` (default `localhost`), `POSTGRES_PORT` (`5432`), `POSTGRES_DB` (`fitball`), `POSTGRES_USER` (`fitball`), `POSTGRES_PASSWORD` (required) and `POSTGRES_SSLMODE` (`disable`), with `url.UserPassword` escaping.
  - If neither is set, startup fails with `POSTGRES_PASSWORD is required (or set DATABASE_URL)` (FR-024). There is no empty or built-in default secret.
  - `HTTP_ADDR` keeps the local default `127.0.0.1:8080`. The image sets `:8080` (FR-008). `STATIC_DIR` keeps `frontend/dist` locally and is `/app/web` in the image.
  - New settings: `MIGRATE_ON_START` (bool, default `true`) and `DB_CONNECT_TIMEOUT` (Go duration, default `60s`). Invalid values fail with a message naming the setting.
- **Rationale**:
  - Using the same `POSTGRES_*` names as the official postgres image means one `.env` configures both the database container and the app.
  - Compose overrides only `POSTGRES_HOST=db` for the app container. The same file then works for local dev with `POSTGRES_HOST=localhost` (FR-023, FR-025).
  - `DATABASE_URL` keeps working unchanged (spec assumption) and is how the external-database option works (FR-013).
- **Local dev loads `.env` through mise**: add `[env] _.file = { path = ".env", redact = true }` to `mise.toml`, so `mise run dev`, `mise run migrate` and `mise run test` all see it.
  - Verify during implementation that mise tolerates a missing `.env`. If it doesn't, document `cp .env.example .env` as part of `mise run install`.
  - `TEST_DATABASE_URL` stays a development-only setting, documented in its own section of the example file.
- **Alternatives considered**:
  - A Go dotenv library (`godotenv`) inside the server: it adds a dependency and a second loading path that behaves differently from compose. mise already manages the dev environment.
  - Only `DATABASE_URL`, with compose assembling it: compose would need the password in two places, and could not give a clean "missing POSTGRES_PASSWORD" message when using an external database.

## R6. Compose stack

- **Decision**: `compose.yaml` at the repo root with two services and one named volume.
  - **`db`**:
    - `postgres:19-alpine`, with `POSTGRES_DB`, `POSTGRES_USER` and `POSTGRES_PASSWORD` from `.env`.
    - Named volume `fitball-db` mounted at **`/var/lib/postgresql`**, the parent directory. Since postgres 18 the official image keeps PGDATA in a versioned subdirectory and recommends mounting the parent.
    - Healthcheck `pg_isready -U $$POSTGRES_USER -d $$POSTGRES_DB`, `restart: unless-stopped`, no published port.
  - **`app`**:
    - `image: ${FITBALL_IMAGE:-ghcr.io/farahzadi/fitball}:${FITBALL_TAG:-latest}` and `build: .`.
    - Explicit `environment:` entries: the `POSTGRES_*` values, `POSTGRES_HOST: db`, `DATABASE_URL: ${DATABASE_URL:-}`, `MIGRATE_ON_START` and `DB_CONNECT_TIMEOUT`.
    - `ports: "${FITBALL_PORT:-8080}:8080"`, `depends_on: db: condition: service_healthy`, `restart: unless-stopped`, `stop_grace_period: 15s`.
    - Inherits the image healthcheck.
- **Rationale**:
  - `image` plus `build` lets one file serve both "pull a published tag" (`docker compose pull && up -d`) and "build locally" (`docker compose up -d --build`) (FR-012).
  - Explicit environment entries keep unrelated `.env` values (such as `TEST_DATABASE_URL` or `HTTP_ADDR`) out of the container.
  - A missing `POSTGRES_PASSWORD` stops startup at both ends. The postgres image refuses to initialize with a message naming `POSTGRES_PASSWORD`, and the app config rejects it too.
  - `${VAR:?}` interpolation was rejected because it would also block the external-database setup, where the bundled database's password is irrelevant.
- **External database**: set `DATABASE_URL` in `.env` and run `docker compose up -d --no-deps app` (or `docker run --env-file .env -p 8080:8080 ghcr.io/farahzadi/fitball:<tag>`). `--no-deps` skips the `db` service.
- **Graceful stop**: the server already handles SIGTERM with `server.Shutdown` and a 10-second drain (FR-009). `stop_grace_period: 15s` gives it room before SIGKILL.
- **Alternatives considered**:
  - A profile for `db`: `docker compose up` without `--profile` would skip the database, which surprises first-time operators.
  - A second `compose.external-db.yaml`: it duplicates the app service definition.

## R7. GitHub Actions workflow

- **Decision**: One workflow, `.github/workflows/ci.yml`.
  - **Triggers**: `pull_request` to `main`, `push` to `main`, and `push` of tags matching `v[0-9]+.[0-9]+.[0-9]+`.
  - **Jobs**:
    1. **`backend`**:
       - Services: `postgres:19-alpine`.
       - Steps: `jdx/mise-action` (installs Go and Node from `mise.toml`), gofmt/vet check, migrate the test database with `go -C backend run ./cmd/migrate up`, then `go test ./...` with `TEST_DATABASE_URL` set.
       - Store tests must run, not skip.
    2. **`frontend`**: mise-action, `npm ci`, `npm run lint`, `npm run test`, `npm run build`.
    3. **`checks`**: Dockerfile versions match `mise.toml`, and `.env.example` covers the compose variables (R9).
    4. **`image`** (`needs: [backend, frontend, checks]`):
       - Setup: `docker/setup-buildx-action`, then `docker/metadata-action` to compute tags and OCI labels.
       - Registry login: `docker/login-action` to `ghcr.io` with `GITHUB_TOKEN`, only when `github.event_name != 'pull_request'`.
       - Build: `docker/build-push-action`.
         - `platforms: linux/amd64,linux/arm64`.
         - `push: ${{ github.event_name != 'pull_request' }}`.
         - `cache-from/to: type=gha,mode=max`.
         - `build-args` VERSION and COMMIT.
         - `provenance: true`.
  - **Permissions**: workflow-level `contents: read`; `packages: write` only on the `image` job (FR-019).
  - **Concurrency**: one run per ref, and superseded PR runs are cancelled.
- **Tags** (`metadata-action`, `flavor: latest=false`):

  | Event | Tags |
  |---|---|
  | push to `main` | `sha-<7 char>`, `main` |
  | tag `v1.2.3` | `1.2.3`, `1.2`, `latest`, `sha-<7 char>` |
  | pull request | computed for the log only; nothing pushed |

  The `latest` tag is added with `type=raw,value=latest,enable=${{ startsWith(github.ref, 'refs/tags/v') }}`. That way `latest` always means the newest release and never an unreleased main build (FR-015, FR-016).
- **Labels**: metadata-action emits `org.opencontainers.image.source`, `.revision`, `.version`, `.created` and `.title`. The binary also logs `version` and `commit` at startup, and `fitball version` prints them (FR-017, US2-AS5).
- **Rationale**:
  - Tests gate the image because they are `needs:` dependencies, so a failure means nothing is published (US2-AS4).
  - PR builds never log in or push.
  - Fork PRs get a read-only `GITHUB_TOKEN` and no secrets, so they could not push even if a step tried (FR-019, SC-005).
  - The `gha` cache keeps the `npm ci` and `go mod download` layers between runs (FR-020).
  - `metadata-action` lowercases the image name (`Farahzadi/fitball` → `ghcr.io/farahzadi/fitball`), which GHCR requires.
- **Alternatives considered**:
  - Separate workflows for test and publish: chaining with `workflow_run` is harder to follow and loses the simple `needs:` gate.
  - QEMU-based multi-arch builds: not needed, see R1.
  - A personal access token for GHCR: forbidden by FR-019.
  - Action version pinning: pin each action to its current major version tag. Pinning to commit SHAs is optional hardening, noted in the deployment docs.

## R8. Secrets hygiene

- **Decision**:
  - `.dockerignore` excludes `.env`, `.env.*`, `.git`, `**/node_modules`, `frontend/dist`, `backend/bin`, `specs`, `docs`, `.claude`, `.opencode`, `.specify` and `coverage` (FR-022).
  - `.gitignore` already ignores `.env` and `.env.*` but keeps `.env.example`. No change is needed.
  - The server never logs `DATABASE_URL` or the password. Logs show only `host:port/dbname`.
  - CI uses a throwaway `postgres/postgres` password for its service container, which is not a secret.
  - No `ARG` carries secrets.
- **Rationale**: This covers SC-007 and the "secrets in build output" edge case.

## R9. Keeping `.env.example` complete

- **Decision**: Two automated checks.
  1. A Go test in `internal/config` reads `../../../.env.example` and asserts every entry in `config.Keys` appears as `KEY=` or `# KEY=`.
  2. A small CI shell step lists every `${VAR…}` referenced in `compose.yaml` and checks each appears in `.env.example`.
- **Rationale**: This covers SC-006 and the "example file drifts" edge case, with no new tooling.

## R10. Documentation location

- **Decision**: Add `docs/deployment.md`, the operator guide covering every FR-026 topic, and a short root `README.md` that points to it and to the local development commands. The repo has no README today.
- **Backups**: `docker compose exec db pg_dump -U "$POSTGRES_USER" "$POSTGRES_DB" > fitball-$(date +%F).sql`, plus the matching restore with `psql`. The data lives in the `fitball-db` named volume.
- **Upgrades**: `FITBALL_TAG=<new>` in `.env`, then `docker compose pull app && docker compose up -d app`. Migrations apply on start. Major PostgreSQL upgrades are out of scope and flagged in the guide.
