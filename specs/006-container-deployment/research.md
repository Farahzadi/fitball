# Research: Container Deployment, Automated Image Builds and Environment File

Phase 0 of [plan.md](plan.md). Each section settles one open design question. The spec had no NEEDS CLARIFICATION markers; these are the choices the spec left to planning.

Revised 2026-12-22 after the spec's clarification session. R11–R13 are new and cover the three clarified points: rollback, network exposure and public images. R3, R5, R6, R7 and R10 were corrected where a check against the real tools contradicted the first version.

## R1. Image layout: one multi-stage Dockerfile, distroless runtime

- **Decision**: One `Dockerfile` at the repo root with three stages. Base images use fully qualified names (`docker.io/library/…`) because Podman does not assume Docker Hub.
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
  - The server binary gains a `healthcheck` subcommand: `fitball healthcheck`. It sends a GET to `http://127.0.0.1:<port from HTTP_ADDR>/healthz` with a 3-second timeout and exits 0 or 1. The Dockerfile `HEALTHCHECK` and the compose healthcheck both call it. Compose declares its own copy because `podman build` writes OCI-format images by default, and that format drops `HEALTHCHECK`.
- **Rationale**: Distroless has no `curl` or `wget`. Reusing the binary avoids adding a second tool to the image. Checking the database satisfies FR-007: the app reports unhealthy when it cannot reach the database.
- **Alternatives considered**:
  - `/api/v1/health`: chi's JSON middleware stack would also handle it. It is a fine option, but `/healthz` is the convention most monitoring tools and proxies expect, and it keeps the versioned API namespace for product endpoints.
  - A separate liveness probe that skips the database: not needed for a single-host compose stack. Kubernetes is out of scope.

## R3. Migrations at startup, safe under concurrency

- **Decision**:
  - Move the goose logic into a new package, `backend/internal/migrate`, exposing `Up(ctx, *sql.DB) (Result, error)` and `Check(ctx, *sql.DB) (Result, error)`. `Result` holds the applied file names, the database's schema version and the newest version in the image. R11 explains why the versions are needed.
  - It uses goose's `Provider` API (`goose.NewProvider(goose.DialectPostgres, db, migrations.FS, goose.WithSessionLocker(locker))`). The locker comes from `lock.NewPostgresSessionLocker()`, which takes a PostgreSQL advisory lock for the whole migration run. Set `lock.WithLockTimeout(1, 300)`: it still waits up to 5 minutes, but retries every second instead of every 5.
  - `cmd/server` calls it after connecting and before `ListenAndServe` when `MIGRATE_ON_START` is true (the default). `cmd/migrate up` uses the same function. `down` stays on goose's existing call path.
- **Rationale**:
  - The migration mechanism stays the same (spec assumption): same embedded files and same `goose_db_version` table.
  - The advisory lock means two instances starting together run migrations one at a time. The second sees nothing pending (FR-005).
  - goose runs each SQL migration in a transaction by default. If one fails, the server returns an error before serving, which covers FR-004. goose's own error text gives only the version number (`partial migration error (type:sql,version:7)`), so `internal/migrate` unwraps `*goose.PartialError` and adds the file name from `Failed.Source.Path`.
- **Alternatives considered**:
  - A one-shot `migrate` service in compose: it adds a service and an ordering dependency, and the spec says migrations happen at app startup with no extra command.
  - An entrypoint shell script: distroless has no shell.
- **Escape hatch**: `MIGRATE_ON_START=false` lets an operator run `fitball migrate` (or `cmd/migrate`) separately, for example against a managed database where the app role has no DDL rights. The server still calls `Check` in this mode and logs a warning if the database is older than the image. A newer database is an error in both modes (R11).
- **Test isolation**: `go test ./...` runs packages in parallel, and the store tests truncate tables in `fitball_test`. The migration tests therefore create a throwaway schema in that database and connect with `search_path` set to it. No migration names a schema explicitly, and goose looks for its version table in `current_schema()`, so this works without changes.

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
  - Compose fixes `POSTGRES_HOST=db`, `POSTGRES_PORT=5432` and `POSTGRES_SSLMODE=disable` for the app container, because those are facts about the bundled database. The operator's values for these three apply only to local dev, so changing `POSTGRES_PORT` for a local database cannot break the stack (FR-023, FR-025).
  - `DATABASE_URL` keeps working unchanged (spec assumption) and is how the external-database option works (FR-013).
- **Local dev loads `.env` through mise**: add `[env] _.file = ".env"` to `mise.toml`, so `mise run dev`, `mise run migrate` and `mise run test` all see it. Checked with mise 2026.12.14:
  - A missing `.env` is not an error, so a fresh clone keeps working.
  - Values in `.env` **override** variables exported in the shell, and an empty `KEY=` line overrides them with an empty string. Optional settings with no default are therefore commented out in `.env.example` (`# DATABASE_URL=`).
  - `redact = true` is not used. It replaces every matching value in task output, including ordinary ones like `fitball` and `8080`, which would garble test output. The app and tasks do not print secrets.
- **Local database scripts**: `scripts/db-setup.sh` and `scripts/db-reset.sh` default to `postgres:postgres@localhost:5432`. They change to build those defaults from `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_HOST` and `POSTGRES_PORT`, falling back to today's values, so they connect to the same database as the server. The scripts cannot URL-escape in plain `sh`, so a password with special characters needs `DATABASE_URL` and `TEST_DATABASE_URL` set explicitly.
  - `TEST_DATABASE_URL` stays a development-only setting, documented in its own section of the example file.
- **Alternatives considered**:
  - A Go dotenv library (`godotenv`) inside the server: it adds a dependency and a second loading path that behaves differently from compose. mise already manages the dev environment.
  - Only `DATABASE_URL`, with compose assembling it: compose would need the password in two places, and could not give a clean "missing POSTGRES_PASSWORD" message when using an external database.

## R6. Compose stack

- **Decision**: `compose.yaml` at the repo root with two services and one named volume.
  - **`db`**:
    - `docker.io/library/postgres:19-alpine`, with `POSTGRES_DB`, `POSTGRES_USER` and `POSTGRES_PASSWORD` from `.env`.
    - Named volume `fitball-db` mounted at **`/var/lib/postgresql`**, the parent directory. Since postgres 18 the official image keeps PGDATA in a versioned subdirectory and recommends mounting the parent.
    - Healthcheck `pg_isready -U $$POSTGRES_USER -d $$POSTGRES_DB`, `restart: unless-stopped`, no published port.
  - **`app`**:
    - `image: ${FITBALL_IMAGE:-ghcr.io/farahzadi/fitball}:${FITBALL_TAG:-latest}` and `build: .`.
    - Explicit `environment:` entries: `POSTGRES_DB`, `POSTGRES_USER` and `POSTGRES_PASSWORD` from `.env`; fixed `POSTGRES_HOST: db`, `POSTGRES_PORT: 5432` and `POSTGRES_SSLMODE: disable`; `DATABASE_URL: ${DATABASE_URL:-}`, `MIGRATE_ON_START` and `DB_CONNECT_TIMEOUT`.
    - `ports: "${FITBALL_BIND_ADDRESS:-0.0.0.0}:${FITBALL_PORT:-8080}:8080"` (R12), `depends_on: db: condition: service_healthy`, `restart: unless-stopped`, `stop_grace_period: 15s`.
    - Declares the healthcheck explicitly (R2).
- **Rationale**:
  - `image` plus `build` lets one file serve both "pull a published tag" (`docker compose pull && up -d`) and "build locally" (`docker compose up -d --build`) (FR-012).
  - Explicit environment entries keep unrelated `.env` values (such as `TEST_DATABASE_URL` or `HTTP_ADDR`) out of the container.
  - A missing `POSTGRES_PASSWORD` stops `docker compose up` itself (FR-024, US3-AS4). The `db` service uses `POSTGRES_PASSWORD: ${POSTGRES_PASSWORD:-${DATABASE_URL:?POSTGRES_PASSWORD is required (or set DATABASE_URL)}}`.
    - Tested with compose-go v2.18.0 (Docker Compose) and podman-compose 1.6.0, which prints a traceback above the message: it fails when both are empty, printing that message, and passes when either is set.
    - Without this, `up -d` would only report that `db` is unhealthy, and the setting's name would be hidden in the container logs.
    - A plain `${POSTGRES_PASSWORD:?}` was rejected because it would also block the external-database setup.
  - The app config checks for the password too, which covers running the image without compose.
- **External database**: set `DATABASE_URL` in `.env` and run `docker compose up -d --no-deps app`. `--no-deps` skips the `db` service. Without compose, use `docker run -e DATABASE_URL=… -p 8080:8080 ghcr.io/farahzadi/fitball:<tag>`. Do not document `--env-file .env`: a developer's `HTTP_ADDR=127.0.0.1:8080` or `STATIC_DIR=frontend/dist` would override the image's values and make the app unreachable.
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
         - `provenance: mode=min`. This image is public, and `max` would also publish build details that nobody needs.
  - **Permissions**: workflow-level `contents: read`; `packages: write` only on the `image` job (FR-019).
  - **Concurrency**: one run per ref. Superseded PR runs are cancelled. Runs on `main` wait in order with `queue: max`, because by default GitHub cancels a waiting run when a newer one arrives, and that merge would publish nothing. `queue` is an expression because GitHub rejects `queue: max` together with `cancel-in-progress: true`. GitHub's own workflow parser (`@actions/workflow-parser` 0.3.62) accepts it; `actionlint` 1.7.12 does not know the key yet and reports it as unexpected.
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
  - Action version pinning: pin each action to its current major version tag. On 2026-12-22 these are `actions/checkout@v7`, `jdx/mise-action@v5`, `docker/setup-buildx-action@v4`, `docker/metadata-action@v6`, `docker/login-action@v4` and `docker/build-push-action@v7`. Pinning to commit SHAs is optional hardening, noted in the deployment docs.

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
- **Backups**: `docker compose exec -T db sh -c 'pg_dump -U "$POSTGRES_USER" "$POSTGRES_DB"' > fitball-$(date +%F).sql`, plus the matching restore with `psql`. The inner `sh -c` matters: the variables exist in the container, not in the operator's shell. `-T` stops a terminal from altering the dump. The data lives in the `fitball-db` named volume.
- **Upgrades**: take a backup, set `FITBALL_TAG=<new>` in `.env`, then `docker compose pull app && docker compose up -d app`. Migrations apply on start. Major PostgreSQL upgrades are out of scope and flagged in the guide.
- **Podman**: supported alongside Docker, and the guide covers both. `podman compose` hands the work to a separate provider, `docker-compose` or `podman-compose`, which must be installed. `docker-compose` talks to Podman's API, so it also needs `podman.socket`. Start that API through systemd: when it was started from a shell, rootless Podman with `runc` failed every scheduled health check (`failed to update /proc/self/oom_score_adj`), and `app` waited for `db` forever. Containers come back after a reboot only if `podman-restart.service` is enabled, plus lingering for rootless users.

## R11. Starting an older image on a newer database

- **Decision** (FR-028): refuse to start. `migrate.Up` and `migrate.Check` compare versions before anything else.
  1. Call `provider.GetVersions(ctx)`, which returns the database's highest applied version and the newest version in the image.
  2. If the database is newer, return an error naming both versions. Nothing is applied and nothing is served.
  3. Otherwise `Up` runs `provider.Up`, then reads the versions again and applies the same rule. This catches a newer instance that migrated the database in the meantime.
- **Error text**: `database schema version 6 is newer than this image supports (4); run a newer image, or restore the backup taken before the upgrade`.
- **Rationale**: Tested with goose v3.30.2 against PostgreSQL 19. With the database at 6 and an image that knows 1–4, goose applies nothing and returns **no error**, so without this check the older app would serve silently against a schema it does not know.
- **Consequence**: with `restart: unless-stopped`, the app container keeps restarting and repeating the error until the operator acts. It is never healthy in that state.
- **Alternatives considered**:
  - Start anyway with a warning: the first clarification answer, reversed during plan review because it risks bad data.
  - An override setting: not requested. Restoring the backup is the supported path.
- **Docs**: the rollback section says to restore the pre-upgrade backup into an empty database, then start the older `FITBALL_TAG`. Migrations are never undone automatically.

## R12. Network exposure and the bind address

- **Decision** (FR-023): add `FITBALL_BIND_ADDRESS`, default `0.0.0.0`, as the host part of the port mapping. `FITBALL_BIND_ADDRESS=127.0.0.1` restricts the app to the host.
- **Rationale**: An explicit `0.0.0.0` shows the exposure in `.env.example`, right next to the warning. Tested with compose-go: both the default and `127.0.0.1` with a changed port resolve correctly.
- **Limitation**: `0.0.0.0` covers every IPv4 interface. Operators who need IPv6 set `[::]`. This is documented, not automated.
- **Warnings** in `.env.example` and `docs/deployment.md` (FR-026):
  - The app has no login, so anyone who can reach the port can change data.
  - Docker publishes ports through its own firewall rules, so a host firewall such as `ufw` may not block the port. The bind address is the reliable control.
- **Unaffected**: `HTTP_ADDR` stays `127.0.0.1:8080` for local dev. It is the address inside the process, not the published one.
- **Alternatives considered**: One combined setting such as `FITBALL_PUBLISH=127.0.0.1:8080`. Fewer variables, but changing only the port would risk dropping the address by accident.

## R13. Public image on GHCR

- **Decision** (FR-027): the maintainer makes the package public once, by hand, after the first publish: package page → Package settings → Change visibility → Public. The deployment guide has the steps and an anonymous pull check (`docker logout ghcr.io`, then `docker pull`).
- **Rationale**: GHCR creates new packages as private, and `GITHUB_TOKEN` cannot change visibility. Automating it would need a personal token, which FR-019 forbids.
- **Irreversible**: GitHub does not allow a public package to become private again. The guide says so next to the step, and the maintainer checks the image contents first (quickstart, "Image hygiene").
- **What becomes public**: the compiled server, the built web app, and labels naming the repository and commit. No source or settings are included.
