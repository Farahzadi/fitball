# REST API Contract: Football Draft Team Builder

**Base path**: `/api/v1`  
**Format**: JSON (`application/json`)  
**Consumers**: SolidJS frontend and API/integration tests  
**Versioning**: This is the v1 external contract. No authentication or account context is used; deployment is intended for one trusted organizer.

## Conventions

- UUIDs are canonical 36-character UUID strings.
- Timestamps are RFC 3339 UTC strings, for example `2026-12-14T12:34:56.123Z`.
- JSON field names are `camelCase`; the nine attribute keys retain the exact specification names.
- `overall` and `totalStrength` are numbers with at most one decimal place of precision (for example `6.5`); integral values such as `5.0` serialize as `5`. Clients never submit either value.
- Successful player list ordering is `id ASC`; history ordering is `createdAt DESC, id DESC`.
- Requests with a body must use `Content-Type: application/json`. Unknown fields and multiple JSON values are rejected.
- Error responses never expose SQL, stack traces, or internal implementation details.

## Shared schemas

### Attributes

```json
{
  "strength": 5,
  "speed": 6,
  "stamina": 5,
  "dribble": 7,
  "shooting": 7,
  "passing": 6,
  "intelligence": 8,
  "defence": 8,
  "goalkeeper": 3
}
```

Every key is required in create/update requests. Every value must be a JSON integer from 1 through 10 inclusive.

### Player

```json
{
  "id": "6a67b9b2-489f-4e43-a391-9c84ea7d8b0f",
  "name": "Alex",
  "attributes": {
    "strength": 5,
    "speed": 6,
    "stamina": 5,
    "dribble": 7,
    "shooting": 7,
    "passing": 6,
    "intelligence": 8,
    "defence": 8,
    "goalkeeper": 3
  },
  "overall": 6.5
}
```

### PlayerInput

```json
{
  "name": "Alex",
  "attributes": {
    "strength": 5,
    "speed": 6,
    "stamina": 5,
    "dribble": 7,
    "shooting": 7,
    "passing": 6,
    "intelligence": 8,
    "defence": 8,
    "goalkeeper": 3
  }
}
```

`name` is required and must be non-blank after trimming. The server stores and returns the trimmed name. Duplicate names are allowed. `id` and `overall` are not accepted input fields.

### SnapshotPlayer

```json
{
  "playerId": "6a67b9b2-489f-4e43-a391-9c84ea7d8b0f",
  "name": "Alex",
  "attributes": {
    "strength": 5,
    "speed": 6,
    "stamina": 5,
    "dribble": 7,
    "shooting": 7,
    "passing": 6,
    "intelligence": 8,
    "defence": 8,
    "goalkeeper": 3
  },
  "overall": 6.5
}
```

Every value is copied from generation time. `playerId` is a logical original-player identifier, not a directive to join current player data.

### HistoryPlayer

A compact snapshot identity used in history lists:

```json
{
  "playerId": "6a67b9b2-489f-4e43-a391-9c84ea7d8b0f",
  "name": "Alex",
  "overall": 6.5
}
```

### Team

```json
{
  "id": "b53a28de-b4a8-45a7-8984-f0d5a44178ce",
  "number": 1,
  "totalStrength": 20.5,
  "players": ["SnapshotPlayer objects"]
}
```

For history-list entries, `players` contains `HistoryPlayer` objects instead. Team numbers are consecutive and one-based. `totalStrength` is the sum of the returned players' `overall` values.

### DraftResult

```json
{
  "id": "54d9c44b-b3a9-4386-9ae6-01db6b7a1db9",
  "createdAt": "2026-12-14T12:34:56.123Z",
  "teamCount": 3,
  "teams": ["Team objects with SnapshotPlayer members"]
}
```

### DraftHistoryEntry

```json
{
  "id": "54d9c44b-b3a9-4386-9ae6-01db6b7a1db9",
  "createdAt": "2026-12-14T12:34:56.123Z",
  "teamCount": 3,
  "teams": ["Team objects with HistoryPlayer members"]
}
```

This gives the history browser timestamps, memberships, and team totals without current-player joins. The detail endpoint supplies all nine snapshot attributes.

### Error envelope

All non-2xx responses use:

```json
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "One or more fields are invalid.",
    "fields": [
      {
        "field": "attributes.speed",
        "message": "speed must be an integer between 1 and 10."
      }
    ]
  }
}
```

`fields` is present for field validation errors and omitted for general errors. The frontend displays `message` when no field errors exist and maps each field error to its input where possible.

## Endpoints

### Create player

**`POST /players`**

Creates one player in the single shared pool (FR-001–FR-007). Manual single-player entry only; no bulk endpoint exists.

**Request**: `PlayerInput`

**Success**: `201 Created`, body is the created `Player`, including server UUID and calculated overall. `Location` is not required because there is no separate player-detail endpoint.

**Errors**:
- `400 VALIDATION_ERROR`: Missing/blank name or any missing, non-integer, or out-of-range attribute (FR-003/FR-004). No player is saved.
- `400 INVALID_JSON`: Malformed JSON, unknown field, or invalid content shape.
- `500 INTERNAL_ERROR`: Unexpected server failure.

Example attribute error:

```json
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "One or more fields are invalid.",
    "fields": [
      {
        "field": "attributes.goalkeeper",
        "message": "goalkeeper must be an integer between 1 and 10."
      }
    ]
  }
}
```

The same message applies when the value is missing, fractional, a string, below 1, or above 10. Multiple invalid attributes may be returned together.

### Update player

**`PUT /players/{playerId}`**

Fully replaces the editable name and attributes of the selected player (FR-008/FR-009). The UUID is unchanged and overall is recalculated. No existing draft is modified (FR-018/FR-022).

**Path parameter**: `playerId` — UUID.

**Request**: `PlayerInput`; all nine attributes remain required.

**Success**: `200 OK`, body is the updated `Player`.

**Errors**:
- `400 VALIDATION_ERROR`: Same validation behavior as create; existing values remain unchanged.
- `400 INVALID_JSON`: Malformed or unsupported body.
- `400 INVALID_ID`: Path value is not a UUID.
- `404 NOT_FOUND`: No current player has that UUID.
- `500 INTERNAL_ERROR`: Unexpected server failure.

### List players

**`GET /players`**

Returns the complete shared pool for player editing and generation views. Each item includes current attribute values and current overall.

**Success**: `200 OK`

```json
{
  "players": ["Player objects"]
}
```

An empty pool returns `{"players":[]}`. There are no filters or pagination parameters in v1.

**Errors**: `500 INTERNAL_ERROR`.

### Get default team count

**`GET /settings/team-count`**

**Success**: `200 OK`

```json
{
  "teamCount": 3
}
```

The initial value is 3, including when the pool has fewer than three players.

**Errors**: `500 INTERNAL_ERROR`.

### Set default team count

**`PUT /settings/team-count`**

Changes the application-owned default used when generation omits `teamCount`. This operation does not generate a draft.

**Request**:

```json
{
  "teamCount": 4
}
```

**Success**: `200 OK`

```json
{
  "teamCount": 4
}
```

**Validation**: `teamCount` must be an integer from 2 through the current number of players inclusive. Invalid writes leave the previous default unchanged. The migration-provided initial value 3 is not retroactively invalid merely because the current pool is smaller.

**Errors**:
- `400 INVALID_TEAM_COUNT`: Count fails FR-011, with the dynamic valid range.
- `400 INSUFFICIENT_PLAYERS`: Fewer than two players exist.
- `400 INVALID_JSON`: Missing, malformed, fractional, or otherwise unsupported body value. A numeric `teamCount` that is the wrong integer/range uses `INVALID_TEAM_COUNT`.
- `500 INTERNAL_ERROR`.

Example with nine players:

```json
{
  "error": {
    "code": "INVALID_TEAM_COUNT",
    "message": "teamCount must be an integer between 2 and 9; received 10.",
    "fields": [
      {
        "field": "teamCount",
        "message": "teamCount must be an integer between 2 and 9."
      }
    ]
  }
}
```

### Generate teams and save draft

**`POST /drafts`**

Sorts and seeds the current shared pool, assigns teams deterministically, snapshots every player, and atomically saves the result (FR-011–FR-019, FR-021/FR-022).

**Request**: Empty body or:

```json
{
  "teamCount": 3
}
```

- If `teamCount` is present, it is the count for this generation only and does not change the saved default.
- If absent (including `{}`), the persisted default is used.
- `null`, strings, and fractional numbers are invalid.
- The valid range is `2..currentPlayerCount`. With fewer than two players, no count is valid.

**Success**: `201 Created`, body is the complete `DraftResult` with full `SnapshotPlayer` members and calculated team totals. `createdAt` is the generation timestamp.

**Errors**:
- `400 INVALID_TEAM_COUNT`: Invalid integer/range; message matches the settings example with current pool size substituted.
- `400 INSUFFICIENT_PLAYERS`: Fewer than two players exist, message `At least 2 players are required to generate teams.`
- `400 INVALID_JSON`: Malformed JSON, unknown field, or non-numeric JSON type.
- `500 INTERNAL_ERROR`: Unexpected server/database failure. Any transaction is rolled back; no partial draft is visible.

Deterministic response guarantees for an unchanged pool and count:
- Player processing order is overall descending, canonical player UUID ascending.
- Every complete seed contributes one player to every team.
- Remainder players go one each to teams `1..r`.
- Team numbers, memberships, and team sizes are identical across repeated generations. Draft UUID and timestamp are new because each generation is a new history entry.

### List draft history

**`GET /drafts`**

Returns every saved generation, newest first (FR-021/FR-023). Each entry contains timestamp, team memberships, and team totals for browsing; no current player table values are used.

**Success**: `200 OK`

```json
{
  "drafts": ["DraftHistoryEntry objects"]
}
```

No drafts returns `{"drafts":[]}`. Pagination is not included in v1.

**Errors**: `500 INTERNAL_ERROR`.

### Get saved draft result

**`GET /drafts/{draftId}`**

Returns one immutable result with all snapshot attributes, overalls, memberships, and team totals exactly as generated (FR-022/FR-023, SC-006).

**Path parameter**: `draftId` — UUID.

**Success**: `200 OK`, body is a complete `DraftResult`.

**Errors**:
- `400 INVALID_ID`: Path value is not a UUID.
- `404 NOT_FOUND`: No saved draft has that UUID.
- `500 INTERNAL_ERROR`.

General not-found shape:

```json
{
  "error": {
    "code": "NOT_FOUND",
    "message": "Draft result not found."
  }
}
```

## HTTP status summary

| Status | Meaning |
|---|---|
| `200` | Successful read, player update, or settings update. |
| `201` | Player or immutable draft created. |
| `400` | Invalid JSON, identifier, field value, team count, or insufficient player pool. |
| `404` | Player or draft UUID does not identify an existing resource. |
| `405` | Method not supported for the path. |
| `413` | JSON request exceeds the server's body-size limit. |
| `415` | Request body does not use `application/json`. |
| `500` | Unexpected failure with generic `INTERNAL_ERROR` envelope. |

## Out-of-scope routes and behavior

- No login, logout, account, organizer, or player-pool routes.
- No player deletion or bulk import.
- No draft update, regeneration-in-place, or deletion. Every regeneration is another `POST /drafts`.
- No team editing, match scheduling, or competition management.
