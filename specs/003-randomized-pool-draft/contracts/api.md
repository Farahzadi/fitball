# REST API Contract Delta: Randomized Drafts from a Selected Player Pool

**Base path**: `/api/v1`. **Baseline**: `specs/001-football-draft-teams/contracts/api.md`. All conventions, shared schemas, the error envelope and the status codes there still apply unless changed below.

## Summary of changes

| Route | Change |
|---|---|
| `POST /drafts/preview` | **New.** Randomized generation from selected players; writes nothing. |
| `POST /drafts` | **Changed.** No longer generates. Saves a previewed assignment. An empty body is now invalid. |
| `GET /drafts`, `GET /drafts/{id}` | Additive: `seed` on snapshot and history players. |
| Players and settings routes | Unchanged. |

## Schema additions

### SnapshotPlayer (additive field)

```json
{
  "playerId": "6a67b9b2-489f-4e43-a391-9c84ea7d8b0f",
  "name": "Alex",
  "attributes": { "strength": 5, "speed": 6, "stamina": 5, "dribble": 7, "shooting": 7, "passing": 6, "intelligence": 8, "defence": 8, "goalkeeper": 3 },
  "overall": 6.5,
  "seed": 2
}
```

`seed` is an integer `≥ 1` for a complete seed, `0` for the remainder, or `null` for drafts saved before this feature. `HistoryPlayer` gains the same field.

### DraftPreview

```json
{
  "teamCount": 3,
  "generatedAt": "2026-12-19T18:02:11.402Z",
  "balanceGap": 0.6,
  "balanceWithinLimit": true,
  "teams": [
    { "number": 1, "totalStrength": 20.5, "players": ["SnapshotPlayer objects with seed"] }
  ]
}
```

Preview teams have no `id`. Team members are ordered by `seed` ascending, with the remainder (`0`) last.

## `POST /drafts/preview`

Generates a randomized, unsaved draft from the selected players (FR-007, FR-009, FR-011–FR-016). It never writes to the database, so repeated calls with the same body may return different teams.

**Request**

```json
{
  "playerIds": ["<uuid>", "<uuid>", "..."],
  "teamCount": 3
}
```

- `playerIds` (required): an array of canonical UUIDs. Order is irrelevant.
- `teamCount` (optional): if absent, the saved default is used. Same JSON integer rules as feature 001.
- Unknown fields and trailing JSON values are rejected (`INVALID_JSON`).

**Success**: `200 OK`, body `DraftPreview`.

**Errors** (no preview is produced in any error case):

| Status | Code | When |
|---|---|---|
| 400 | `INVALID_JSON` | Malformed body, missing `playerIds`, non-array value, non-integer `teamCount`. |
| 400 | `VALIDATION_ERROR` | A `playerIds[i]` is not a canonical UUID, or an id appears twice. `fields[].field` is `playerIds[i]`. |
| 400 | `UNKNOWN_PLAYER` | One or more ids are not in the pool. The `fields` list names each offending `playerIds[i]`. |
| 400 | `INSUFFICIENT_PLAYERS` | Fewer than 2 ids. Message: `At least 2 players must be selected to generate teams.` |
| 400 | `INVALID_TEAM_COUNT` | Count outside `2..len(playerIds)`. Message: `teamCount must be an integer between 2 and {selectedCount}; received {n}.` |
| 500 | `INTERNAL_ERROR` | Unexpected failure. |

**Randomness guarantees** (validated statistically, see quickstart):

- Every complete seed contributes exactly one player to every team. Team sizes differ by ≤ 1.
- Within a seed, every player is equally likely to land on every team, subject to the balance filter.
- `balanceWithinLimit` is `true` whenever an assignment with a gap ≤ 1.0 was found within 1,000 attempts. Otherwise the best attempt found is returned with `false`, and it is still `200`.

## `POST /drafts` (changed)

Saves a previewed assignment as an immutable draft (FR-017a). `createdAt` is the save time.

**Request**

```json
{
  "teamCount": 3,
  "teams": [
    {
      "number": 1,
      "players": [
        { "playerId": "<uuid>", "seed": 1, "attributes": { "strength": 5, "speed": 6, "stamina": 5, "dribble": 7, "shooting": 7, "passing": 6, "intelligence": 8, "defence": 8, "goalkeeper": 3 } }
      ]
    }
  ]
}
```

**Success**: `201 Created`, body `DraftResult` (with `seed` on each player). The snapshot uses the player's **current** name together with the submitted attributes, which must equal the current ones.

**Errors** (nothing is written in any error case; the transaction is rolled back):

| Status | Code | When |
|---|---|---|
| 400 | `INVALID_JSON` | Empty, malformed or wrongly typed body; unknown fields. |
| 400 | `VALIDATION_ERROR` | Bad UUID, duplicate player, team numbers not exactly `1..teamCount`, or attributes out of range. |
| 400 | `UNKNOWN_PLAYER` | A player is no longer in the pool. |
| 400 | `INVALID_TEAM_COUNT` / `INSUFFICIENT_PLAYERS` | As for preview, against the submitted player count. |
| 400 | `INVALID_DRAFT` | The seed structure is violated: team sizes, one-per-seed-per-team, remainder placement or seed ordering. |
| 409 | `STALE_PREVIEW` | A submitted player's attributes no longer match the pool. Message: `Player ratings changed since this preview was generated. Generate again to get an up-to-date draft.` The `fields` list names each affected `playerId`. |
| 500 | `INTERNAL_ERROR` | Unexpected failure. |

Saving never changes the assignment: team numbers, memberships and seeds are stored exactly as submitted.

## Removed behavior

- `POST /drafts` with an empty body or `{ "teamCount": n }` no longer generates from the whole pool. It returns `400 INVALID_JSON` (missing `teams`).
- The deterministic guarantees of feature 001 (UUID tie-break, repeatable memberships, remainder to teams `1..r`) are withdrawn.

## Frontend client surface (`frontend/src/api/client.ts`)

```ts
previewDraft(input: { playerIds: string[]; teamCount?: number }): Promise<DraftPreview>
saveDraft(input: SaveDraftRequest): Promise<DraftResult>   // replaces generateDraft()
```
