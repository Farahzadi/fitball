# Feature Specification: UI Redesign per Design Screenshots

**Feature Branch**: `002-screenshot-ui-redesign`

**Created**: 2026-12-15

**Status**: Draft

**Input**: User description: "we are going to change the design according to the screenshots in @docs folder"

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Rebranded App Shell with Tab Navigation (Priority: P1)

The organizer opens the app and sees the new PITCHDRAFT brand on every screen: logo and wordmark in the top bar, context pills (feature branch, draft status date, organizer mode), and tab navigation with icons, active underline, and live count badges for Player Pool, Draft Builder, and Draft History.

**Why this priority**: Every other screen depends on the shared shell; consistent branding and navigation must land first so subsequent screens inherit the new identity.

**Independent Test**: Can be fully tested by opening each of the three screens and verifying the brand, pills, tabs, active states, and count badges render identically everywhere.

**Acceptance Scenarios**:

1. **Given** the organizer opens the app, **When** any screen loads, **Then** the top bar shows the PITCHDRAFT logo and wordmark, pills for feature branch, DRAFT date, and "Single Organizer (No Login Required)".
2. **Given** the organizer is on any screen, **When** they click a tab, **Then** the target screen opens and that tab shows the active state (accent color plus underline) with its count badge (e.g., "14 Players", "4 Saved Drafts").
3. **Given** the organizer navigates between tabs, **When** badges change (players added, drafts saved), **Then** badge counts update without reloading the page.

---

### User Story 2 - Redesigned Player Pool (Priority: P1)

The organizer manages the player pool through a redesigned roster screen: a stats strip, search/filter/sort toolbar, a roster table with weight-annotated attribute columns, an attribute weights reference, and a create/edit drawer with sliders, live weighted-score calculation, and explicit validation error states.

**Why this priority**: The player pool is the primary data-entry surface and the starting point for every draft; it receives the highest-frequency interactions (create, edit, search).

**Independent Test**: Can be fully tested by creating, editing, and searching players on the Player Pool screen without visiting any other screen.

**Acceptance Scenarios**:

1. **Given** the pool has players, **When** the organizer opens Player Pool, **Then** the stats strip shows Total Players, Average Rating (x.x / 10.0), Top Seed Base (players with Score ≥ 8.2), and Attribute Weighting ("9 Attributes • Total Weight: 24"); the roster table shows columns ID #, Player Name, Score, Seed, STR, SPD, STA, DRI, SHO, PAS, INT, DEF, GK with weight sublabels like "7 (w:1)", and an Actions column with an Edit button per row.
2. **Given** the roster is visible, **When** the organizer types in the "Search players..." box, selects a seed from the "All Seeds" filter, or changes the "Weighted Score (High to Low)" sort, **Then** the table filters and re-sorts accordingly.
3. **Given** the organizer clicks "+ Create Player", **When** the drawer opens, **Then** it shows a player name input, nine sliders (1 to 10) each with a "Weight: N" chip and value display, a "Live Weighted Overall Score" badge with the weighted-sum formula, a validity line ("✓ Valid rating range (all attributes 1–10)"), and Save Player / Cancel buttons.
4. **Given** valid values in the create drawer, **When** the organizer clicks Save Player, **Then** the player is added to the pool, the drawer closes, and the roster and stats strip update immediately.
5. **Given** the edit drawer with an out-of-range value (e.g., Goalkeeper = 12), **When** the value is entered, **Then** the field shows a red border and message "Value must be an integer between 1 and 10", a "Cannot Save Player" alert appears explaining which attribute is out of range, the live score shows a suspended state ("Calculation suspended due to invalid attribute"), and Save Changes is disabled.
6. **Given** the edit drawer is open, **When** the organizer reads the drawer, **Then** an amber banner states "Modifying this player will not affect past saved drafts in History."

---

### User Story 3 - Redesigned Draft Builder (Priority: P2)

The organizer configures team count, reviews a pre-draft seed breakdown, generates teams, and reviews the result as named team cards with seed chips, balance metrics, and export/print options.

**Why this priority**: Draft generation is the core value of the app; the redesign surfaces the fairness rationale (seeds, variance) that was previously invisible.

**Independent Test**: Can be fully tested on the Draft Builder screen alone: configure, preview seeds, generate, regenerate with a different count, export, and print.

**Acceptance Scenarios**:

1. **Given** the Draft Builder tab is open, **When** the organizer views the Draft Configuration card, **Then** it shows a team-count input (range 2 to the player count) with steppers and a "Default" pill, helper text explaining the range, an "Available Players for Draft" counter (e.g., "14 / 14 Players Selected"), a "Deterministic Seeding Method" explanation (sorted by weighted overall descending, tie-break by internal ID ascending), and a "Generate Fair Seeded Teams" button with a caption stating the player/team distribution.
2. **Given** 14 players and 3 teams, **When** the organizer views the "Pre-Draft Seed Breakdown" panel, **Then** it shows seed tier panels of 3 players each with per-tier average, a remainder tier, a callout explaining that each complete seed contains 3 players and remainders are distributed evenly, and the forecasted team sizes (2 teams of 5, 1 team of 4).
3. **Given** the organizer clicks Generate, **When** generation completes, **Then** a dismissible green success banner shows the result ("Fair Seeded Teams Generated"), the save timestamp, and the team-size distribution; summary chips show Team Count, Pool, Seed Tiers ("4 Complete + Remainder"), and Max Strength Variance with a balance label ("Highly Balanced" when variance ≤ 0.5).
4. **Given** generated results, **When** the organizer views team cards, **Then** each card shows a letter and name ("TEAM A — TITANS"), total strength, player count, average, per-player rows with ID, name, score, and seed or remainder chip, a strength progress bar, and a dashed placeholder row when a squad is smaller than the largest squad.
5. **Given** a result screen, **When** the organizer changes the team count in the "Configure Teams" control, **Then** the regenerate button label reflects the count ("Re-Generate (4 Teams)") and clicking it produces a new result with a new banner and saved history entry.
6. **Given** a result screen, **When** the organizer clicks "Export Draft" or "Print Teams", **Then** the draft is produced as shareable/printable output including teams, players, and scores.
7. **Given** a result screen, **When** the organizer opens the "Seed Distribution Chart" panel, **Then** it explains one player per seed per team, remainder assignment, and the deterministic tie-break.

---

### User Story 4 - Redesigned Draft History (Priority: P2)

The organizer browses saved drafts as titled cards with a quick-view sidebar, opens an immutable snapshot detail page, and inspects any player's frozen rating against the current pool rating in a modal.

**Why this priority**: History proves the immutability guarantee and lets the organizer revisit past drafts; the redesign adds the snapshot-vs-current comparison that was previously impossible to see.

**Independent Test**: Can be fully tested on the Draft History screens: list, quick view, snapshot detail, and rating snapshot modal.

**Acceptance Scenarios**:

1. **Given** saved drafts exist, **When** the organizer opens Draft History, **Then** a stats strip shows Total Drafts Saved, Last Generated, Active Player Pool, and Storage Snapshot Mode ("Immutable Snapshots Active"); draft cards show a title ("Draft Result #004 — Current Session" style), a meta line (timestamp • teams • players • total pool strength), colored team chips with strength and player count, and a "View Full Snapshot" button.
2. **Given** the history list, **When** the organizer selects a draft card, **Then** the card shows a selected state ("Selected Draft" pill, green outline) and a right-side Quick View shows an immutable-snapshot callout, a per-team bar chart of strengths, and an "Open Full History Details" button.
3. **Given** the organizer opens a snapshot, **When** the detail page loads, **Then** it shows a back link, a gold "HISTORICAL SNAPSHOT" banner with save timestamp and a read-only warning ("Player attributes are permanently locked as of the generation timestamp"), and a stats strip (Generated, Configured Teams, Players Drafted, Total Strength, Variance, Status "Archived Match").
4. **Given** a snapshot detail page, **When** the organizer views team grids, **Then** each team shows strength and player count, and each player row shows a status dot, player ID, name, and a color-banded rating (green ≥ 7.0, yellow 6.0–6.9, red ≤ 5.9).
5. **Given** a snapshot detail page, **When** the organizer views the "Historical Player Roster Snapshot" table and clicks export, **Then** the frozen data is produced as CSV or copied to the clipboard, with an amber note that all 9 attributes are frozen per snapshot.
6. **Given** a snapshot detail page, **When** the organizer clicks a player, **Then** a modal opens showing the frozen weighted overall score, nine attribute tiles with weights, the full weighted-sum formula, the player's current pool rating with a "Snapshot Preserved" callout, an info bar stating the historical draft stays locked while future drafts use the current rating, and Close / Print Historical Card buttons.

---

### Edge Cases

- Empty player pool: stats show zeros, roster shows an empty state, and the Draft Builder indicates no players are available.
- Fewer players than the requested team count: team-count input is bounded so teams cannot exceed players.
- Team count boundaries: 1 and values above the player count are rejected with clear messages; 2 and the player count are accepted.
- Attribute boundary values: 1 and 10 are valid; 0, 11, and decimals are rejected with the field error state.
- Duplicate player names (e.g., two "Lucas Silva"): rows are distinguished by their PL-### display ID everywhere.
- Zero remainder players: no remainder tier appears and no placeholder rows are shown.
- Score ties: ordering uses the deterministic tie-break, and the breakdown states it visibly.
- Export on an empty history: no drafts to export; the action is unavailable.
- Print with a large team count: output remains readable (page breaks per team).
- Fewer players than one full seed: all players form the first tier; the breakdown adapts.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The app MUST present the PITCHDRAFT brand (logo and wordmark) in the top bar of every screen.
- **FR-002**: The app MUST use a single dark visual theme with a mint-green accent across all surfaces, including drawers, modals, banners, and tables.
- **FR-003**: The top bar MUST show context pills for the feature branch, the draft status date, and "Single Organizer (No Login Required)".
- **FR-004**: Navigation MUST provide three tabs — Player Pool, Draft Builder, Draft History — each with an icon, an active underline state, and a count badge showing the current player count or saved draft count.
- **FR-005**: Player Pool MUST show a stats strip with Total Players, Average Rating (x.x / 10.0), Top Seed Base (count of players with Score ≥ 8.2), and Attribute Weighting ("9 Attributes • Total Weight: 24").
- **FR-006**: The roster MUST show columns ID #, Player Name, Score, Seed, and the nine attributes (STR, SPD, STA, DRI, SHO, PAS, INT, DEF, GK) with weight sublabels "(w:N)" beneath each value, plus an Actions column with an Edit button per row.
- **FR-007**: Players MUST be displayed with short identifiers in PL-### format derived from roster order; internal identifiers remain unchanged and unseen by users.
- **FR-008**: The roster MUST support client-side search by name, filtering by seed, and sorting by weighted score (high to low).
- **FR-009**: Seed shown on the roster MUST be derived from the player's rank position by weighted score descending, grouped into tiers of 3 (top 3 = Seed 1, next 3 = Seed 2, and so on).
- **FR-010**: Player Pool MUST show an "Attribute Weights Reference" panel listing the nine weights (Strength 1, Speed 3, Stamina 2, Dribble 3, Shooting 3, Passing 3, Intelligence 3, Defence 4, Goalkeeper 2) with Sum = 24.
- **FR-011**: "+ Create Player" MUST open a right-side drawer containing a name input and nine sliders (1–10) with weight chips, a live weighted overall score (weighted sum ÷ 24, rounded half-up to one decimal), the formula breakdown, and a validity line.
- **FR-012**: The edit drawer MUST prefill current values, show the amber banner "Modifying this player will not affect past saved drafts in History", and label its submit button "Save Changes".
- **FR-013**: Any out-of-range attribute value MUST produce a field-level error ("Value must be an integer between 1 and 10"), a "Cannot Save Player" alert naming the offending attribute, a suspended live-score state, and a disabled submit button.
- **FR-014**: Player edits MUST apply only to future drafts; historical draft snapshots remain unchanged.
- **FR-015**: Draft Builder MUST show a Draft Configuration card with a team-count input (range 2 to player count) with steppers and a Default pill, helper text, an "Available Players for Draft" counter, a deterministic seeding method explanation, and a generate call-to-action with a distribution caption.
- **FR-016**: Draft Builder MUST show a Pre-Draft Seed Breakdown with tier panels sized to the team count, per-tier averages, a remainder tier, a distribution callout, and a forecast of final team sizes.
- **FR-017**: After generation, a dismissible green success banner MUST show the result, save timestamp, and team-size distribution.
- **FR-018**: The result MUST show summary chips: Team Count, Pool size, Seed Tiers ("N Complete + Remainder"), and Max Strength Variance with a balance label ("Highly Balanced" when variance ≤ 0.5).
- **FR-019**: Each result team card MUST show a letter and name ("TEAM A — TITANS"), total strength, player count, average, per-player seed or remainder chips, a strength progress bar, and a dashed placeholder row when the squad is smaller than the largest squad.
- **FR-020**: Team strength variance MUST be computed as the difference between the highest and lowest team totals and displayed with min and max values.
- **FR-021**: The organizer MUST be able to regenerate with a changed team count, with the button label reflecting the requested count.
- **FR-022**: The organizer MUST be able to export a generated draft as shareable output and print teams via a print-friendly view.
- **FR-023**: A Seed Distribution panel MUST explain one-player-per-seed distribution, remainder assignment, and the deterministic tie-break.
- **FR-024**: Draft History MUST show a stats strip: Total Drafts Saved, Last Generated, Active Player Pool, and Storage Snapshot Mode ("Immutable Snapshots Active").
- **FR-025**: Draft history entries MUST appear as cards with an auto-generated title ("Draft Result #NNN"), a meta line (timestamp, team count, player count, total pool strength), colored team chips with strength and player count, and a "View Full Snapshot" action.
- **FR-026**: Selecting a draft card MUST show a selected state and a Quick View sidebar with an immutable-snapshot callout, a per-team strength bar chart, and an "Open Full History Details" action.
- **FR-027**: The snapshot detail page MUST show a back link, a gold "HISTORICAL SNAPSHOT" banner with save timestamp, a read-only warning, and a stats strip (Generated, Configured Teams, Players Drafted, Total Strength, Variance, Status "Archived Match").
- **FR-028**: Snapshot team rows MUST show a status dot, player ID, name, and color-banded rating (green ≥ 7.0, yellow 6.0–6.9, red ≤ 5.9).
- **FR-029**: The snapshot detail page MUST include a Historical Player Roster Snapshot table (Player, Name, Weighted, Rating), an amber "All 9 attributes frozen per player snapshot" note, and export as CSV or clipboard.
- **FR-030**: Clicking a player in a historical draft MUST open a rating snapshot modal showing the frozen overall score, nine attribute tiles with weights, the weighted-sum formula, the player's current pool rating, a "Snapshot Preserved" callout, an info bar explaining future drafts use the current rating, and Close / Print Historical Card actions.
- **FR-031**: The rating snapshot modal MUST compare the frozen snapshot rating with the current pool rating using live current values only; no edit-history timeline is shown.
- **FR-032**: Total pool strength shown on history cards MUST equal the sum of the draft's team strengths.
- **FR-033**: All export and print affordances (CSV, clipboard, print) shown in Draft Builder and Draft History MUST be functional.

### Key Entities *(include if feature involves data)*

- **Player**: a pool member with a display ID (PL-###), name, nine weighted attributes (1–10), and a weighted overall score (1.0–10.0).
- **Seed Tier**: a grouping of players by rank position (size 3 on the roster; size equal to team count during a draft), used for labels and breakdowns.
- **Team**: a generated group of players with a letter (A, B, C, ...), a name (TITANS, ROVERS, ...), total strength, player count, and average.
- **Draft**: a saved generation with an auto title ("Draft Result #NNN"), timestamp, team count, and total pool strength.
- **Player Snapshot**: a frozen copy of a player's attributes and score at generation time; never altered by later pool edits.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: All nine reference screens in the design docs have a matching implemented view, verified by a side-by-side visual review with a 100% pass rate on the agreed checklist.
- **SC-002**: A new user can create a rated player in under 2 minutes, including reading the live score.
- **SC-003**: 100% of app surfaces use the unified dark theme with mint-green accent; no screen retains default, unstyled appearance.
- **SC-004**: An organizer can compare a player's snapshot rating with the current pool rating in 2 clicks or fewer from the snapshot detail page.
- **SC-005**: An organizer can judge draft fairness without manual calculation: seed breakdown and strength variance are visible before and after generation.
- **SC-006**: Exporting a draft or printing teams completes in 2 actions or fewer from the result screen.

## Assumptions

- Mockup arithmetic errors are ignored; score and variance formulas follow the established behavior (weighted sum ÷ 24 rounded half-up to one decimal; variance = max team total − min team total).
- Rating color bands are green ≥ 7.0, yellow 6.0–6.9, red ≤ 5.9, as observed in the history detail mockup.
- "Highly Balanced" applies when variance ≤ 0.5; otherwise only the numeric variance is shown.
- "Top Seed Base" threshold is 8.2, as shown in the roster mockup.
- PL-### IDs are presentation-only and derived from roster order; existing internal identifiers are not migrated or changed.
- Team names come from a fixed list per letter (A — TITANS, B — ROVERS, C — ATHLETIC, ...) and are assigned deterministically.
- Draft titles are auto-generated ("Draft Result #NNN"); user-editable titles are out of scope.
- The "Available Players for Draft" counter is shown, but per-player selection is out of scope for this feature; all pool players are always included.
- The rating snapshot modal compares snapshot vs current pool values only; an edit-history/audit trail is out of scope for this feature.
- FR-ID annotations visible inside mockup screenshots are design annotations and are not shipped as UI copy.
- Single-organizer, no-login operation is unchanged.
- Screens render for desktop-first use; mobile optimization is out of scope.
