# Deploying Fitball

This guide runs Fitball and its PostgreSQL database on one host using containers.

> **Fitball has no login.** With the default settings, anyone who can reach the host over the network can open the app and change data. To limit it to the host itself, set `FITBALL_BIND_ADDRESS=127.0.0.1` in `.env`. See [Network access](#network-access).

## Prerequisites

You need one of these on a 64-bit x86 or ARM Linux host:

- **Docker** Engine 25 or newer with the Compose plugin (`docker compose version`).
- **Podman** with a Compose provider: install `docker-compose` or `podman-compose`, then check `podman compose version`. `docker-compose` also needs Podman's API socket: `systemctl --user enable --now podman.socket`.

The commands below use `docker compose`. With Podman, type `podman compose` instead; everything else is the same.

## Start

1. Get the project files. Only `compose.yaml` and `.env.example` are needed to run a published image.

   ```sh
   git clone https://github.com/Farahzadi/fitball.git && cd fitball
   ```

2. Create your settings file and set `POSTGRES_PASSWORD` in it. Generate a password with `openssl rand -hex 24`.

   ```sh
   cp .env.example .env
   ```

3. Download the images and start.

   ```sh
   docker compose pull
   docker compose up -d
   ```

4. Open `http://<host>:8080`.

To build the image from the source code instead of downloading it, replace step 3 with `docker compose up -d --build`.

`.env.example` explains every setting. Run `docker compose up -d` again after changing `.env`. `POSTGRES_PASSWORD`, `POSTGRES_USER` and `POSTGRES_DB` take effect only when the database is first created; changing them later does not change the existing database.

## Everyday commands

| Goal | Command |
|---|---|
| See status and health | `docker compose ps` |
| Follow the app's log | `docker compose logs -f app` |
| Stop, keeping data | `docker compose down` |
| Start again | `docker compose up -d` |
| **Delete everything, including data** | `docker compose down -v` |

The app also answers `GET /healthz`: `200` when it can reach the database, `503` when it cannot.

### Starting after a reboot

Docker starts the containers again by itself, as long as the Docker service is enabled.

Podman needs a service enabled once. For rootless Podman:

```sh
systemctl --user enable podman-restart.service
loginctl enable-linger "$USER"
```

If the containers are not running after a reboot, start them with `podman compose up -d`.

## Network access

`FITBALL_BIND_ADDRESS` in `.env` controls who can connect:

| Value | Reachable from |
|---|---|
| `0.0.0.0` (default) | Every IPv4 network the host is on |
| `127.0.0.1` | The host only, for example behind a reverse proxy |
| `[::]` | IPv6 networks |

Docker publishes ports with its own firewall rules, so a host firewall such as `ufw` may not block the port. Use the bind address to restrict access.

Fitball serves plain HTTP. For HTTPS or a password, put a reverse proxy in front of it. The database is never published on the host.

`FITBALL_PORT` changes the port. If it is already in use, starting fails with a port conflict; choose another one.

## Back up and restore

The data is in the `fitball-db` volume (named `fitball_fitball-db` on the host). Back up with `pg_dump`:

```sh
docker compose exec -T db sh -c 'pg_dump -U "$POSTGRES_USER" "$POSTGRES_DB"' > fitball-backup.sql
```

Restoring **replaces all current data**:

```sh
docker compose stop app
docker compose exec -T db sh -c 'dropdb --force -U "$POSTGRES_USER" "$POSTGRES_DB" && createdb -U "$POSTGRES_USER" "$POSTGRES_DB"'
docker compose exec -T db sh -c 'psql -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" "$POSTGRES_DB"' < fitball-backup.sql
docker compose up -d
```

## Upgrade

1. **Take a backup** (see above). It is the only way back if the new version changes the database.
2. Set `FITBALL_TAG` in `.env` to the new version, for example `1.3.0`.
3. Download and start it. Database changes are applied automatically.

   ```sh
   docker compose pull app
   docker compose up -d app
   ```

Available tags:

| Tag | Meaning |
|---|---|
| `1.2.0` | One exact release |
| `1.2` | Newest `1.2.x` release |
| `latest` | Newest release |
| `main` | Newest build of the main branch, not a release |
| `sha-abc1234` | The build of one commit |

Fitball upgrades do not include moving to a new major version of PostgreSQL. That needs a dump and restore of the database.

## Roll back

If the newer version changed the database, the older one refuses to start and logs:

```text
database schema version 6 is newer than this image supports (4); run a newer image, or restore the backup taken before the upgrade
```

To go back:

1. Set `FITBALL_TAG` in `.env` to the older version and run `docker compose pull app`.
2. Restore the backup you took before the upgrade, using the commands in [Back up and restore](#back-up-and-restore). Anything saved since that backup is lost.

If the newer version did not change the database, step 1 followed by `docker compose up -d app` is enough.

## Use an external database

Set `DATABASE_URL` in `.env`:

```dotenv
DATABASE_URL=postgres://user:password@db.example.com:5432/fitball?sslmode=require
```

Then start only the app:

```sh
docker compose up -d --no-deps app
```

Special characters in the user name or password must be URL-encoded. `localhost` in this URL means the container, not the host.

If the app's database user may not change the schema, set `MIGRATE_ON_START=false`. Then run `fitball migrate` yourself for each upgrade, with a user that may:

```sh
docker run --rm -e DATABASE_URL='postgres://admin:…' ghcr.io/farahzadi/fitball:1.2.0 migrate
```

## Troubleshooting

| Message or symptom | What to do |
|---|---|
| `POSTGRES_PASSWORD is required (or set DATABASE_URL)` | Set it in `.env`. `podman-compose` prints this as the last line of a longer error. |
| `database not reachable after 1m0s` | Check `docker compose ps` and `docker compose logs db`. For an external database, check `DATABASE_URL`. |
| `password authentication failed` | `.env` has a different password than the one the database was created with. |
| `migration … failed` | The app did not start and that migration was undone. Restore your backup or report the error. |

## For the maintainer

### Publish a release

Push a tag of the form `vMAJOR.MINOR.PATCH`:

```sh
git tag v1.2.0
git push origin v1.2.0
```

GitHub Actions runs the tests, then publishes `1.2.0`, `1.2` and `latest`. `latest` follows the most recently pushed tag, so tagging an older line, such as `v1.1.5` after `v1.2.0`, moves it back. Merges to `main` publish `main` and `sha-<commit>`. Pull requests are built but never published.

### Make the image public (once)

GitHub creates the package as private on the first publish. Until you change that, operators cannot download it.

1. On GitHub, open your profile, then **Packages**, then **fitball**.
2. Open **Package settings** and choose **Change visibility** under *Danger Zone*.
3. Select **Public** and confirm. **GitHub does not let you make it private again.**
4. Check that it works without a login:

   ```sh
   docker logout ghcr.io
   docker pull ghcr.io/farahzadi/fitball:main
   ```
