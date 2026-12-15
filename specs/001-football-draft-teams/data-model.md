# Data Model: Football Draft Team Builder

**Phase**: 1 design  
**Source**: `spec.md` FR-001–FR-023 and the five clarification decisions

## Model overview

There is one shared player pool represented by one `players` table. There is no pool entity, pool ID, account, organizer, or authentication table. Every draft reads that same table. Player attributes are fixed columns rather than an entity-attribute-value schema because their names and weights are fixed by the specification.

`Seed` is a derived, transient grouping produced by the generation algorithm. It is not persisted. A `DraftResult` owns immutable player snapshots, teams, and team memberships. Team strength is derived from snapshot overall values rather than independently stored.

## Fixed attributes and scoring

| Attribute | Column name | Weight | Valid value |
|---|---|---:|---|
| Strength | `strength` | 1 | Integer 1–10 |
| Speed | `speed` | 3 | Integer 1–10 |
| Stamina | `stamina` | 2 | Integer 1–10 |
| Dribble | `dribble` | 3 | Integer 1–10 |
| Shooting | `shooting` | 3 | Integer 1–10 |
| Passing | `passing` | 3 | Integer 1–10 |
| Intelligence | `intelligence` | 3 | Integer 1–10 |
| Defence | `defence` | 4 | Integer 1–10 |
| Goalkeeper | `goalkeeper` | 2 | Integer 1–10 |

For values `a_i` and weights `w_i`:

`overall = round_half_up(Σ(a_i × w_i) / 24, 1)`

The possible overall range is 1.0–10.0. The same fixed formula applies to current players and snapshots. Weights are domain constants documented in code and migrations, not user-editable settings.

## Persisted entities

### Player — `players`

| Field | PostgreSQL type | Constraints and meaning |
|---|---|---|
| `id` | `uuid` | Primary key; default `gen_random_uuid()`; unique internal identity. |
| `name` | `text` | Required, non-blank after trimming. No uniqueness constraint; duplicate names are allowed. |
| `strength`, `speed`, `stamina`, `dribble`, `shooting`, `passing`, `intelligence`, `defence`, `goalkeeper` | `smallint` each | `NOT NULL`; each has `CHECK (value BETWEEN 1 AND 10)`. |
| `overall` | `numeric(3,1)` | `GENERATED ALWAYS AS (ROUND((strength*1 + speed*3 + stamina*2 + dribble*3 + shooting*3 + passing*3 + intelligence*3 + defence*4 + goalkeeper*2)::numeric / 24.0, 1)) STORED`. |

The database-generated overall is stored with the player, satisfying retention and preventing application/database formula drift. API responses expose it as a number with one decimal place. Inserts and updates supply name and attributes only, never `id` or `overall`.

### AppSettings — `app_settings`

| Field | PostgreSQL type | Constraints and meaning |
|---|---|---|
| `id` | `smallint` | Primary key, fixed to `1` by `CHECK (id = 1)`; enforces one settings row. |
| `default_team_count` | `integer` | `NOT NULL DEFAULT 3`, `CHECK (default_team_count >= 2)`. |

The initial migration inserts the singleton row. Generation additionally checks the default against the current player count. The initial default of 3 is valid configuration even when fewer than three players exist; generation then explains the required correction.

### DraftResult — `draft_results`

| Field | PostgreSQL type | Constraints and meaning |
|---|---|---|
| `id` | `uuid` | Primary key; default `gen_random_uuid()`. |
| `created_at` | `timestamptz` | `NOT NULL DEFAULT now()`; generation timestamp, returned in UTC. |
| `team_count` | `integer` | `NOT NULL CHECK (team_count >= 2)`; exact configured count used for this result. |

Index `(created_at DESC, id DESC)` for deterministic newest-first history. Every successful generation inserts a new row, even when pool and count are unchanged.

### DraftPlayerSnapshot — `draft_players`

| Field | PostgreSQL type | Constraints and meaning |
|---|---|---|
| `id` | `uuid` | Primary key; identity of this draft-owned snapshot. |
| `draft_result_id` | `uuid` | `NOT NULL`; foreign key to `draft_results.id`, `ON DELETE CASCADE`. |
| `player_id` | `uuid` | `NOT NULL`; original internal player UUID, retained as a logical reference only. |
| `name` | `text` | `NOT NULL`; copied at generation time. |
| Nine attribute columns | `smallint` each | Same names and `1–10` checks as `players`; copied at generation time. |
| `overall` | `numeric(3,1)` | `NOT NULL`; copied at generation time, with a check equal to the weighted expression and range 1.0–10.0. |

Constraints:
- `UNIQUE (draft_result_id, player_id)` ensures a player appears once in a draft.
- `UNIQUE (id, draft_result_id)` supports same-draft membership integrity.
- There is deliberately **no foreign key** from `player_id` to `players.id`. History is self-contained and will remain intact if player deletion is added in a later version.
- Index `(draft_result_id, overall DESC, player_id ASC)` supports stable snapshot/member reads.

### Team — `teams`

| Field | PostgreSQL type | Constraints and meaning |
|---|---|---|
| `id` | `uuid` | Primary key. |
| `draft_result_id` | `uuid` | `NOT NULL`; foreign key to `draft_results.id`, `ON DELETE CASCADE`. |
| `number` | `smallint` | `NOT NULL CHECK (number >= 1)`; one-based deterministic team position. |

Constraints:
- `UNIQUE (draft_result_id, number)` gives each team one position in its result.
- `UNIQUE (id, draft_result_id)` supports composite membership foreign keys.
- The service ensures `number` is in `1..draft_results.team_count` and exactly `team_count` team rows exist.
- `total_strength` is not stored. It is `SUM` of the team's snapshot `overall` values, avoiding a second value that could drift.

### Team membership — `team_players`

| Field | PostgreSQL type | Constraints and meaning |
|---|---|---|
| `draft_result_id` | `uuid` | `NOT NULL`; repeated to enforce that team and snapshot belong to the same draft. |
| `team_id` | `uuid` | Part of composite foreign key `(team_id, draft_result_id)` to `teams(id, draft_result_id)`, `ON DELETE CASCADE`. |
| `draft_player_id` | `uuid` | Part of composite foreign key `(draft_player_id, draft_result_id)` to `draft_players(id, draft_result_id)`, `ON DELETE CASCADE`. |

Constraints:
- Primary key `(team_id, draft_player_id)` prevents duplicate membership in one team.
- `UNIQUE (draft_player_id)` ensures each snapshot is assigned to exactly one team at most; the generation service verifies every snapshot has a membership before commit.
- Composite foreign keys prevent cross-draft team/snapshot associations.

The cascade rules only support possible future administrative deletion. Version 1 exposes no draft deletion or mutation API.

## Derived entity: Seed

A seed has no table or persistent identifier. For `n` sorted players and `k` teams:

1. Sort by `overall DESC`, then `player_id ASC`.
2. There are `k` players in each complete seed and `q = floor(n/k)` complete seeds.
3. Seed `s` (zero-based) contains sorted positions `[s*k, (s+1)*k)`.
4. Offset `j` within a complete seed maps to team number `j+1`.
5. The remaining `r = n mod k` players are a partial final seed, assigned one each to teams `1..r`.

Seeds therefore exist only inside the pure generation function and its tests. Historical reconstruction never depends on recomputing seeds; it reads saved memberships.

## Relationships

```text
players (one shared pool; independent of history)

app_settings (exactly one row)

draft_results 1 ─── * draft_players
     │                       │
     │                       │ logical player_id, no current-player FK
     │                       ▼
     │                    players (optional future correlation only)
     │
     └─── 1 ─── * teams
                    │
draft_players * ─── 1 team_players 1 ─── * teams
                    (each membership constrained to one draft_result)
```

In exact membership cardinality, one `DraftPlayerSnapshot` belongs to one `Team` for its draft, and one `Team` has one or more snapshots. Composite foreign keys enforce draft consistency; the generation transaction enforces complete coverage.

## Validation rules

### Player create and update — FR-001 through FR-009

- Name must be present and non-blank after trimming. Store the trimmed form.
- All nine attributes are required. JSON numbers must have integer values; strings, floats, nulls, and omitted fields are invalid.
- Each attribute must be from 1 through 10 inclusive. A validation error identifies the specific attribute and the allowed range.
- All fields are validated before any write. Update is a full replacement of editable fields, so omitted attributes are not treated as unchanged.
- Duplicate names are valid and never merge records. Selection and update use UUID only.
- Overall is recalculated automatically on insert/update by the generated column.
- Player deletion is out of scope.

### Team count and generation — FR-010 through FR-019

- The stored default starts at 3.
- A generation count must be a JSON integer satisfying `2 <= teamCount <= currentPlayerCount`.
- Zero, one, negatives, non-integers, and counts above current player count are rejected with a message identifying the valid dynamic range.
- With fewer than two players, generation is rejected with an at-least-two-players message rather than an inverted numeric range.
- Updating the persisted default uses the same `2..currentPlayerCount` validation. This does not alter the migration-provided initial default of 3 before players exist.
- Invalid generation performs no draft, snapshot, team, or membership writes.
- Team sizes differ by at most one; each complete seed contributes exactly one member to every team.

### History — FR-021 through FR-023

- Draft timestamp, snapshot values, team numbers, and memberships are written atomically at generation.
- History list is newest first, using `created_at DESC, id DESC`.
- Member ordering within a team is `overall DESC, player_id ASC` for stable display.
- Player edits do not update any history table.
- No API may update a saved result or recalculate it from current player values.

## State transitions

### Player

```text
[not present] -- valid create --> [current player]
[current player] -- valid full update --> [current player with new values/overall]
[current player] -- invalid create/update --> [unchanged; validation error]
```

There is no deleted or archived state in v1. Existing drafts remain unchanged in every player transition.

### DraftResult

```text
[valid generation request]
  -- one committed transaction --> [immutable saved result + snapshots + teams + memberships]
  -- validation/query/insert failure --> [no saved result; transaction rolled back]
[immutable saved result] -- explicit later generation --> [new independent immutable saved result]
```

No mutable status field is needed. A draft does not exist before its transaction commits and cannot transition after commit.

## Transaction and consistency boundaries

- Player create/update uses one SQL statement and returns the generated overall; validation errors happen before execution.
- Draft generation uses one read/write transaction with a consistent database snapshot. It reads all players and the applicable default, validates and computes in Go, then inserts the complete object graph before commit.
- The store returns only the inserted snapshot data for history responses. Current player rows are never joined to supply missing historical display values.
- Integration tests cover rollback after a forced membership-insert failure, current-player edits after generation, and concurrent read/write consistency. Pure domain tests cover ordering, ties, complete seeds, and every remainder size.
