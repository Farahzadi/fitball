# Feature Specification: Football Draft Team Builder

**Feature Branch**: `001-football-draft-teams`

**Created**: 2026-12-14

**Status**: Draft

**Input**: User description: "Implement a football draft team application. We should be able to create and modify players. Each player has attributions that define how good he is and each attribution has a weight: strength 1, speed 3, stamina 2, dribble 3, shooting 3, passing 3, intelligence 3, defence 4, goalkeeper 2. Based on the attributions and their weights we divide players to seeds and make fair teams. The teams are 3 by default but it is configurable."

## Clarifications

### Session 2026-12-14

- Q: Who will use the application — a single organizer on one device, or multiple people? → A: Single organizer, no accounts or login.
- Q: One shared player pool reused for every draft, or multiple separate pools? → A: One shared player pool for all drafts.
- Q: Should past draft results be saved so the user can view them later? → A: Full history — every generated result saved with a timestamp and browsable later.
- Q: Should version 1 include bulk import of players, or is manual entry enough? → A: Manual entry only in v1; import considered for later versions.
- Q: When a player is edited after a result is saved, does history show values as at generation time or current values? → A: Snapshot — saved results keep player values from generation time; later edits never change history.
- Q: What scale should player attribute values and the overall score use? → A: Each of the nine attribute values is an integer from 1 through 10, and the overall score is the weighted average (weighted sum divided by the total weight of 24) rounded half up to one decimal place, giving a range of 1.0 through 10.0.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Create a Rated Player (Priority: P1)

A user creates a player by providing a name and a value for each of the nine football attributes, then saves the player for future drafting. The app is used by a single organizer and does not require accounts or login.

**Why this priority**: A complete, persisted player pool is the foundation for every other feature. Creating players delivers immediate value by establishing the ratings needed for fair team generation.

**Independent Test**: Create a player with a name and all nine valid attribute values, then reopen the player pool and verify that the player, attribute values, and weighted overall score are available without generating teams.

**Acceptance Scenarios**:

1. **Given** a user has entered a player name and valid values for all nine attributes, **When** the user saves the player, **Then** the player is added to the player pool with a unique identifier and all entered values are retained.
2. **Given** a player with known attribute values, **When** the player is saved, **Then** the player's weighted overall score equals the sum of each attribute value multiplied by its fixed weight, divided by the total of all weights (24), rounded half up to one decimal place.
3. **Given** a user has entered an attribute value outside the allowed range or a non-integer value, **When** the user attempts to save the player, **Then** the player is not saved and the user receives a clear message identifying the invalid value and allowed range.

---

### User Story 2 - Modify Player Ratings (Priority: P2)

A user selects an existing player, changes the player's name or attributes, and saves the updated information for subsequent drafts.

**Why this priority**: Ratings can be initially incorrect or change over time. Editing keeps the player pool accurate so future drafts reflect each player's current ability.

**Independent Test**: Create a player, change one or more saved values, and verify that the updated details and recalculated weighted overall score are retained and used during a later team generation.

**Acceptance Scenarios**:

1. **Given** an existing player in the player pool, **When** the user changes one or more attributes to valid values and saves, **Then** the updated values replace the previous values and the weighted overall score is recalculated.
2. **Given** teams were generated before a player was edited, **When** the edited player is saved, **Then** the existing generated teams remain unchanged until the user requests regeneration.
3. **Given** an edited player has been saved, **When** the user generates teams again with the same player pool and team count, **Then** seeding and team assignment use the player's current attributes and recalculated score.
4. **Given** a player was edited after a draft result was saved, **When** the user views the saved result, **Then** the saved result still shows the player's attribute values from generation time.

---

### User Story 3 - Generate Fair Seeded Teams (Priority: P3)

A user generates teams from the current player pool, with players sorted into strength-based seeds and distributed so that each team receives a comparable mix of stronger and weaker players. Each generated result is saved to history with a timestamp and can be browsed later.

**Why this priority**: Fair team generation is the central outcome of the feature and turns the maintained player ratings into balanced teams for play.

**Independent Test**: Prepare players with known weighted overall scores, generate teams using the default count of three, and verify descending-score seeding, one-player-per-seed distribution for complete seeds, balanced remainder distribution, and repeatable results.

**Acceptance Scenarios**:

1. **Given** nine players with distinct weighted overall scores and no team count explicitly selected, **When** the user generates teams, **Then** three teams are created, three seeds are formed in descending score order, and each team receives exactly one player from each seed.
2. **Given** ten players and a requested team count of three, **When** the user generates teams, **Then** every team receives one player from each complete seed, the remaining player is assigned to one team, and team sizes differ by at most one player.
3. **Given** two or more players have identical weighted overall scores, **When** teams are generated more than once for the same unchanged player pool and team count, **Then** players are ordered using the deterministic tie-break and the resulting seeds and team memberships are identical each time.
4. **Given** teams have been generated at least once, **When** the user opens the saved draft history, **Then** every past generation is listed with its timestamp, team memberships, and team totals, and opening one shows the teams exactly as generated.

---

### User Story 4 - Configure the Team Count (Priority: P4)

A user changes the number of teams before generation to suit the available players and desired group sizes.

**Why this priority**: Configurability makes the draft useful for different session sizes while retaining three teams as the convenient default.

**Independent Test**: Change the team count to a valid value other than three, generate teams, and verify that the requested number of teams is produced and that invalid counts are rejected without changing the existing player pool.

**Acceptance Scenarios**:

1. **Given** twelve players, **When** the user sets the team count to four and generates teams, **Then** exactly four teams of three players are generated, and each team receives one player from each of the three complete seeds.
2. **Given** any player pool, **When** the user requests zero teams, one team, or more teams than there are players, **Then** generation is rejected with a clear message stating that the team count must be between two and the number of players.
3. **Given** a valid player pool and no user-selected team count, **When** the user opens team generation, **Then** the team count is three by default.

---

### Edge Cases

- **Fewer players than requested teams**: Generation is rejected with a clear message that the team count cannot exceed the number of players; no partial teams are produced.
- **Player count not divisible by team count**: Complete seeds are distributed normally, remaining players are assigned one per team, and final team sizes differ by at most one player.
- **Identical weighted overall scores**: Tied players are ordered by their unique internal identifier in ascending order, making seed membership and team generation deterministic.
- **Attribute values outside the allowed range**: Values below 1, above 10, or non-integer values are rejected with a clear validation message, and neither creation nor modification is saved until all values are valid.
- **Editing after teams are generated**: Existing team results remain unchanged; the user must explicitly regenerate teams to apply current player data.
- **Team count of zero or one**: Generation is rejected because at least two teams are required.
- **Team count greater than player count**: Generation is rejected because every team must be able to receive at least one player.
- **Default team count with fewer than three players**: The default remains three, but the user must select a valid count of two when exactly two players are available; generation is not possible with fewer than two players.
- **Duplicate player names**: Both players remain distinct through their unique internal identifiers, and either player can be edited without changing the other.
- **Player edited after a result is saved to history**: Saved results keep the player's values from generation time; later edits never alter historical drafts.
- **Repeated drafts from one shared pool**: Each generation creates a new history entry with its own timestamp; earlier entries remain unchanged and browsable.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: Users MUST be able to create a player by providing a name and values for all nine attributes: strength, speed, stamina, dribble, shooting, passing, intelligence, defence, and goalkeeper.
- **FR-002**: The system MUST assign each created player a unique internal identifier and MUST allow duplicate player names without merging or confusing player records.
- **FR-003**: The system MUST validate that every attribute value is an integer from 1 through 10, inclusive, where higher values represent greater ability.
- **FR-004**: The system MUST reject player creation or modification containing a missing, non-integer, or out-of-range attribute value and MUST present a clear message identifying the invalid attribute and allowed range.
- **FR-005**: The system MUST apply these fixed attribute weights when assessing players: strength 1, speed 3, stamina 2, dribble 3, shooting 3, passing 3, intelligence 3, defence 4, and goalkeeper 2.
- **FR-006**: The system MUST calculate a player's weighted overall score as the sum of each of the nine attribute values multiplied by its corresponding fixed weight, divided by the total of all fixed weights (24), rounded half up to one decimal place, so the score is always between 1.0 and 10.0.
- **FR-007**: The system MUST retain created player data, including the player's name, nine attributes, unique identifier, and weighted overall score, so it remains available for later viewing, modification, and team generation.
- **FR-008**: Users MUST be able to select an existing player and modify the player's name or any of the nine attributes, subject to the same validation required during creation.
- **FR-009**: The system MUST recalculate and retain a player's weighted overall score whenever that player's attributes are modified.
- **FR-010**: The system MUST use three teams by default and MUST allow the user to configure the team count before generating teams.
- **FR-011**: The system MUST accept team counts only from two through the current number of players, inclusive, and MUST reject zero, one, negative values, non-integer values, and counts greater than the player count with a clear message.
- **FR-012**: During team generation, the system MUST sort players by weighted overall score in descending order and divide them into strength-based seeds, where each complete seed contains as many players as the configured team count; any players remaining after the complete seeds form a final partial seed.
- **FR-013**: The system MUST resolve identical weighted overall scores by ordering tied players by unique internal identifier in ascending order before forming seeds.
- **FR-014**: The system MUST distribute players so that every team receives one player from each complete seed and no team receives a second player from a seed until every team has received one player from that seed.
- **FR-015**: When the player count is not divisible by the team count, the system MUST distribute remaining players one per team so that final team sizes differ by at most one player.
- **FR-016**: The system MUST make team generation deterministic and repeatable for the same unchanged player pool and configured team count.
- **FR-017**: The system MUST present each generated team's player membership and total strength, where total strength is the sum of the weighted overall scores of that team's players.
- **FR-018**: Saving a player modification MUST NOT automatically regenerate existing teams; a subsequent explicit generation MUST use the current saved player data and configured team count.
- **FR-019**: When team generation cannot proceed because the player pool or team count is invalid, the system MUST explain the required correction and MUST NOT produce partial team results.
- **FR-020**: The system MUST operate for a single organizer without requiring accounts or login.
- **FR-021**: The system MUST save every generated team result to history with a timestamp at the time of generation.
- **FR-022**: A saved result MUST retain a snapshot of each player's attribute values as they were at generation time; later player edits MUST NOT alter saved results.
- **FR-023**: Users MUST be able to browse saved draft history and view any past result, including its teams, team totals, and the player values from that generation.

### Key Entities *(include if feature involves data)*

- **Player**: A participant in the draft, identified by a unique internal identifier and having a name, nine attribute values, and a calculated weighted overall score from 1.0 through 10.0. Players can share names without sharing identity.
- **Attribute**: One of the nine named measures of football ability, each with a value from 1 through 10 for a player and a fixed weight used in the weighted overall calculation.
- **Seed**: A strength tier formed from players ordered by weighted overall score, containing players of similar relative ability for balanced distribution across teams.
- **Team**: A generated group of players with a membership drawn across seeds and a total strength equal to the sum of its players' weighted overall scores; teams belong to a saved Draft Result.
- **Draft Result**: A saved team-generation outcome with a timestamp, containing the generated teams and a snapshot of each player's attribute values at generation time.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: A user can create a player with all nine attributes in under 2 minutes.
- **SC-002**: Team generation for a pool of up to 50 players completes fast enough that results appear instantly, in under 5 seconds.
- **SC-003**: When player count is a multiple of team count, every team gets exactly one player from each seed.
- **SC-004**: When player count is not a multiple of team count, team sizes differ by at most 1 player.
- **SC-005**: At least 90% of users complete the create-player-to-generate-teams flow on their first attempt without errors.
- **SC-006**: A user can open any past saved draft and see the teams and player values exactly as they were at generation time.

## Assumptions

- Attribute values are integers from 1 through 10, higher values are better, and out-of-range values are rejected with a clear message.
- Weighted overall score equals the sum of each attribute value multiplied by its fixed weight, divided by the total of all weights (24), rounded half up to one decimal place, yielding a range of 1.0 through 10.0.
- Seeds are strength tiers created by sorting players by weighted overall score in descending order. Each complete seed contains one player per team (its size equals the configured team count), each team receives one player from every complete seed, and any remainder players are distributed so team sizes differ by at most one player.
- Team generation is deterministic and repeatable for the same unchanged player pool and team count, with tied scores ordered by unique internal identifier in ascending order.
- Team count must be between two and the number of players, inclusive, is set before generating teams, and defaults to three.
- Editing a player after generation does not automatically regenerate teams and never alters saved history; regeneration reads the current saved player data and creates a new history entry.
- Deleting players is out of scope for version 1 because the requested scope includes only creation and modification.
- There is one shared player pool used for all drafts; matches, schedules, and competition management are out of scope.
- Duplicate names are allowed, and players are identified by a unique internal identifier.
- The app is used by a single organizer with no accounts or login.
- Players are entered manually one at a time; bulk import is out of scope for v1 and considered for a later version.
- Saved draft results store a snapshot of player values at generation time.
