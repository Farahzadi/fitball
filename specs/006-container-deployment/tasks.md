---

description: "Task list for Container Deployment, Automated Image Builds and Environment File"
---

# Tasks: Container Deployment, Automated Image Builds and Environment File

**Input**: Design documents from `/specs/006-container-deployment/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/ (configuration.md, runtime.md, ci.md), quickstart.md

**Tests**: Included. plan.md (Technical Context → Testing) and quickstart.md (Automated checks) ask for Go unit and integration tests. The container and CI behavior is validated by the quickstart scenarios.

**Organization**: Tasks are grouped by user story, so each story can be built and tested on its own.

**Status (2026-12-22)**: This list was written after most of the feature was implemented. `[X]` means the work is in the working tree and was checked. `[ ]` means it still has to be done; nearly all of these are checks that need GitHub, Docker or another machine. Nothing is committed yet.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies on incomplete tasks)
- **[Story]**: The user story the task belongs to (US1, US2, US3)
- Paths are relative to the repository root

## Conventions used below

- Field constraints come from `data-model.md`. Tasks cite them as `data-model.md` *Entity.field* and do not repeat them. `Config` is the "Configuration" section and `Result` is the "Schema version check" section.
- Commands say `docker compose`. `podman compose` accepts the same ones (research.md R10).
- Validate the stack with a separate project name, a spare port and a temporary env file, so that it cannot touch a real deployment's volume.

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Keep secrets out of builds, and define the settings everything else reads.

- [X] T001 [P] Create `.dockerignore` with the exclusions in contracts/runtime.md → "Build context", including `.env` and `.env.*`.
- [X] T002 [P] Create `.env.example` listing every setting in contracts/configuration.md with a one-line comment, the `REQUIRED` marker on `POSTGRES_PASSWORD`, and the no-login warning on `FITBALL_BIND_ADDRESS`. Comment out the optional and local-development settings (research.md R5). `.gitignore` already ignores `.env` and keeps `.env.example`.

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: The settings loader that the server, the migrate command and the health check all use.

- [X] T003 Write `backend/internal/config/config_test.go`: defaults, `DATABASE_URL` precedence, credential escaping, one case per error message in contracts/configuration.md with proof that the value is never echoed, and coverage of `config.Keys` by `.env.example` (depends on T002).
- [X] T004 Implement `backend/internal/config/config.go` with `Load(getenv)`, `LoadHTTPAddress(getenv)`, `Keys` and `Config.DatabaseTarget()`. Validate `data-model.md` Config.DatabaseURL and its `POSTGRES_*` parts, `data-model.md` Config.HTTPAddress, `data-model.md` Config.StaticDir, `data-model.md` Config.MigrateOnStart and `data-model.md` Config.DBConnectTimeout.

**Checkpoint**: Settings load and fail clearly. User story work can begin.

---

## Phase 3: User Story 1 - Run the Whole App on a Fresh Host from a Container Stack (Priority: P1) 🎯 MVP

**Goal**: One command starts the app and its database, applies migrations, and keeps data across restarts.

**Independent Test**: On a host with only a container runtime, copy `.env.example` to `.env`, set a password, start the stack, add a player and save a draft, restart the stack, and confirm both are still there.

### Tests for User Story 1

- [X] T005 [P] [US1] Write `backend/internal/store/postgres_test.go` for the bounded database wait: recovers, gives up at the timeout, bounds a hanging attempt, and stops when cancelled. Use `testing/synctest` instead of real sleeps.
- [X] T006 [P] [US1] Write `backend/internal/migrate/migrate_test.go`: idempotent, concurrent, a failing migration named by file, a newer database refused, and `Check` applying nothing. Each test uses its own schema in `fitball_test` (research.md R3).
- [X] T007 [P] [US1] Extend `backend/cmd/server/main_test.go` with `/healthz` cases (200, 503, 405, never the SPA page, no error details), health check address derivation, and unknown subcommands.

### Implementation for User Story 1

- [X] T008 [P] [US1] Add `OpenWithRetry` to `backend/internal/store/postgres.go` with the backoff in research.md R4. Log the target only, never the URL.
- [X] T009 [P] [US1] Implement `Up` and `Check` in `backend/internal/migrate/migrate.go` with goose's `Provider` and the Postgres session lock. Return `data-model.md` Result.Applied, `data-model.md` Result.DBVersion and `data-model.md` Result.ImageVersion, and return an error in the "Ahead" state (FR-028, research.md R11).
- [X] T010 [US1] Rework `backend/cmd/server/main.go`: the `serve`, `migrate`, `healthcheck` and `version` subcommands, the startup order in data-model.md → "App process lifecycle", `/healthz`, and build-time version values (depends on T004, T008, T009).
- [X] T011 [P] [US1] Switch `backend/cmd/migrate/main.go` to the shared config, wait and `migrate.Up`. Keep `down` on goose's existing call (depends on T004, T008, T009).
- [X] T012 [P] [US1] Create `Dockerfile` with the three stages in research.md R1 and the image properties in contracts/runtime.md → "Image".
- [X] T013 [US1] Create `compose.yaml` with the `db` and `app` services, `fitball-db` volume, health checks, start order, restart policy and stop grace period in contracts/runtime.md → "Stack" (depends on T010, T012).
- [X] T014 [P] [US1] Write the operator sections of `docs/deployment.md`: prerequisites, start and stop, reboot, backup and restore, upgrade, roll back, troubleshooting (FR-026).

### Validation for User Story 1

- [X] T015 [US1] Run these `specs/006-container-deployment/quickstart.md` US1 scenarios with `podman-compose`: start, a player surviving `down` and `up`, database outage, concurrent migrations, newer database refused, backup and restore, and image size, user and missing shell.
- [X] T016 [US1] In a browser on a running stack, load the home page, add a player, save a draft and open the draft's URL in a new tab. Then run `docker compose up -d --force-recreate` for the whole stack and confirm both are still there (`specs/006-container-deployment/quickstart.md` US1). Checked in Chrome with `podman-compose`.
- [X] T017 [US1] Validate an upgrade that adds a migration (US1-AS6): save data with the current image, then build a second image from a temporary copy of the repo with an extra `backend/migrations/00005_*.sql`, start it on the same volume, and confirm the migration applies and the data remains. Then start the first image and confirm it refuses. Do not commit the extra migration.
- [ ] T018 [US1] Repeat T015 with Docker Engine and `docker compose` on `compose.yaml`. Also confirm that `docker inspect` shows the health check from `Dockerfile`, which Podman builds drop. Partly done: the official `docker compose` v5.8.1 passes the start, persistence, outage, backup, newer-database and missing-password scenarios against Podman's API. Docker Engine itself is still untested.
- [ ] T019 [US1] Reboot a host running the stack and confirm that it comes back with its data, following "Starting after a reboot" in `docs/deployment.md`. Correct the guide if the Podman steps are not enough.

**Checkpoint**: User Story 1 works on its own from a locally built image.

---

## Phase 4: User Story 2 - Build and Publish the Image Automatically from GitHub (Priority: P2)

**Goal**: Pull requests are tested and built. Merges and release tags publish a public, versioned image.

**Independent Test**: A pull request passes without publishing. Merging it publishes `main` and `sha-<7>`. A version tag publishes that version, which another machine can pull and start.

### Implementation for User Story 2

- [X] T020 [P] [US2] Create `scripts/check-config.sh` and the `check-config` task in `mise.toml`: `Dockerfile` toolchain versions match `mise.toml`, and every variable in `compose.yaml` is in `.env.example` (research.md R9).
- [X] T021 [US2] Create `.github/workflows/ci.yml` with the triggers, read-only default permissions, and the `backend`, `frontend` and `checks` jobs in contracts/ci.md. `backend` fails if any test is skipped (depends on T020).
- [X] T022 [US2] Add the `image` job to `.github/workflows/ci.yml`: the tags, labels, platforms, cache, and publish rules in contracts/ci.md → "Publish rules". It needs the three other jobs and never logs in or pushes on pull requests.
- [X] T023 [P] [US2] Write "For the maintainer" in `docs/deployment.md`: publishing a release, and the one-time, irreversible step that makes the package public (research.md R13).

### Validation for User Story 2

- [X] T024 [US2] Run `actionlint` on `.github/workflows/ci.yml`, and build `Dockerfile` locally for `linux/amd64` and `linux/arm64`.
- [ ] T025 [US2] Commit the feature, push `main` (it is not on GitHub yet; the default branch there is `003-randomized-pool-draft`), push `006-container-deployment` and open a pull request to `main`. Make `main` the default branch on GitHub. Confirm that all four jobs in `.github/workflows/ci.yml` pass, the login step is skipped and no package is published. Ask the maintainer before pushing.
- [ ] T026 [US2] On that pull request, push a commit that breaks one test in `backend/internal/config/config_test.go`. Confirm that `backend` fails and `image` is skipped, then revert the commit (depends on T025).
- [ ] T027 [US2] Merge the pull request and confirm that `.github/workflows/ci.yml` publishes `main` and `sha-<7>` within 15 minutes (SC-004; depends on T016, T017, T026).
- [ ] T028 [US2] **Maintainer only, cannot be undone**: make the GHCR package public with the steps in `docs/deployment.md`, then confirm a pull works after `docker logout ghcr.io` (FR-027; depends on T027, T039).
- [ ] T029 [US2] Push the tag `v0.1.0` and confirm that `.github/workflows/ci.yml` publishes `0.1.0`, `0.1`, `latest` and `sha-<7>` (depends on T028).
- [ ] T030 [US2] Check the published `0.1.0` image against contracts/runtime.md → "Image": both platforms are present, the labels name the source, commit and version, and `version` runs on an ARM host or under emulation. The ARM image has only been built so far, never run (FR-017, FR-018; depends on T029).
- [ ] T031 [P] [US2] Compare the `image` job's time in `.github/workflows/ci.yml` between the first run and a later run that changes only Go code, and confirm that the cache makes it noticeably faster (FR-020; depends on T027).

**Checkpoint**: Operators can pull a versioned image without building anything.

---

## Phase 5: User Story 3 - Configure Everything from One Environment File (Priority: P3)

**Goal**: One documented `.env` configures the stack, network access, an external database and local development.

**Independent Test**: Change the port and password in `.env` and confirm that the stack uses them. Then empty the password and confirm that startup stops with a message naming it.

### Implementation for User Story 3

- [X] T032 [US3] Add to `compose.yaml` the `FITBALL_BIND_ADDRESS` and `FITBALL_PORT` mapping (research.md R12), the check that stops startup without a password (research.md R6), `DATABASE_URL`, and the fixed `POSTGRES_HOST`, `POSTGRES_PORT` and `POSTGRES_SSLMODE` (depends on T013).
- [X] T033 [P] [US3] Load `.env` in `mise.toml` with `_.file`, without `redact` (research.md R5).
- [X] T034 [P] [US3] Build the default URLs in `scripts/db-setup.sh` and `scripts/db-reset.sh` from the `POSTGRES_*` settings, keeping today's defaults.
- [X] T035 [P] [US3] Write "Network access" and "Use an external database" in `docs/deployment.md`, including the no-login warning and how to restrict the app to the host.
- [X] T036 [P] [US3] Create `README.md` with short run and development instructions that link to `docs/deployment.md`.

### Validation for User Story 3

- [X] T037 [US3] Run these `specs/006-container-deployment/quickstart.md` US3 scenarios with `podman-compose`: missing password, changed port, loopback-only binding, external database with `--no-deps`, `MIGRATE_ON_START=false` on an older schema, and `db-setup` and `migrate` using `.env`.
- [ ] T038 [US3] With the stack on default settings, open the app from a second machine, then set `FITBALL_BIND_ADDRESS=127.0.0.1` and confirm that machine is refused (US3-AS6, `specs/006-container-deployment/quickstart.md` US3 step 6). So far this was tested only from the host through its own network address.

**Checkpoint**: All three stories work.

---

## Phase 6: Polish & Cross-Cutting Concerns

- [ ] T039 [P] Check for secrets (SC-007): the image history and files built from `Dockerfile` contain no password or `.env`, `git log --all -- .env` is empty, and the pull request's workflow logs show no secret values (depends on T025). The image and git checks pass locally; the workflow logs remain.
- [X] T040 Run `mise run test`, `mise run lint` and `mise run check-config` (`mise.toml`), with no skipped Go tests.
- [ ] T041 Follow `docs/deployment.md` from start to finish on a clean host with only a container runtime, using the published image. Confirm a working app in under 10 minutes, and fix anything unclear (SC-001, SC-002; depends on T029).

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies.
- **Foundational (Phase 2)**: Needs T002. Blocks US1 and US3.
- **US1 (Phase 3)**: Needs Phase 2.
- **US2 (Phase 4)**: Needs the `Dockerfile` and `compose.yaml` from US1.
- **US3 (Phase 5)**: Needs `compose.yaml` from US1. Independent of US2.
- **Polish (Phase 6)**: T039 needs the pull request, and must finish before the package becomes public (T028). T041 needs the first release.

### Remaining work, in order

```text
T025 (pull request) ─► T026 ──────► T027 (merge) ─► T028 (public) ─► T029 (release) ─► T030, T041
        └─► T039 (secrets) ─────────────────────────►┘        T027 ─► T031
T018, T019, T038: any time, on suitable machines
```

### Parallel Opportunities

- **Phase 1**: T001 and T002.
- **US1**: T005, T006 and T007 together; then T008, T009, T012 and T014; then T010 and T011.
- **US2**: T020 and T023 together.
- **US3**: T033, T034, T035 and T036 together.
- **Remaining**: T018, T019 and T038 need other machines or a reboot, and can run alongside the GitHub tasks.

## Parallel Example: User Story 1

```bash
# Tests, in different files:
Task: "Database wait tests in backend/internal/store/postgres_test.go"
Task: "Migration tests in backend/internal/migrate/migrate_test.go"
Task: "Health check tests in backend/cmd/server/main_test.go"

# Then the independent parts:
Task: "OpenWithRetry in backend/internal/store/postgres.go"
Task: "Up and Check in backend/internal/migrate/migrate.go"
Task: "Dockerfile"
```

---

## Implementation Strategy

### MVP First (User Story 1)

Phases 1–3 give an operator a working deployment from a local build. The code is done and validated on this machine with Podman.

### Incremental Delivery

1. Open the pull request (T025). It carries all three stories.
2. Check the failure path and secrets (T026, T039), then merge (T027).
3. Make the package public (T028) and publish `v0.1.0` (T029).
4. Finish the checks that need the published image or other machines (T018, T019, T030, T031, T038, T041).

## Notes

- T025–T029 change things outside this machine. Get the maintainer's approval for each one.
- If a validation task finds a fault, fix it and add a test where one is practical before ticking the task.

## Phase 7: Convergence

- [X] T042 Change `concurrency` in `.github/workflows/ci.yml` so that a waiting `main` run is never cancelled by a newer push. Today all `main` pushes share one group, and GitHub keeps only one waiting run per group, so a merge can end without a published image. Keep cancelling superseded pull request runs, and do not let an older build overwrite a newer `main` tag. GitHub's `queue: max` keeps waiting runs, but it cannot be combined with `cancel-in-progress: true`. Run `actionlint`, update the same block in `specs/006-container-deployment/contracts/ci.md`, and finish before T027, per FR-015 and SC-004 (partial). Checked with GitHub's own workflow parser. `actionlint` 1.7.12 does not know `queue` yet and reports only that key; the first pull request (T025) and merge (T027) confirm it on GitHub.
