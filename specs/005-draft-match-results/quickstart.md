# Quickstart: Validate Match Results for Draft Sessions

Contracts: [contracts/api.md](contracts/api.md). Model: [data-model.md](data-model.md).

## Prerequisites

```sh
mise install && mise run install
mise run db-setup        # first time only
mise run migrate         # applies 00004_draft_matches
mise run dev             # API on localhost:8080, SPA on http://127.0.0.1:3000
```

Save two drafts from at least 9 players: one with 3 teams and one with 2 teams.

## Automated checks

```sh
mise run test            # go test ./... (set TEST_DATABASE_URL for store tests) and vitest
mise run lint
```

They must cover:

- **`domain` validation**: same team on both sides, a team from another draft, scores of -1, 100 and missing, scorer goals of 0, a scorer not in the draft, a duplicate scorer on one side, the same player on both sides, and scorer goals above the score. Each case returns the documented field path and message.
- **`domain` summary (US2 scenario)**: from the matches 1–3 v 2, 2–2 v 3 and 0–4 v 1 (team 3 against team 1), Team 1 is P2 W2 D0 L0 GF7 GA1. Most wins is [T1] and most losses is [T2, T3].
- **`domain` edge cases**:
  - No matches gives empty highlights and all-zero rows.
  - All draws give empty highlights.
  - A tie on wins names every tied team.
  - Shared positions follow the 1, 1, 3 pattern.
  - Top scorers merge goals for one player across sides and matches.
- **`domain` invariants (SC-003)**: property-style checks over random sessions. Σ played = 2 × matches, Σ won = Σ lost, and Σ goalsFor = Σ goalsAgainst.
- **`httpapi` contracts**:
  - Status codes: 201 on create, 200 on GET/PUT/DELETE, 400 `INVALID_JSON` for `1.5` and `"3"`, 400 `VALIDATION_ERROR` with fields, 404 `NOT_FOUND` and 404 `MATCH_NOT_FOUND`.
  - `GET /drafts` and `GET /drafts/{id}` bodies are unchanged.
- **`store` integration**:
  - Numbering follows `seq` and renumbers after a delete.
  - A PUT keeps `number`.
  - A forced failure mid-replace leaves the old match intact.
  - Deleting a draft cascades to its matches.
  - The DB rejects cross-draft teams and scorers.
  - A scorer keeps their snapshot name after the pool player is renamed.
  - Two concurrent creates are both stored.
- **Frontend**:
  - The empty state and "Add match" appear.
  - Teams are pre-filled for a 2-team draft.
  - Save is blocked with inline messages.
  - Scorers are listed own team first.
  - "Unknown scorer" shows when goals are unassigned.
  - Delete asks for confirmation.
  - Standings and highlights re-render from each response.
  - Not more than 10 matches show until "Show all" is used.
  - The history card is unchanged.
  - GeneratePage has no match UI.

## Manual end-to-end scenarios

1. **Empty state (US1-1)**: Open the saved 3-team draft. A Matches section shows an empty state and an "Add match" button. The Standings show every team with zeros and the hint "Results appear once matches are logged".
2. **Log matches (US1-2/5)**: Add the following matches: Team 1 3–1 Team 2, Team 2 2–2 Team 3, Team 3 0–4 Team 1. They are listed as Match 1–3, with winners marked and Match 2 shown as a draw.
3. **Rejections (US1-3/4)**: Choose Team 1 against Team 1, then try a score of `-1`, then a score of `100`, then an empty score. Each is blocked with a message on the field.
4. **Standings (US2)**: Team 1 is first with 2 wins and is highlighted as "Most wins". Teams 2 and 3 are both highlighted as "Most losses" (1 each).
5. **Edit and delete (US1-7/8, US2-6)**:
   - Edit Match 2 to 3–2 for Team 2. The standings update immediately.
   - Delete Match 1 and confirm. The remaining matches become Match 1 and Match 2, and the standings update.
6. **Scorers (US3-1/2/3)**:
   - Add the match Team 1 3–1 Team 2. Give 2 goals to one Team 1 player and 1 goal to another. Leave Team 2's goal unassigned.
   - The match shows both scorers and one "Unknown scorer" goal for Team 2.
   - Top scorers lists the first player with 2 goals.
   - Trying to assign 4 goals to Team 1 is blocked.
7. **Swapped player (US3-7/8)**:
   - Record a Team 3 drafted player as scoring for Team 1 in a Team 1 v Team 2 match. The goal is saved, and the player is marked as drafted into Team 3.
   - Adding the same player to Team 2's scorers is blocked.
8. **Lower score below scorers (US3-6)**: Edit that match to a 1–1 score. Save is blocked until the scorers are reduced.
9. **Persistence (US1-9, SC-005)**: Reload, then open the app in a second browser. All matches, scores and scorers are identical.
10. **Renamed player (US3-9)**: Rename a scorer on the Players page and reopen the draft. The old name is still shown.
11. **Network failure**: Stop the API and try to save a match. An error is shown and the form keeps its values. Restart the API and retry: exactly one match is added.
12. **Long session (SC-006)**: Seed 50 matches through the API (a loop of `curl -X POST`). The draft opens in under 2 s. The last 10 matches show, with a "Show all 50 matches" toggle.
13. **2-team draft**: Open the 2-team draft and add a match. Both team pickers are pre-filled.
14. **Out of scope checks**: The History list cards show no results. The Draft Builder preview has no match logging.
