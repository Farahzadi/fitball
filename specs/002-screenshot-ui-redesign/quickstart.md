# Quickstart and Validation Guide

This guide validates the redesigned application through existing mise tasks, focused frontend checks, and browser flows. It contains no implementation code. Run all commands from the repository root after implementation. The backend schema and API are unchanged; database setup is needed only to run the existing application and regression tests.

## Prerequisites

- **mise** installed and available on `PATH` (minimum from project configuration is 2026.12.7).
- **PostgreSQL 19** running locally, with credentials permitted to create development/test databases.
- `psql` available for the existing database setup task.
- A modern desktop browser with JavaScript, Blob downloads, print support, and clipboard access in a secure context. `localhost` is accepted as a secure context by current browsers; permission can still be denied.
- Go and Node.js do not need to be preinstalled globally: `mise install` provisions **Go 1.27.5** and **Node.js 26.15.0 LTS** from project configuration.
- The nine screenshots under `docs/01-player-pool`, `docs/02-draft-builder`, and `docs/03-draft-history` available for side-by-side review.

Set the local application connection string, changing credentials/host only as needed:

```sh
export DATABASE_URL="postgres://postgres:postgres@localhost:5432/fitball?sslmode=disable"
```

Do not use a production database for setup, reset, integration tests, clipboard/print test data, or this manual scenario.

## Setup

```sh
mise install
mise run install
mise run db-setup
mise run migrate
```

Expected outcomes:

1. `mise install` makes pinned Go and Node.js versions available.
2. `mise run install` downloads existing Go modules and installs the locked frontend dependencies, including version-matched Tailwind CSS v4 and `@tailwindcss/vite` packages.
3. `mise run db-setup` prepares local `fitball` and `fitball_test` databases and grants; it fails clearly if PostgreSQL is unavailable.
4. `mise run migrate` applies only the already-existing migrations. This feature contributes no migration and adds no schema, settings row, or presentation column.
5. Frontend dependency lockfile and Vite production build use the same Tailwind version; no PostCSS configuration is required for the v4 Vite-plugin path.

For a deliberately clean **local development** run only:

```sh
mise run db-reset
mise run migrate
```

`db-reset` must refuse non-local or unrecognized database targets. Never point it at production.

## Run and standard checks

Start both backend and frontend:

```sh
mise run dev
```

Expected outcomes:

- Go API listens on its existing local address (default `http://localhost:8080`).
- Vite serves the SPA at `http://localhost:3000` and proxies `/api` to Go.
- The first screen is fully styled before interaction: PITCHDRAFT brand, three context pills, three tabs, dark green-tinted background, mint accent, and no unstyled flash attributable to missing CSS.
- Existing `/`, `/generate`, `/history`, and `/drafts/:draftId` routes work directly and after reload. No CORS or new API configuration is introduced.
- Browser developer tools show Tailwind-generated CSS loaded through the normal Vite asset pipeline and no Tailwind/PostCSS plugin errors.

Run complete automated and static checks:

```sh
mise run test
mise run lint
mise run build
```

Run focused frontend checks while iterating:

```sh
npm --prefix frontend run test
npm --prefix frontend run lint
npm --prefix frontend run build
```

Expected outcomes:

- `test`: Existing Go domain, HTTP contract, and PostgreSQL integration tests still pass; Solid/Vitest tests and new focused presentation/interaction tests pass. Integration tests use `fitball_test`, not `fitball`.
- `lint`: Existing Go formatting/vet plus frontend ESLint and TypeScript checks pass. Solid markup uses `class`, not `className`.
- `build`: `tsc --noEmit && vite build` succeeds, Tailwind emits production CSS, and existing Go server build succeeds. No dynamic class-name construction leaves required production utilities missing.
- No backend source or migration change is needed to make any check pass.

## End-to-end acceptance walkthrough

Use a fresh local database for the primary sequence. The primary dataset has **14 current players** so the three-team and four-team examples match the spec. Give players known attribute sets and record their API UUIDs when testing tie-breaks. Displayed PL-### labels are presentation positions, not creation identifiers. Exact example scores below are validation aids, not additional scoring rules.

### A. Shared PITCHDRAFT shell and live navigation — User Story 1, FR-001–FR-004, SC-003

1. Open `/` with empty local history and inspect the top bar.
2. Navigate using Player Pool, Draft Builder, and Draft History tabs; then open any saved snapshot after creating one in scenario F.
3. Create a player and generate a draft in later scenarios, observing badges after each success.
4. Reload each route.

Expected:
- Logo and `PITCHDRAFT` wordmark appear on every route and behind every drawer/modal context.
- Pills read `Feature branch: 002-screenshot-ui-redesign`, `DRAFT: No saved drafts` or the newest saved UTC `YYYY-MM-DD`, and `Single Organizer (No Login Required)`.
- All tabs have icons and active accent/underline. Snapshot detail keeps Draft History active.
- Player Pool and Draft Builder badges show full current player count; Draft History shows saved draft count with correct singular/plural copy.
- Counts update after successful create/generation without page reload and do not change when roster search/filter reduces visible rows.
- No screen, drawer, modal, banner, or table retains a light or default unstyled treatment.

### B. Player Pool stats, display IDs, seeds, and toolbar — User Story 2, FR-005–FR-010

1. Create 14 players with varied overalls, including at least one score tie and two players named **Lucas Silva**.
2. Open Player Pool and inspect stats, full roster, and Attribute Weights Reference.
3. Record the default roster's weighted-score-descending order and internal-UUID tie-break, then verify the resulting PL-### labels.
4. Search `lucas`, choose a seed under All Seeds, and change Weighted Score (High to Low) ordering.

Expected:
- Total Players is 14; Average Rating is full-pool mean displayed `x.x / 10.0`; Top Seed Base counts only Score ≥ 8.2; weighting reads `9 Attributes • Total Weight: 24`.
- Columns are ID #, Player Name, Score, Seed, STR, SPD, STA, DRI, SHO, PAS, INT, DEF, GK, Actions. Attribute weights appear as `(w:N)` and each row has Edit.
- Weights are Strength 1, Speed 3, Stamina 2, Dribble 3, Shooting 3, Passing 3, Intelligence 3, Defence 4, Goalkeeper 2; Sum = 24.
- PL labels equal one-based rank in the default roster order—Score descending, internal UUID ascending for ties—from `PL-001`, padded to three digits. Default rows therefore show PL labels ascending while scores descend. Duplicate names have different labels. Search/filter/sort reorders rows without renumbering them.
- The same PL mapping appears in the seed breakdown, team cards, history snapshots, modal, and exports while the pool is stable. Creating a player or changing an overall recomputes the mapping from the current pool; internal UUIDs remain unchanged and unseen.
- Roster seeds use those same default-roster ranks in groups of three: ranks 1–3 Seed 1, 4–6 Seed 2, and so on. Score ties use internal UUID, not name or PL label.
- Search is trimmed case-insensitive name substring; seed filter and score sort compose correctly. Stats and nav badge still describe all 14 players.

### C. Create drawer and live score — User Story 2, FR-011, SC-002

1. Click `+ Create Player`.
2. Enter a name and adjust all nine sliders/value displays.
3. Independently calculate weighted sum and overall for one attribute set.
4. Click Save Player.

Expected:
- Right-side dark drawer contains name, nine 1–10 sliders, Weight chips, current values, full weighted-sum formula, `Live Weighted Overall Score`, valid range line, Save Player, and Cancel.
- Live score equals weighted sum ÷ 24 rounded half-up to one decimal and updates with every valid attribute edit.
- Valid line reads `✓ Valid rating range (all attributes 1–10)`.
- Successful save closes drawer, persists server UUID/overall, refreshes roster/stats/badges, and creates no draft history entry.
- A new user can complete create, including reading live score, in under 2 minutes (SC-002).
- Cancel closes without mutation; keyboard focus enters the drawer and returns to Create Player after close.

### D. Edit validation and future-only player changes — User Story 2, FR-012–FR-014

1. Open Edit for an existing player and confirm prefilled values and `Save Changes` label.
2. Enter Goalkeeper = 12, then test 0, 11, a decimal, and a blank/non-numeric editable value where supported.
3. Test boundaries 1 and 10 and restore valid values.
4. Save a real name/attribute change; reopen a pre-edit saved snapshot after scenario F.

Expected:
- Amber banner states `Modifying this player will not affect past saved drafts in History.`
- Every invalid attribute shows red border and `Value must be an integer between 1 and 10`, dark `Cannot Save Player` alert naming the attribute, `Calculation suspended due to invalid attribute`, and disabled Save Changes.
- Multiple offending attributes are all identified. Blank name has its own error and disables save without replacing a valid attribute score with suspended state.
- Values 1 and 10 are accepted and live score resumes. Server field errors, if forced around client validation, map to the same design field copy while raw API remains `<name> must be an integer between 1 and 10.`
- Successful edit updates current pool only. Past saved names, attributes, scores, teams, totals, and variance remain unchanged.

### E. Draft Configuration and Pre-Draft Seed Breakdown — User Story 3, FR-015/FR-016, SC-005

1. With 14 players, open Draft Builder and select team count 3 using steppers and direct input.
2. Inspect Available Players, deterministic method, generate caption, every seed panel, remainder, and forecast.
3. Change count to 4 and compare forecast.

Expected:
- Input range is 2–14, with Default pill or explicit unavailable-default explanation, helper text, `14 / 14 Players Selected`, and no per-player selection controls.
- Method copy states weighted overall descending and internal ID ascending tie-break. CTA reads `Generate Fair Seeded Teams` with correct distribution caption.
- For 3 teams: four complete tiers of three, two Remainder players, per-tier averages, one-player-per-seed explanation, and forecast `2 teams of 5, 1 team of 4`.
- For 4 teams: three complete tiers of four, two Remainder players, and forecast `2 teams of 4, 2 teams of 3`.
- Fairness is understandable before generation without manual grouping or calculation (SC-005).

### F. Generate result, metrics, export, and print — User Story 3, FR-017–FR-020, FR-022/FR-023, FR-032/FR-033, SC-005/SC-006

1. Select 3 teams and click Generate Fair Seeded Teams.
2. Inspect banner, summary chips, all team cards, Seed Distribution Chart, and member order.
3. Click Export Draft and inspect downloaded CSV.
4. Click Print Teams and inspect browser print preview; cancel after review.

Expected:
- Dismissible green banner contains `Fair Seeded Teams Generated`, saved timestamp, and `2 teams of 5, 1 team of 4`. Dismissal hides only banner.
- Chips show Team Count 3, Pool 14 Players, Seed Tiers `4 Complete + Remainder`, and non-negative max-minus-min variance with min/max values. `Highly Balanced` appears only when variance ≤ 0.5.
- Cards are `TEAM A — TITANS`, `TEAM B — ROVERS`, `TEAM C — ATHLETIC`; totals equal member score sums, player counts are 5/5/4, and averages are calculated from totals rather than copied from mockups.
- Every member shows PL-###, name, score, Seed 1–4 or `Remainder`. Smaller Team C has one dashed no-remainder placeholder; placeholders have no score and do not appear in CSV.
- Bars reflect relative totals and have numeric text. Seed Distribution explains one player per complete seed per team, remainder assignment, and UUID tie-break.
- Export completes in one button action plus normal browser download behavior and filename is `pitchdraft-draft-NNN.csv`. It includes every actual team/player/score, fixed metadata and nine attributes, properly quoted Unicode/punctuation, RFC 3339 timestamp, and no placeholder.
- Print is available in one button action plus the browser dialog, includes all teams/players/scores/summary, hides controls/navigation, expands overflow, and keeps team page breaks readable (SC-006).
- History badge increments once and Total Pool Strength equals the three team strengths.

### G. Regenerate with four teams — User Story 3, FR-016–FR-023

1. On the result screen, change Configure Teams to 4.
2. Confirm CTA reads `Re-Generate (4 Teams)` and submit.
3. Compare the new result with the prior history entry.

Expected:
- New banner/result and one additional saved history entry appear; previous result is unchanged.
- Four fixed identities use Team D — WANDERERS and orange for the fourth chip. Sizes are 4/4/3/3, with correct placeholders only in smaller squads.
- Summary shows `3 Complete + Remainder`; totals, averages, variance, min/max, bars, exports, and print reflect the new response.
- Rapid double submission is prevented while pending. A forced failed request adds no history entry and retains prior result/configuration.

### H. Draft History cards and Quick View — User Story 4, FR-024–FR-026, FR-032

1. Open Draft History after scenarios F/G.
2. Verify title numbering against oldest-first `createdAt, id` order while cards remain newest first.
3. Select each card and inspect Quick View and team bars.
4. Reload.

Expected:
- Stats show Total Drafts Saved, newest Last Generated, current Active Player Pool, and `Immutable Snapshots Active`.
- Titles are `Draft Result #001`, `#002`, and so on without custom subtitles. Only newest has `— Current Session`, including after reload.
- Meta lines show timestamp, team count, player count, and Total Pool Strength equal to team-strength sum. Chips show fixed team color/name, strength, and count.
- Selected card has green outline and `Selected Draft` pill. Quick View shows immutable callout, per-team numeric strength bars, and `Open Full History Details`.
- View Full Snapshot and Quick View action open `/drafts/:draftId` for the selected UUID; Draft History tab remains active.

### I. Immutable detail, roster CSV, and clipboard — User Story 4, FR-027–FR-029, FR-032/FR-033

1. Open the older three-team snapshot.
2. Inspect gold banner, stats, team grids, and Historical Player Roster Snapshot.
3. Export CSV and compare records with the detail response.
4. Copy CSV, paste into a plain-text editor, then deny clipboard permission and use the fallback.

Expected:
- Back link returns to history. Gold `HISTORICAL SNAPSHOT` banner includes derived title/save timestamp and read-only warning `Player attributes are permanently locked as of the generation timestamp`.
- Stats show Generated, Configured Teams, Players Drafted, Total Strength, Variance, and Status `Archived Match`.
- Player rows show status dot, PL-###, frozen name, and banded frozen rating: green ≥ 7.0, yellow 6.0–6.9, red ≤ 5.9.
- Roster columns Player, Name, Weighted, Rating use frozen weighted-sum numerator and frozen overall. Amber note states all 9 attributes are frozen per player snapshot.
- CSV and clipboard contain identical records/column order apart from download-only BOM; frozen attributes and scores match API exactly. Spreadsheet-like player names are neutralized against formula execution.
- Successful copy announces only after browser promise resolves. Denial/unavailability opens selectable CSV fallback and never reports false success.

### J. Rating snapshot modal, current comparison, and historical print — User Story 4, FR-030/FR-031, FR-033, SC-004

1. From snapshot detail, click one player whose current pool rating was changed in scenario D.
2. Inspect frozen score, nine attribute tiles/weights, formula, current rating, Snapshot Preserved, and info bar.
3. Click Print Historical Card and review preview; cancel, then Close.
4. Simulate current-player fetch failure and retry.

Expected:
- Comparison is visible after one click from detail, within SC-004's 2-click maximum.
- Frozen values remain from the snapshot; current overall alone comes from a fresh current pool response. No edit timeline is present.
- Copy explains historical draft remains locked while future drafts use current rating.
- Print output isolates the player's historical card and comparison, with no navigation or obscured full page. Close restores focus to invoking player row.
- Fetch failure leaves frozen content intact and shows retryable current-unavailable state, never a fabricated current score.

### K. Edge-case matrix — spec Edge Cases and FR boundary behavior

Run these checks with controlled local datasets, preserving production data:

| Case | Action | Expected |
|---|---|---|
| Empty player pool | Open all three tabs. | Zeroed stats, roster empty state, no players available, generation disabled, empty history actions unavailable. |
| Too few players | Use zero or one player. | No valid team count; at-least-two-players explanation; no POST-generated history entry. |
| Two players/default 3 | Load builder with persisted default 3. | Effective input bounded to 2; saved default labelled unavailable; no silent settings write; 2 can generate. |
| Team-count boundaries | Try 1, above player count, decimals, 2, and player count. | Invalid values rejected clearly; 2 and player count accepted; 50-team maximum dataset remains labelled through AZ. |
| Attribute boundaries | Try 1, 10, 0, 11, decimals. | 1/10 valid; all others exact invalid treatment from scenario D. |
| Duplicate names | Create two Lucas Silva entries and find everywhere. | Distinct PL-### in roster, result, snapshot, modal, CSV; UUID still drives API operations. |
| Zero remainder | Generate with 14 players/7 teams or 14 teams. | No remainder tier/chip/summary fragment and no dashed placeholders. |
| Score ties | Create equal overalls and generate repeatedly. | UUID ascending order visible in explanation and consistent memberships; new drafts have new UUID/timestamp only. |
| Empty history export | Open history before first generation. | No draft export/copy action available; no empty file created. |
| Large print | Generate high team count and open print preview. | Page breaks per team, no clipped overflow/orphaned controls, readable players/scores. |
| Fewer players than full roster seed | Use one or two players. | All players form Seed 1; no empty seed panels invented. |
| Clipboard denied | Deny permission and Copy CSV. | Selectable fallback works; no false success or application mutation. |
| Refresh/output failure | Force network failure after saved generation. | Saved result remains distinguishable from history-refresh failure; no duplicate local draft or data loss. |

### L. Nine-screen visual review — SC-001, SC-003, SC-005

At one agreed desktop viewport, compare implemented states side by side with every reference:

1. `01-player-pool-roster.png` — stats, toolbar, weighted columns, weights reference.
2. `02-create-rated-player-drawer.png` — dark-adapted drawer, sliders, formula, actions.
3. `03-edit-player-validation-error.png` — dark-adapted edit drawer, amber banner, red invalid state.
4. `01-draft-config-seed-breakdown.png` — configuration, method, tier averages, remainder, forecast.
5. `02-generated-3-teams-result.png` — banner, chips, named teams, placeholders, seed explanation.
6. `03-configured-4-teams-result.png` — regeneration count, fourth team identity/color, changed distribution.
7. `01-draft-history-list.png` — stats, chronological titles/newest Current Session, selection, Quick View.
8. `02-historical-snapshot-detail.png` — gold banner, stats, team grids, frozen roster/export.
9. `03-player-rating-snapshot-modal.png` — dark-adapted modal, frozen attributes/formula, current comparison, print action.

Expected:
- Every screen passes the agreed checklist for layout, content, state, and interactions; SC-001 requires 100% across all nine.
- FR-ID annotations and mockup arithmetic/nonsensical placeholder cells are not shipped. Light overlay mockups follow the canonical dark theme. Copy choices remain `Feature branch:`, named teams, and `Remainder`.
- All surfaces use the canonical `#0B1512` / mint token system with no default browser-looking residue; SC-003 passes.
- Functional acceptance A–K accompanies visual review; pixels alone do not prove live data, immutability, export, or print.

## Automated verification map

| Test surface | Required focused coverage |
|---|---|
| Frontend presentation derivation tests | Fixed weights/weighted sums; half-up score and average formatting; PL default-roster weighted rank, internal-ID tie-break, >999 extension, stable-pool cross-screen mapping, recomputation after roster changes, and no renumbering after view sort/filter; roster groups of three; draft groups of `k`; all remainder sizes; zero remainder; stats/full-pool behavior; rating thresholds 5.9/6.0/6.9/7.0; titles oldest-first/newest Current Session; team identity through AZ; total/variance/balance threshold 0.5. |
| Frontend CSV tests | Stable columns/rows; actual members only; frozen attributes; UTF-8/CRLF conventions; comma/quote/newline/Unicode escaping; formula-injection neutralization; filename numbering; clipboard text equivalence; empty result unavailable. |
| Solid shell/component tests | Brand/pills/tab route ownership; count singular/plural and mutation refresh; initial-load/refresh failure; stats/search/filter/sort without PL reassignment; drawer create/edit prefill and live score; every invalid attribute state; server-field-to-design-copy mapping; Cancel/success/failure/focus states. |
| Solid builder/result tests | Default and pool-safe effective count; bounded steppers; 14-player 3/4-team forecasts; pending duplicate prevention; generation failure preserving old result; success banner dismissal; summary/named cards/placeholders; regeneration label; export and print actions invoked with loaded result. |
| Solid history/detail/modal tests | Newest-first cards with chronological titles; selection/Quick View; empty history; snapshot-only aggregates and rating bands; full frozen roster; current fresh fetch comparison; current failure/retry; modal close focus; historical print isolation. |
| Existing API-client tests | All eight endpoint paths and unchanged JSON shapes; error envelope parsing; field paths; network/invalid responses; no presentation fields added to request types. |
| Existing Go domain/HTTP/PostgreSQL tests | Unchanged scoring, deterministic generation, dynamic count validation, status/error contract, atomic persistence, and snapshot isolation after current-player edits. Any failure is regression, not an invitation to change backend for styling. |
| Manual browser checks | Nine-screen visual checklist; SC-002 create timing; keyboard/focus; dark-theme coverage; Blob download inspection; clipboard success/denial; Print Teams large-count layout; Print Historical Card; SC-004 click count and SC-006 action count. |

Automated tests can prove derivation and interaction correctness, but SC-001's side-by-side visual pass, SC-002's new-user timing, and print/clipboard browser behavior require the manual checks above.
