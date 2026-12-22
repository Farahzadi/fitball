# REST API Contract Delta: Match Results for Draft Sessions

**Base path**: `/api/v1`. **Baseline**: `specs/001-football-draft-teams/contracts/api.md` plus `specs/003-randomized-pool-draft/contracts/api.md`. The conventions, error envelope, strict JSON decoding (unknown fields rejected, `Content-Type: application/json`) and status codes there still apply.

## Summary of changes

| Route | Change |
|---|---|
| `GET /drafts/{draftId}/matches` | **New.** Returns the session's matches, standings and top scorers. |
| `POST /drafts/{draftId}/matches` | **New.** Logs a finished match. |
| `PUT /drafts/{draftId}/matches/{matchId}` | **New.** Replaces a match's teams, scores and scorers. |
| `DELETE /drafts/{draftId}/matches/{matchId}` | **New.** Deletes a match. |
| `GET /drafts`, `GET /drafts/{id}`, `POST /drafts`, preview, players, settings | **Unchanged** (FR-009, FR-010a). |

## Schemas

### MatchInput (request body for POST and PUT)

```json
{
  "sides": [
    {
      "teamId": "<team uuid from DraftResult.teams[].id>",
      "score": 3,
      "scorers": [
        { "playerId": "<pool player uuid in this draft>", "goals": 2 },
        { "playerId": "<uuid>", "goals": 1 }
      ]
    },
    { "teamId": "<uuid>", "score": 1, "scorers": [] }
  ]
}
```

- `sides` (required): exactly 2 items. The order is kept: `sides[0]` is stored as team A.
- `teamId` and `score` (required): `score` is a JSON integer from 0 to 99.
- `scorers` (optional, defaults to `[]`): each `goals` is a JSON integer from 1 to 99.
- The validation rules and messages are those in [data-model.md](../data-model.md#validation-rules-domain-layer-backendinternaldomainmatchgo).

### Match

```json
{
  "id": "<uuid>",
  "number": 2,
  "loggedAt": "2026-12-20T19:41:07.120Z",
  "outcome": "a",
  "sides": [
    {
      "teamId": "<uuid>",
      "teamNumber": 1,
      "score": 3,
      "unknownGoals": 0,
      "scorers": [
        { "playerId": "<uuid>", "name": "Alex", "draftedTeamNumber": 3, "goals": 2 }
      ]
    },
    { "teamId": "<uuid>", "teamNumber": 2, "score": 1, "unknownGoals": 1, "scorers": [] }
  ]
}
```

- `outcome` is `"a"` (the `sides[0]` team won), `"b"` (the `sides[1]` team won) or `"draw"`.
- `draftedTeamNumber` lets the UI mark players who scored for a team other than the one they were drafted into (US3-7).
- `name` is the snapshot name from the saved draft (FR-021).

### MatchSession (response body for every match endpoint)

```json
{
  "draftId": "<uuid>",
  "matches": ["Match objects, ordered by number ascending"],
  "standings": [
    { "teamId": "<uuid>", "teamNumber": 1, "position": 1, "played": 2, "won": 2, "drawn": 0, "lost": 0, "goalsFor": 7, "goalsAgainst": 1, "goalDifference": 6 }
  ],
  "mostWins": ["<teamId>"],
  "mostLosses": ["<teamId>", "<teamId>"],
  "topScorers": [
    { "playerId": "<uuid>", "name": "Alex", "goals": 2, "position": 1 }
  ]
}
```

- `standings` lists every team in the draft, in ranking order (FR-011, FR-013).
- `mostWins` and `mostLosses` are empty when the maximum is 0 (FR-012).
- `topScorers` is empty when no scorers are recorded (FR-020).

## `GET /drafts/{draftId}/matches`

**200 OK**: returns a `MatchSession`. A draft with no matches has `matches: []`, standings with all zeros, and empty highlights and scorers.

## `POST /drafts/{draftId}/matches`

**201 Created**: returns a `MatchSession` that includes the new match as the last entry. Nothing is written on any error.

## `PUT /drafts/{draftId}/matches/{matchId}`

Fully replaces the match in one transaction. Its `number` and `loggedAt` are unchanged. **200 OK** returns a `MatchSession`.

## `DELETE /drafts/{draftId}/matches/{matchId}`

Deletes the match and its goal records. **200 OK** returns a `MatchSession` with the remaining matches renumbered.

## Errors

| Status | Code | When |
|---|---|---|
| 400 | `INVALID_ID` | `draftId` or `matchId` is not a canonical UUID. |
| 400 | `INVALID_JSON` | Malformed body, missing `sides`, unknown fields, or non-integer `score` or `goals` (e.g. `1.5`, `"3"`). |
| 400 | `VALIDATION_ERROR` | Any rule in the data model's validation table. `fields[]` names every failing path. |
| 404 | `NOT_FOUND` | The draft does not exist. |
| 404 | `MATCH_NOT_FOUND` | The match does not exist in this draft (it was deleted, or belongs to another draft). |
| 415 | `UNSUPPORTED_MEDIA_TYPE` | As in the baseline. |
| 500 | `INTERNAL_ERROR` | Unexpected failure. The transaction is rolled back. |

## Frontend client surface (`frontend/src/api/client.ts`)

```ts
getMatchSession(draftId: string): Promise<MatchSession>
createMatch(draftId: string, input: MatchInput): Promise<MatchSession>
updateMatch(draftId: string, matchId: string, input: MatchInput): Promise<MatchSession>
deleteMatch(draftId: string, matchId: string): Promise<MatchSession>
```

New types in `frontend/src/types.ts`: `MatchInput`, `MatchSideInput`, `ScorerInput`, `Match`, `MatchSide`, `MatchScorer`, `StandingRow`, `TopScorer`, `MatchSession`.
