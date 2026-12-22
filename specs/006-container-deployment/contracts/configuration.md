# Contract: Configuration (`.env` / environment variables)

This is the complete list of settings. `.env.example` must list every row, in these groups, with the comment text shortened to one line. A CI check and a Go test enforce coverage (see [research.md](../research.md) R9).

**Precedence for the app process**: real environment variables, then (local dev) `.env` loaded by mise, then built-in defaults. In the stack, compose interpolates `.env` into `compose.yaml` and passes only the variables listed under each service's `environment:`.

## Stack

| Variable | Default | Required | Meaning |
|---|---|---|---|
| `FITBALL_IMAGE` | `ghcr.io/farahzadi/fitball` | no | Image repository the `app` service runs or builds as. |
| `FITBALL_TAG` | `latest` | no | Image tag to run, such as `1.2.0`, `1.2`, `main` or `sha-abc1234`. |
| `FITBALL_PORT` | `8080` | no | Host port the app is published on. |

## Database (shared by the `db` container and the app)

| Variable | Default | Required | Meaning |
|---|---|---|---|
| `POSTGRES_DB` | `fitball` | no | Database name. |
| `POSTGRES_USER` | `fitball` | no | Database role. |
| `POSTGRES_PASSWORD` | none | **yes**, unless `DATABASE_URL` is set | Database password. |
| `POSTGRES_HOST` | `localhost` | no | Host the app connects to. The stack forces `db`. |
| `POSTGRES_PORT` | `5432` | no | Port the app connects to. |
| `POSTGRES_SSLMODE` | `disable` | no | libpq `sslmode`. Use `require` or `verify-full` for remote databases. |
| `DATABASE_URL` | empty | no | Full connection URL. If set, it overrides every `POSTGRES_*` value for the app. Use it for an external database. |

## App runtime

| Variable | Default | Required | Meaning |
|---|---|---|---|
| `MIGRATE_ON_START` | `true` | no | Apply pending migrations before serving. Set to `false` to run them separately. |
| `DB_CONNECT_TIMEOUT` | `60s` | no | How long startup keeps retrying the database before exiting. |
| `HTTP_ADDR` | `127.0.0.1:8080` | no | Listen address for local dev. The image always uses `:8080`, and the stack ignores this value. |
| `STATIC_DIR` | `frontend/dist` | no | Built SPA directory for local dev. The image always uses `/app/web`, and the stack ignores this value. |

## Development only

| Variable | Default | Required | Meaning |
|---|---|---|---|
| `TEST_DATABASE_URL` | empty (store tests skip) | no | Database for the `go test` store integration tests. The stack never reads it. |

## Error messages (exit code 1, printed before anything is served)

| Condition | Message (prefix match) |
|---|---|
| No `DATABASE_URL` and no `POSTGRES_PASSWORD` | `POSTGRES_PASSWORD is required (or set DATABASE_URL)` |
| Bad `POSTGRES_PORT` | `POSTGRES_PORT must be a port number between 1 and 65535` |
| Bad `MIGRATE_ON_START` | `MIGRATE_ON_START must be true or false` |
| Bad `DB_CONNECT_TIMEOUT` | `DB_CONNECT_TIMEOUT must be a positive duration such as 60s` |
| Bad `HTTP_ADDR` | `HTTP_ADDR must be host:port` |

Messages name the setting and never echo its value.

## Example `.env.example` shape

```dotenv
# ---- Stack ---------------------------------------------------------------
# Image to run (or tag a local build as).
FITBALL_IMAGE=ghcr.io/farahzadi/fitball
# ...

# ---- Database ------------------------------------------------------------
# Database password. Required unless DATABASE_URL is set.
POSTGRES_PASSWORD=
# ...
```
