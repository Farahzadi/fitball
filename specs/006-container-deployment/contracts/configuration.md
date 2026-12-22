# Contract: Configuration (`.env` / environment variables)

This is the complete list of settings. `.env.example` must list every row, in these groups, with the comment text shortened to one line. A CI check and a Go test enforce coverage (see [research.md](../research.md) R9).

**Precedence for the app process**: environment variables, then built-in defaults. In local dev, mise loads `.env` into the environment, and its values **replace** any already exported in the shell, even when the `.env` value is empty. In the stack, compose interpolates `.env` into `compose.yaml` and passes only the variables listed under each service's `environment:`.

## Stack

| Variable | Default | Required | Meaning |
|---|---|---|---|
| `FITBALL_IMAGE` | `ghcr.io/farahzadi/fitball` | no | Image repository the `app` service runs or builds as. |
| `FITBALL_TAG` | `latest` | no | Image tag to run, such as `1.2.0`, `1.2`, `main` or `sha-abc1234`. |
| `FITBALL_BIND_ADDRESS` | `0.0.0.0` | no | Host address the app is published on. The default makes it reachable from the network, and the app has no login. Use `127.0.0.1` to allow only this host. |
| `FITBALL_PORT` | `8080` | no | Host port the app is published on. |

## Database (shared by the `db` container and the app)

| Variable | Default | Required | Meaning |
|---|---|---|---|
| `POSTGRES_DB` | `fitball` | no | Database name. |
| `POSTGRES_USER` | `fitball` | no | Database role. |
| `POSTGRES_PASSWORD` | none | **yes**, unless `DATABASE_URL` is set | Database password. |
| `POSTGRES_HOST` | `localhost` | no | Host the app connects to. The stack forces `db`. |
| `POSTGRES_PORT` | `5432` | no | Port the app connects to. The stack forces `5432`. |
| `POSTGRES_SSLMODE` | `disable` | no | libpq `sslmode`. The stack forces `disable` for the bundled database. For a remote database, put `sslmode` in `DATABASE_URL`. |
| `DATABASE_URL` | unset | no | Full connection URL. If set, it overrides every `POSTGRES_*` value for the app. Use it for an external database. |

## App runtime

| Variable | Default | Required | Meaning |
|---|---|---|---|
| `MIGRATE_ON_START` | `true` | no | Apply pending migrations before serving. Set to `false` to run them separately; the server then only warns if the schema version differs. |
| `DB_CONNECT_TIMEOUT` | `60s` | no | How long startup keeps retrying the database before exiting. |
| `HTTP_ADDR` | `127.0.0.1:8080` | no | Listen address for local dev. The image always uses `:8080`, and the stack ignores this value. |
| `STATIC_DIR` | `frontend/dist` | no | Built SPA directory for local dev. The image always uses `/app/web`, and the stack ignores this value. |

## Development only

| Variable | Default | Required | Meaning |
|---|---|---|---|
| `TEST_DATABASE_URL` | local `fitball_test` as `postgres:postgres` | no | Database for the `go test` integration tests. It must be local and named `fitball_test`. The tests skip if it is unreachable. The stack never reads it. |

## Error messages (exit code 1, printed before anything is served)

| Condition | Message (prefix match) |
|---|---|
| No `DATABASE_URL` and no `POSTGRES_PASSWORD` | `POSTGRES_PASSWORD is required (or set DATABASE_URL)` |
| Bad `DATABASE_URL` | `DATABASE_URL must be a valid PostgreSQL connection URL` |
| Bad `POSTGRES_PORT` | `POSTGRES_PORT must be a port number between 1 and 65535` |
| Bad `POSTGRES_SSLMODE` | `POSTGRES_SSLMODE must be disable, allow, prefer, require, verify-ca or verify-full` |
| Bad `MIGRATE_ON_START` | `MIGRATE_ON_START must be true or false` |
| Bad `DB_CONNECT_TIMEOUT` | `DB_CONNECT_TIMEOUT must be a positive duration such as 60s` |
| Bad `HTTP_ADDR` | `HTTP_ADDR must be host:port` |

Messages name the setting and never echo its value.

In the stack, a missing password is caught earlier: `docker compose up` stops before creating any container, with an error containing `POSTGRES_PASSWORD is required (or set DATABASE_URL)`.

## Example `.env.example` shape

`DATABASE_URL` and the local-development settings (`POSTGRES_HOST`, `POSTGRES_PORT`, `POSTGRES_SSLMODE`, `HTTP_ADDR`, `STATIC_DIR`, `TEST_DATABASE_URL`) are commented out. An empty line would override a shell export, and the two app paths apply only to local dev.

```dotenv
# ---- Stack ---------------------------------------------------------------
# Image to run (or tag a local build as).
FITBALL_IMAGE=ghcr.io/farahzadi/fitball
# WARNING: Fitball has no login. With 0.0.0.0, anyone on your network can open it
# and change data. Set 127.0.0.1 to allow only this host.
FITBALL_BIND_ADDRESS=0.0.0.0
# ...

# ---- Database ------------------------------------------------------------
# Database password. Required unless DATABASE_URL is set.
POSTGRES_PASSWORD=
# Full connection URL for an external database. Overrides POSTGRES_* for the app.
# DATABASE_URL=
# ...
```
