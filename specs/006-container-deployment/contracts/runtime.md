# Contract: Image, Process and Stack Runtime Interface

## Binary commands (`/app/fitball`)

| Invocation | Behavior | Exit |
|---|---|---|
| `fitball` or `fitball serve` | Load config → wait for DB → migrate (unless `MIGRATE_ON_START=false`) → serve the SPA and the API on `HTTP_ADDR`. | 0 on graceful stop; 1 on any startup failure |
| `fitball migrate` | Load config → wait for DB → apply pending migrations under the advisory lock → exit. | 0 when up to date; 1 on failure, or when the database is newer than the image |
| `fitball healthcheck` | Send `GET http://127.0.0.1:<port of HTTP_ADDR>/healthz` with a 3s timeout. Needs only `HTTP_ADDR`, never the database settings. | 0 if 200; 1 otherwise |
| `fitball version` | Print `fitball <version> (<commit>)`. | 0 |

`backend/cmd/migrate up|down` keeps working for local development and shares the same `internal/migrate` code for `up`.

**Startup log lines** (no secrets):

```text
fitball 1.2.0 (abc1234) starting
waiting for database db:5432/fitball (attempt 3): connection refused
database db:5432/fitball reachable
migrations: applied 00004_draft_matches.sql
migrations: 1 applied, now at version 4
listening on :8080
```

**Database newer than the image** (FR-028): the process makes no schema change, prints the error below and exits 1. This also applies with `MIGRATE_ON_START=false`.

```text
database schema version 6 is newer than this image supports (4); run a newer image, or restore the backup taken before the upgrade
```

**Database older than the image with `MIGRATE_ON_START=false`**:

```text
WARNING: database schema version 3 is older than this image expects (4); run "fitball migrate"
```

## HTTP: `/healthz`

| Request | Condition | Response |
|---|---|---|
| `GET /healthz` or `HEAD /healthz` | DB ping succeeds within 2s | `200`, `Content-Type: application/json`, `{"status":"ok"}` |
| same | DB ping fails or times out | `503`, `{"status":"unavailable"}` |
| other methods | none | `405` |

- The response is never cached (`Cache-Control: no-store`) and never falls through to the SPA's `index.html`.
- It reports database reachability only, not the schema version.
- Error details stay in the server log, not the response body.
- Every existing route keeps its current behavior: `/api/v1/**` (unchanged) and SPA deep links, which fall back to `index.html` (covered by the existing `TestProductionSPAAndAPIRouting`, which gains a `/healthz` case).

## Image

| Property | Contract |
|---|---|
| Reference | `ghcr.io/farahzadi/fitball:<tag>` |
| Platforms | `linux/amd64`, `linux/arm64` (one multi-arch manifest) |
| Access | Public: pulls need no registry login |
| User | non-root, `65532` |
| Exposed port | `8080/tcp` |
| Env defaults baked in | `HTTP_ADDR=:8080`, `STATIC_DIR=/app/web` |
| `HEALTHCHECK` | `CMD ["/app/fitball","healthcheck"]`, `--interval=30s --timeout=5s --start-period=60s --retries=3` |
| Stop signal | `SIGTERM`. The server drains for up to 10s. |
| Size | < 100 MB per platform (target is about 25 MB) |
| Must not contain | source, tests, `node_modules`, Go or Node toolchains, a shell, `.env` |
| Labels | `org.opencontainers.image.source`, `org.opencontainers.image.revision`, `org.opencontainers.image.version`, `org.opencontainers.image.created`, `org.opencontainers.image.title` |

Run it standalone against any PostgreSQL:

```sh
docker run --rm -p 8080:8080 \
  -e DATABASE_URL='postgres://user:pass@dbhost:5432/fitball?sslmode=require' \
  ghcr.io/farahzadi/fitball:1.2.0
```

## Stack (`compose.yaml`)

| Item | Contract |
|---|---|
| Location | Repo root, `compose.yaml`. It reads `.env` from the same directory. |
| Services | `db` (`docker.io/library/postgres:19-alpine`) and `app` (`${FITBALL_IMAGE}:${FITBALL_TAG}`, `build: .`) |
| Volume | `fitball-db` → `db:/var/lib/postgresql` |
| Ports | `app`: `${FITBALL_BIND_ADDRESS:-0.0.0.0}:${FITBALL_PORT:-8080}:8080`. `db`: none. |
| Start order | `app` waits for `db` healthy (`pg_isready`). |
| Restart | `unless-stopped` for both |
| Stop | `app` has `stop_grace_period: 15s` |
| Healthchecks | `db`: `pg_isready`. `app`: `/app/fitball healthcheck`, declared in `compose.yaml` as well as in the image |
| App env passed from `.env` | `POSTGRES_DB`, `POSTGRES_USER`, `POSTGRES_PASSWORD`, `DATABASE_URL`, `MIGRATE_ON_START`, `DB_CONNECT_TIMEOUT` |
| App env fixed by the stack | `POSTGRES_HOST=db`, `POSTGRES_PORT=5432`, `POSTGRES_SSLMODE=disable` |
| Missing password | `docker compose up` fails before creating containers unless `POSTGRES_PASSWORD` or `DATABASE_URL` is set |

**Operator commands** (documented in `docs/deployment.md`; `podman compose` accepts the same ones):

| Goal | Command |
|---|---|
| Start (pull the published image) | `docker compose pull && docker compose up -d` |
| Start (build locally) | `docker compose up -d --build` |
| Stop, keeping data | `docker compose down` |
| Upgrade | back up, set `FITBALL_TAG`, then `docker compose pull app && docker compose up -d app` |
| Roll back | stop `app`, restore the pre-upgrade backup into an empty database, set the older `FITBALL_TAG`, then start `app`. If the newer version added no migrations, the restore is not needed. |
| Restrict to this host | set `FITBALL_BIND_ADDRESS=127.0.0.1`, then `docker compose up -d` |
| External DB only | set `DATABASE_URL`, then `docker compose up -d --no-deps app` |
| Logs | `docker compose logs -f app` |
| Backup | `docker compose exec -T db sh -c 'pg_dump -U "$POSTGRES_USER" "$POSTGRES_DB"' > backup.sql` |
| Destroy data (explicit) | `docker compose down -v` |

## Build context (`.dockerignore`)

Must exclude at least `.env`, `.env.*`, `.git`, `**/node_modules`, `frontend/dist`, `backend/bin`, `specs`, `docs`, `.claude`, `.opencode`, `.specify` and `coverage`.
