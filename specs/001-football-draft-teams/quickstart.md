# Quickstart and Validation Guide

This guide validates the planned application through its mise tasks and browser flow. It contains no implementation code. Run all commands from the repository root.

## Prerequisites

- **mise** installed and available on `PATH` (planned against 2026.12.8).
- **PostgreSQL 19** running locally, with credentials permitted to create the development/test databases. Other still-supported PostgreSQL versions may work, but 19 is the planned validation target.
- `psql` available for the database setup task.
- A modern browser.
- Go and Node.js do not need to be preinstalled globally: `mise install` provisions **Go 1.27.5** and **Node.js 26.15.0 LTS** from the project configuration.

Set the local application connection string, changing credentials/host only as needed:

```sh
export DATABASE_URL="postgres://postgres:postgres@localhost:5432/fitball?sslmode=disable"
```

Do not use a production database for setup, reset, integration tests, or this manual scenario.

## Setup

```sh
mise install
mise run install
mise run db-setup
mise run migrate
```

Expected outcomes:

1. `mise install` makes the pinned Go and Node.js versions available.
2. `mise run install` downloads Go modules and installs frontend dependencies from the lockfile.
3. `mise run db-setup` is idempotent and prepares local `fitball` and `fitball_test` databases and grants. It fails with a clear connection/permission message if PostgreSQL is unavailable.
4. `mise run migrate` applies all pending goose migrations in order. Re-running it reports no pending changes and does not duplicate schema or settings rows.
5. The database has the shared players table, singleton settings row with default 3, immutable draft/snapshot/team/membership tables, and goose version tracking.

For a deliberately clean **local development** run only:

```sh
mise run db-reset
mise run migrate
```

`db-reset` must refuse non-local or unrecognized database targets. Never point it at production.

## Run and standard checks

Start both backend and frontend:

```sh
mise run dev
```

Expected outcomes:

- Go API listens on its documented local address (planned default `http://localhost:8080`).
- Vite serves the SPA (planned default `http://localhost:3000`) and proxies `/api` to Go.
- Opening the Vite URL shows navigation for Players, Generate Teams, and History without a login screen.
- Browser and API requests use the same `/api/v1` contract; no CORS configuration is required.

Run automated and static checks in separate terminals after stopping or keeping the dev servers as desired:

```sh
mise run test
mise run lint
mise run build
```

Expected outcomes:

- `test`: Go domain, HTTP contract, and PostgreSQL integration tests pass; Solid/Vitest tests pass. Database integration tests use `fitball_test`, not `fitball`.
- `lint`: Go formatting/vet and frontend TypeScript/ESLint checks pass.
- `build`: frontend production assets and Go server binary build successfully.

## End-to-end acceptance walkthrough

Use a fresh local database for the primary sequence. Enter players manually through the Players page; no import tool should exist. The exact overalls below are example values chosen to make seed order obvious, not extra validation rules.

### A. Create and validate players — User Story 1, FR-001–FR-007, SC-001

1. Open Players and create **P1** through **P9**, giving every player all nine attributes.
2. Choose values so their displayed overalls are distinct and conveniently ranked, for example 9.0, 8.5, 8.0, 7.5, 7.0, 6.5, 6.0, 5.5, 5.0. Use the displayed weighted overall to verify values before generation.
3. Reopen/reload Players.

Expected:
- Nine players persist with distinct UUIDs, entered values, and overalls.
- For at least one player, manually verify `overall` equals strength×1 + speed×3 + stamina×2 + dribble×3 + shooting×3 + passing×3 + intelligence×3 + defence×4 + goalkeeper×2, divided by 24 and rounded half up to one decimal place.
- A normal create can be completed in under two minutes (SC-001).
- No teams or history entries are created merely by saving players.

Validation checks:
- Try to save with one attribute omitted, set to 0, set to 11, and set to a fractional value.
- Each attempt is rejected, identifies the exact attribute, and states integer range 1–10.
- The invalid player/update is not persisted.
- Create two players with the same display name but different IDs. Both remain independently selectable and editable.

### B. Generate three default teams — User Story 3, FR-010, FR-012–FR-017, SC-003

1. With exactly the nine players from A, open Generate Teams.
2. Confirm the displayed default is **3**.
3. Generate without selecting another count.

Expected:
- Exactly three teams are saved with three players each.
- In descending overall order, players ranked 1–3 form the first seed, 4–6 the second, and 7–9 the third.
- Every team has exactly one member from each of those three groups.
- Team numbers are 1, 2, 3 and each displayed total equals the sum of its members' overalls.
- One new history entry appears with a generation timestamp.

### C. Remainder distribution — FR-014/FR-015, SC-004

1. Add **P10** with an overall below the existing players, for example 4.5.
2. Generate again with team count 3.

Expected:
- The first nine sorted players are distributed as three complete seeds.
- P10 is assigned to team 1 as the sole remainder player.
- Team sizes are 4, 3, 3; no player is duplicated or omitted.
- This generation creates another history entry and does not alter scenario B's result.

### D. Four configured teams — User Story 4, FR-010–FR-015

1. Add **P11** and **P12**, choosing distinct overalls below P10 for an unambiguous order.
2. Open team-count settings/generation, set the default to **4**, and save.
3. Reload and confirm 4 remains the default.
4. Generate with the saved default.

Expected:
- Exactly four teams are generated with three players each.
- Sorted ranks 1–4, 5–8, and 9–12 form three complete seeds.
- Every team receives exactly one member from each seed.
- Team sizes differ by zero in this divisible case.

### E. Invalid team counts and atomic failure — FR-011/FR-019

With 12 players, attempt generation using 0, 1, a negative number, 13, and a fractional value through available UI/API validation checks.

Expected:
- Every attempt is rejected with a clear message that team count must be an integer between 2 and 12 (or the at-least-two-players message when the pool is too small).
- No new draft history entry or partial team result is produced.
- The player pool and previous settings remain unchanged.

With a fresh/controlled pool of exactly two players, confirm the initial UI default may still be 3 but generation fails until 2 is selected. With fewer than two players, no generation succeeds.

### F. Deterministic ties — FR-013/FR-016

1. In a controlled test pool, create players with equal overalls and record their UUIDs.
2. Generate more than once with the same unchanged pool and count.
3. Compare seed positions, team numbers, and memberships.

Expected:
- Equal-overall players are ordered by UUID ascending.
- Repeated generations have identical team memberships and totals.
- Draft IDs/timestamps differ and every generation remains separately browsable.

The pure Go table tests must exhaustively cover every remainder for representative team counts, not only this manual example.

### G. Edit current player; preserve history — User Story 2, FR-008/FR-009/FR-018/FR-022/FR-023, SC-006

1. Open scenario D's saved result and record P1's name, all nine attributes, overall, team membership, and team total.
2. Return to Players and change P1's name and several attributes; save.
3. Verify Players shows the new values and recalculated overall.
4. Reopen scenario D's saved result without regenerating.
5. Generate a new draft with the same team count and compare it with the old result.

Expected:
- Step 4 is byte-for-byte equivalent at the API data level to the pre-edit result for P1's snapshot values and membership; its team total is unchanged.
- Merely editing a player creates no history entry and changes no old team.
- The new generation uses P1's current values and creates a separate timestamped result.
- All older results remain browsable with their original values.

### H. History browsing — FR-021–FR-023

1. Open History after scenarios B–G.
2. Confirm every successful generation is listed newest first with timestamp, team memberships, and totals.
3. Open several results.

Expected:
- Counts match the number of successful generations only; rejected attempts add nothing.
- Detail views show the saved nine attributes and overall for every member, not current player values.
- Team totals equal sums of snapshot overalls.

### I. Performance smoke check — SC-002

1. In a disposable local/test dataset, prepare 50 valid players through test fixtures (manual UI entry remains the only user-facing creation method).
2. Request generation with a valid team count and measure time from request to displayed result.

Expected: result appears in under 5 seconds on the development target, with no partial state if interrupted. This is a smoke check, not a general load benchmark.

## Automated verification map

| Test surface | Required focused coverage |
|---|---|
| Go domain unit tests | Exact weights and overall bounds; descending sort; UUID tie-break; complete seeds; every remainder; team sizes/totals; invalid counts; input slice not mutated. |
| Go HTTP tests | Every route/status; malformed/missing/fractional JSON; FR-004 attribute messages; FR-011 dynamic range messages; default/override behavior; error envelope. |
| PostgreSQL integration tests | Player persistence/update; default persistence; full draft transaction; rollback on forced insert failure; newest-first history; snapshot isolation after player edit; duplicate names. |
| Solid tests | Player form all nine fields and errors; weighted display from API; generation count default/override; history/result rendering from snapshots; API error mapping. |
| Manual browser checks | SC-001 create timing, SC-002 50-player smoke timing, navigation/reload behavior, and first-attempt usability observations for SC-005. |

SC-005's 90% first-attempt completion target requires a separate representative usability check; automated tests alone cannot prove it.
