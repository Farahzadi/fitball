# Feature Specification: Match Results for Draft Sessions

**Feature Branch**: `005-draft-match-results`

**Created**: 2026-12-20

**Status**: Draft

**Input**: User description: "- we want to log the results of games for a draft session. what matches made and what was the result. - who won the most and who lost the most - optionally who scored the goals in each match"

## Overview

Today a saved draft records which teams were made, but nothing about what happened on the pitch afterwards. On a typical session the teams from one draft play several short matches against each other (for example, three teams rotating). This feature lets the organizer:

1. **Log matches** for a saved draft: which two teams played and the final score.
2. **See who won the most and who lost the most** from the logged matches.
3. **Optionally record goal scorers** for each match.

A **draft session** in this feature is one saved draft from Draft History (feature 003). Matches are always attached to exactly one saved draft and are played between that draft's teams.

## Clarifications

### Session 2026-12-20

- Q: Who is "who" in "who won the most and who lost the most" — teams within a session, players across all sessions, or both? → A: Teams within a session only. Each saved draft shows its own standings and its most-wins / most-losses teams; there is no cross-session or per-player leaderboard.
- Q: When teams have played different numbers of matches, what decides "most wins" and "most losses" — raw count or share of matches played? → A: Raw count. Most wins = highest number of wins; most losses = highest number of losses; ranking is wins, then goal difference, then goals scored.
- Q: Should the organizer enter only the final score after a match, or also log a match live goal-by-goal? → A: Final score only. Teams, final score and optional scorers are entered once the match ends; there is no live or in-progress match state.
- Q: If a player plays for a team other than the one they were drafted into (swap or stand-in), should scorers be limited to the scoring team's drafted roster? → A: No — a scorer can be any player in this draft, regardless of which team they were drafted into, to cover mid-session swaps. Guests not in the draft are not supported.
- Q: Should the Draft History list show a results summary on each saved draft's card, or only inside the opened draft? → A: Only inside the opened draft. History cards are unchanged; matches, standings and scorers appear only on the saved draft's detail view.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Log Matches and Scores for a Draft Session (Priority: P1)

After the teams are drafted and saved, the organizer opens that saved draft and adds a match each time two teams finish a game: they pick the two teams and enter each team's goals. The draft shows a list of all matches played in the session, in the order they were played, each with its score and outcome (win, loss or draw). The organizer can fix a mistake by editing or deleting a match.

**Why this priority**: Without a record of matches, nothing else in this feature (standings, scorers) can exist. On its own it already replaces the paper or chat message where results are kept today.

**Independent Test**: Open a saved draft with 3 teams, log three matches (Team 1 3–1 Team 2, Team 2 2–2 Team 3, Team 3 0–4 Team 1), reload the app, and verify the draft shows all three matches in order with the correct scores and outcomes.

**Acceptance Scenarios**:

1. **Given** a saved draft with no matches, **When** the organizer opens it, **Then** a Matches section is shown with an empty state and an "Add match" action.
2. **Given** a saved draft with 3 teams, **When** the organizer adds a match, **Then** they choose two different teams from that draft and enter a whole-number score of 0 or more for each, and the match appears at the end of the match list with its number (Match 1, Match 2, …).
3. **Given** the organizer picks the same team for both sides, **When** they try to save the match, **Then** saving is blocked with a message that a match needs two different teams.
4. **Given** a score is missing, negative or not a whole number, **When** the organizer tries to save the match, **Then** saving is blocked with a message on the invalid field and nothing is saved.
5. **Given** a logged match where one team scored more, **When** the organizer views the match list, **Then** the match shows the score and marks the higher-scoring team as the winner; **Given** equal scores, **Then** it is shown as a draw.
6. **Given** two teams already played each other in this session, **When** the organizer adds another match between the same two teams, **Then** it is accepted and listed as a separate match.
7. **Given** a logged match, **When** the organizer edits its teams or score, **Then** the match list and all figures derived from it update to the new values.
8. **Given** a logged match, **When** the organizer deletes it and confirms, **Then** it is removed, the remaining matches keep their order and are renumbered, and all derived figures update.
9. **Given** matches were logged for a draft, **When** the app is reloaded or opened on another device, **Then** the same matches are shown.

---

### User Story 2 - See Who Won the Most and Who Lost the Most (Priority: P2)

From the logged matches of one draft session, the organizer and players can see that session's team standings, which answer "which team won the most" and "which team lost the most", with the number of matches played, won, drawn and lost and goals scored and conceded. Standings are per session; there is no view that combines results across sessions.

**Why this priority**: This is the main reason to log results — settling who came out on top — but it depends on matches being logged first.

**Independent Test**: Using the three matches from User Story 1, verify the standings show Team 1 with 2 wins and 0 losses as the team with the most wins, Team 2 and Team 3 each with 1 loss as the teams with the most losses, and the correct played/won/drawn/lost and goal figures for every team.

**Acceptance Scenarios**:

1. **Given** a draft session with logged matches, **When** the organizer views the standings, **Then** every team in the draft is listed with matches played, won, drawn, lost, goals scored, goals conceded and goal difference, including teams that have not played yet (all zeros).
2. **Given** the standings, **When** the organizer views them, **Then** the team (or teams, if tied) with the most wins is highlighted as "Most wins" and the team (or teams, if tied) with the most losses is highlighted as "Most losses".
3. **Given** two or more teams are tied on wins or on losses, **When** the highlights are shown, **Then** every tied team is named; no tie-breaker hides a tied team.
4. **Given** no matches are logged yet, **When** the organizer views the standings, **Then** no "Most wins" or "Most losses" highlight is shown and a hint explains that results appear once matches are logged.
5. **Given** every logged match is a draw, **When** the standings are shown, **Then** no team is highlighted as having the most wins or most losses.
6. **Given** a match is added, edited or deleted, **When** the standings are viewed, **Then** they reflect the change immediately.

---

### User Story 3 - Record Goal Scorers for a Match (Priority: P3)

When logging or editing a match, the organizer can optionally record who scored each goal, choosing from the players on the scoring team. Matches without scorers are still valid. When scorers are recorded, the session shows its top scorers.

**Why this priority**: Nice-to-have detail requested as optional; the core value (results and standings) works without it.

**Independent Test**: Log a match Team 1 3–1 Team 2, assign two goals to one Team 1 player and one to another, leave Team 2's goal without a scorer, and verify the match shows those scorers, the unassigned goal is shown as "Unknown scorer", and the session's top scorers list the Team 1 player with 2 goals first.

**Acceptance Scenarios**:

1. **Given** the organizer is adding or editing a match, **When** they choose to add scorers, **Then** for each team they can pick any player from this draft (the team's own drafted players listed first, then players drafted into other teams) and set how many goals each scored for that team.
2. **Given** the organizer assigns scorers, **When** the number of goals assigned to a team's players would exceed that team's score, **Then** saving is blocked with a message that assigned goals cannot exceed the team's score.
3. **Given** a team's score is higher than the goals assigned to its players, **When** the match is saved, **Then** it is saved and the remaining goals are shown as "Unknown scorer".
4. **Given** a match has no scorers recorded, **When** the match is viewed, **Then** it shows only the score, with no warning or error.
5. **Given** scorers are recorded in a session's matches, **When** the organizer views the session summary, **Then** a Top scorers list shows each scorer with their total goals in the session, highest first, with ties sharing a position.
6. **Given** a match's score is lowered below the goals already assigned to scorers, **When** the organizer tries to save, **Then** saving is blocked until scorers are adjusted so that they do not exceed the new score.
7. **Given** a player drafted into Team 3 played for Team 1 in a match between Team 1 and Team 2, **When** the organizer records that player as scoring for Team 1, **Then** the goal is saved for Team 1 and counts toward that player's total in Top scorers.
8. **Given** a player is already recorded as scoring for one team in a match, **When** the organizer tries to also record them as scoring for the other team in the same match, **Then** saving is blocked with a message that a player can only score for one side in a match.
9. **Given** a player was later edited or deleted from the player pool, **When** a past match is viewed, **Then** the scorer is still shown with the name they had in the saved draft.

---

### Edge Cases

- **Draft with exactly 2 teams**: Every match is between Team 1 and Team 2; the team selection may be pre-filled.
- **0–0 match**: Valid; recorded as a draw with no scorers.
- **Very high scores**: Scores up to 99 per team are accepted; higher values are rejected as likely typos.
- **Teams played different numbers of matches** (e.g., winner-stays-on): "Most wins" and "Most losses" still use raw counts; the played column shows the difference.
- **Player swaps teams during the session**: Their goals are recorded for the team they actually played for in that match; the draft's saved teams are not changed, and team standings use only match scores.
- **Player removed from the pool after the draft was saved**: Their team membership and goals in past matches remain, shown with the name from the saved draft.
- **Saving a match fails (e.g., network error)**: The form keeps what was entered, an error message is shown, and the organizer can retry; no half-saved match appears.
- **Two people log a match at the same time**: Both matches are kept as separate entries; the organizer can delete a duplicate.
- **Unsaved draft preview**: Matches can only be logged on a saved draft; the Draft Builder preview offers no match logging.
- **Long sessions**: A session with 30 or more matches remains readable, with the newest matches easy to reach.

## Requirements *(mandatory)*

### Functional Requirements

**Logging matches**

- **FR-001**: The organizer MUST be able to add a match to any saved draft by choosing two different teams from that draft and entering each team's score.
- **FR-001a**: Matches MUST be entered after they finish, as a complete record (teams, final score, optional scorers); the system MUST NOT have a live, started or in-progress match state.
- **FR-002**: Scores MUST be whole numbers from 0 to 99; the system MUST reject missing, negative, fractional or larger values with a field-level message.
- **FR-003**: The system MUST reject a match whose two sides are the same team, or that names a team not belonging to that draft.
- **FR-004**: The same pair of teams MAY play any number of matches in one session; each is stored as its own match.
- **FR-005**: Each match MUST record the order in which it was logged; the saved draft MUST list its matches in that order, numbered from 1.
- **FR-006**: The system MUST derive each match's outcome from the score: the team with more goals wins and the other loses; equal scores are a draw.
- **FR-007**: The organizer MUST be able to edit a match's teams, scores and scorers, and delete a match after confirming; remaining matches MUST be renumbered to stay consecutive.
- **FR-008**: Matches MUST be saved so they are shown after reloading the app and on any device using the app.
- **FR-009**: Logging, editing or deleting matches MUST NOT change the draft's teams, players or rating snapshots.
- **FR-010**: Matches MUST only be attached to saved drafts; unsaved previews MUST NOT allow match logging.
- **FR-010a**: Matches, standings and top scorers MUST be shown only on the saved draft's detail view; the Draft History list and its cards MUST NOT show match results or summaries.

**Standings**

- **FR-011**: For each draft session the system MUST show standings listing every team in the draft with matches played, won, drawn, lost, goals scored, goals conceded and goal difference.
- **FR-012**: The standings MUST highlight the team(s) with the highest number of wins and the team(s) with the highest number of losses, using raw counts regardless of how many matches each team played (not win rate or points); all tied teams MUST be named. No highlight is shown when the relevant count is zero for every team.
- **FR-013**: Standings MUST be ordered by wins (most first), then goal difference, then goals scored; teams still tied share a position.
- **FR-014**: Standings and highlights MUST update as soon as a match is added, edited or deleted.
- **FR-015**: Standings and "Most wins" / "Most losses" highlights MUST be computed per draft session from that session's matches only, and MUST be for teams; the system MUST NOT combine results across sessions or credit team results to individual players.

**Goal scorers (optional)**

- **FR-016**: When adding or editing a match, the organizer MAY record scorers for each team by choosing any player from that draft (any team, to cover mid-session swaps) and the number of goals each scored for that team; the scoring team's own drafted players SHOULD be listed first.
- **FR-017**: The total goals assigned to a team's scorers MUST NOT exceed that team's score in the match; any difference MUST be shown as "Unknown scorer" goals.
- **FR-018**: A match MUST be valid and savable with no scorers recorded.
- **FR-019**: A scorer MUST be a player in that draft; players not in the draft (guests) cannot be recorded. Within one match a player MAY be recorded as scoring for only one of the two teams. A goal recorded for a team means the player scored for that team; own goals are not tracked as a separate category.
- **FR-020**: When at least one scorer is recorded in a session, the session MUST show a Top scorers list with each scorer's total goals in that session, highest first, with ties sharing a position.
- **FR-021**: Scorers MUST be shown with their name as recorded in the saved draft, even if the player was later renamed or deleted from the pool.

### Key Entities

- **Draft Session**: A saved draft (Draft Result from features 001/003) together with the matches played by its teams. The draft's teams and players are unchanged by this feature.
- **Match**: One game between two different teams of the same draft session. Records the two teams, each team's score, its position in the session's order, and optionally its goal scorers. Its outcome (win/loss/draw) is derived from the score.
- **Goal Record**: An optional entry on a match saying that a player from the draft (from any of its teams) scored a given number of goals for one of the two teams in that match. Goals in a match not covered by goal records are "unknown scorer" goals.
- **Standings**: A summary derived from a session's matches — per team played, won, drawn, lost, goals for, goals against, goal difference — plus "Most wins" and "Most losses" highlights. Not stored separately; always computed from the matches.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: An organizer can log a match result (teams and score, no scorers) in under 20 seconds on a phone.
- **SC-002**: An organizer can log a match with scorers for up to 6 goals in under 60 seconds on a phone.
- **SC-003**: In 100% of sessions, the standings' played/won/drawn/lost and goal totals match a manual count of the logged matches.
- **SC-004**: Organizers can answer "who won the most and who lost the most tonight?" by opening the saved draft, without any manual counting, in under 10 seconds.
- **SC-005**: 100% of logged matches are still present and unchanged after reloading the app or opening it on another device.
- **SC-006**: A session with 50 logged matches loads its matches and standings in under 2 seconds.

## Assumptions

- A "draft session" is one saved draft from Draft History; the teams that play are exactly the teams in that draft. Logging matches for an unsaved preview is out of scope.
- Matches are always between two teams; mini-tournaments with three or more teams on the pitch at once are out of scope.
- Draft History cards stay as they are; results appear only when a saved draft is opened (confirmed in Clarifications).
- Live, goal-by-goal match tracking is out of scope (confirmed in Clarifications); every match is entered with its final score.
- Draws are allowed; extra time, penalty shoot-outs and match duration are not recorded.
- "Who won the most" and "who lost the most" refer to teams within one draft session (confirmed in Clarifications). A per-player or all-sessions leaderboard is out of scope for this feature.
- "Who won the most" is decided by number of wins and "who lost the most" by number of losses; points systems (e.g., 3 for a win, 1 for a draw) are not used in this feature.
- Matches can be logged, edited or deleted at any time after the draft is saved, including days later; there is no "close session" step.
- Match time is not entered; the order of logging is the order of play. The time each match was logged is kept for reference.
- There is still a single organizer role; anyone using the app can log and edit matches, consistent with existing features (permissions are out of scope).
- Scorers can be any player in the draft, whatever team they were drafted into (confirmed in Clarifications); stand-ins who are not in the draft cannot be named and their goals are left as "Unknown scorer".
- Own goals and assists are not tracked; an own goal can be left as an "Unknown scorer" goal for the benefiting team.
- Existing saved drafts start with no matches and can have matches logged after this feature ships.
