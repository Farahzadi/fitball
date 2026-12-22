# Feature Specification: Randomized Drafts from a Selected Player Pool

**Feature Branch**: `003-randomized-pool-draft`

**Created**: 2026-12-19

**Status**: Draft

**Input**: User description: "- we need to have randomnes in each iteration of draft builder - also in draft building we need to pick from the player pool"

## Overview

Today the Draft Builder always uses every player in the pool and always produces the same teams for the same pool and team count (team 1 always gets the strongest player in each seed). This feature makes two changes:

1. **Pick participants**: the organizer picks which players from the player pool take part in a draft (for example, only the players who turned up today).
2. **Randomness on every generation**: each time the organizer generates, the teams are built with a fresh random assignment, while keeping the existing seed-based fairness rules.

This feature supersedes the determinism rules of feature 001 (FR-013 tie-break by identifier for seeding, FR-016 repeatable generation, and the "deterministic and repeatable" assumption) and its rule that every generation is saved to history automatically (drafts are now saved only on an explicit Save). All other seeding and fairness rules from feature 001 remain in force.

## Clarifications

### Session 2026-12-19

- Q: What does "pick from the player pool" mean? → A: Choose participants — the organizer ticks which pool players take part in this draft, and only they are drafted (no captain's pick).
- Q: How much may randomness affect team balance? → A: Shuffle within seeds, then accept only results whose strongest and weakest team totals are within 1.0 point (measured on complete-seed players); otherwise re-shuffle.
- Q: Which players are selected when the Draft Builder opens? → A: None — no players are selected on a fresh app load; the organizer ticks everyone who is playing.
- Q: Should every generation (including re-rolls) be saved to Draft History? → A: No — generating produces an unsaved preview; only an explicit "Save draft" action saves the chosen result to history. Unsaved previews are discarded.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Pick Participants from the Player Pool (Priority: P1)

Before generating, the organizer sees the player pool in the Draft Builder and chooses which players take part in this draft. Only chosen players are seeded and placed on teams; the rest of the pool is left out of this draft and stays unchanged.

**Why this priority**: Not everyone in the pool plays every session. Without choosing participants the organizer must delete or ignore players, which makes the draft wrong. This is the most direct value of the feature.

**Independent Test**: With a pool of 12 players, select 9, generate with 3 teams, and verify the result contains exactly the 9 selected players, none of the 3 unselected ones, and the pool still contains all 12 players.

**Acceptance Scenarios**:

1. **Given** the pool has players, **When** the organizer opens the Draft Builder, **Then** every pool player is listed with a selection control and their score, no players are selected, the count reads "0 of N selected", and Generate is unavailable until at least 2 players are selected.
2. **Given** the participant list, **When** the organizer selects or deselects players, **Then** a selected-players count updates immediately (for example "9 of 12 selected") and the seed preview reflects only the selected players.
3. **Given** a selection of 9 players, **When** the organizer generates teams, **Then** the preview contains exactly those 9 players, and **When** the organizer saves it, **Then** the history entry contains and reports exactly 9 players.
4. **Given** the participant list, **When** the organizer uses "Select all" or "Clear selection", **Then** all pool players become selected or none are selected, respectively.
5. **Given** the participant list, **When** the organizer types in a search box, **Then** the list is filtered by player name without changing which players are selected.
6. **Given** fewer than 2 players are selected, **When** the organizer tries to generate, **Then** generation is blocked with a message that at least 2 players must be selected, and no preview is produced.
7. **Given** a team count greater than the number of selected players, **When** the organizer tries to generate, **Then** generation is blocked with a message that the team count must be between 2 and the number of selected players.

---

### User Story 2 - Random Team Assignment on Every Generation (Priority: P1)

Each time the organizer clicks Generate (including generating again with the same participants and team count), the teams are built with a new random assignment. Seeds are still formed by strength, every team still gets one player from each complete seed, and team sizes still differ by at most one, but which team gets which player within a seed is random.

**Why this priority**: The same players meet every week; identical teams every time (and team 1 always getting the best player of each seed) makes the draft predictable and unfair to whoever ends up on team 1's opponents. Randomness keeps sessions fresh while keeping teams balanced.

**Independent Test**: With 12 selected players and 3 teams, generate 20 times without changing anything, and verify that the results are not all identical, and that in every result each team has one player from each of the 4 seeds.

**Acceptance Scenarios**:

1. **Given** 9 selected players with distinct scores and 3 teams, **When** the organizer generates teams, **Then** three seeds of three are formed in descending score order and each team receives exactly one player from each seed, with which seed player goes to which team chosen at random.
2. **Given** an unchanged selection and team count, **When** the organizer generates several times in a row, **Then** each generation produces its own random assignment, results can differ between generations, each new preview replaces the previous one, and nothing is added to history until the organizer saves.
3. **Given** 10 selected players and 3 teams, **When** the organizer generates teams, **Then** the one remaining player goes to a randomly chosen team, and team sizes differ by at most one.
4. **Given** 11 selected players and 3 teams, **When** the organizer generates teams, **Then** the two remaining players go to two different, randomly chosen teams.
5. **Given** selected players with identical scores that straddle a seed boundary, **When** the organizer generates teams, **Then** which of the tied players falls into the higher seed is decided at random rather than by a fixed order.
6. **Given** a preview the organizer saved to history, **When** the organizer later views it, **Then** it shows exactly the teams shown in the preview at save time; viewing never re-randomizes it.
7. **Given** selected players whose scores allow a balanced split, **When** the organizer generates teams, **Then** the difference between the strongest and weakest team totals (counting only complete-seed players) is at most 1.0 point.
8. **Given** selected players whose scores make a 1.0-point balance gap impossible (e.g., one far stronger player), **When** the organizer generates teams, **Then** generation still succeeds and returns the most balanced random assignment it found.

---

### User Story 3 - Understand That Results Are Randomized (Priority: P3)

The organizer can tell that generation is randomized and that generating again will give different teams, and can easily try again if they don't like a result.

**Why this priority**: Without this, an organizer who was used to repeatable results may be confused when the same inputs give different teams. It is helpful but not required for the core value.

**Independent Test**: Open the Draft Builder and generate once; verify the builder states that teams are randomly assigned within seeds and offers a clearly labeled way to generate again.

**Acceptance Scenarios**:

1. **Given** the Draft Builder, **When** the organizer views the generate controls, **Then** a short note explains that players are assigned to teams at random within each seed and each generation gives a new result.
2. **Given** a generated result is showing, **When** the organizer clicks "Generate again" (or "Re-roll"), **Then** a new randomized preview with the same participants and team count replaces the current one, and nothing is added to history.

---

### Edge Cases

- **Player edited or deleted while selected**: The selection keeps referring to the same player; a deleted player disappears from the selection and the selected count updates. Generation uses each selected player's current ratings.
- **Player added to the pool while the Draft Builder is open**: The new player appears in the participant list unselected.
- **Empty pool**: The participant list shows an empty state and generation is not available.
- **Exactly 2 selected players**: Only a team count of 2 is valid; each team gets one player, assigned at random.
- **Team count equal to the number of selected players**: Each team gets exactly one player, assigned at random within the single seed.
- **All selected players have the same score**: All teams are formed purely at random, with sizes differing by at most one.
- **Saved default team count larger than the current selection**: The effective team count falls back to a valid value (2), consistent with existing behavior for small pools; the saved default is not changed.
- **Generation fails (e.g., network or validation error)**: No preview is produced, any earlier preview stays as it was, the selection and team count are kept, and the organizer can retry.
- **Saving fails**: The preview stays on screen unsaved with an error message, and the organizer can retry saving the same preview; it is not re-randomized.
- **Same preview saved twice**: A preview can be saved at most once; after saving, the Save action shows it is saved and is unavailable until a new preview is generated.
- **Unsaved preview when the app is reloaded or the organizer generates again**: The unsaved preview is discarded without a warning; it never appears in history.

## Requirements *(mandatory)*

### Functional Requirements

**Participant selection**

- **FR-001**: The Draft Builder MUST list every player in the player pool with a control to include or exclude that player from the next draft.
- **FR-002**: On a fresh app load, no players MUST be selected; the organizer explicitly selects each participant. Players added to the pool later also start unselected.
- **FR-003**: The selection MUST be kept while the organizer navigates between screens within the same app session, and MUST reset to "none selected" when the app is freshly loaded.
- **FR-004**: The Draft Builder MUST show the number of selected players out of the pool size (e.g., "9 of 12 selected").
- **FR-005**: The Draft Builder MUST provide "Select all" and "Clear selection" actions.
- **FR-006**: The Draft Builder MUST let the organizer filter the participant list by player name without changing the selection.
- **FR-007**: Team generation MUST use only the selected players; unselected players MUST NOT appear in the preview, its seeds, or its saved history entry.
- **FR-008**: Selecting or deselecting players MUST NOT change the player pool itself (no players are created, edited, or deleted).
- **FR-009**: Team-count validation (minimum 2, maximum the number of players) MUST use the number of selected players, and the generation request MUST be rejected with a clear message if fewer than 2 players are selected or the team count is outside 2..selected count.
- **FR-010**: The seed preview and all pool-size figures shown in the Draft Builder and in the generated result (e.g., the Pool chip, team-size distribution) MUST reflect the selected players, not the whole pool.
- **FR-011**: The system MUST reject a generation request that names a player not in the pool or names the same player twice, and MUST NOT produce a partial preview.

**Randomized generation**

- **FR-012**: Seeds MUST still be formed by ordering the selected players by weighted overall score, highest first; each complete seed has as many players as there are teams and any leftover players form a final partial seed.
- **FR-013**: When selected players have identical scores, their relative order for seeding MUST be decided at random for each generation (replacing feature 001's fixed tie-break by identifier).
- **FR-014**: Within every complete seed, the assignment of seed players to teams MUST be random, so that each team receives exactly one player from that seed and every team is equally likely to receive any given player of that seed.
- **FR-015**: Players in the final partial seed MUST each go to a different team, with those teams chosen at random, so that team sizes differ by at most one.
- **FR-015a**: A random assignment MUST be accepted only if its **balance gap** is at most 1.0 point. The balance gap is the difference between the highest and lowest team totals counting only players from complete seeds, so the one extra player some teams get from the final partial seed does not count against balance. If the gap is larger, the system MUST discard that assignment and draw a new random one.
- **FR-015b**: If no assignment within the 1.0-point limit is found after a bounded number of attempts (because the selected players' scores make it impossible or very unlikely), the system MUST keep the attempt with the smallest balance gap it found, and MUST NOT fail the generation.
- **FR-016**: Each generation MUST draw a new random assignment independently of earlier generations; generating again with the same selection and team count MUST be allowed to produce different teams (replacing feature 001's repeatable-generation rule).
- **FR-017**: Generating MUST produce an unsaved **draft preview** and MUST NOT add anything to Draft History.
- **FR-017a**: The Draft Builder MUST offer a "Save draft" action on the current preview that saves exactly the shown teams to Draft History, with the save time as its timestamp; a preview MUST be savable at most once.
- **FR-017b**: Generating again, or reloading the app, MUST discard the current unsaved preview; discarded previews MUST NOT appear in history.
- **FR-017c**: Viewing, exporting, or printing a saved draft MUST NOT re-randomize it.
- **FR-018**: The Draft Builder MUST state that players are assigned at random within each seed and that each generation produces a new result.
- **FR-019**: After a preview is shown, the Draft Builder MUST offer a "Generate again" action that creates a new randomized preview with the current selection and team count, replacing the current one.

### Key Entities

- **Player Pool**: The single shared roster of all players (unchanged from feature 001).
- **Participant Selection**: The set of pool players chosen to take part in the next draft. Not saved to history on its own; lives for the app session; starts empty (no players selected).
- **Draft Preview**: An unsaved, randomized team assignment produced by Generate. Shown in the Draft Builder only; replaced by the next generation; becomes a Draft Result only when the organizer saves it.
- **Draft Result**: A saved, immutable draft created when the organizer saves a preview. Now contains only the selected participants, randomly assigned to teams within seeds. Its player count is the number of participants, not the pool size.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: An organizer can select the players who turned up and generate teams in under 30 seconds for a pool of up to 50 players.
- **SC-002**: In 100% of generated drafts, the result contains exactly the selected players and none of the unselected ones.
- **SC-003**: In 100% of generated drafts, every team has exactly one player from each complete seed and team sizes differ by at most one.
- **SC-004**: For 12 selected players with distinct scores and 3 teams, at least 95% of runs of 10 consecutive generations contain at least two different team assignments.
- **SC-005**: Over 1,000 generations with the same inputs, each player in a complete seed lands on each team between 25% and 42% of the time (expected ≈33% for 3 teams), showing no team is favored.
- **SC-005a**: For typical pools (12–30 selected players with scores spread across the normal range), at least 99% of generated drafts have a balance gap of at most 1.0 point.
- **SC-006**: Generation for up to 50 selected players completes in under 5 seconds.

## Assumptions

- "Randomness in each iteration" means each press of Generate gives a new random draft; it does not mean animating or revealing picks one at a time.
- Randomness is applied *within* the existing seed-based fairness rules, so balance guarantees from feature 001 (one player per seed per team, sizes differ by at most one) are kept. Random assignments are additionally filtered by a fixed balance limit (balance gap ≤ 1.0 point, see FR-015a/FR-015b); the limit is not configurable in this feature.
- "Pick from the player pool" means choosing which pool players participate in a given draft; it does not mean a turn-by-turn captain's pick (confirmed in Clarifications; captain's pick is out of scope).
- No players are selected by default (confirmed in Clarifications), so every draft reflects a deliberate attendance check; "Select all" restores the old whole-pool behavior in one click.
- The selection is not saved across app reloads or devices; the saved history entry records which players took part.
- Organizers do not need to reproduce a past random draft from a seed value; reproduction is done by viewing the saved history entry.
- Existing saved drafts are unaffected and remain viewable as before.
- The existing result presentation from feature 002 (team cards, summary chips, seed breakdown) is reused for the preview; the success banner's "saved" timestamp and the history title number appear only after the preview is saved.
- There is still a single organizer and a single shared pool; permissions are out of scope.
