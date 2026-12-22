# Fitball

Create rated football players, generate fair seeded teams, and record match results.

Fitball is a Go API and a SolidJS web app, stored in PostgreSQL and shipped as one container image.

## Run it

```sh
cp .env.example .env        # then set POSTGRES_PASSWORD in .env
docker compose pull
docker compose up -d        # http://localhost:8080
```

`podman compose` works too. Fitball has **no login** and is reachable from your network by default. The [deployment guide](docs/deployment.md) covers restricting access, backups, upgrades and external databases.

## Develop

You need [mise](https://mise.jdx.dev) and a local PostgreSQL 19 with the `psql` client.

```sh
cp .env.example .env        # set POSTGRES_USER=postgres and its POSTGRES_PASSWORD
mise install
mise run install
mise run db-setup           # creates the fitball and fitball_test databases
mise run migrate
mise run dev                # web app on http://127.0.0.1:3000, API on :8080
```

| Command | Purpose |
|---|---|
| `mise run test` | Backend and frontend tests |
| `mise run lint` | Formatting, vet, TypeScript and ESLint |
| `mise run check-config` | `.env.example` and the Dockerfile match the project |

Values in `.env` replace variables already exported in your shell. The Go integration tests use `postgres:postgres` on `localhost:5432` unless `TEST_DATABASE_URL` is set, and skip if they cannot connect.

Specifications and design notes are in [`specs/`](specs/).
