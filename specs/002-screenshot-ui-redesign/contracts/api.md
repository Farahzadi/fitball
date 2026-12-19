# REST API Contract: UI Redesign per Design Screenshots

**Base path**: `/api/v1`  
**Format**: JSON (`application/json`)  
**Consumers**: Redesigned SolidJS frontend and existing API/integration tests  
**Versioning**: Existing v1 external contract, consumed unchanged. No authentication or account context is used; deployment remains intended for one trusted organizer.

**Feature boundary**: This feature adds **no endpoints and changes no existing endpoint, status, schema, validation, or persistence behavior**. The eight routes below are the complete HTTP contract consumed by the redesign. PL-### IDs, seed labels, team names, draft titles, variance display, rating bands, CSV/clipboard serialization, and print views are client-side presentations, not API extensions.

## Conventions

- UUIDs are canonical 36-character UUID strings and remain internal correlation keys. PL-### never replaces a UUID in a path, request, or response.
- Timestamps are RFC 3339 UTC strings, for example `2026-12-15T12:34:56.123Z`. UI may format them as UTC `YYYY-MM-DD HH:mm:ss`; exports retain the original value.
- JSON field names are `camelCase`; the nine attribute keys retain the exact specification names.
- `overall` and `totalStrength` are numbers with at most one decimal place of precision; integral values such as `5.0` may serialize as `5`. Clients never submit either value.
- Successful player list ordering is `id ASC`; history ordering is `createdAt DESC, id DESC`.
- Requests with a body must use `Content-Type: application/json`. Unknown fields and multiple JSON values are rejected.
- Error responses never expose SQL, stack traces, or internal implementation details.
- Browser CSV, clipboard, and print operations do not call these endpoints except to obtain the documented current/snapshot source data. Blob and clipboard APIs are browser capabilities, not REST routes.

### Client-derived values outside the API schemas

| Presentation value | Existing API source | Explicit non-contract behavior |
|---|---|---|
| PL-### | Player UUID order from `GET /players` | Display-only; not accepted or returned by server. |
| Roster Seed | Current `overall` and `id` | Groups of three; no server seed field. |
| Draft Seed / Remainder | Current pool forecast or saved member order/memberships | Explanation only; generation remains server-owned. |
| Team letter/name/color | Existing one-based `Team.number` | Fixed client mapping; not persisted. |
| Draft title / Current Session | Full history `id` and `createdAt` | Auto-generated client label; not editable or persisted. |
| Average, total pool strength, variance | Existing team `totalStrength` and member overalls | Client aggregates; no new response fields. |
| Rating band and weighted sum | Existing snapshot/current overall and attributes | Client formatting/formula; no score recalculation write. |
| CSV rows and printable card | Existing `DraftResult`/`DraftHistoryEntry` | Browser-only serialization/rendering; no HTTP media-type addition. |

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

Every key is required in create/update requests. Every value must be a JSON integer from 1 through 10 inclusive. The redesign renders these as STR, SPD, STA, DRI, SHO, PAS, INT, DEF, GK without changing their JSON keys.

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

Used by Player Pool, shared player counts/statistics, pre-draft forecast, and the current side of the rating snapshot modal. `overall` is server-calculated and never a PlayerInput field.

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

`name` is required and must be non-blank after trimming. The server stores and returns the trimmed name. Duplicate names are allowed. `id`, `overall`, PL-###, seed, and display metadata are not accepted input fields. Create/edit drawers perform client validation first but submit this unchanged shape.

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

Every value is copied from generation time. `playerId` is a logical original-player identifier, not a directive to join current player data. Historical tables, frozen formula, team aggregates, and CSV use these values even when a current Player differs.

### HistoryPlayer

A compact snapshot identity used in history lists:

```json
{
  "playerId": "6a67b9b2-489f-4e43-a391-9c84ea7d8b0f",
  "name": "Alex",
  "overall": 6.5
}
```

History cards and Quick View can use this shape for names, counts, and totals. The rating modal requires full attributes from the detail endpoint instead of attempting to expand this compact shape.

### Team

```json
{
  "id": "b53a28de-b4a8-45a7-8984-f0d5a44178ce",
  "number": 1,
  "totalStrength": 20.5,
  "players": ["SnapshotPlayer objects"]
}
```

For history-list entries, `players` contains `HistoryPlayer` objects instead. Team numbers are consecutive and one-based. `totalStrength` is the sum of returned players' `overall` values. The client maps `number` to fixed team identity, for example number 1 to `TEAM A — TITANS`, without changing this response.

### DraftResult

```json
{
  "id": "54d9c44b-b3a9-4386-9ae6-01db6b7a1db9",
  "createdAt": "2026-12-15T12:34:56.123Z",
  "teamCount": 3,
  "teams": ["Team objects with SnapshotPlayer members"]
}
```

Consumed by generated result, snapshot detail, historical roster, rating modal, CSV/clipboard export, and print. There is no title, variance, seed, team-name, or rating-band property; all are derived without modifying saved values.

### DraftHistoryEntry

```json
{
  "id": "54d9c44b-b3a9-4386-9ae6-01db6b7a1db9",
  "createdAt": "2026-12-15T12:34:56.123Z",
  "teamCount": 3,
  "teams": ["Team objects with HistoryPlayer members"]
}
```

Provides timestamps, memberships, and totals for history cards, title numbering, Current Session, Quick View bars, Last Generated, and shell DRAFT date. Detail supplies all nine snapshot attributes.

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

For attribute fields, the shipped server string remains exactly `<name> must be an integer between 1 and 10.` Client-side design copy is `Value must be an integer between 1 and 10` under FR-013. The drawer maps `attributes.<name>` to that canonical display sentence and names the attribute in `Cannot Save Player`; it does not alter the envelope or misrepresent the raw server string.

## Endpoints

### Create player

**`POST /players`**

Creates one player in the single shared pool. Consumed by `Save Player` in the create drawer (US2; FR-011/FR-013). Manual single-player entry only; no bulk endpoint exists.

**Request**: `PlayerInput`

**Success**: `201 Created`, body is the created `Player`, including server UUID and calculated overall. `Location` is not required because there is no separate player-detail endpoint. On success the drawer closes and shared players are refreshed so PL mappings, roster seeds, stats, and badges recompute from canonical data.

**Errors**:
- `400 VALIDATION_ERROR`: Missing/blank name or any missing, non-integer, or out-of-range attribute. No player is saved. Client maps field paths to design copy while preserving the error code/general message.
- `400 INVALID_JSON`: Malformed JSON, unknown field, or invalid content shape.
- `500 INTERNAL_ERROR`: Unexpected server failure; drawer remains open with entered values.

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

The same server message applies when the value is missing, fractional, a string, below 1, or above 10. Multiple invalid attributes may be returned together. Normal redesigned UI catches these locally before submission and shows `Value must be an integer between 1 and 10`.

### Update player

**`PUT /players/{playerId}`**

Fully replaces editable name and attributes of the selected current player. Consumed by `Save Changes` in the edit drawer (FR-012–FR-014). UUID is unchanged and overall is recalculated by the backend. No existing draft is modified.

**Path parameter**: `playerId` — UUID, never PL-###.

**Request**: `PlayerInput`; all nine attributes remain required.

**Success**: `200 OK`, body is the updated `Player`. Shared current-pool data refreshes; old history responses remain frozen.

**Errors**:
- `400 VALIDATION_ERROR`: Same validation behavior as create; existing values remain unchanged and drawer stays open.
- `400 INVALID_JSON`: Malformed or unsupported body.
- `400 INVALID_ID`: Path value is not a UUID.
- `404 NOT_FOUND`: No current player has that UUID.
- `500 INTERNAL_ERROR`: Unexpected server failure.

### List players

**`GET /players`**

Returns the complete shared pool for Player Pool, shell player badges, history Active Player Pool, Draft Builder configuration/forecast, and fresh current values in the rating modal (FR-003–FR-011, FR-015/FR-016, FR-024, FR-031).

**Success**: `200 OK`

```json
{
  "players": ["Player objects"]
}
```

An empty pool returns `{"players":[]}`. There are no filters or pagination parameters in v1. Search, seed filter, weighted sort, PL-### mapping, statistics, and roster seeds are all client-side over this complete list. Response order is `id ASC` and supplies canonical PL roster order.

**Errors**: `500 INTERNAL_ERROR`. Before first success counts are unavailable; refresh failure does not replace good data with an empty pool.

### Get default team count

**`GET /settings/team-count`**

Reads the application default for the Draft Configuration card and Default pill (FR-015).

**Success**: `200 OK`

```json
{
  "teamCount": 3
}
```

The initial value is 3, including when the pool has fewer than three players. The client separately bounds its effective generation count to `2..currentPlayerCount` and labels an out-of-range saved default unavailable rather than silently changing it.

**Errors**: `500 INTERNAL_ERROR`.

### Set default team count

**`PUT /settings/team-count`**

Changes the application-owned default used when generation omits `teamCount`. This existing route remains available for explicit default-setting behavior; generation/regeneration override does not implicitly call it.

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

**Validation**: `teamCount` must be an integer from 2 through current player count inclusive. Invalid writes leave previous default unchanged. Migration-provided initial value 3 is not retroactively invalid merely because current pool is smaller; the UI handles its temporary unavailability locally.

**Errors**:
- `400 INVALID_TEAM_COUNT`: Count fails the dynamic valid range.
- `400 INSUFFICIENT_PLAYERS`: Fewer than two players exist.
- `400 INVALID_JSON`: Missing, malformed, fractional, or otherwise unsupported body value. A numeric `teamCount` with wrong integer/range uses `INVALID_TEAM_COUNT`.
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

Sorts and seeds current shared pool, assigns teams deterministically, snapshots every player, and atomically saves result. Consumed by Generate Fair Seeded Teams and Re-Generate (k Teams) (FR-015–FR-023).

**Request**: Empty body or:

```json
{
  "teamCount": 3
}
```

- Redesigned generation normally supplies the validated local effective `teamCount` explicitly.
- If present, it is count for this generation only and does not change saved default.
- If absent, including `{}`, persisted default is used.
- `null`, strings, and fractional numbers are invalid.
- Valid range is `2..currentPlayerCount`. With fewer than two players, no count is valid.

**Success**: `201 Created`, body is complete `DraftResult` with full `SnapshotPlayer` members and team totals. `createdAt` is generation timestamp. Client shows dismissible success banner, derived team identities/metrics, export/print actions, and refreshes history count/cards. Every success is a new history entry, including regeneration with unchanged pool/count.

**Errors**:
- `400 INVALID_TEAM_COUNT`: Invalid integer/range; dynamic range reflects current pool.
- `400 INSUFFICIENT_PLAYERS`: Fewer than two players exist, message `At least 2 players are required to generate teams.`
- `400 INVALID_JSON`: Malformed JSON, unknown field, or non-numeric JSON type.
- `500 INTERNAL_ERROR`: Unexpected server/database failure. Any transaction is rolled back; no partial draft is visible. Client retains previous visible result and adds no history item.

Deterministic response guarantees for unchanged pool and count:
- Player processing order is overall descending, canonical player UUID ascending.
- Every complete seed contributes one player to every team.
- Remainder players go one each to teams `1..r`.
- Team numbers, memberships, and sizes are identical across repeated generations. Draft UUID/timestamp are new because each generation is a new history entry.

### List draft history

**`GET /drafts`**

Returns every saved generation newest first. Consumed by shell history badge and DRAFT date, Draft History stats/cards/Quick View, chronological Draft Result #NNN titles, and Current Session suffix (FR-003/FR-004, FR-024–FR-026, FR-032).

**Success**: `200 OK`

```json
{
  "drafts": ["DraftHistoryEntry objects"]
}
```

No drafts returns `{"drafts":[]}`. Pagination is not included in v1. Empty history disables export and selection. Client derives title numbers by sorting a copy oldest first with `createdAt ASC, id ASC`; it does not reverse title numbering after each generation. Total pool strength is sum of each entry's team strengths.

**Errors**: `500 INTERNAL_ERROR`.

### Get saved draft result

**`GET /drafts/{draftId}`**

Returns one immutable result with all snapshot attributes, overalls, memberships, and team totals exactly as generated. Consumed by snapshot detail, Historical Player Roster Snapshot, rating modal frozen content, CSV/clipboard, Print Teams where opened from history, and Print Historical Card (FR-027–FR-033).

**Path parameter**: `draftId` — UUID, never Draft Result #NNN.

**Success**: `200 OK`, body is complete `DraftResult`.

The client derives gold-banner title, stats, variance, team names, rating bands, weighted sums, and export rows. A separate fresh `GET /players` is permitted only for modal current-rating comparison; it never changes this result's frozen values.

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

| Status | Meaning and redesign handling |
|---|---|
| `200` | Successful read, player update, or settings update; replace relevant canonical data and recompute derived UI. |
| `201` | Player or immutable draft created; close drawer or show new result, then refresh canonical collections. |
| `400` | Invalid JSON, identifier, field value, team count, or insufficient pool; show mapped local/global error without mutation. |
| `404` | Player or draft UUID does not identify existing resource; keep drawer/detail error explicit. |
| `405` | Method not supported for path; no redesigned control issues unsupported methods. |
| `413` | JSON request exceeds existing server body-size limit; show general request error. |
| `415` | Request body does not use `application/json`; existing typed client prevents normal occurrence. |
| `500` | Unexpected failure with generic `INTERNAL_ERROR`; retain last good data where available and offer retry. |

## Out-of-scope routes and behavior

- No login, logout, account, organizer, or player-pool routes.
- No player deletion, bulk import, pagination, or server-side roster search/filter/sort route.
- No endpoint for PL-###, roster seeds, team names, team colors, draft titles, Current Session, rating bands, variance, or presentation statistics.
- No draft title editing, draft update, regeneration-in-place, or deletion. Every regeneration is another `POST /drafts`.
- No player edit-history/audit timeline and no current-player values embedded into snapshot responses.
- No server CSV, clipboard, PDF, or print endpoint. Browser export and print consume existing JSON only.
- No per-player draft selection route or selected-player IDs in generation; all current pool players participate.
- No team editing, match scheduling, competition management, mobile-specific API, or backend validation-message change.
