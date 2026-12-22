# Quickstart: Validate Container Deployment, Image Builds and `.env`

Contracts: [configuration](contracts/configuration.md), [runtime](contracts/runtime.md), [CI](contracts/ci.md). Model: [data-model.md](data-model.md).

## Prerequisites

- Docker Engine 25+ with Compose v2 (`docker compose version`). Podman also works: every `docker compose` command below runs as `podman compose`, with `docker-compose` or `podman-compose` installed as its provider.
- For the automated checks, the usual dev toolchain: `mise install && mise run install`.
- For US2, push access to the GitHub repository.

## Automated checks

```sh
mise run test     # go test ./... and vitest
mise run lint
```

They must cover:

- **`internal/config`**:
  - Defaults apply when only `POSTGRES_PASSWORD` is set.
  - `DATABASE_URL` wins over the parts.
  - A password containing `@:/?#%` is escaped correctly.
  - A missing password gives `POSTGRES_PASSWORD is required (or set DATABASE_URL)`.
  - Bad `POSTGRES_PORT`, `MIGRATE_ON_START`, `DB_CONNECT_TIMEOUT` and `HTTP_ADDR` each give the message naming the setting, without the value.
  - `DatabaseTarget()` never contains the password.
- **`.env.example` coverage**: every `config.Keys` entry appears in `.env.example`.
- **`store.OpenWithRetry`**: succeeds once a fake pinger recovers within the timeout, and returns `database not reachable after …` when it never does (use an injected clock or pinger, not real sleeps).
- **`internal/migrate`** (needs a reachable `fitball_test`; each test uses its own schema):
  - `Up` on a fresh schema reaches the latest version, and a second `Up` is a no-op.
  - Two concurrent `Up` calls both succeed, and each migration is applied exactly once (count the rows in `goose_db_version`).
  - A deliberately broken migration in a test FS returns an error naming its file.
  - With a newer version recorded in the database, `Up` and `Check` apply nothing and return an error naming both versions.
  - The same holds when the image also has a migration the database lacks (database at 1–4 and 6, image with 1–5).
  - `Check` never applies a migration.
- **`cmd/server`**:
  - `/healthz` returns 200 with a healthy pinger and 503 with a failing one.
  - `/healthz` is never served `index.html`.
  - The existing SPA and API routing cases still pass.
  - `healthcheck` derives `127.0.0.1:8080` from `:8080`, `0.0.0.0:9000` and `127.0.0.1:8080`.

## US1: fresh host to running app

```sh
cp .env.example .env
# edit .env: set POSTGRES_PASSWORD to a long random value
docker compose up -d --build          # or: docker compose pull && docker compose up -d
docker compose ps                     # within 2 minutes: app and db are "healthy"
curl -fsS localhost:8080/healthz      # {"status":"ok"}
docker compose logs app | grep -E 'migrations|listening'
```

Expected:

1. The log shows migrations applied up to `00004` and then `listening on :8080`.
2. In a browser, `http://localhost:8080` loads.
3. Add a player and save a draft.
4. Open that draft's URL directly in a new tab. It loads, so the deep link works.

**Persistence**: run `docker compose down && docker compose up -d`, and also `docker compose up -d --force-recreate`. The player and draft are still there each time.

**DB outage marks the app unhealthy**:

```sh
docker compose stop db
curl -s -o /dev/null -w '%{http_code}\n' localhost:8080/healthz   # 503
docker compose start db                                            # back to 200 within ~30s
```

**Concurrent migrations**: on an empty volume (`docker compose down -v`), start two app containers at once:

```sh
docker compose up -d db
docker compose run -d --rm app; docker compose run -d --rm app   # -d returns at once, so both start together
```

Both containers reach `listening`, and `goose_db_version` has exactly one row per migration.

**Upgrade keeps data**: with data present, build an image from a commit that adds a migration (or set `FITBALL_TAG` to a newer tag) and run `docker compose up -d app`. The new migration applies and the existing rows remain.

**Image hygiene**:

```sh
# a local build is tagged ${FITBALL_IMAGE}:${FITBALL_TAG}
docker image inspect ghcr.io/farahzadi/fitball:latest --format '{{.Config.User}} {{.Size}}'   # 65532, < 100 MB
docker run --rm --entrypoint sh ghcr.io/farahzadi/fitball:latest                # fails: no shell
docker history --no-trunc ghcr.io/farahzadi/fitball:latest | grep -i password   # no output
```

**Rollback to an older image** (FR-028): simulate a newer database by recording a version the image does not know.

```sh
docker compose exec -T db sh -c 'psql -U "$POSTGRES_USER" "$POSTGRES_DB" -c "INSERT INTO goose_db_version (version_id, is_applied) VALUES (99999, true)"'
docker compose restart app
docker compose logs app | grep 'newer than this image'   # names 99999 and the image's version
curl -fsS localhost:8080/healthz                         # fails: the app is not serving
docker compose exec -T db sh -c 'psql -U "$POSTGRES_USER" "$POSTGRES_DB" -c "DELETE FROM goose_db_version WHERE version_id = 99999"'
```

After the last command the app starts again on its next automatic restart, and saved players and drafts still load.

**Backup and restore**: run the backup command from [contracts/runtime.md](contracts/runtime.md), destroy the volume, start only `db`, restore with `psql`, then start `app`. The saved data is back. Rolling back a real upgrade uses the same steps with the older `FITBALL_TAG`.

## US3: `.env` configuration

1. `git status --ignored` lists `.env` as ignored, and `git ls-files .env.example` prints it as tracked.
2. Set `FITBALL_PORT=9090` and run `docker compose up -d`. The app answers on `localhost:9090` and not on 8080.
3. Empty `POSTGRES_PASSWORD` in `.env`, then run `docker compose up -d`. It fails with `POSTGRES_PASSWORD is required (or set DATABASE_URL)`. The image alone behaves the same: `docker run --rm ghcr.io/farahzadi/fitball:latest` prints that message and exits 1.
4. **External DB**: set `DATABASE_URL` to a reachable PostgreSQL and run `docker compose up -d --no-deps app`. The app migrates that database and serves, with no `db` container running.
5. **Local dev**: with the same `.env`, `POSTGRES_HOST=localhost` and a local PostgreSQL, run `mise run db-setup && mise run migrate && mise run dev`. All of them use the `.env` values without extra exports. `POSTGRES_USER` must be an existing local role that can create databases, usually `postgres`.
6. **Network exposure**: with the defaults, open `http://<host-ip>:8080` from another machine. It loads. Set `FITBALL_BIND_ADDRESS=127.0.0.1` and run `docker compose up -d`. The other machine is refused, and `localhost:8080` still works on the host.

## US2: GitHub automation

1. **Pull request**: open a PR against `main`. The `backend`, `frontend`, `checks` and `image` jobs run and pass. The `image` log shows no `login` step and `push: false`. No new package version appears under the repository's Packages.
2. **Failing PR**: push a commit that breaks one Go test. `backend` fails and `image` is skipped.
3. **Merge to main**: after merging, `ghcr.io/farahzadi/fitball:main` and `:sha-<7>` exist within 15 minutes.
4. **Make the package public** (once, after the first publish): follow the steps in `docs/deployment.md`. Then run `docker logout ghcr.io && docker pull ghcr.io/farahzadi/fitball:main`. The pull succeeds without a login.
5. **Release**: run `git tag v0.1.0 && git push origin v0.1.0`. The tags `0.1.0`, `0.1`, `latest` and `sha-<7>` appear.
6. **Provenance**: `docker buildx imagetools inspect ghcr.io/farahzadi/fitball:0.1.0` lists `linux/amd64` and `linux/arm64`. Then run `docker inspect --format '{{json .Config.Labels}}' ghcr.io/farahzadi/fitball:0.1.0`: the labels show `source`, `revision` (the tagged commit) and `version` `0.1.0`.
7. **arm64**: on an arm64 host (or `docker run --platform linux/arm64` with emulation), run `docker run --rm ghcr.io/farahzadi/fitball:0.1.0 version`. It prints `fitball 0.1.0 (<commit>)`.
8. **Cache**: re-run the main workflow after a one-line Go change. The `image` job is noticeably faster than the first cold run.

## Docs check

Follow `docs/deployment.md` from scratch on a clean VM with only Docker installed. A working instance should be up in under 10 minutes (SC-001).
