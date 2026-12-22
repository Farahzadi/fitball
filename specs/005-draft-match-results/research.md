# Research: Match Results for Draft Sessions

**Feature**: [spec.md](spec.md) · **Plan**: [plan.md](plan.md)

The stack is unchanged from features 001–004 (Go + chi + PostgreSQL backend, SolidJS SPA), so there were no technology unknowns. The decisions below settle how matches fit into the existing draft model and API.

## R1. API shape: nested match resource vs. embedding in the draft

- **Decision**: A new nested resource, `/api/v1/drafts/{draftId}/matches` (list, create), and `/api/v1/drafts/{draftId}/matches/{matchId}` (replace, delete). `GET /drafts` and `GET /drafts/{id}` are **unchanged**.
- **Rationale**: FR-010a forbids results on history cards, so the list endpoint must not grow. Keeping the draft payload immutable matches FR-009 (matches never change the draft). The detail page loads the draft and its matches in parallel.
- **Alternatives considered**: Embedding `matches` in `GET /drafts/{id}` would mean one request, but it mixes mutable data into an immutable snapshot and complicates the save/read code in `store/drafts.go`. A top-level `/matches?draftId=` would lose the natural 404 on an unknown draft.

## R2. Where standings and top scorers are computed

- **Decision**: In a pure Go domain function, `domain.SummarizeMatches(teams, players, matches)`, which returns standings, highlights and top scorers. Every match endpoint (GET, POST, PUT, DELETE) returns the full **MatchSession**: matches, standings and top scorers.
- **Rationale**: One tested implementation of the ranking and tie rules (FR-011–FR-015, FR-020) backs SC-003. The UI replaces its state with each response, so standings update right after any change (FR-014) with no client-side recomputation that could drift. At 50 matches the payload is a few KB (SC-006).
- **Alternatives considered**: Computing in the frontend would avoid a round trip, but the rules would live in two languages or only in the untested-by-Go path. A separate `/standings` endpoint would need an extra request after each mutation.

## R3. Match order and numbering

- **Decision**: `matches.seq bigint GENERATED ALWAYS AS IDENTITY` fixes the logging order. The match `number` is **not stored**. It is the 1-based position in `ORDER BY seq` at read time. `logged_at timestamptz` is kept for reference (Assumptions).
- **Rationale**: Deleting a match renumbers the rest automatically (FR-007). Editing never moves a match. Two concurrent creates both get distinct `seq` values and are both kept (edge case).
- **Alternatives considered**: A stored `number` column would need a renumbering UPDATE on every delete, and concurrent inserts would race on it. Ordering by `logged_at` alone can tie at equal timestamps.

## R4. Keeping a match's teams inside its draft

- **Decision**: `matches` holds `team_a_id` and `team_b_id`, each with a composite FK `(team_x_id, draft_result_id) → teams (id, draft_result_id)`, which reuses the existing `UNIQUE (id, draft_result_id)`. A `CHECK (team_a_id <> team_b_id)` and `CHECK (score BETWEEN 0 AND 99)` back FR-002/FR-003. `ON DELETE CASCADE` from `draft_results`.
- **Rationale**: The database itself guarantees FR-003, even if a handler bug slipped through. The domain layer still validates first, so the user gets field-level messages instead of constraint errors.
- **Alternatives considered**: A `match_sides` child table (one row per side) is more normalized, but "exactly two sides, different teams" then needs triggers.

## R5. Storing goal scorers

- **Decision**: `match_goals (match_id, side smallint CHECK (side IN (1, 2)), draft_player_id, goals smallint CHECK (goals BETWEEN 1 AND 99))`, with `PRIMARY KEY (match_id, draft_player_id)` and FK `(draft_player_id, draft_result_id) → draft_players (id, draft_result_id)`. The API identifies scorers by `playerId`, which is unique within a draft per `UNIQUE (draft_result_id, player_id)`.
- **Rationale**:
  - `side` instead of a team id means a goal can only ever belong to one of the match's two teams, so no trigger is needed.
  - The primary key enforces "a player scores for only one side per match" (FR-019, US3-8).
  - Referencing the draft snapshot row restricts scorers to players in this draft (no guests, FR-019). It also keeps the saved name even after the player is renamed or changed in the pool (FR-021).
  - "Assigned goals ≤ team score" (FR-017) crosses rows, so the domain layer validates it before the write, inside the same transaction.
- **Alternatives considered**: Referencing `players.id` would break FR-021 and allow guests. One row per goal (no `goals` count) inflates rows and makes the "2 goals" stepper UI map awkwardly. A DB trigger for the sum rule adds hidden logic for a rule the domain layer already enforces.

## R6. Edit and delete semantics, and concurrency

- **Decision**: `PUT …/matches/{matchId}` replaces the whole match (teams, scores, scorers) in one transaction: update the row, delete its goals, insert the new goals. `DELETE` removes it (goals cascade). Both return the updated MatchSession with `200`. A missing match returns `404 MATCH_NOT_FOUND`. Concurrent edits are last-write-wins.
- **Rationale**: The form always submits a complete record (FR-001a: no partial or live state), so full replacement is simplest and atomic (no half-saved match). With a single organizer role and no permissions, optimistic locking adds a lot of complexity for very little benefit.
- **Alternatives considered**: PATCH with per-field merges. Version columns with `409` on conflict.

## R7. Validation and error mapping

- **Decision**: Use the existing error envelope. Strict JSON integers reuse `strictJSONInteger`, so `1.5`, `"3"` and `null` are rejected. All rule failures are `400 VALIDATION_ERROR` with field paths such as `sides[1].score`, `sides[0].teamId` and `sides[0].scorers[2].playerId`, and spec wording ("A match needs two different teams.", "Assigned goals cannot exceed the team's score.", "A player can only score for one side in a match."). An unknown draft returns `404 NOT_FOUND`. A malformed id returns `400 INVALID_ID`, as in `getDraft`.
- **Rationale**: This matches how the frontend already maps `fieldErrors` onto form fields (`ApiClientError.fieldErrors`). FR-002 asks for field-level messages.
- **Alternatives considered**: Dedicated codes per rule. None of them would drive different client behavior.

## R8. Ranking and tie display

- **Decision**: Standings are ordered by wins desc, then goal difference desc, then goals for desc, then team number asc for a stable display. `position` uses standard competition ranking (1, 1, 3), and teams equal on all three keys share it (FR-013). Top scorers are ordered by goals desc, then name asc, with the same shared-position rule (FR-020). "Most wins" and "Most losses" list every team at the max count, and are empty when that max is 0 (FR-012, US2-4/5).
- **Rationale**: These rules are fully determined by the spec. The team-number tiebreak only affects order on screen, not position.

## R9. Frontend structure and mobile entry speed

- **Decision**:
  - A new `MatchesSection` on `DraftResultPage` contains three parts: the match list, a standings table with highlight chips, and a top scorers list.
  - Matches are added and edited in a `MatchForm` inside the existing `BottomSheet` on mobile and a centered dialog on desktop.
  - Scores use numeric inputs with `inputmode="numeric"` and ± steppers.
  - The team pickers are pre-filled when the draft has 2 teams.
  - Scorers are collapsed behind "Add scorers". The picker lists the side's own drafted players first, then "Other teams". Each scorer has a goals stepper.
  - The list stays in played order, and the "Add match" button sits at the top of the section. When there are more than 10 matches, only the last 10 show, with a "Show all N matches" toggle.
  - State lives in a page-local signal holding the latest MatchSession, with no global store.
  - Matches are not available on `GeneratePage` (FR-010).
- **Rationale**: Steppers and pre-filled teams keep a no-scorer entry to a few taps (SC-001 < 20 s, SC-002 < 60 s). The latest matches stay within reach in long sessions (edge case). Reusing `BottomSheet` keeps the feature 004 responsive patterns.
- **Alternatives considered**: Newest-first ordering, which conflicts with "in the order they were played". A separate matches route, which adds a navigation step and conflicts with SC-004's "open the saved draft".
