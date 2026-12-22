# Data Model: Randomized Drafts from a Selected Player Pool

**Phase**: 1 design | **Source**: `spec.md` FR-001–FR-019, research R4–R8

This is a delta to the model in `specs/001-football-draft-teams/data-model.md`. Tables not mentioned here (`players`, `app_settings`, `draft_results`, `teams`, `team_players`) are unchanged.

## Persisted changes

### DraftPlayerSnapshot — `draft_players` (one new column)

| Field | PostgreSQL type | Constraints and meaning |
|---|---|---|
| `seed` | `smallint NULL` | Seed the player was drafted from: `1..q` for complete seeds, `0` for the final partial (remainder) seed. `NULL` only for drafts saved before this feature. `CHECK (seed IS NULL OR seed >= 0)`. |

Migration `00003_draft_player_seed.sql`:
- **Up**: `ALTER TABLE draft_players ADD COLUMN seed smallint NULL CHECK (seed IS NULL OR seed >= 0);`
- **Down**: drop the column.

There is no backfill. Legacy rows keep `NULL`, and the UI falls back to derived labels for them.

`draft_results.created_at` keeps `DEFAULT now()` but now means **save time** rather than generation time. The column itself does not change.

The number of players in a draft is still derived from its snapshots. It now equals the number of selected participants, not the pool size.

## Transient (not persisted) entities

### Participant Selection (frontend session only)

| Field | Type | Rules |
|---|---|---|
| `selectedIds` | `Set<playerId>` | Empty at app load (FR-002). Kept across route changes, reset on reload (FR-003). Always a subset of current pool ids; ids missing after a pool refresh are pruned. New pool players are not added. |
| `searchText` | `string` | Filters the visible list by case-insensitive name match only and never changes `selectedIds` (FR-006). Page-local. |

Derived values: `selectedCount`, `poolCount`, the label `"{selectedCount} of {poolCount} selected"` (FR-004), and `canGenerate = selectedCount ≥ 2 && 2 ≤ teamCount ≤ selectedCount` (FR-009).

### Generation Input (request to preview)

| Field | Rules |
|---|---|
| `playerIds` | Required array of canonical UUIDs, length ≥ 2. No duplicates, and every id must exist in `players` (FR-011). Order is irrelevant. |
| `teamCount` | Optional integer. If absent, the saved default is used. Must satisfy `2 ≤ teamCount ≤ len(playerIds)` (FR-009). |

### Seed (derived, now randomized)

For `n` selected players and `k` teams in one generation attempt:

1. Shuffle the selected players uniformly, then stable-sort them by `overall DESC`. Ties are now in random order (FR-013).
2. Let `q = floor(n/k)` and `r = n mod k`. Seed `s ∈ 1..q` holds sorted positions `[(s−1)k, sk)`. The remainder (seed `0`) holds the last `r` positions.
3. For each complete seed, a uniformly random permutation `π_s` of teams gives member `j` to team `π_s(j)` (FR-014).
4. For the remainder, the first `r` entries of a random team permutation receive one remainder player each (FR-015).

### Balance gap

`balanceGapTenths = max_t C_t − min_t C_t`, where `C_t` is the sum, in integer tenths, of team `t`'s **complete-seed** members' overall values. Remainder members are excluded (FR-015a).

- Accept an attempt when `balanceGapTenths ≤ 10`.
- Otherwise retry, up to `MaxBalanceAttempts = 1000`. If none is accepted, return the attempt with the smallest gap; on equal gaps keep the earliest (FR-015b).
- Report `balanceGap = balanceGapTenths / 10` and `balanceWithinLimit = balanceGapTenths ≤ 10`.

`team.totalStrength` still includes **all** members, remainder too, as in feature 001. The balance gap is a separate figure.

### Draft Preview

| Field | Type | Meaning |
|---|---|---|
| `teamCount` | int | Count used. |
| `generatedAt` | RFC 3339 UTC | When the preview was produced. Shown only as "Preview"; it is not the saved timestamp. |
| `balanceGap` | number (1 dp) | See above. |
| `balanceWithinLimit` | bool | `balanceGap ≤ 1.0`. |
| `teams[]` | `{ number, totalStrength, players: PreviewPlayer[] }` | No `id`, because nothing is persisted. |
| `PreviewPlayer` | `SnapshotPlayer + seed` | `playerId`, `name`, `attributes`, `overall` as read at generation, plus `seed`. |

Lifecycle (frontend `draftSession`):

```text
[none] --Generate ok--> [preview, unsaved]
[preview, unsaved] --Generate again ok--> [new preview, unsaved]   (old one discarded, FR-017b)
[preview, unsaved] --Generate fails--> [preview, unsaved]          (unchanged)
[preview, unsaved] --Save ok--> [preview, saved(draftId)]          (Save disabled, FR-017a)
[preview, unsaved] --Save 409 STALE_PREVIEW--> [preview, unsaved + stale error]  (regenerate needed)
[preview, unsaved] --Save other failure--> [preview, unsaved + error]            (retry same preview)
[preview, saved]   --Generate--> [new preview, unsaved]
[any] --app reload--> [none]
```

### Save Draft Request → Draft Result

The client returns the preview's assignment: `teamCount` and `teams[{ number, players[{ playerId, seed, attributes }] }]`.

Server validation, in one `REPEATABLE READ` transaction with players read `FOR SHARE`:

1. `teamCount` is an integer, at least 2 and at most the number of submitted players. Team `number`s are exactly `1..teamCount`, each appearing once.
2. Each `playerId` is a canonical UUID, appears once across all teams, and exists in `players`. Otherwise return `400`, as for preview.
3. Seed structure: with `n` players, the `seed` values are exactly `1..q`, each with `k` members, plus `r` players with seed `0`. Each team has exactly one member of each complete seed. Remainder members are on distinct teams. With current overall values, `min(seed s) ≥ max(seed s+1)` and `min(seed q) ≥ max(remainder)`. Any breach returns `400 INVALID_DRAFT`.
4. Stale check: if any submitted `attributes` differ from the player's current attributes, return `409 STALE_PREVIEW` and write nothing.
5. Insert `draft_results` (`created_at = now()`, the save time), `teams`, `draft_players` (current name, attributes, overall and the submitted seed), and `team_players`. Commit.

The result is an immutable `DraftResult`, the same as feature 001 plus `seed` on each snapshot.

## Validation summary by requirement

| Requirement | Enforced where |
|---|---|
| FR-002/003 selection default and lifetime | `draftSession` module init; no persistence |
| FR-007/010 only selected players | Preview uses `playerIds` only; UI seed preview built from selected presentations |
| FR-009 count range on selected | Frontend `canGenerate`; backend `ValidateTeamCount(count, len(playerIds))` |
| FR-011 unknown/duplicate ids | Backend preview and save → `400`, no partial output |
| FR-012–015 seeds and random assignment | `domain.GenerateDraft` |
| FR-015a/b balance limit and fallback | `domain.GenerateDraft` attempt loop |
| FR-016 independent draws | Fresh `crypto/rand`-seeded source per request |
| FR-017/017a/017b preview vs. save | Separate endpoints; `draftSession` state machine |
| FR-017c no re-randomization on view | Saved memberships and seeds are read back verbatim |
