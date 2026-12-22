# Data Model: Match Results for Draft Sessions

**Feature**: [spec.md](spec.md) · **Research**: [research.md](research.md)

Existing tables (`draft_results`, `teams`, `draft_players`, `team_players`) are **read only** in this feature (FR-009). Migration `backend/migrations/00004_draft_matches.sql` adds two tables.

## Draft Session (existing, unchanged)

A `draft_results` row with its `teams` and `draft_players` snapshots. This feature adds a one-to-many relation to `matches`. Existing drafts start with zero matches.

## Match (new table `matches`)

| Column | Type | Rules |
|---|---|---|
| `id` | `uuid` PK | `gen_random_uuid()` |
| `draft_result_id` | `uuid NOT NULL` | FK → `draft_results(id) ON DELETE CASCADE` |
| `seq` | `bigint GENERATED ALWAYS AS IDENTITY` | Logging order; never updated |
| `team_a_id` | `uuid NOT NULL` | FK `(team_a_id, draft_result_id)` → `teams(id, draft_result_id)` |
| `team_a_score` | `smallint NOT NULL` | `CHECK (team_a_score BETWEEN 0 AND 99)` |
| `team_b_id` | `uuid NOT NULL` | FK `(team_b_id, draft_result_id)` → `teams(id, draft_result_id)` |
| `team_b_score` | `smallint NOT NULL` | `CHECK (team_b_score BETWEEN 0 AND 99)` |
| `logged_at` | `timestamptz NOT NULL DEFAULT now()` | Creation time, for reference |
| `updated_at` | `timestamptz NOT NULL DEFAULT now()` | Set on every replace |

Constraints and indexes: `CHECK (team_a_id <> team_b_id)`, `UNIQUE (id, draft_result_id)` (the target of the goal FK), and `INDEX (draft_result_id, seq)`.

**Derived (never stored)**:

- `number`: the 1-based position in `ORDER BY seq` within the draft. Deletes renumber automatically (FR-005, FR-007).
- `outcome`: `"a"` if the A score is higher, `"b"` if the B score is higher, `"draw"` if equal (FR-006).
- `unknownGoals` per side: the side's score minus the sum of its goal records (FR-017).

There are no states or lifecycle. A match exists fully formed from creation until it is deleted (FR-001a).

## Goal Record (new table `match_goals`)

| Column | Type | Rules |
|---|---|---|
| `match_id` | `uuid NOT NULL` | FK `(match_id, draft_result_id)` → `matches(id, draft_result_id) ON DELETE CASCADE` |
| `draft_result_id` | `uuid NOT NULL` | Shared by both FKs, so match and scorer belong to the same draft |
| `side` | `smallint NOT NULL` | `CHECK (side IN (1, 2))`: 1 = team A, 2 = team B |
| `draft_player_id` | `uuid NOT NULL` | FK `(draft_player_id, draft_result_id)` → `draft_players(id, draft_result_id)` |
| `goals` | `smallint NOT NULL` | `CHECK (goals BETWEEN 1 AND 99)` |

`PRIMARY KEY (match_id, draft_player_id)` means a player appears at most once per match, so they score for one side only (FR-019).

A scorer may be any player in the draft, whatever their drafted team (FR-016). The name shown comes from `draft_players.name` (FR-021).

## Validation rules (domain layer, `backend/internal/domain/match.go`)

`ValidateMatch(draft DraftResult, input MatchInput) []FieldError` runs before any write and reports **all** failures:

| Rule | Field | Message |
|---|---|---|
| Exactly 2 sides | `sides` | `A match needs exactly two teams.` |
| `teamId` belongs to the draft | `sides[i].teamId` | `Team is not part of this draft.` |
| Sides differ | `sides[1].teamId` | `A match needs two different teams.` |
| Score is an integer from 0 to 99 | `sides[i].score` | `Score must be a whole number from 0 to 99.` |
| Scorer `playerId` is in the draft | `sides[i].scorers[j].playerId` | `Player is not part of this draft.` |
| Scorer goals are an integer from 1 to 99 | `sides[i].scorers[j].goals` | `Goals must be a whole number from 1 to 99.` |
| Player listed once per side | `sides[i].scorers[j].playerId` | `Player is already listed for this team.` |
| Player not on both sides | `sides[1].scorers[j].playerId` | `A player can only score for one side in a match.` |
| Σ scorer goals ≤ side score | `sides[i].scorers` | `Assigned goals cannot exceed the team's score.` |

## Standings (derived, `domain.SummarizeMatches`)

Each team in the draft appears, including teams with no matches (US2-1), with the following fields:

- `teamId`, `teamNumber`
- `played`, `won`, `drawn`, `lost`
- `goalsFor`, `goalsAgainst`, `goalDifference`
- `position`

**Order**: wins desc, goal difference desc, goals for desc, then team number asc for display only. Teams equal on the first three keys share a `position` (competition ranking: 1, 1, 3) (FR-013).

**Highlights**: `mostWins` holds the team IDs at the maximum `won`, or an empty list if that maximum is 0. `mostLosses` works the same way with `lost` (FR-012, US2-3/4/5).

**Invariants checked by tests (SC-003)**:

- Σ played = 2 × match count.
- Σ won = Σ lost.
- Σ drawn is even.
- Σ goalsFor = Σ goalsAgainst = the total of all scores.

## Top Scorer (derived)

Each entry has `playerId`, `name` (from the snapshot) and `goals` (the sum across the session's matches and sides), plus a `position`.

**Order**: goals desc, then name asc. Equal goals share a position. Players with zero goals are omitted. The list is empty when no goal records exist (FR-020).

## Relationships

```text
draft_results 1 ── * teams
draft_results 1 ── * draft_players
draft_results 1 ── * matches ── team_a_id, team_b_id → teams (same draft)
matches       1 ── * match_goals ── draft_player_id → draft_players (same draft)
```
