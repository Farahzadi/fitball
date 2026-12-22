# Data Model: Container Deployment, Automated Image Builds and Environment File

This feature does not change the database schema. No migration is added, and existing tables and the `goose_db_version` table are untouched. The "entities" here are deployment artifacts and runtime state. Field-level contracts are in [contracts/](contracts/).

## Configuration (`backend/internal/config.Config`)

Loaded once at startup from the process environment by `config.Load(getenv)`.

| Field | Source variable(s) | Default | Validation |
|---|---|---|---|
| `DatabaseURL` | `DATABASE_URL`, or built from `POSTGRES_*` | none | Required. A set `DATABASE_URL` must parse as a PostgreSQL connection URL. If it is empty, `POSTGRES_PASSWORD` must be non-empty. Otherwise fail with `POSTGRES_PASSWORD is required (or set DATABASE_URL)`. |
| (parts) | `POSTGRES_HOST`, `POSTGRES_PORT`, `POSTGRES_DB`, `POSTGRES_USER`, `POSTGRES_SSLMODE` | `localhost`, `5432`, `fitball`, `fitball`, `disable` | Port must be 1–65535. `POSTGRES_SSLMODE` must be `disable`, `allow`, `prefer`, `require`, `verify-ca` or `verify-full`. The user and password are URL-escaped. |
| `HTTPAddress` | `HTTP_ADDR` | `127.0.0.1:8080` (image: `:8080`) | Must parse with `net.SplitHostPort`. |
| `StaticDir` | `STATIC_DIR` | `frontend/dist` (image: `/app/web`) | None at load. A missing `index.html` logs a warning. |
| `MigrateOnStart` | `MIGRATE_ON_START` | `true` | Must pass `strconv.ParseBool`. Otherwise fail with `MIGRATE_ON_START must be true or false`. |
| `DBConnectTimeout` | `DB_CONNECT_TIMEOUT` | `60s` | Must pass `time.ParseDuration` and be > 0. |

`config.Keys` lists every variable above. A test checks that each appears in `.env.example`.

**Redaction**: `Config.DatabaseTarget()` returns `host:port/dbname` for logs. The URL and password are never logged.

**Stack-only variables**: the compose file reads these; the app does not. They are still documented in `.env.example`.

| Variable | Default | Used by |
|---|---|---|
| `FITBALL_IMAGE` | `ghcr.io/farahzadi/fitball` | `app.image` |
| `FITBALL_TAG` | `latest` | `app.image` |
| `FITBALL_BIND_ADDRESS` | `0.0.0.0` | `app.ports` (host address) |
| `FITBALL_PORT` | `8080` | `app.ports` (host side) |

**Development-only**: `TEST_DATABASE_URL` is read by the store and migration integration tests and ignored by the stack.

## Schema version check (`backend/internal/migrate.Result`)

Returned by `migrate.Up` and `migrate.Check`. It is held in memory only.

| Field | Meaning |
|---|---|
| `Applied` | File names of the migrations applied by this call. Always empty for `Check`. |
| `DBVersion` | Highest version recorded in `goose_db_version`, read after any migrations. |
| `ImageVersion` | Newest version embedded in the binary. |

| State | Rule | What happens |
|---|---|---|
| Behind | `DBVersion < ImageVersion` | `Up` applies the pending migrations. With `MIGRATE_ON_START=false`, log a warning and serve. |
| Current | equal | Serve. |
| Ahead | `DBVersion > ImageVersion` | `Up` applies nothing, even if the image has a migration the database lacks. Exit 1 with an error naming both versions, also with `MIGRATE_ON_START=false` (FR-028). |

## Application image

| Attribute | Value |
|---|---|
| Name | `ghcr.io/farahzadi/fitball` |
| Tags | `MAJOR.MINOR.PATCH`, `MAJOR.MINOR`, `latest` (release tags only), `main` (newest main build), `sha-<7>` (every published build) |
| Platforms | `linux/amd64`, `linux/arm64` |
| Visibility | Public. The registry creates it private, and the maintainer changes it once. This cannot be undone. |
| Contents | `/app/fitball` (static Go binary) and `/app/web/**` (built SPA). Nothing else besides the distroless base. |
| User | `65532:65532` (`nonroot`) |
| Port | `8080/tcp` |
| Entrypoint / Cmd | `["/app/fitball"]` / `["serve"]` |
| Healthcheck | `/app/fitball healthcheck`, interval 30s, timeout 5s, start period 60s, retries 3 |
| Labels | OCI `source`, `revision`, `version`, `created`, `title`, `licenses` (if any) |

`main`, `latest` and `MAJOR.MINOR` move to newer builds. Each `sha-*` tag and each full `MAJOR.MINOR.PATCH` tag is meant to stay on one build.

## Stack (`compose.yaml`)

```text
┌───────────────────────── host ─────────────────────────┐
│  ${FITBALL_BIND_ADDRESS}:${FITBALL_PORT} ──► app:8080  │
│                                                 │      │
│                                                 ▼      │
│                                              db:5432   │
│                                                 │      │
│              volume fitball-db (/var/lib/postgresql)   │
└────────────────────────────────────────────────────────┘
```

| Element | Relationship / rule |
|---|---|
| `db` service | Owns the `fitball-db` volume. It has no host port and is reachable only on the stack's default network as `db`. |
| `app` service | `depends_on: db (service_healthy)`. Gets fixed `POSTGRES_HOST=db`, `POSTGRES_PORT=5432` and `POSTGRES_SSLMODE=disable`. Publishes `${FITBALL_BIND_ADDRESS}:${FITBALL_PORT}` → 8080. |
| `fitball-db` volume | Survives `docker compose down`, `up --force-recreate`, image upgrades and host reboots. It is removed only by `docker compose down -v` (documented as destructive). |

## Environment files

| File | Tracked | Contents |
|---|---|---|
| `.env.example` | yes | Every variable from the tables above, each with a one-line comment and either a default value or `# required`. Optional settings without a stack default are commented out (`# KEY=`). |
| `.env` | no (`.gitignore`, `.dockerignore`) | The operator's or developer's values. |

## App process lifecycle

```text
start
  │ config.Load ──(invalid/missing setting)──► exit 1 "<SETTING> …"
  ▼
waiting-for-db ──(not reachable within DB_CONNECT_TIMEOUT)──► exit 1 "database not reachable after …"
  │ ping ok
  ▼
checking-version ──(database newer than image)──► exit 1 "database schema version … is newer …"
  │ behind or current
  ▼
migrating (advisory lock held) ──(migration fails)──► exit 1 "migration <file> failed: …"
  │ up to date   (skipped when MIGRATE_ON_START=false)
  ▼
serving  ── /healthz: 200 while DB ping ok, 503 otherwise
  │ SIGTERM / SIGINT
  ▼
draining (≤10s, in-flight requests finish) ──► stopped (exit 0)
```

- The HTTP listener opens only once the process reaches `serving`, so no request reaches a half-migrated schema (FR-004).
- When a second instance reaches `migrating` while the first holds the lock, it waits for the lock, finds no pending migrations and moves on to `serving` (FR-005).
- A non-zero exit triggers `restart: unless-stopped` in the stack.

## Build automation run

| Trigger | Tests | Image build | Push | Tags |
|---|---|---|---|---|
| `pull_request` → `main` | ✅ | ✅ both platforms | ❌ | none |
| `push` → `main` | ✅ | ✅ | only if tests pass | `main`, `sha-<7>` |
| `push` tag `vX.Y.Z` | ✅ | ✅ | only if tests pass | `X.Y.Z`, `X.Y`, `latest`, `sha-<7>` |
| Any other tag or branch | none (workflow not triggered) | | | |
