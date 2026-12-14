---

description: "Task list for Football Draft Team Builder implementation"
---

# Tasks: Football Draft Team Builder

**Input**: Design documents from `/specs/001-football-draft-teams/`

**Prerequisites**: `plan.md`, `spec.md`, `research.md`, `data-model.md`, `contracts/api.md`, and `quickstart.md`

**Tests**: Test files in `plan.md` are planned deliverables. Focused domain, HTTP, PostgreSQL integration, API-client, component, and page tests are included alongside implementation; this is not a test-first mandate.

**Organization**: Tasks are grouped by user story in priority order so each increment can be implemented, tested, and demonstrated independently.

**Constitution**: `.specify/memory/constitution.md` is a placeholder template; no gates apply.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel with other ready tasks because files differ and prerequisites are complete.
- **[Story]**: US1–US4 labels appear only in user-story phases.
- Every task names the exact file or files it creates, modifies, or validates.

## Path Conventions

- **Backend**: `backend/cmd/`, `backend/internal/`, and `backend/migrations/`
- **Frontend**: `frontend/src/`
- **Shared tooling**: `mise.toml` and `scripts/`
- Paths below are relative to the repository root.

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Initialize the pinned toolchain, backend module, frontend scaffold, database helpers, and planned directory structure.

- [X] T001 Create `mise.toml` with Go 1.27.5, Node.js 26.15.0 LTS, compatible mise minimum version, and the `install`, `dev`, `test`, `build`, `db-setup`, `db-reset`, `migrate`, and `lint` task catalog.
- [X] T002 Initialize `backend/go.mod` for Go 1.27.5 with chi v5.5.0, pgx/v5 v5.13.0, and goose/v3 v3.30.2 using `database/sql` integration.
- [X] T003 [P] Scaffold `backend/cmd/server/main.go` with localhost-default configuration, `DATABASE_URL` loading, HTTP timeouts, and graceful shutdown lifecycle; leave store/router wiring for the foundational phase.
- [X] T004 [P] Scaffold `backend/cmd/migrate/main.go` with explicit migration-command configuration and failure exits; leave embedded goose execution for the foundational phase.
- [X] T005 [P] Scaffold the SolidJS 2.0.5/Vite 8.4.3 package in `frontend/package.json`, generate `frontend/package-lock.json`, and configure `frontend/tsconfig.json`, `frontend/index.html`, `frontend/vite.config.ts` with the `/api` localhost proxy, and `frontend/eslint.config.js` with Vitest 5.1.2 support.
- [X] T006 Create the Solid bootstrap entry point in `frontend/src/index.tsx`, mounting the application shell without accounts or login (FR-020).
- [X] T007 [P] Create the goose Up/Down skeleton in `backend/migrations/00001_initial.sql` and safe, idempotent local-only development/test database helpers in `scripts/db-setup.sh` and `scripts/db-reset.sh`, with reset refusing unrecognized or non-local targets.

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Establish the complete schema, migration runner, database connection, API transport conventions, typed client, and routed application shell.

**⚠️ CRITICAL**: No user-story implementation can begin until this phase is complete.

- [X] T008 Implement the reversible PostgreSQL schema in `backend/migrations/00001_initial.sql`: constrained `Player.id`, `Player.name`, `Player.strength`, `Player.speed`, `Player.stamina`, `Player.dribble`, `Player.shooting`, `Player.passing`, `Player.intelligence`, `Player.defence`, `Player.goalkeeper`, and generated `Player.overall`; singleton `AppSettings.id` and `AppSettings.default_team_count` initialized to 3; `DraftResult.id`, `DraftResult.created_at`, and `DraftResult.team_count`; `DraftPlayerSnapshot.id`, `DraftPlayerSnapshot.draft_result_id`, `DraftPlayerSnapshot.player_id`, `DraftPlayerSnapshot.name`, `DraftPlayerSnapshot.strength`, `DraftPlayerSnapshot.speed`, `DraftPlayerSnapshot.stamina`, `DraftPlayerSnapshot.dribble`, `DraftPlayerSnapshot.shooting`, `DraftPlayerSnapshot.passing`, `DraftPlayerSnapshot.intelligence`, `DraftPlayerSnapshot.defence`, `DraftPlayerSnapshot.goalkeeper`, and `DraftPlayerSnapshot.overall`; `Team.id`, `Team.draft_result_id`, `Team.number`, and derived `Team.total_strength`; `Team membership.draft_result_id`, `Team membership.team_id`, and `Team membership.draft_player_id`; include all checks, unique/composite foreign keys, indexes, and snapshot overall expressions from `data-model.md`.
- [X] T009 Complete `backend/cmd/migrate/main.go` with embedded `backend/migrations/00001_initial.sql`, goose up/down handling, context-aware `DATABASE_URL` connection, and explicit non-zero failures.
- [X] T010 [P] Implement `backend/internal/store/postgres.go` with pgx/stdlib `database/sql` opening, ping/close lifecycle, context-aware query helpers, and reusable transaction boundaries that always commit or roll back.
- [X] T011 [P] Implement `backend/internal/httpapi/errors.go` with the documented JSON error envelope, field errors, safe `INTERNAL_ERROR` mapping, strict single-value/unknown-field JSON decoding, and JSON response helpers.
- [X] T012 [P] Define all camelCase API contracts in `frontend/src/types.ts`, including Attributes, PlayerInput, Player, SnapshotPlayer, HistoryPlayer, Team, DraftResult, DraftHistoryEntry, settings payloads, and the error envelope.
- [X] T013 [P] Implement the typed same-origin `/api/v1` fetch base in `frontend/src/api/client.ts`, including JSON headers, response parsing, abort/context propagation where supported, and global/field error mapping without exposing internals.
- [X] T014 Add base transport and error-envelope tests in `frontend/src/api/client.test.ts` for success JSON, empty responses where applicable, field/global failures, malformed responses, and network errors.
- [X] T015 Configure `backend/internal/httpapi/router.go` with the `/api/v1` route group, chi middleware composition, shared JSON/error helpers, and route registration points for players, drafts, and settings.
- [X] T016 [P] Build the no-login application shell and navigation in `frontend/src/App.tsx` plus Players, Generate Teams, History, and Draft Result route definitions in `frontend/src/router.ts`, using placeholders until story pages land.
- [X] T017 Wire configuration, `backend/internal/store/postgres.go`, and `backend/internal/httpapi/router.go` into `backend/cmd/server/main.go`, keeping migration execution explicit and development binding local by default.

**Checkpoint**: Schema migrates cleanly, server and SPA shells start, and shared API transport is ready; story work can now begin.

---

## Phase 3: User Story 1 - Create a Rated Player (Priority: P1) 🎯 MVP

**Goal**: Manually create and persist a player with a unique UUID, non-blank name, nine validated ratings, and fixed-weight overall, then list the shared pool.

**Independent Test**: Create a player with a name and all nine valid attribute values, then reopen the player pool and verify that the player, attribute values, and weighted overall score are available without generating teams.

- [X] T018 [P] [US1] Implement player types, trimming, full-input validation, fixed weights, and scoring in `backend/internal/domain/player.go` for `Player.id`, `Player.name`, `Player.strength`, `Player.speed`, `Player.stamina`, `Player.dribble`, `Player.shooting`, `Player.passing`, `Player.intelligence`, `Player.defence`, `Player.goalkeeper`, and `Player.overall`, rejecting missing, fractional, and non-1–100 values with attribute-specific errors (FR-001–FR-006).
- [X] T019 [P] [US1] Add typed `POST /players` and `GET /players` methods to `frontend/src/api/client.ts`, submitting only PlayerInput and returning persisted UUIDs, attributes, and overall values.
- [X] T020 [US1] Implement create/list SQL in `backend/internal/store/players.go`, inserting trimmed `Player.name` and all nine attributes but never `Player.id` or generated `Player.overall`, returning inserted values, allowing duplicate names, and ordering lists by `Player.id` ascending (FR-002, FR-007).
- [X] T021 [US1] Implement `POST /players` and `GET /players` in `backend/internal/httpapi/players.go` and register them in `backend/internal/httpapi/router.go`, returning 201/200 and documented validation, malformed-JSON, and safe internal errors without writes on invalid input.
- [X] T022 [US1] Build create-mode `frontend/src/components/PlayerForm.tsx` with required `Player.name` and all nine constrained attribute inputs, integer/range hints, API field-error mapping, duplicate-name support, and no overall input.
- [X] T023 [US1] Build the persistent player pool and create flow in `frontend/src/pages/PlayersPage.tsx` and activate its route in `frontend/src/router.ts`, reloading displayed attributes and weighted overall after save and on revisit.
- [X] T024 [P] [US1] Add table-driven validation, exact-weight, overall-bound, trimming, and duplicate-name-independent identity tests in `backend/internal/domain/player_test.go`.
- [X] T025 [P] [US1] Add `POST /players` and `GET /players` contract tests in `backend/internal/httpapi/players_test.go` for success, empty lists, every invalid attribute class, blank names, malformed/unknown/multiple JSON values, and error envelopes.
- [X] T026 [P] [US1] Add PostgreSQL integration tests in `backend/internal/store/players_test.go` for round-trip persistence, exact generated `Player.overall`, UUID identity, duplicate `Player.name`, deterministic list ordering, and rejected database constraint violations.
- [X] T027 [P] [US1] Add Solid tests in `frontend/src/components/PlayerForm.test.tsx` covering all nine fields, valid creation, displayed API overall, exact field/global validation messages, and prevention of invalid submission.

**Checkpoint**: User Story 1 is fully functional and independently testable; no draft is needed to demonstrate the MVP.

---

## Phase 4: User Story 2 - Modify Player Ratings (Priority: P2)

**Goal**: Select a player by UUID and fully replace the editable name/ratings, retaining the new values and recalculated overall for later drafts without mutating history.

**Independent Test**: Create a player, change one or more saved values, and verify that the updated details and recalculated weighted overall score are retained and used during a later team generation.

- [X] T028 [US2] Implement full-replacement update SQL in `backend/internal/store/players.go`, selecting by `Player.id`, updating trimmed `Player.name` and all nine attributes in one statement, returning recalculated `Player.overall`, leaving invalid/not-found records unchanged, and never writing draft tables (FR-008, FR-009, FR-018).
- [X] T029 [P] [US2] Add the typed `PUT /players/{playerId}` method to `frontend/src/api/client.ts`, requiring complete PlayerInput and mapping invalid IDs, not-found responses, and field errors.
- [X] T030 [P] [US2] Implement `PUT /players/{playerId}` in `backend/internal/httpapi/players.go` and register it in `backend/internal/httpapi/router.go`, enforcing canonical UUIDs, full validation, 200/400/404/500 behavior, and no automatic regeneration.
- [X] T031 [US2] Extend `frontend/src/components/PlayerForm.tsx` for edit/full-replacement mode and `frontend/src/pages/PlayersPage.tsx` for UUID-based selection, ensuring duplicate names remain independent and saved values/overall refresh immediately.
- [X] T032 [P] [US2] Extend `backend/internal/httpapi/players_test.go` with `PUT /players/{playerId}` success, recalculation, malformed/fractional/missing input, invalid UUID, not-found, and unchanged-after-error contract coverage.
- [X] T033 [P] [US2] Extend `backend/internal/store/players_test.go` with full-update persistence, generated `Player.overall` recalculation, duplicate-name isolation, not-found behavior, and proof that updates do not write history rows.
- [X] T034 [P] [US2] Extend `frontend/src/components/PlayerForm.test.tsx` with edit prefill, changed name/attributes, complete submission, recalculated display, and invalid-update preservation cases.
- [X] T035 [P] [US2] Extend `frontend/src/api/client.test.ts` with update request/response, canonical ID transport, validation-field, and not-found error mapping coverage.

**Checkpoint**: User Stories 1 and 2 work together; current-player edits are durable, and generation/history immutability is verified when US3 is added.

---

## Phase 5: User Story 3 - Generate Fair Seeded Teams (Priority: P3)

**Goal**: Deterministically generate complete-seed teams from the current pool, save immutable timestamped snapshots atomically, and browse full history and saved results.

**Independent Test**: Prepare players with known weighted overall scores, generate teams using the default count of three, and verify descending-score seeding, one-player-per-seed distribution for complete seeds, balanced remainder distribution, and repeatable results.

- [X] T036 [P] [US3] Implement pure generation and draft types in `backend/internal/domain/draft.go`: validate `DraftResult.team_count`, copy and sort by overall descending then `DraftPlayerSnapshot.player_id` ascending, assign every complete seed across consecutive `Team.number` values, assign remainder players one each to teams 1..r, calculate derived `Team.total_strength`, and return ordered immutable snapshots without mutating input (FR-011–FR-017, FR-019).
- [X] T037 [P] [US3] Add typed `POST /drafts`, `GET /drafts`, and `GET /drafts/{draftId}` methods to `frontend/src/api/client.ts`, supporting an empty/default request, optional generation-only count, full snapshot detail, history entries, and dynamic validation errors.
- [X] T038 [P] [US3] Add exhaustive table-driven tests in `backend/internal/domain/draft_test.go` for descending order, canonical UUID ties, complete seeds, every remainder for representative counts, team sizes/totals, invalid/insufficient inputs, repeatability, and unchanged input slices.
- [X] T039 [P] [US3] Implement atomic generation and snapshot-only history reads in `backend/internal/store/drafts.go`: in one consistent read/write transaction persist `DraftResult.id`, `DraftResult.created_at`, and `DraftResult.team_count`; every `DraftPlayerSnapshot.id`, `DraftPlayerSnapshot.draft_result_id`, `DraftPlayerSnapshot.player_id`, `DraftPlayerSnapshot.name`, `DraftPlayerSnapshot.strength`, `DraftPlayerSnapshot.speed`, `DraftPlayerSnapshot.stamina`, `DraftPlayerSnapshot.dribble`, `DraftPlayerSnapshot.shooting`, `DraftPlayerSnapshot.passing`, `DraftPlayerSnapshot.intelligence`, `DraftPlayerSnapshot.defence`, `DraftPlayerSnapshot.goalkeeper`, and `DraftPlayerSnapshot.overall`; `Team.id`, `Team.draft_result_id`, and `Team.number`; and `Team membership.draft_result_id`, `Team membership.team_id`, and `Team membership.draft_player_id`, rolling back all writes on any failure, deriving `Team.total_strength`, reading no current-player display values, and returning newest-first history (FR-018, FR-019, FR-021–FR-023).
- [X] T040 [US3] Implement `POST /drafts`, `GET /drafts`, and `GET /drafts/{draftId}` in `backend/internal/httpapi/drafts.go` and register them in `backend/internal/httpapi/router.go`, including persisted-default fallback, 201/200 responses, canonical draft UUID handling, insufficient-player/dynamic-range errors, 404s, and no partial result on failure.
- [X] T041 [P] [US3] Build `frontend/src/components/TeamList.tsx` to render one-based team numbers, snapshot memberships, overalls, all detail attributes where supplied, and totals summed from snapshot overalls rather than current players.
- [X] T042 [US3] Build `frontend/src/pages/GeneratePage.tsx` and activate its route in `frontend/src/router.ts`, showing the initial default of 3, submitting an empty `POST /drafts` body so persisted `AppSettings.default_team_count` applies, rendering the saved result with TeamList, and surfacing invalid-count/insufficient-player messages.
- [X] T043 [US3] Build `frontend/src/pages/HistoryPage.tsx` and `frontend/src/pages/DraftResultPage.tsx` and activate both routes in `frontend/src/router.ts`, listing every timestamped result newest first with memberships/totals and opening immutable full nine-attribute snapshots.
- [X] T044 [P] [US3] Add `POST /drafts`, `GET /drafts`, and `GET /drafts/{draftId}` contract tests in `backend/internal/httpapi/drafts_test.go` for default/override behavior, ties, remainders, totals, history ordering, invalid JSON/counts, insufficient players, invalid/missing UUIDs, and atomic failure envelopes.
- [X] T045 [P] [US3] Add PostgreSQL integration tests in `backend/internal/store/drafts_test.go` for complete transaction persistence, rollback after forced membership failure, consistent concurrent reads, newest-first history, exact membership coverage, snapshot isolation after player edits, and repeat generations creating independent `DraftResult.created_at`/`DraftResult.id` values.
- [X] T046 [P] [US3] Extend `frontend/src/api/client.test.ts` with draft default/override requests, history/detail decoding, dynamic team-count and insufficient-player errors, and snapshot-only response handling.
- [X] T047 [P] [US3] Add Solid page tests in `frontend/src/pages/GeneratePage.test.tsx`, `frontend/src/pages/HistoryPage.test.tsx`, and `frontend/src/pages/DraftResultPage.test.tsx` for default-three generation, team memberships/totals, timestamped newest-first history, and historical attributes remaining unchanged when current API player data differs.

**Checkpoint**: Generation, immutable persistence, and history are independently demonstrable; US2 edit-versus-history acceptance can now be verified end to end.

---

## Phase 6: User Story 4 - Configure the Team Count (Priority: P4)

**Goal**: Persist a validated default team count and allow a generation-specific override, while retaining three as the migration-provided initial default.

**Independent Test**: Change the team count to a valid value other than three, generate teams, and verify that the requested number of teams is produced and that invalid counts are rejected without changing the existing player pool.

- [X] T048 [US4] Implement singleton settings reads/updates in `backend/internal/store/settings.go`, reading `AppSettings.id` and `AppSettings.default_team_count`, validating updates against the current player count in one transaction, preserving the previous default on errors, and retaining initial value 3 even for a smaller pool (FR-010, FR-011).
- [X] T049 [P] [US4] Add typed `GET /settings/team-count` and `PUT /settings/team-count` methods to `frontend/src/api/client.ts`, distinguishing malformed JSON from integer/range errors and mapping the dynamic valid range.
- [X] T050 [P] [US4] Implement `GET /settings/team-count` and `PUT /settings/team-count` in `backend/internal/httpapi/settings.go` and register them in `backend/internal/httpapi/router.go`, returning 200 and documented `INVALID_TEAM_COUNT`, `INSUFFICIENT_PLAYERS`, `INVALID_JSON`, and safe internal errors without generating drafts.
- [X] T051 [US4] Integrate settings into `frontend/src/pages/GeneratePage.tsx`: load/save `AppSettings.default_team_count`, retain it across reloads, support a valid one-off `POST /drafts` override without rewriting the default, reject 0/1/negative/fractional/count-above-pool values, and keep the player pool unchanged on rejection.
- [X] T052 [P] [US4] Add `GET /settings/team-count` and `PUT /settings/team-count` contract tests in `backend/internal/httpapi/settings_test.go` for initial 3, valid persistence, every invalid count class, dynamic messages, insufficient players, and unchanged settings/pool after rejection.
- [X] T053 [P] [US4] Add PostgreSQL integration tests in `backend/internal/store/settings_test.go` for singleton reads, persisted updates, concurrent player-count validation, rollback/unchanged defaults on invalid writes, and the non-retroactive initial default.
- [X] T054 [P] [US4] Extend `frontend/src/pages/GeneratePage.test.tsx` for loading/saving a non-three default, reload persistence, exact configured team totals, generation-only overrides, invalid-count feedback, and no generation request after client-rejected input.
- [X] T055 [P] [US4] Extend `frontend/src/api/client.test.ts` with settings get/put payloads, dynamic-range and insufficient-player envelopes, and separation of settings updates from draft overrides.

**Checkpoint**: All four user stories work; two through player-count teams are configurable, and invalid configurations create no drafts or player changes.

---

## Phase 7: Polish & Cross-Cutting Concerns

**Purpose**: Complete production serving, HTTP hardening, whole-project checks, and manual acceptance.

- [X] T056 [P] Add production SPA asset serving and client-route fallback to `backend/cmd/server/main.go`, keeping `/api/v1` responses authoritative, avoiding API-to-HTML fallback, and preserving localhost-default/no-CORS same-origin behavior.
- [X] T057 [P] Harden `backend/internal/httpapi/router.go` and `backend/internal/httpapi/errors.go` with bounded JSON bodies, `application/json` enforcement for body routes, strict unknown/multiple-value rejection, and stable 405/413/415 envelopes without SQL or stack disclosure.
- [X] T058 Add cross-cutting contract tests in `backend/internal/httpapi/router_test.go` for 405, 413, 415, malformed/unknown/multiple JSON values, non-API SPA fallback exclusion, and generic internal-error envelopes across representative routes.
- [X] T059 Using the task definitions in `mise.toml`, run `mise run lint`, `mise run test`, and `mise run build`; resolve failures so Go formatting/vet, domain/HTTP/PostgreSQL tests, Solid/Vitest tests, frontend production assets, and the Go server binary all pass against the dedicated test database.
- [X] T060 Execute every scenario and timing check in `specs/001-football-draft-teams/quickstart.md`, including setup/reset safety, create validation, nine/ten/twelve-player drafts, ties, invalid-count atomicity, edit/history isolation, history browsing, 50-player sub-five-second smoke, and record any separate representative usability check needed for SC-005.

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies; establishes all project paths and pinned tools.
- **Foundational (Phase 2)**: Depends on Setup and **BLOCKS** every user story.
- **US1 (Phase 3)**: Depends on Foundational only; establishes current-player behavior.
- **US2 (Phase 4)**: Depends on US1 create/list/store/form behavior; its generation-related acceptance is rechecked after US3.
- **US3 (Phase 5)**: Depends on US1 player data and uses US2 updates to prove current-versus-snapshot behavior.
- **US4 (Phase 6)**: Depends on US3 generation and adds persisted settings plus overrides.
- **Polish (Phase 7)**: Depends on all desired story increments; full delivery expects US1–US4.

### Story Completion Graph

```text
Phase 1 Setup
    ↓
Phase 2 Foundational
    ↓
Phase 3 US1 Create a Rated Player (MVP)
    ↓
Phase 4 US2 Modify Player Ratings
    ↓
Phase 5 US3 Generate Fair Seeded Teams
    ↓
Phase 6 US4 Configure the Team Count
    ↓
Phase 7 Polish & Cross-Cutting Concerns
```

Complete stories in priority order for the safest path because they share player, client, router, and page files. Backend and frontend tasks inside a ready story can still run in parallel as marked.

### Within Each User Story

1. Domain/store or client foundations precede dependent handlers and pages.
2. Route handlers precede end-to-end page integration.
3. Focused tests run against completed units and can execute in parallel once their subjects exist.
4. Run the story's Independent Test at its checkpoint before advancing.
5. Do not add deletion, bulk import, authentication, draft mutation, random/snake assignment, or other out-of-scope behavior.

### Parallel Opportunities

- Setup tasks T003, T004, T005, and T007 touch independent files after their toolchain prerequisites.
- Foundational tasks T010–T013 and T016 can progress independently before final server wiring.
- Each story's marked client/domain work and marked test files can run in parallel at the stages shown below.
- Phase 7 SPA serving and HTTP hardening can run in parallel; full validation waits for both.

---

## Parallel Example: User Story 1

```text
Start together after Foundational:
- T018: domain player model in backend/internal/domain/player.go
- T019: player client methods in frontend/src/api/client.ts

Run together after their subjects are implemented:
- T024: backend/internal/domain/player_test.go
- T025: backend/internal/httpapi/players_test.go
- T026: backend/internal/store/players_test.go
- T027: frontend/src/components/PlayerForm.test.tsx
```

## Parallel Example: User Story 2

```text
Start together after T028:
- T029: update client method in frontend/src/api/client.ts
- T030: update handler in backend/internal/httpapi/players.go

Run together after update implementation:
- T032: backend/internal/httpapi/players_test.go
- T033: backend/internal/store/players_test.go
- T034: frontend/src/components/PlayerForm.test.tsx
- T035: frontend/src/api/client.test.ts
```

## Parallel Example: User Story 3

```text
Start together after US2:
- T036: pure generator in backend/internal/domain/draft.go
- T037: draft client methods in frontend/src/api/client.ts

Start together after T036:
- T038: backend/internal/domain/draft_test.go
- T039: backend/internal/store/drafts.go

Run together after draft endpoints/pages:
- T044: backend/internal/httpapi/drafts_test.go
- T045: backend/internal/store/drafts_test.go
- T046: frontend/src/api/client.test.ts
- T047: frontend/src/pages/GeneratePage.test.tsx, HistoryPage.test.tsx, DraftResultPage.test.tsx
```

## Parallel Example: User Story 4

```text
Start together after T048:
- T049: settings client methods in frontend/src/api/client.ts
- T050: settings handlers in backend/internal/httpapi/settings.go

Run together after settings implementation:
- T052: backend/internal/httpapi/settings_test.go
- T053: backend/internal/store/settings_test.go
- T054: frontend/src/pages/GeneratePage.test.tsx
- T055: frontend/src/api/client.test.ts
```

---

## MVP Scope

The MVP is **Phase 1 Setup + Phase 2 Foundational + Phase 3 US1 only**. It delivers manual creation, validation, persistence, weighted overall calculation, and reloadable player listing through `POST /players` and `GET /players`, plus the Players UI. Editing, generation, history, and configurable team counts are explicitly outside the MVP checkpoint.

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Setup and verify pinned tools install.
2. complete Foundational and verify migration/server/client shells.
3. Complete US1 and its focused tests.
4. **STOP and VALIDATE** using the US1 Independent Test.
5. Demonstrate or deploy the player-pool MVP before adding later stories.

### Incremental Delivery

1. **US1**: Persist rated players → independently test → MVP demo.
2. **US2**: Edit current ratings → independently test persistence/recalculation → demo.
3. **US3**: Generate and save deterministic teams → test seeding, atomicity, snapshots, and history → demo; recheck US2 historical acceptance.
4. **US4**: Configure defaults and overrides → test valid/invalid counts and unchanged pools → demo.
5. **Polish**: Harden HTTP/production serving, run all mise checks, and complete quickstart acceptance.

Each increment preserves prior behavior and adds value without in-place mutation of saved drafts.

---

## Notes

- [P] tasks require different files and completed prerequisites; shared files such as `client.ts`, `router.go`, and page tests are deliberately ordered across stories.
- `Team membership.*` citations refer to the exact `Team membership` entity (`team_players`) in `data-model.md`.
- Every successful generation creates a new immutable draft UUID/timestamp; determinism applies to team numbers, memberships, sizes, and totals, not those new identity/timestamp values.
- Integration tests must use the dedicated local test database, never development or production data.
- Stop at any story checkpoint to validate that story independently before continuing.
