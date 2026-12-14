# Phase 0 Research: Football Draft Team Builder

**Date**: 2026-12-14  
**Feature**: `001-football-draft-teams`

All technical-context questions are resolved below. Versions are current stable releases at planning time; implementation must pin them in `mise.toml`, `go.mod`, and the frontend lockfile rather than tracking unversioned latest releases.

## 1. Go HTTP framework/router

**Decision**: Use Go 1.27.5 with `github.com/go-chi/chi/v5` v5.5.0 and the standard `net/http` server and handler interfaces. Keep JSON encoding, request-size limits, timeouts, and shutdown handling in small application-owned helpers.

**Rationale**: The API is a compact set of player, settings, and draft endpoints. Chi adds path parameters, route groups, and composable middleware without introducing a framework-specific handler or lifecycle model. Handlers remain ordinary `net/http` handlers, which keeps `httptest` contract tests simple and avoids the broader dependency and abstraction surface of Echo.

**Alternatives considered**:
- **Standard library `net/http` alone**: Viable because modern ServeMux supports methods and path variables, and would minimize dependencies. Chi is preferred for clearer nested `/api/v1` routes and middleware composition while retaining standard handlers.
- **Echo**: Includes binding, validation, rendering, and many middleware features this small application does not need. Its framework-specific context and larger API surface add little value here.

## 2. PostgreSQL access layer

**Decision**: Use `database/sql` with `github.com/jackc/pgx/v5` v5.13.0 through `pgx/stdlib`. Put SQL in a small Postgres store package, pass contexts to every query, and use explicit `sql.Tx` boundaries for player writes and draft generation. Pin pgx v5.13.0 or a later stable security patch, not an older v5 release.

**Rationale**: The schema and queries are small and fixed. Handwritten SQL makes snapshot insertion, team membership, ordering, and transaction behavior explicit. `database/sql` is sufficient for this workload and shares its `*sql.DB` directly with goose. Pgx supplies a maintained PostgreSQL driver and correct UUID, timestamp, and integer handling without requiring an ORM or generation step.

**Alternatives considered**:
- **sqlc**: Strong typed-query generation and schema checking are attractive, but a generator, configuration, generated models, and regeneration task are disproportionate for this small set of fixed queries. Reconsider if query volume grows substantially.
- **GORM**: Convenient for CRUD, but model hooks, associations, reflection, and implicit query behavior obscure the generation transaction and immutable snapshot semantics. Explicit SQL is easier to review and test for this feature.
- **Native `pgxpool` rather than `database/sql`**: Useful for advanced PostgreSQL features, but unnecessary here; the standard interface is enough and aligns directly with goose.

## 3. Schema migrations

**Decision**: Use `pressly/goose/v3` v3.30.2 with numbered SQL migrations under `backend/migrations`. Each file has explicit `-- +goose Up` and `-- +goose Down` sections. Invoke migration through a small `backend/cmd/migrate` entry point using goose's embedded-filesystem support; `mise run migrate` runs that command against `DATABASE_URL`.

**Rationale**: Goose provides version tracking, transactional PostgreSQL migrations by default, reversible SQL, and an embeddable Go library. Migrations remain reviewable plain SQL, while the Go entry point avoids requiring a separately installed CLI. Migration execution remains an explicit task rather than an unexpected side effect of starting the web server.

**Alternatives considered**:
- **golang-migrate**: Mature and capable, but paired up/down files and its dirty-version recovery model offer no advantage for this application.
- **Raw SQL files executed manually**: Simple initially, but no reliable applied-version tracking, ordering, rollback convention, or repeatable environment setup.
- **ORM auto-migration**: Rejected with GORM; generated schema changes would be less explicit and would not replace reviewed migrations.

## 4. SolidJS application and API communication

**Decision**: Build a client-only TypeScript SolidJS SPA using Solid 2.0.5, Vite 8.4.3, `@solidjs/vite-plugin` 3.0.1, and `@solidjs/router` 2.0.1, running on Node.js 26.15.0 LTS. Use routes for Players, Generate Teams, History, and Draft Result. A typed `src/api/client.ts` wrapper uses browser `fetch` for `/api/v1` calls and converts the common error envelope into displayable field/global errors.

During development, Vite proxies `/api` to the Go server on localhost. In production, the Go server serves the built `frontend/dist` assets and API under one origin, with SPA fallback for client routes. No CORS policy is needed for the supported same-origin flow.

**Rationale**: Vite is the maintained Solid build path, Solid Router provides typed page navigation, and a single API wrapper prevents components from duplicating response and error handling. Same-origin production serving avoids extra deployment and CORS configuration for a single-organizer application.

**Alternatives considered**:
- **SolidStart/server rendering**: Unnecessary for a private, data-entry SPA with no SEO requirement; it adds server/runtime decisions without user value.
- **Separate frontend deployment with CORS**: More operational complexity and another origin to secure, with no benefit for v1.
- **Direct `fetch` in every component**: Rejected because validation handling, JSON checks, and endpoint types would be inconsistent.

## 5. mise task runner

**Decision**: Declare Go 1.27.5 and Node.js 26.15.0 in root `mise.toml`, with `min_version` set to a compatible mise release (planned and researched against mise 2026.12.8). Declare short tasks as `[tasks.<name>]` tables using `run`, `dir`, `env`, and `depends`; use ordered run steps where backend/frontend order matters and parallel task steps where it does not. Move multi-line database setup/reset logic into file tasks or scripts referenced by mise.

Required project tasks:

| Task | Purpose |
|---|---|
| `mise run install` | Download Go modules and install locked frontend dependencies. |
| `mise run dev` | Run Go API and Vite development server together; Vite proxies `/api`. |
| `mise run test` | Run Go unit/integration tests and frontend Vitest tests. |
| `mise run build` | Build frontend production assets and the Go server binary. |
| `mise run db-setup` | Idempotently create local development/test databases and required role grants; requires PostgreSQL to be running. |
| `mise run migrate` | Apply all pending goose migrations to `DATABASE_URL`. |
| `mise run lint` | Check Go formatting, run `go vet`, and run frontend TypeScript/ESLint checks. |
| `mise run db-reset` | Recreate only explicitly named local development/test databases for clean manual and integration runs; never target an arbitrary production URL. |

**Rationale**: A root task catalog gives every contributor the same setup, validation, and development commands. `depends` captures prerequisites, while ordered run arrays handle commands that must execute sequentially. Keeping long shell logic out of inline TOML makes it reviewable and lintable.

**Alternatives considered**:
- **npm scripts plus ad hoc Go commands**: Splits the workflow and leaves database setup undocumented.
- **Make**: Workable, but mise is the authoritative requested task runner and also pins tool versions.
- **Server auto-migration on every startup**: Rejected in favor of the explicit `migrate` task and clearer failure ownership.

## 6. Deterministic seed/team algorithm

**Decision**: Implement generation as a pure Go domain function taking an immutable player slice and integer team count `k`, wrapped by a transactional store/service operation.

1. Validate that `k` is an integer and `2 <= k <= len(players)`. If fewer than two players exist, return a validation error before creating any draft rows.
2. Calculate or read each player's weighted overall using the fixed weights: strength 1, speed 3, stamina 2, dribble 3, shooting 3, passing 3, intelligence 3, defence 4, goalkeeper 2.
3. Sort a copy of the player slice by overall descending, then canonical UUID ascending. Never use map iteration order or player names for ordering.
4. Let `q = n / k` and `r = n % k`. A complete seed contains `k` players, one for each team. For each complete seed `s` in `[0,q)`, take sorted positions `[s*k, (s+1)*k)`. Assign the player at offset `j` in that seed to team `j+1`. Thus every team gets exactly one player from every complete seed. This complete-seed/remainder interpretation is the operative reading of FR-014/FR-015; it guarantees every player is assigned once and team sizes differ by at most one for every `n` and `k`.
5. Assign the final `r` sorted players one each to teams `1..r`. These players form a partial final seed and are not duplicated. Final sizes are `q+1` for the first `r` teams and `q` for all others, so sizes differ by at most one.
6. Calculate each team total as the sum of its players' overall scores. Return ordered teams and ordered member snapshots; do not use randomness, current time, or names in assignment.
7. In one database transaction, read a consistent player pool, validate and generate, then insert the draft, all player snapshots, teams, and memberships. Any validation or insertion error rolls back the entire draft.

Example with 10 players and 3 teams: sorted positions 1–3 form seed 1, 4–6 seed 2, 7–9 seed 3; each goes across teams 1–3. Position 10 goes to team 1, producing sizes 4, 3, 3.

**Rationale**: This directly implements FR-011 through FR-017 and gives repeatable, easily table-tested behavior. The pure function covers tie and remainder cases without a database; the transaction separately proves atomic persistence and snapshot consistency.

**Alternatives considered**:
- **Random assignment within seeds**: Can vary balance but violates repeatable results.
- **Snake/serpentine assignment or post-generation team-total optimization**: Not specified by the accepted algorithm and would change expected deterministic memberships. The required fairness rule is one player per complete seed per team, not global score optimization.
- **SQL-only procedural generation**: Harder to unit-test and reason about than a pure Go function; SQL remains responsible for consistent storage, not domain assignment.

## 7. Immutable draft history snapshots

**Decision**: Persist a `draft_results` row, a `draft_players` snapshot row for every participating player, numbered `teams` rows, and `team_players` membership rows in one transaction. A snapshot copies the original player UUID, name, all nine values, and overall at generation time. Do not make snapshot rows foreign-key dependent on the current `players` row; retain the UUID as a logical identifier only. Derive team totals from snapshot overall values when reading history.

Expose no update or delete operation for drafts, snapshots, teams, or memberships. Player edits update only `players`; subsequent generation creates a new draft with new snapshots. All history reads resolve names, values, memberships, and totals exclusively from snapshot tables.

**Rationale**: Copying all display and scoring values is the direct way to satisfy FR-021 through FR-023 and SC-006. A current-player foreign key or join would either leak later edits into history or make future player deletion impossible without damaging history. Transactional insertion prevents partially saved drafts.

**Alternatives considered**:
- **Join history to current players**: Violates snapshot semantics after edits.
- **Store only player IDs and overalls**: Preserves scores but loses historical names and attribute values required by FR-022/FR-023.
- **JSON snapshot blob**: Valid for immutability, but relational snapshot and membership rows provide constraints, indexing, straightforward totals, and typed API queries with little added complexity.
- **Temporal/player-version tables**: More general than required; a draft-owned snapshot is simpler and records exactly what participated even if player versioning is added later.

## 8. Default team-count persistence

**Decision**: Store the default in a singleton `app_settings` row, initialized to 3. Generation accepts an optional `teamCount` override; when absent it reads the persisted default. A separate settings endpoint changes the default and validates it against the current pool. An override used for one generation does not silently rewrite the default.

**Rationale**: The frontend needs a stable default across reloads, while explicit generation and settings operations avoid surprising side effects. The initial value remains 3 even with fewer than three players, matching the specification; generation still rejects invalid combinations.

**Alternatives considered**:
- **Browser local storage**: Does not make the setting application-owned or consistent across browsers/devices.
- **Always persist the last generation count**: Convenient but conflates one-off generation with changing the configured default.

## Reference sources

- Go releases: <https://go.dev/dl/>
- Chi releases: <https://github.com/go-chi/chi/releases>
- Pgx releases: <https://github.com/jackc/pgx/releases>
- Goose releases and usage: <https://github.com/pressly/goose/releases>, <https://github.com/pressly/goose>
- PostgreSQL supported versions: <https://www.postgresql.org/support/versioning/>
- Solid quick start and router: <https://docs.solidjs.com/getting-started/quick-start/>, <https://docs.solidjs.com/routing/solid-router/>
- Solid package versions: <https://www.npmjs.com/package/solid-js>, <https://www.npmjs.com/package/@solidjs/router>, <https://www.npmjs.com/package/@solidjs/vite-plugin>
- Vite and Vitest versions: <https://www.npmjs.com/package/vite>, <https://www.npmjs.com/package/vitest>
- Node.js releases: <https://nodejs.org/en/about/previous-releases>
- mise TOML tasks: <https://mise.jdx.dev/tasks/toml-tasks.html>
