---

description: "Task list for Match Results for Draft Sessions"
---

# Tasks: Match Results for Draft Sessions

**Input**: Design documents from `/specs/005-draft-match-results/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/api.md, quickstart.md

**Tests**: Included. plan.md (Technical Context → Testing) and quickstart.md (Automated checks) ask for Go domain, contract and integration tests and Vitest component tests. Within each story, write the tests first and confirm they fail before implementing.

**Organization**: Tasks are grouped by user story, so each story can be built and tested on its own.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies on incomplete tasks)
- **[Story]**: The user story the task belongs to (US1, US2, US3)
- Paths are relative to the repository root (web app layout: `backend/`, `frontend/src/`)

## Conventions used below

- "Session" means the **MatchSession** response from contracts/api.md. Every match endpoint returns it, and the frontend replaces its page-local signal with each response (research.md R2, R9).
- Field constraints come from `data-model.md`. Tasks cite them as `data-model.md` *Entity.field* (for example `data-model.md` Match.team_a_score) and do not repeat them.
- The API's scorer `playerId` is the pool player id (`SnapshotPlayer.PlayerID`). The store maps it to `draft_players.id` through `UNIQUE (draft_result_id, player_id)` (research.md R5).

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Add the schema. Nothing else in the stack changes (no new packages).

- [X] T001 Create goose migration `backend/migrations/00004_draft_matches.sql`:
  - **Up** creates `matches` with every column, check, FK, `UNIQUE (id, draft_result_id)` and the `(draft_result_id, seq)` index from `data-model.md` Match.id, Match.draft_result_id, Match.seq, Match.team_a_id, Match.team_a_score, Match.team_b_id, Match.team_b_score, Match.logged_at, Match.updated_at.
  - **Up** also creates `match_goals` from `data-model.md` Goal Record.match_id, Goal Record.draft_result_id, Goal Record.side, Goal Record.draft_player_id, Goal Record.goals, with `PRIMARY KEY (match_id, draft_player_id)`.
  - **Down** drops `match_goals`, then `matches`.
  - `backend/migrations/migrations.go` already embeds `*.sql`, so it needs no change.
- [X] T002 Run `mise run migrate` (applies `backend/migrations/00004_draft_matches.sql`) against the dev database and a fresh `TEST_DATABASE_URL` database, and confirm the migration applies and rolls back cleanly (`goose down` then `goose up`).

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Shared types, store and API wiring, and the client functions that every story builds on.

**⚠️ CRITICAL**: No user story work can begin until this phase is complete.

- [X] T003 [P] Create `backend/internal/domain/match.go` with these types and the JSON tags from contracts/api.md:
  - Input types: `MatchInput{Sides []MatchSideInput}`, `MatchSideInput{TeamID, Score, Scorers []ScorerInput}`, `ScorerInput{PlayerID, Goals}`.
  - Output types: `Match{ID, Number, LoggedAt, Outcome, Sides [2]MatchSide}`, `MatchSide{TeamID, TeamNumber, Score, UnknownGoals, Scorers []MatchScorer}`, `MatchScorer{PlayerID, Name, DraftedTeamNumber, Goals}`, `StandingRow`, `TopScorer`, `MatchSession{DraftID, Matches, Standings, MostWins, MostLosses, TopScorers}`.
  - Add a constructor or a `MarshalJSON` so that empty slices encode as `[]`, never `null`.
  - Add the outcome constants `"a"`, `"b"` and `"draw"`.
- [X] T004 [P] Add `MatchInput`, `MatchSideInput`, `ScorerInput`, `Match`, `MatchSide`, `MatchScorer`, `StandingRow`, `TopScorer` and `MatchSession` (with `MatchOutcome = "a" | "b" | "draw"`) to `frontend/src/types.ts`, matching the contracts/api.md schemas field for field.
- [X] T005 Create `backend/internal/store/matches.go` with:
  - `var ErrMatchNotFound = errors.New("match not found")`.
  - The method signatures `ListMatches(ctx, draftID) ([]domain.Match, error)`, `CreateMatch(ctx, draftID, input domain.MatchInput) error`, `ReplaceMatch(ctx, draftID, matchID, input) error` and `DeleteMatch(ctx, draftID, matchID) error`. Their bodies return `errors.ErrUnsupported` until US1.
  - Every method returns `ErrDraftNotFound` for an unknown draft. `ReplaceMatch` and `DeleteMatch` return `ErrMatchNotFound` for a match that is missing or belongs to another draft. (Depends on T003.)
- [X] T006 Create `backend/internal/httpapi/matches.go` with a `matchStore` interface: the four T005 methods plus `GetDraft`. Then, in `backend/internal/httpapi/router.go`:
  - Add a `matches matchStore` field to `API`.
  - Set it in `newRouter` with the same type-assertion pattern used for `draftStore`.
  - Add a `writeMatchSession(w, status, draft, matches)` helper in `matches.go` that calls `domain.SummarizeMatches` (T003 declares it, US1 implements it). (Depends on T005.)
- [X] T007 [P] In `frontend/src/api/client.ts`, add `getMatchSession`, `createMatch`, `updateMatch` and `deleteMatch` with the signatures from contracts/api.md (`GET`/`POST /drafts/{draftId}/matches`, `PUT`/`DELETE /drafts/{draftId}/matches/{matchId}`, all returning `MatchSession`). Add request URL, method, body and `ApiClientError.fieldErrors` tests in `frontend/src/api/client.test.ts`. (Depends on T004.)

**Checkpoint**: The schema exists, the types compile and the store and API are wired. User story work can begin.

---

## Phase 3: User Story 1 - Log Matches and Scores for a Draft Session (Priority: P1) 🎯 MVP

**Goal**: On a saved draft, the organizer can add, list, edit and delete finished matches (two teams and a final score). The matches appear in logging order, numbered from 1, with a win or draw outcome, and are still there after a reload.

**Independent Test**:
1. Open a saved 3-team draft and log Team 1 3–1 Team 2, Team 2 2–2 Team 3, Team 3 0–4 Team 1.
2. Reload the app. Matches 1–3 show in order with the right scores, winners marked, and Match 2 shown as a draw.
3. Delete Match 1. The other two become Match 1 and Match 2 (quickstart.md scenarios 1–5, 9, 11, 13).

### Tests for User Story 1 ⚠️

> Write these first and confirm they fail before implementing.

- [X] T008 [P] [US1] Table-driven `ValidateMatch` tests in `backend/internal/domain/match_test.go`. Assert the exact field path and message from the data-model.md validation table for each case:
  - The number of sides is not 2.
  - A `teamId` is not in the draft.
  - The same team is on both sides.
  - Scores of -1 and 100.
  - Several failures at once are all reported.

  Also test `SummarizeMatches` match derivation: `Number` is the position from 1, `Outcome` is `a`, `b` or `draw` per `data-model.md` Match (Derived: outcome), and `UnknownGoals` equals the score when there are no scorers.
- [X] T009 [P] [US1] Contract tests in `backend/internal/httpapi/matches_test.go`, using a fake `matchStore` with the real domain, for all four routes:
  - Success statuses: 201 on POST, 200 on GET, PUT and DELETE, each returning a Session body with `[]` (not `null`) collections.
  - `400 INVALID_ID` for a non-canonical `draftId` or `matchId`.
  - `400 INVALID_JSON` for `score` values `1.5`, `"3"` and `null`, a missing `sides`, and unknown fields.
  - `400 VALIDATION_ERROR` with `fields[]` paths.
  - `404 NOT_FOUND` for an unknown draft and `404 MATCH_NOT_FOUND` for an unknown match.
  - `415` without `Content-Type: application/json`.
  - The `GET /drafts` and `GET /drafts/{id}` bodies are unchanged (FR-009, FR-010a).
- [X] T010 [P] [US1] PostgreSQL integration tests in `backend/internal/store/matches_test.go`. Skip them when `TEST_DATABASE_URL` is unset, following the pattern in `players_test.go`. Cover:
  - Numbering follows `seq`, and a delete renumbers the rest.
  - `ReplaceMatch` keeps `Number` and `LoggedAt` and advances `updated_at`.
  - A failure forced mid-replace leaves the old match intact.
  - Deleting the draft cascades to its matches.
  - Raw inserts that break `data-model.md` Match.team_a_id / Match.team_b_id (a team from another draft, the same team twice) or Match.team_a_score (100) are rejected by the DB.
  - Two concurrent `CreateMatch` calls are both stored.
  - `ErrMatchNotFound` is returned for a match from another draft.
  - The draft's teams and players are unchanged after match writes (FR-009).
- [X] T011 [P] [US1] Tests for outcome labels ("Team 1 won", "Draw") and client-side pre-validation of teams and scores (same messages as the data-model.md validation table) in `frontend/src/presentation/matches.test.ts`.
- [X] T012 [P] [US1] Component tests in `frontend/src/components/MatchForm.test.tsx`:
  - The two team pickers list the draft's teams and are pre-filled for a 2-team draft.
  - Choosing the same team for both sides blocks saving with "A match needs two different teams."
  - Score fields with ± steppers use `inputmode="numeric"`, and empty, -1 and 100 are blocked with inline messages.
  - Server `fieldErrors` are mapped onto the fields.
  - On a network error the form keeps its values and shows an error.
- [X] T013 [P] [US1] Component tests in `frontend/src/components/MatchesSection.test.tsx`:
  - The empty state shows with an "Add match" action.
  - Matches render in order as "Match N" with the score and a winner or draw marker.
  - With more than 10 matches only the last 10 show, plus a "Show all N matches" toggle.
  - Edit opens the form pre-filled.
  - Delete asks for confirmation, then shows the Session the API returns.
- [X] T014 [P] [US1] In `frontend/src/pages/DraftResultPage.test.tsx`, test that the page calls `getMatchSession` alongside `getDraftResult`, renders the Matches section below the teams, and replaces the shown session after create, update and delete.

### Implementation for User Story 1

- [X] T015 [US1] In `backend/internal/domain/match.go`, implement `ValidateMatch(draft DraftResult, input MatchInput) []FieldError` for the sides, team and score rules in the data-model.md validation table (`data-model.md` Match.team_a_id, Match.team_b_id, Match.team_a_score, Match.team_b_score). It reports every failure and does not stop at the first. (Makes T008's validation cases pass.)
- [X] T016 [US1] In `backend/internal/domain/match.go`, implement `SummarizeMatches(draft DraftResult, matches []Match) MatchSession`. It:
  - Sets each match's `Number` from its 1-based position (`data-model.md` Match, Derived: number).
  - Sets `Outcome`, each side's `TeamNumber` from the draft, and `UnknownGoals` as the score minus the side's scorer goals (`data-model.md` Match, Derived: outcome and unknownGoals).
  - Returns `Standings`, `MostWins`, `MostLosses` and `TopScorers` as empty slices for now. US2 and US3 fill them.
- [X] T017 [US1] In `backend/internal/store/matches.go`, implement `ListMatches`. Check the draft exists (`ErrDraftNotFound`), then select the draft's matches `ORDER BY seq` (`data-model.md` Match.seq), mapping `team_a_*` to `Sides[0]` and `team_b_*` to `Sides[1]`, with `Scorers` set to `[]`.
- [X] T018 [US1] In `backend/internal/store/matches.go`, implement `CreateMatch`, `ReplaceMatch` and `DeleteMatch` inside `postgres.WithTx`:
  - `CreateMatch` inserts with `sides[0]` as team A.
  - `ReplaceMatch` updates the teams and scores, sets `updated_at = now()` and never touches `seq` or `logged_at` (`data-model.md` Match.seq, Match.logged_at, Match.updated_at).
  - `DeleteMatch` deletes the row (goals cascade).
  - All three scope `WHERE id = $1 AND draft_result_id = $2` and return `ErrMatchNotFound` when no row is affected. (Depends on T017.)
- [X] T019 [US1] In `backend/internal/httpapi/matches.go`, implement `decodeMatchInput`:
  - Use strict decoding (unknown fields rejected) and `strictJSONInteger` for `score`. `1.5`, `"3"`, `null` and a missing value all give `INVALID_JSON`.
  - Require `sides`, and accept an optional `scorers` array that defaults to `[]`.
- [X] T020 [US1] In `backend/internal/httpapi/matches.go`, implement the `listMatches`, `createMatch`, `replaceMatch` and `deleteMatch` handlers. Each one:
  - Checks the canonical UUIDs (`INVALID_ID`).
  - Calls `GetDraft` (`404 NOT_FOUND`).
  - Decodes the body and runs `domain.ValidateMatch` (`400 VALIDATION_ERROR` with every field).
  - Calls the store write (`404 MATCH_NOT_FOUND` on `store.ErrMatchNotFound`, `500` otherwise).
  - Calls `ListMatches` and `writeMatchSession` (201 for create, 200 for the rest). (Depends on T016–T019.)
- [X] T021 [US1] Register `router.Route("/{draftId}/matches", ...)` in `registerDraftRoutes` in `backend/internal/httpapi/router.go`, with `GET /`, `POST /`, `PUT /{matchId}` and `DELETE /{matchId}`. The existing draft routes stay unchanged. (Depends on T020; T009 should now pass.)
- [X] T022 [P] [US1] In `frontend/src/presentation/matches.ts`, implement `outcomeLabel(match)`, `teamLabel(teamNumber)` and `validateMatchInput(input, draft)`, which returns field-path errors that mirror the backend for the teams and scores. (Makes T011 pass.)
- [X] T023 [US1] Create `frontend/src/components/MatchForm.tsx`:
  - Two team pickers, pre-filled when `draft.teams.length === 2`.
  - Score inputs with `inputmode="numeric"` and ± steppers clamped to 0–99.
  - Pre-validation via `validateMatchInput` before submit.
  - Server `fieldErrors` mapped inline.
  - The entered values kept on failure.
  - Rendered in the existing `BottomSheet` on mobile and as a centered dialog on desktop (feature 004 media helper in `frontend/src/lib/media.ts`).

  (Depends on T022; makes T012 pass.)
- [X] T024 [US1] Create `frontend/src/components/MatchesSection.tsx`:
  - An "Add match" button at the top and an empty state.
  - The match list in `number` order, each match showing "Match N", both teams, the score and the outcome.
  - Only the last 10 matches shown, plus a "Show all N matches" toggle.
  - Edit and Delete actions (Delete confirms first) that call the client functions and pass the returned Session to an `onSession` callback.

  (Depends on T023; makes T013 pass.)
- [X] T025 [US1] In `frontend/src/pages/DraftResultPage.tsx`, load `getMatchSession(draftId)` in parallel with the draft, hold the result in a page-local signal, and render `<MatchesSection>` below the teams, replacing the signal from each `onSession`. A failed session load shows a retryable error without hiding the draft. (Depends on T024; makes T014 pass.)

**Checkpoint**: US1 works on its own: matches can be logged, listed, edited and deleted, and they persist. Run `mise run test` and quickstart.md scenarios 1–3, 5, 9, 11 and 13.

---

## Phase 4: User Story 2 - See Who Won the Most and Who Lost the Most (Priority: P2)

**Goal**: Each saved draft shows its own team standings (P/W/D/L/GF/GA/GD, ranked) with "Most wins" and "Most losses" highlights. The standings update right after every match change.

**Independent Test**: With the three US1 matches, the standings show:
- Team 1 first, P2 W2 D0 L0 GF7 GA1, highlighted "Most wins".
- Teams 2 and 3 both highlighted "Most losses" (1 each).

A draft with no matches shows every team with zeros, no highlights and the hint text (quickstart.md scenarios 1, 4, 5).

### Tests for User Story 2 ⚠️

- [X] T026 [P] [US2] In `backend/internal/domain/match_test.go`, add `SummarizeMatches` standings tests:
  - The US2 scenario: Team 1 is P2 W2 D0 L0 GF7 GA1, `MostWins` is [T1] and `MostLosses` is [T2, T3].
  - No matches gives all-zero rows for every team and empty highlights.
  - All draws give empty highlights.
  - A tie on wins names every tied team.
  - Shared positions follow 1, 1, 3, and equal teams display in team-number order.
  - Property-style invariants over random sessions (SC-003): Σ played = 2 × matches, Σ won = Σ lost, Σ drawn is even, and Σ goalsFor = Σ goalsAgainst = the total of all scores.
- [X] T027 [US2] In `backend/internal/httpapi/matches_test.go`, add contract cases asserting that the POST, PUT and DELETE responses carry recomputed `standings`, `mostWins` and `mostLosses` (FR-014). (Same file as T009, so not parallel.)
- [X] T028 [P] [US2] Component tests in `frontend/src/components/StandingsTable.test.tsx`:
  - Every team row shows position, P, W, D, L, GF, GA and GD.
  - The "Most wins" and "Most losses" chips name every listed team.
  - With no matches there are no chips, and the hint "Results appear once matches are logged" shows.
  - When every match is a draw there are no chips.

### Implementation for User Story 2

- [X] T029 [US2] In `backend/internal/domain/match.go`, extend `SummarizeMatches` to build the `Standings` for every team in the draft, `MostWins` and `MostLosses`. It follows the order, competition-ranking `position` and highlight rules in `data-model.md` Standings (StandingRow.position, StandingRow.won, StandingRow.lost) and research.md R8. (Makes T026 and T027 pass.)
- [X] T030 [P] [US2] Create `frontend/src/components/StandingsTable.tsx`. It renders `session.standings` as a compact table that scrolls horizontally on narrow screens, with "Most wins" and "Most losses" chips from `mostWins`/`mostLosses` (team labels via `teamLabel`) and the empty hint when `matches` is empty. (Makes T028 pass.)
- [X] T031 [US2] Render `<StandingsTable session={...}>` inside `frontend/src/components/MatchesSection.tsx`, above the match list, so it re-renders from every Session response. Add an assertion for this to `frontend/src/components/MatchesSection.test.tsx`. (Depends on T030.)

**Checkpoint**: US1 and US2 both work. The standings answer "who won the most and who lost the most" without any manual counting (SC-004).

---

## Phase 5: User Story 3 - Record Goal Scorers for a Match (Priority: P3)

**Goal**: When adding or editing a match, the organizer can optionally record which draft players scored, and how many goals each. Goals not assigned to anyone show as "Unknown scorer", and the session shows its top scorers.

**Independent Test**:
1. Log Team 1 3–1 Team 2, with 2 goals for one Team 1 player and 1 for another, and Team 2's goal unassigned.
2. The match shows both scorers and one "Unknown scorer" goal for Team 2, and Top scorers lists the 2-goal player first.
3. Assigning 4 goals to Team 1 is blocked.
4. A Team 3 drafted player can score for Team 1, but not for both sides (quickstart.md scenarios 6–8, 10).

### Tests for User Story 3 ⚠️

- [X] T032 [P] [US3] In `backend/internal/domain/match_test.go`, add scorer validation cases with the exact paths and messages from the data-model.md validation table:
  - A scorer not in the draft.
  - Goals of 0 and 100.
  - A duplicate player on one side.
  - The same player on both sides.
  - Σ goals above the score.
  - A lowered score below the assigned goals (US3-6).

  Also add `SummarizeMatches` cases: `UnknownGoals` is the score minus the assigned goals, top scorers merge one player's goals across sides and matches, and the order is goals desc then name asc with shared positions, zero-goal players omitted and an empty list when there are no scorers.
- [X] T033 [US3] In `backend/internal/httpapi/matches_test.go`, add contract cases:
  - `goals` values `1.5` and `"2"` give `INVALID_JSON`.
  - A missing `scorers` is accepted as `[]`.
  - `VALIDATION_ERROR` paths such as `sides[0].scorers[2].playerId`.
  - The Session includes `scorers[].name`, `draftedTeamNumber`, `unknownGoals` and `topScorers`.

  (Same file as T009 and T027.)
- [X] T034 [P] [US3] In `backend/internal/store/matches_test.go`, add integration cases:
  - Scorers are stored and returned with the snapshot `name` and `draftedTeamNumber`.
  - `ReplaceMatch` swaps the goal rows atomically.
  - A pool player renamed after the draft still shows the snapshot name (FR-021).
  - Raw inserts that break `data-model.md` Goal Record.draft_player_id (a player from another draft), Goal Record.side (3), Goal Record.goals (0), or the `(match_id, draft_player_id)` primary key (the same player on both sides) are rejected by the DB.
  - Deleting a match cascades to its goals.
- [X] T035 [P] [US3] In `frontend/src/presentation/matches.test.ts`, add tests for the scorer picker order (the side's own drafted players first, then an "Other teams" group, each sorted by name) and for pre-validation of the goal sum, duplicate players and the same player on both sides.
- [X] T036 [P] [US3] Component tests in `frontend/src/components/TopScorers.test.tsx`: entries are listed highest first with shared positions, and the component renders nothing when `topScorers` is empty.
- [X] T037 [US3] In `frontend/src/components/MatchForm.test.tsx`, add tests:
  - Scorers are collapsed behind "Add scorers".
  - Each side's picker lists its own players first.
  - The goals steppers work.
  - Assigning more goals than the score blocks saving with "Assigned goals cannot exceed the team's score."
  - The same player on both sides is blocked.
  - Editing a match pre-fills its scorers.
- [X] T038 [US3] In `frontend/src/components/MatchesSection.test.tsx`, add tests that a match lists its scorers with goal counts, marks a scorer whose `draftedTeamNumber` differs from the side's team, and shows "Unknown scorer ×N" when `unknownGoals > 0`. A match with no scorers shows only the score, with no warning.

### Implementation for User Story 3

- [X] T039 [US3] In `backend/internal/domain/match.go`, extend `ValidateMatch` with the scorer rules from the data-model.md validation table (`data-model.md` Goal Record.draft_player_id, Goal Record.goals, Goal Record.side). `playerId` is checked against `draft.Teams[].Players[].PlayerID`. (Makes T032's validation cases pass.)
- [X] T040 [US3] In `backend/internal/domain/match.go`, extend `SummarizeMatches` to compute `UnknownGoals` from the scorers and to build `TopScorers` per `data-model.md` Top Scorer (TopScorer.goals, TopScorer.position), using the snapshot names from the draft. (Makes T032's summary cases pass.)
- [X] T041 [US3] In `backend/internal/httpapi/matches.go`, extend `decodeMatchInput` to decode `scorers[].playerId` and `scorers[].goals`, using `strictJSONInteger` for `goals` and keeping the `[]` default. (Makes T033 pass.)
- [X] T042 [US3] In `backend/internal/store/matches.go`:
  - In `CreateMatch` and `ReplaceMatch`, inside the same transaction, resolve each scorer's `playerId` to `draft_players.id` for this draft. On replace, delete the match's existing `match_goals`, then insert one row per scorer with `side` 1 or 2 (`data-model.md` Goal Record.match_id, Goal Record.draft_result_id, Goal Record.side, Goal Record.draft_player_id, Goal Record.goals).
  - In `ListMatches`, load all of the draft's goals in one query joined to `draft_players` (for the snapshot `name` and `player_id`) and `team_players`/`teams` (for `draftedTeamNumber`), and attach them to their match sides. That makes 2 queries plus the draft read (SC-006).

  (Makes T034 pass.)
- [X] T043 [P] [US3] In `frontend/src/presentation/matches.ts`, add `scorerOptions(draft, teamId)`, which returns the own-team players and then the "Other teams" group, and extend `validateMatchInput` with the goal-sum, duplicate and both-sides rules. (Makes T035 pass.)
- [X] T044 [P] [US3] Create `frontend/src/components/TopScorers.tsx`, which renders `session.topScorers` (position, name, goals) and nothing when the list is empty. (Makes T036 pass.)
- [X] T045 [US3] In `frontend/src/components/MatchForm.tsx`, add a collapsible "Add scorers" area for each side: a player picker from `scorerOptions` (grouped, with "Other teams" labelled), a goals stepper (1–99) for each scorer row, and remove-row buttons. It is pre-filled from the match when editing, and the scorers are submitted in `MatchInput.sides[i].scorers`. (Depends on T043; makes T037 pass.)
- [X] T046 [US3] In `frontend/src/components/MatchesSection.tsx`:
  - Show each side's scorers with their goal counts, plus a "drafted into Team N" marker when `draftedTeamNumber` differs from the side's team.
  - Show "Unknown scorer ×N" when `unknownGoals > 0`.
  - Render `<TopScorers>` below the standings.

  (Depends on T044; makes T038 pass.)

**Checkpoint**: All three stories work on their own and together.

---

## Phase 6: Polish & Cross-Cutting Concerns

**Purpose**: Scope guards, quality gates and end-to-end validation.

- [X] T047 [P] In `frontend/src/components/HistoryCard.test.tsx`, add an assertion that the history cards show no match results or summaries (FR-010a).
- [X] T048 [P] In `frontend/src/pages/GeneratePage.test.tsx`, add an assertion that the Draft Builder preview has no match logging UI (FR-010).
- [X] T049 [P] Accessibility pass on `frontend/src/components/MatchForm.tsx`, `MatchesSection.tsx`, `StandingsTable.tsx` and `TopScorers.tsx`:
  - Labelled inputs and steppers (`aria-label` "Increase Team 1 score").
  - `<th scope>` on the standings headers.
  - The delete confirm dialog gets focus.
  - Touch targets are at least 44 px.
- [X] T050 Run `mise run lint` and `mise run test` (with `TEST_DATABASE_URL` set so the store tests run) and fix any failures in the files above.
- [ ] T051 Run all 14 manual scenarios in `specs/005-draft-match-results/quickstart.md` against `mise run dev`. They include scenario 12, which seeds 50 matches with `curl` and checks that the draft opens in under 2 s with only the last 10 shown (SC-006). Record any defects as follow-up tasks.
  - **Status**: Scenarios 1, 2, 4–8, 12, 13 and 14 were run against the real API with `curl`-style requests (all as specified; 50 matches read in about 2 ms). The browser-only parts (the form UX in scenarios 3, 9, 10 and 11, and the visual check) were not run, so this task stays open.
  - **Defect found and fixed**: deleting a draft failed on the `match_goals → draft_players` foreign key. The migration now uses `ON DELETE CASCADE` on the composite foreign keys, and the store test covers it.

---

## Dependencies & Execution Order

### Phase dependencies

- **Setup (Phase 1)**: No dependencies.
- **Foundational (Phase 2)**: Depends on Phase 1. It blocks all user stories.
- **US1 (Phase 3)**: Depends on Phase 2.
- **US2 (Phase 4)**: Depends on Phase 2. On the backend, it extends `SummarizeMatches` (T016). Its frontend work mounts into `MatchesSection` (T024).
- **US3 (Phase 5)**: Depends on Phase 2. It extends the US1 validator, store, decoder, `MatchForm` and `MatchesSection` (T015–T024).
- **Polish (Phase 6)**: Depends on the stories you plan to ship.

### User story dependencies

- **US1 (P1)**: The MVP, with no story dependencies.
- **US2 (P2)**: The domain standings (T026, T029) and `StandingsTable` (T028, T030) can be built in parallel with US1. Only T031 needs US1's `MatchesSection`.
- **US3 (P3)**: The domain scorer rules (T032, T039, T040), `TopScorers` (T036, T044) and presentation helpers (T035, T043) can be built in parallel with US1. The store, decoder, form and section tasks (T041, T042, T045, T046) extend US1 files, so they come after US1.

### Within each story

- Write the tests first and watch them fail.
- Backend order: domain → store → httpapi decode and handlers → route registration.
- Frontend order: presentation helpers → components → page integration.
- Tasks that touch the same file run in task-ID order.

### Shared-file sequencing (not [P] across stories)

- `backend/internal/domain/match.go`: T003 → T015 → T016 → T029 → T039 → T040
- `backend/internal/httpapi/matches_test.go`: T009 → T027 → T033
- `backend/internal/store/matches.go`: T005 → T017 → T018 → T042
- `frontend/src/components/MatchesSection.tsx`: T024 → T031 → T046
- `frontend/src/components/MatchForm.tsx`: T023 → T045

---

## Parallel Examples

### User Story 1

```bash
# All US1 tests together (different files):
Task: "T008 ValidateMatch + derivation tests in backend/internal/domain/match_test.go"
Task: "T009 Contract tests in backend/internal/httpapi/matches_test.go"
Task: "T010 Store integration tests in backend/internal/store/matches_test.go"
Task: "T011 Presentation tests in frontend/src/presentation/matches.test.ts"
Task: "T012 MatchForm tests in frontend/src/components/MatchForm.test.tsx"
Task: "T013 MatchesSection tests in frontend/src/components/MatchesSection.test.tsx"
Task: "T014 DraftResultPage tests in frontend/src/pages/DraftResultPage.test.tsx"

# Backend and frontend tracks in parallel once the tests exist:
Task: "T015–T021 backend (domain → store → httpapi → router)"
Task: "T022–T025 frontend (presentation → MatchForm → MatchesSection → page)"
```

### User Story 2

```bash
Task: "T026 Standings + invariant tests in backend/internal/domain/match_test.go"
Task: "T028 StandingsTable tests in frontend/src/components/StandingsTable.test.tsx"
# then
Task: "T029 Standings in backend/internal/domain/match.go"
Task: "T030 StandingsTable in frontend/src/components/StandingsTable.tsx"
```

### User Story 3

```bash
Task: "T032 Scorer validation + top scorer tests in backend/internal/domain/match_test.go"
Task: "T034 Scorer store tests in backend/internal/store/matches_test.go"
Task: "T035 Scorer picker tests in frontend/src/presentation/matches.test.ts"
Task: "T036 TopScorers tests in frontend/src/components/TopScorers.test.tsx"
# then
Task: "T043 scorerOptions in frontend/src/presentation/matches.ts"
Task: "T044 TopScorers in frontend/src/components/TopScorers.tsx"
```

---

## Implementation Strategy

### MVP first (User Story 1 only)

1. Phase 1: the migration (T001–T002).
2. Phase 2: types, store and API wiring, and the client (T003–T007).
3. Phase 3: US1 (T008–T025).
4. **Stop and validate**: `mise run test` and quickstart.md scenarios 1–3, 5, 9, 11 and 13. The Session's `standings`, `mostWins`, `mostLosses` and `topScorers` are empty `[]` at this point, which is valid per the contract.

### Incremental delivery

1. Setup and Foundational give the base.
2. Adding US1 gives match logging (the MVP), which replaces the paper or chat record.
3. Adding US2 gives standings and the Most wins / Most losses highlights, the main reason for the feature.
4. Adding US3 gives optional scorers and Top scorers.
5. Polish adds the scope guards, the accessibility pass and the full quickstart run.

### Parallel team strategy

After Phase 2:
- **Developer A**: US1 backend (T008–T010, T015–T021).
- **Developer B**: US1 frontend (T011–T014, T022–T025).
- **Developer C**: US2 domain and `StandingsTable` (T026, T028–T030), then the US3 domain, presentation and `TopScorers` work (T032, T035, T036, T039, T040, T043, T044).

The tasks that extend US1 files (T031, T033, T037, T038, T041, T042, T045, T046) start after US1 merges.

---

## Notes

- [P] tasks use different files and have no dependencies on incomplete tasks.
- The draft snapshot tables are read-only in this feature (FR-009). No task writes to `draft_results`, `teams`, `draft_players` or `team_players`.
- There is no live match state (FR-001a): every write submits a complete `MatchInput`.
- Commit after each task or logical group, and stop at any checkpoint to validate the story on its own.
