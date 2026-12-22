# Feature Specification: Container Deployment, Automated Image Builds and Environment File

**Feature Branch**: `006-container-deployment`

**Created**: 2026-12-20

**Status**: Draft

**Input**: User description: "- we are going to make this project ready to deploy using containers - we should also have github actions support to make image - let's have a .env file"

## Overview

Today Fitball runs only from a developer's machine: someone has to install the right toolchains, build the web app, build the server, start a database, run the migrations and set environment variables by hand. Nothing about this is written down in one place or repeatable on another machine.

This feature makes Fitball something an operator can deploy by pulling a ready-made application image and starting it, with all settings kept in one environment file. It has three parts:

1. **Container packaging**: one self-contained application image that serves both the web app and the API, plus a ready-to-use stack definition that starts the app together with its database on one host.
2. **Automated image builds**: the project's GitHub repository builds the image on every change and publishes versioned images when changes land on the main branch or a release is tagged.
3. **Environment file**: every setting the app and the stack need lives in a single `.env` file, with a committed, documented example file to copy from. The real file holds secrets and is never committed.

The people this serves are the **operator** (whoever deploys and runs a Fitball instance for a group) and the **maintainer** (whoever changes the code and ships new versions). Players and organizers using the app see no change in behavior.

## Clarifications

### Session 2026-12-22

- Q: When an operator starts the stack with default settings, should the app be reachable from other machines on the network, or only from the host itself? → A: Reachable from the network by default; the docs warn that there is no login, and a setting in `.env` can restrict it to the host.
- Q: Should the published application image be public, so anyone can pull it without logging in, or private, so each operator needs registry access first? → A: Public; anyone can pull without logging in, and the docs cover the one-time visibility change for the maintainer.
- Q: If an operator rolls back to an older image after a newer version has already updated the database, should the older app refuse to start or run anyway? → A: Refuse to start, with an error naming both versions; the operator restores the pre-upgrade backup before running the older version. (Changed during plan review; the first answer was to start anyway with a warning.)

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Run the Whole App on a Fresh Host from a Container Stack (Priority: P1)

An operator has a server (or laptop) with a container runtime and nothing else: no language toolchains, no database installed. They get the project's stack definition and example environment file, copy the example to `.env`, fill in a database password, and start the stack with one command. The database starts, the schema is brought up to date automatically, and the app becomes reachable in a browser on the configured port. Stopping and restarting the stack keeps all saved players, drafts and match results.

**Why this priority**: This is the core of "ready to deploy using containers". Without it, the automated builds in Story 2 have nothing useful to run, and the environment file in Story 3 has nothing to configure.

**Independent Test**: On a machine with only a container runtime installed, copy the example env file to `.env`, set a password, start the stack, open the app in a browser, add a player and save a draft, restart the stack, and verify the player and draft are still there.

**Acceptance Scenarios**:

1. **Given** a host with only a container runtime and a filled-in `.env`, **When** the operator starts the stack, **Then** within 2 minutes the app is reachable in a browser on the configured port and the home page loads.
2. **Given** a running stack on an empty database, **When** the app starts, **Then** all database migrations have been applied before the app accepts requests, without the operator running any separate command.
3. **Given** a running stack with saved players and drafts, **When** the operator stops and restarts the stack (or the host reboots), **Then** all previously saved data is still present.
4. **Given** a running stack, **When** the operator opens a deep link such as a saved draft's page directly in a new browser tab, **Then** the page loads (the web app's client-side routes work, not only the home page).
5. **Given** a running stack, **When** a monitoring tool or the container runtime checks the app's health, **Then** it gets a healthy result while the app and database are working and an unhealthy result when the app cannot reach the database.
6. **Given** a database that already has data from an earlier version, **When** the operator starts a newer image, **Then** any new migrations are applied and existing data is kept.

---

### User Story 2 - Build and Publish the Image Automatically from GitHub (Priority: P2)

The maintainer pushes changes to GitHub. For every pull request, the repository's automation builds the image (and runs the existing tests) to prove it still builds, without publishing it. When changes are merged to the main branch, the automation publishes the image to a container registry tagged as the latest main build and with the commit it came from. When the maintainer tags a release (for example `v1.2.0`), the automation publishes the image tagged with that version. The operator can then pull a specific version, or the latest one, by name.

**Why this priority**: It removes the need to build images by hand and gives operators a trustworthy, versioned image to deploy. It depends on Story 1's image definition but is independently valuable once that exists.

**Independent Test**: Open a pull request and confirm the image build check runs and passes without anything being published; merge it and confirm a new image appears in the registry tagged with the commit and as latest main; push a version tag and confirm an image with that version tag appears; pull that version on another machine and start it with the stack.

**Acceptance Scenarios**:

1. **Given** a pull request against the main branch, **When** the automation runs, **Then** the backend and frontend tests run and the image is built, and the pull request shows a pass or fail result; no image is published.
2. **Given** a change merged to the main branch, **When** the automation finishes, **Then** an image is published to the registry tagged with the short commit identifier and with a moving "main / latest build" tag.
3. **Given** the maintainer pushes a release tag in the form `vMAJOR.MINOR.PATCH`, **When** the automation finishes, **Then** an image is published tagged with the full version, the `MAJOR.MINOR` version, and `latest`.
4. **Given** the tests fail or the image fails to build, **When** the automation runs on the main branch or a release tag, **Then** no image is published and the run is marked failed.
5. **Given** a published image, **When** an operator inspects it, **Then** they can tell which source commit and version it was built from.
6. **Given** a published image, **When** an operator on either a standard 64-bit x86 host or a 64-bit ARM host pulls it without logging in to the registry, **Then** the pull succeeds and it runs on their host.

---

### User Story 3 - Configure Everything from One Environment File (Priority: P3)

The operator (and the maintainer during local development) keeps all settings in one `.env` file: database name, user and password, the port the app is exposed on, and anything else the app needs. The repository includes an example file listing every setting with a short comment and a safe default where one exists. The real `.env` is ignored by version control so passwords are never committed. If a required setting is missing, the app refuses to start and says which setting is missing.

**Why this priority**: The stack in Story 1 needs configuration, but sensible defaults for everything except secrets make a minimal deployment possible; this story makes configuration complete, documented and safe.

**Independent Test**: Copy the example file to `.env`, change the exposed port and the database password, start the stack and confirm the app is on the new port and the database uses the new password; then remove the password and confirm startup fails with a message naming the missing setting.

**Acceptance Scenarios**:

1. **Given** the repository, **When** a new operator opens the example environment file, **Then** every setting the app and the stack read is listed with a one-line explanation, and each is either given a default or clearly marked as required.
2. **Given** a `.env` in the project root, **When** someone runs the version-control status command, **Then** `.env` is not listed as a file to commit, while the example file is tracked.
3. **Given** a `.env` with a changed exposed port, **When** the stack starts, **Then** the app is reachable on that port.
4. **Given** a `.env` missing a required setting (such as the database password), **When** the stack starts, **Then** startup stops with a message naming the missing setting instead of starting with an empty or default secret.
5. **Given** a maintainer running the app locally without containers, **When** a `.env` exists in the project root, **Then** the same settings file can be used for the local development workflow.
6. **Given** a `.env` with default network settings, **When** the stack starts, **Then** the app is reachable from another machine on the same network; **and Given** the bind address is set to the host's loopback address, **Then** it is reachable only from the host itself.

---

### Edge Cases

- **Database not ready yet**: on first start the database may take several seconds to accept connections. The app waits for it (with retries up to a bounded time) instead of crashing immediately; if the database never becomes available, the app exits with a clear error and the runtime restarts it.
- **Migration fails**: if a migration cannot be applied, the app does not start serving requests with a half-migrated schema; it exits with an error that names the failing migration.
- **Rollback to an older image**: if the database was already updated by a newer version, the older app refuses to start and logs an error saying the database is newer than the image. It changes nothing in the database. To go back, the operator restores the backup taken before the upgrade and then starts the older image.
- **Two app instances start at once** against the same database: migrations must not be applied twice or corrupt the schema.
- **Port already in use** on the host: the stack fails to start with the runtime's port-conflict message; the operator changes the port in `.env`.
- **Using an external database** instead of the bundled one: the operator can point the app at an existing database through `.env` and run only the app container.
- **Example file drifts from the code**: a setting added to the app but not to the example file would leave operators unaware of it. Every setting the app reads must appear in the example file (checked during review and by the automated build where practical).
- **Secrets in build output**: the image and the build logs must not contain the contents of `.env` or any password.
- **Registry credentials**: publishing uses the repository's own built-in automation credentials; no personal access token or password is stored in the repository.
- **Pull requests from forks** must not be able to publish images.
- **Image size and contents**: the image must not include source code, tests, development dependencies or build toolchains, only what is needed to run.

## Requirements *(mandatory)*

### Functional Requirements

**Container packaging**

- **FR-001**: The project MUST provide a single application image that contains the built web app and the API server and serves both from one port.
- **FR-002**: The application image MUST build from a clean checkout of the repository with no prerequisites other than a container build tool.
- **FR-003**: The application image MUST contain only what is needed to run the app (no source code, tests, development dependencies or build toolchains), and MUST run as a non-root user.
- **FR-004**: The application MUST apply any pending database migrations automatically before it starts accepting requests, and MUST NOT start serving if migrations fail.
- **FR-005**: Applying migrations MUST be safe when more than one app instance starts at the same time against the same database.
- **FR-006**: The application MUST wait for the database to become reachable for a bounded time at startup before giving up with a clear error.
- **FR-007**: The application MUST expose a health check that reports healthy only when the app is running and can reach the database, and the image MUST declare it so container runtimes can use it.
- **FR-008**: The application MUST listen on all network interfaces inside the container by default so it is reachable through the container's published port.
- **FR-009**: The application MUST shut down gracefully when the container runtime asks it to stop, finishing in-flight requests within a short grace period.
- **FR-010**: The project MUST provide a stack definition that starts the application together with a database on one host with a single command, with the database's data stored on a persistent volume that survives restarts and re-creation of the containers.
- **FR-011**: The stack definition MUST start the application only after the database is accepting connections, and MUST restart the application and database automatically if they stop unexpectedly.
- **FR-012**: The stack definition MUST be able to run either from a locally built image or from a published image chosen by name and tag in `.env`.
- **FR-013**: The operator MUST be able to run the application image against an external database (not the bundled one) by setting the database connection in `.env`.
- **FR-028**: When the database schema is newer than the image supports, the application MUST NOT change the schema or serve requests, and MUST exit with an error that names both the database's schema version and the newest version the image knows.

**Automated image builds**

- **FR-014**: The repository MUST include automation that, on every pull request to the main branch, runs the backend and frontend test suites and builds the application image, reporting pass/fail on the pull request without publishing the image.
- **FR-015**: On every push to the main branch, the automation MUST run the tests, build the image and, only if both succeed, publish it to the container registry tagged with the short commit identifier and a moving tag for the latest main build.
- **FR-016**: On every pushed tag of the form `vMAJOR.MINOR.PATCH`, the automation MUST run the tests, build the image and, only if both succeed, publish it tagged with `MAJOR.MINOR.PATCH`, `MAJOR.MINOR` and `latest`.
- **FR-017**: Published images MUST carry metadata identifying the source repository, the commit and the version they were built from.
- **FR-018**: Published images MUST run on both 64-bit x86 and 64-bit ARM hosts.
- **FR-019**: Publishing MUST use the repository's built-in automation credentials with only the permissions needed to publish packages; no long-lived personal secrets may be stored in the repository, and runs triggered from forks MUST NOT publish.
- **FR-020**: The automation SHOULD reuse build results between runs so a build that changes only application code finishes noticeably faster than a cold build.
- **FR-027**: Published images MUST be publicly pullable without registry credentials. If the registry creates the package as private, the maintainer makes it public once after the first publish.

**Environment file**

- **FR-021**: The repository MUST include a committed example environment file that lists every setting read by the application and the stack, each with a one-line explanation and either a safe default or a clear "required" marker.
- **FR-022**: The real `.env` file MUST be excluded from version control and from the image build context, so its contents can never be committed or baked into an image.
- **FR-023**: The stack MUST read its settings from `.env` in the project root, including at least: database name, database user, database password, the host port the app is exposed on, the host address it is bound to, and the image name/tag to run. The bind address MUST default to all of the host's network interfaces, and the operator MUST be able to restrict the app to the host itself by changing it.
- **FR-024**: The application MUST refuse to start, with a message naming the missing setting, when a required setting (such as the database connection or password) is absent, rather than falling back to an empty or built-in secret.
- **FR-025**: The local development workflow (running the app without containers) MUST be able to use the same `.env` file for its settings.

**Documentation**

- **FR-026**: The project MUST include deployment instructions covering: prerequisites, creating `.env` from the example, starting and stopping the stack, upgrading to a new image version (including taking a backup first), rolling back to an older version by restoring the pre-upgrade backup, using an external database, where the data lives and how to back it up, how releases are tagged to produce versioned images, and the maintainer's one-time step to make the published image public. The instructions and the example environment file MUST warn that the app has no login and is reachable from the network by default, and MUST show how to restrict it to the host.

### Key Entities

- **Application image**: the deployable unit. Identified by registry name and tag; tags are a version (`1.2.0`, `1.2`, `latest`), a commit identifier, or the latest main build. Carries metadata pointing to its source commit and version.
- **Stack definition**: describes the application service, the database service, the persistent data volume, port mapping, health checks and restart behavior for a single-host deployment.
- **Environment file (`.env`)**: the operator's private settings for one deployment (database credentials, exposed port, image tag, and any app settings). Never committed.
- **Example environment file**: the committed, documented template for `.env` listing every setting, its meaning and its default or required status.
- **Build automation workflow**: the repository automation that tests, builds and (on main or release tags) publishes the image.
- **Release tag**: a `vMAJOR.MINOR.PATCH` tag on the repository that triggers publishing a versioned image.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: An operator who has never seen the project can go from an empty host (with only a container runtime) to a working Fitball instance in a browser in under 10 minutes by following the deployment instructions.
- **SC-002**: Starting the stack takes one command after `.env` is created, and the app is reachable within 2 minutes of that command on a typical small server.
- **SC-003**: 100% of saved data (players, drafts, match results) survives stopping, restarting and re-creating the stack, and upgrading to a newer image version.
- **SC-004**: Every merge to the main branch and every release tag results in a published, pullable image within 15 minutes, with no manual steps after the one-time change that makes the package public.
- **SC-005**: No pull request, failed test run or fork can publish an image (0 images published from such runs).
- **SC-006**: Every setting the app reads appears in the example environment file (0 undocumented settings).
- **SC-007**: No password or `.env` contents appear in the repository history, the published images or the build logs.
- **SC-008**: The published image is under 100 MB per platform, so pulls on a small server take well under a minute.

## Assumptions

- **Single image, single port**: the API server already serves the built web app, so one application image serving both is the target; there is no separate web server container.
- **Registry**: images are published to the GitHub Container Registry under the project's repository owner, since the code is hosted on GitHub and that registry works with the repository's built-in automation credentials. The image is public, whatever the repository's own visibility.
- **Database**: the bundled database in the stack is the same database product and major version already used in development. Operators who prefer a managed database use the external-database option.
- **Deployment target**: a single host running a container runtime with a stack/compose tool. Orchestrators (Kubernetes, Nomad, etc.), TLS termination, domain names, reverse proxies and automatic deployment to a specific server are out of scope; the app is exposed over plain HTTP on a configurable port, and operators put their own proxy in front if they need HTTPS.
- **Migrations at startup**: migrations run as part of application startup (not as a separate manual step), using the migration mechanism that already exists in the project.
- **No authentication changes**: the app has no login today and this feature does not add one; the stack is reachable from the network by default, so anyone who can reach the port can change data. Operators who need to limit access restrict the bind address or put their own access control in front.
- **Release process**: versions are created by the maintainer pushing a `vMAJOR.MINOR.PATCH` git tag; automatic version bumping and changelog generation are out of scope.
- **Platforms**: 64-bit x86 and 64-bit ARM cover typical cloud servers, home servers and single-board computers; other architectures are out of scope.
- **Existing settings**: the app currently reads the database connection, listen address and static files location from environment variables; these keep working and gain container-friendly defaults.
- **Backups**: the instructions explain where data lives and how to take a backup with standard database tools; scheduled automated backups are out of scope.
