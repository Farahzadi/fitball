# Tasks: UI Redesign per Design Screenshots

**Input**: Design documents from `/specs/002-screenshot-ui-redesign/`
**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/api.md, quickstart.md
**Tests**: Included — plan.md "Testing" section and quickstart.md "Automated verification map" explicitly require focused Vitest coverage for presentation derivations, interactions, exports, and route states.
**Constitution**: `.specify/memory/constitution.md` is an unfilled placeholder template with no ratified principles; no constitution gates apply (plan.md Constitution Check: PASS).

**Organization**: Tasks grouped by user story; each story independently implementable and testable. All paths are under `frontend/` unless noted. Backend (`backend/`, migrations) is UNCHANGED — no task touches it.

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Tailwind CSS v4 styling system per research.md §1–2

- [X] T001 Add version-matched Tailwind CSS v4 (`tailwindcss` v4) and `@tailwindcss/vite` v4 as devDependencies in frontend/package.json, run install, and lock the resolved versions in frontend/package-lock.json (no PostCSS/Autoprefixer config, no component library, no CSS-in-JS runtime — research.md §1)
- [X] T002 [P] Register the `@tailwindcss/vite` plugin beside the existing Solid plugin in frontend/vite.config.ts
- [X] T003 [P] Create frontend/src/styles.css: `@import "tailwindcss"`, CSS-first `@theme` tokens for the canonical palette from research.md §2 (`--color-surface-base` #0B1512, surface-card, surface-inset, border-subtle/strong, text-primary/secondary/muted, accent-mint #2EE6A0, accent-on-mint, accent-soft, rating-good/warning/danger, success/warning/gold/error banner tokens, team-a/b/c/d), minimal global element defaults, reusable component classes for pills/stat cards/table cells, focus rings with accent-mint, and `@media print` rules per research.md §14 (ink-saving white background, page breaks per team, hide nav/controls)
- [X] T004 Import frontend/src/styles.css once in frontend/src/index.tsx (single stylesheet entry; depends on T003)

**Checkpoint**: `npm --prefix frontend run build` emits Tailwind-generated CSS through the Vite plugin.

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Shared presentation derivations, export serializer, and reactive query owner that all four user stories consume. No user story work starts before this phase.

- [X] T005 Extend frontend/src/types.ts with client-only types for the derived entities in data-model.md: PlayerPresentation, PoolStatistics, TeamPresentation, DraftPresentation, RatingSnapshotComparison, draft seed tiers, and transient drawer/modal/selection state. Existing API types (`Player`, `SnapshotPlayer`, `HistoryPlayer`, `Team`, `DraftResult`, `DraftHistoryEntry` from contracts/api.md) stay unchanged and remain the server boundary.
- [X] T006 Create frontend/src/api/store.ts as the single shared reactive query/state owner (research.md §3): initial loads of `GET /players` and `GET /drafts`; refresh players after successful create/update, refresh drafts and players after successful generation; badge counts derive only from these canonical collections; refresh failure retains last successful collection with a visible warning; before first successful load badges show an em dash, never a fabricated zero. Implement per data-model.md "Shared shell and navigation — FR-001 through FR-004" validation rules.
- [X] T007 Create frontend/src/presentation/players.ts: `weightedSum` (Σ attribute × fixed weight), `overall` = half-up(`weightedSum`/24, 1 decimal), `displayId` PL-### from one-based `rosterRank` over `overall DESC, id ASC` (recomputed from the full current pool whenever pool data changes; never renumbered by view filters), `rosterSeed` = floor((rank−1)/3)+1, `ratingBand` (green ≥ 7.0, yellow 6.0–6.9, red ≤ 5.9), `searchText` (trimmed case-folded name), and `PoolStatistics`. Cite data-model.md `PlayerPresentation.displayId`, `PlayerPresentation.rosterRank`, `PlayerPresentation.rosterSeed`, `PlayerPresentation.weightedSum`, `PlayerPresentation.ratingBand`, `PlayerPresentation.searchText`, `Player.overall`, `PoolStatistics.totalPlayers`, `PoolStatistics.averageRating`, `PoolStatistics.topSeedBase`, `PoolStatistics.attributeWeighting`.
- [X] T008 [P] Create frontend/src/presentation/drafts.ts: team `letter` (1–26 → A–Z, 27–50 → AA–AZ), fixed `name` table and `colorToken` repeat per research.md §7, `heading` "TEAM X — NAME", `playerCount`/`totalStrength`/`average`/`progressRatio`; `DraftPresentation.titleNumber` (oldest-first `createdAt ASC, id ASC`, padded ≥3 digits), `title` with " — Current Session" on the newest entry only, `createdDisplay` UTC `YYYY-MM-DD HH:mm:ss`, `totalPoolStrength`, `minimumTeamStrength`/`maximumTeamStrength`, `variance`, `balanceLabel` ("Highly Balanced" only when variance ≤ 0.5), `seedTierSummary`, `sizeDistribution`, `filenameStem`; draft seed tiers q=floor(n/k), r=n mod k with per-tier averages and remainder labels. Cite data-model.md `TeamPresentation.letter`, `TeamPresentation.name`, `TeamPresentation.heading`, `TeamPresentation.colorToken`, `TeamPresentation.playerCount`, `TeamPresentation.totalStrength`, `TeamPresentation.average`, `TeamPresentation.progressRatio`, `DraftPresentation.titleNumber`, `DraftPresentation.title`, `DraftPresentation.createdDisplay`, `DraftPresentation.totalPoolStrength`, `DraftPresentation.minimumTeamStrength`, `DraftPresentation.maximumTeamStrength`, `DraftPresentation.variance`, `DraftPresentation.balanceLabel`, `DraftPresentation.seedTierSummary`, `DraftPresentation.sizeDistribution`, `DraftPresentation.filenameStem`, and the "Draft Seed — FR-016, FR-019, FR-023" rules of derived entity Seed.
- [X] T009 [P] Create frontend/src/presentation/export.ts: deterministic CSV serializer per research.md §12 — UTF-8 BOM, CRLF endings, comma delimiters, RFC 4180 quoting, formula-injection neutralization (apostrophe-prefix cells starting with `=`, `+`, `-`, `@`, tab, CR), Blob download with revoked object URL, filename `pitchdraft-draft-NNN.csv`, and clipboard text parity (same records minus BOM). Use the normative 23-column order cited from data-model.md "Draft History, snapshot comparison, and output — FR-024 through FR-033" validation rules (items 1–23, optional `Current Overall` column only for historical comparison exports).
- [X] T010 [P] Create frontend/src/presentation/players.test.ts covering the quickstart.md verification map: fixed weights/weighted sums, half-up score formatting, PL default-roster weighted rank, internal-UUID tie-break, >999 padding, recomputation after pool changes, no renumbering after sort/filter, roster groups of three, stats full-pool behavior, rating thresholds 5.9/6.0/6.9/7.0
- [X] T011 [P] Create frontend/src/presentation/drafts.test.ts: chronological title numbering with Current Session newest-only, team identity through AZ/AA–AZ, variance/balance threshold 0.5, sizeDistribution, draft tiers for all remainder sizes including r=0
- [X] T012 [P] Create frontend/src/presentation/export.test.ts: stable column order/rows, actual members only (no placeholders), frozen attributes, escaping of comma/quote/newline/Unicode, formula neutralization, filename numbering, clipboard text equivalence, empty result unavailable

**Checkpoint**: Foundation ready — all stories consume these helpers; run `npm --prefix frontend run test` green before proceeding.

---

## Phase 3: User Story 1 — Rebranded App Shell with Tab Navigation (Priority: P1) 🎯 MVP

**Goal**: PITCHDRAFT brand, context pills, and three-tab navigation with icons, active underline, and live count badges on every route (spec.md US1, FR-001–FR-004).

**Independent Test**: Open `/`, `/generate`, `/history`, and a saved `/drafts/:draftId`; brand, pills, tabs, active states, and count badges render identically everywhere; badges update after a player create and a generation without reload.

### Implementation for User Story 1

- [X] T013 [US1] Implement frontend/src/components/AppShell.tsx: PITCHDRAFT logo and wordmark, three exact context pills (`Feature branch: 002-screenshot-ui-redesign`, `DRAFT: <newest saved UTC YYYY-MM-DD>` or `DRAFT: No saved drafts`, `Single Organizer (No Login Required)`), three tabs (Player Pool, Draft Builder, Draft History) each with an icon, mint active text + underline, and count badges with grammar `0 Players`/`1 Player`/`N Players` and `0 Saved Drafts`/`1 Saved Draft`/`N Saved Drafts`; route ownership: `/` → Player Pool, `/generate` → Draft Builder, `/history` and `/drafts/:draftId` → Draft History; badges read full canonical collections from src/api/store.ts, never filtered rows; em-dash badge before first successful load. Cite data-model.md "Shared shell and navigation — FR-001 through FR-004" validation rules.
- [X] T014 [US1] Wire the shell around the routed outlet in frontend/src/App.tsx so every route (including overlays) renders the shared brand/pills/tabs, and pages consume the shared store from src/api/store.ts; keep frontend/src/router.ts routes (`/`, `/generate`, `/history`, `/drafts/:draftId`) unchanged
- [X] T015 [P] [US1] Create frontend/src/components/AppShell.test.tsx: brand and pill copy, route ownership and active underline states, badge singular/plural grammar, badge refresh after store mutation without reload, initial-load em-dash, refresh-failure retention of last good counts

**Checkpoint**: US1 fully functional — shell identity visible and testable on every screen.

---

## Phase 4: User Story 2 — Redesigned Player Pool (Priority: P1)

**Goal**: Stats strip, search/filter/sort toolbar, weighted roster table, weights reference, and create/edit drawer with sliders, live weighted score, and explicit validation (spec.md US2, FR-005–FR-014).

**Independent Test**: On the Player Pool screen alone: create a player, edit a player (including an out-of-range attribute), search/filter/sort the roster, and watch stats and badges update.

### Implementation for User Story 2

- [X] T016 [P] [US2] Create frontend/src/components/PlayerDrawer.tsx: right-side dark drawer for create/edit; player name input; nine 1–10 sliders with editable value display and `Weight: N` chips; `Live Weighted Overall Score` badge with the weighted-sum formula; validity line `✓ Valid rating range (all attributes 1–10)`; per-field error `Value must be an integer between 1 and 10` with red border; `Cannot Save Player` dark alert naming every offending attribute; `Calculation suspended due to invalid attribute` score state; disabled Save while invalid; edit mode prefills current values, shows the exact amber banner `Modifying this player will not affect past saved drafts in History.` and label `Save Changes` (create uses `Save Player`); Cancel without mutation; success closes drawer and refreshes shared players; failure keeps values and drawer open; maps server field errors `attributes.<name>` to the canonical design copy while preserving the error envelope; focus trap, Escape, scrim, scroll lock, focus restore. Cite data-model.md `Player.name` (required, trimmed, non-blank, duplicates allowed), the nine attribute columns (integer 1–10), and the "Player Pool, drawer, and edits — FR-005 through FR-014" validation rules.
- [X] T017 [P] [US2] Adapt frontend/src/components/PlayerForm.tsx for the dark drawer presentation, reusing existing create (POST /players) and full-replace update (PUT /players/{playerId}) behavior without changing request shapes
- [X] T018 [US2] Rebuild frontend/src/pages/PlayersPage.tsx: stats strip (Total Players, Average Rating `x.x / 10.0`, Top Seed Base count of Score ≥ 8.2, `9 Attributes • Total Weight: 24`), toolbar with `Search players...` (trimmed case-insensitive substring), `All Seeds` seed filter built from full-pool roster seeds, and `Weighted Score (High to Low)` sort; roster table columns ID #, Player Name, Score, Seed, STR, SPD, STA, DRI, SHO, PAS, INT, DEF, GK each with `(w:N)` weight sublabel, plus Actions with Edit per row; Attribute Weights Reference panel (Strength 1, Speed 3, Stamina 2, Dribble 3, Shooting 3, Passing 3, Intelligence 3, Defence 4, Goalkeeper 2; Sum = 24); empty-pool state; search/filter/sort operate on a decorated copy and never renumber PL assignments; open PlayerDrawer for create/edit. Cite data-model.md `PlayerPresentation.displayId`, `PlayerPresentation.rosterSeed`, `PlayerPresentation.searchText`, `PoolStatistics.totalPlayers`, `PoolStatistics.averageRating`, `PoolStatistics.topSeedBase`, `PoolStatistics.attributeWeighting`, `Player.name`.
- [X] T019 [P] [US2] Create frontend/src/components/PlayerDrawer.test.tsx: create/edit prefill, live score on valid edits, every invalid attribute state (0, 11, decimal, blank, non-numeric), blank-name independent disable without suspending a valid score, multiple offending attributes named, server-field-to-design-copy mapping, success closes + refreshes, failure retains values, Cancel no mutation, focus restore
- [X] T020 [P] [US2] Create frontend/src/pages/PlayersPage.test.tsx: stats always describe the full pool under filters, case-insensitive substring search, seed filter options from the full pool, sort/filter composition without PL reassignment, empty state
- [X] T021 [US2] Update frontend/src/components/PlayerForm.test.tsx for dark drawer markup and validation states while keeping existing API-client behavior assertions green

**Checkpoint**: US1 and US2 both independently functional.

---

## Phase 5: User Story 3 — Redesigned Draft Builder (Priority: P2)

**Goal**: Team-count configuration, pre-draft seed breakdown, generation, named team cards with balance metrics, regeneration, export, and print (spec.md US3, FR-015–FR-023).

**Independent Test**: On the Draft Builder screen alone: configure team count, review the seed forecast, generate, regenerate with a different count, export CSV, and print.

### Implementation for User Story 3

- [X] T022 [P] [US3] Create frontend/src/components/SeedBreakdown.tsx: pre-draft tier panels sized to the selected team count with per-tier averages, a remainder tier, the one-player-per-seed-per-team callout, the forecasted final team sizes (`r` teams of `q+1`, `k−r` teams of `q`, larger squads first), and the deterministic tie-break (internal ID ascending) explanation; omit remainder UI when r=0. Cite data-model.md derived entity Seed "Draft Seed — FR-016, FR-019, FR-023" rules.
- [X] T023 [P] [US3] Create frontend/src/components/TeamCard.tsx: heading `TEAM X — NAME` (letter/name/color from src/presentation/drafts.ts), total strength, player count, average (2 decimals), per-member rows with PL-###, name, score, and `Seed N` or `Remainder` chip, strength progress bar scaled to the largest team total in the result, and dashed placeholder rows only for squads smaller than the largest squad when a remainder exists; placeholders carry no identity/score and are excluded from data. Cite data-model.md `TeamPresentation.letter`, `TeamPresentation.name`, `TeamPresentation.heading`, `TeamPresentation.colorToken`, `TeamPresentation.playerCount`, `TeamPresentation.totalStrength`, `TeamPresentation.average`, `TeamPresentation.progressRatio`.
- [X] T024 [US3] Rebuild frontend/src/pages/GeneratePage.tsx: Draft Configuration card with team-count input (range 2..player count, steppers + direct input), `Default` pill from the saved default or explicit `Default: <saved> (Unavailable)` helper when out of range, range helper text, `Available Players for Draft` counter (`n / n Players Selected`), deterministic seeding method explanation, and `Generate Fair Seeded Teams` CTA with the player/team distribution caption; Pre-Draft Seed Breakdown via SeedBreakdown; dismissible green success banner (`Fair Seeded Teams Generated`, save timestamp, team-size distribution); summary chips Team Count, Pool, Seed Tiers (`N Complete` / `N Complete + Remainder`), Max Strength Variance with min/max and `Highly Balanced` when ≤ 0.5; Configure Teams control relabels CTA `Re-Generate (k Teams)`; pending generation disables duplicate submission; failure retains prior result and adds no history entry; fewer than two players disables input/generation with explanation. Cite data-model.md `AppSettings.default_team_count`, the "Draft Seed — FR-016, FR-019, FR-023" rules, `DraftPresentation.variance`, `DraftPresentation.balanceLabel`, `DraftPresentation.sizeDistribution`, and the "Draft Builder and generation — FR-015 through FR-023" validation rules.
- [X] T025 [US3] Adapt frontend/src/components/TeamList.tsx to compose named TeamCard grids from a result's teams (actual members only, placeholders rendered by TeamCard, no exported/aggregate inclusion of placeholders)
- [X] T026 [US3] Wire Export Draft (CSV download via src/presentation/export.ts using the generated result) and Print Teams (`window.print()` with the print stylesheet; page breaks per team; hide navigation/drawers/transient controls; expand overflow) in frontend/src/pages/GeneratePage.tsx; both disabled without a loaded result
- [X] T027 [P] [US3] Update frontend/src/pages/GeneratePage.test.tsx: default and pool-safe effective count handling, bounded steppers, 14-player 3-team and 4-team forecasts, pending duplicate-submission prevention, generation failure preserving the old result, success banner dismissal, named cards and placeholders, regeneration button label, export and print invoked only with a loaded result
- [X] T028 [P] [US3] Create frontend/src/components/TeamCard.test.tsx: team identity/color through D, member rows and Seed/Remainder chips, placeholder rendering only for smaller squads with remainder, average/progress derivation, exclusion of placeholders from aggregates
- [X] T029 [P] [US3] Create frontend/src/components/SeedBreakdown.test.tsx: tier sizing by team count, per-tier averages, remainder zero/partial, forecast strings, zero-remainder UI omission

**Checkpoint**: US1–US3 all independently functional.

---

## Phase 6: User Story 4 — Redesigned Draft History (Priority: P2)

**Goal**: History stats, titled selectable cards with Quick View, immutable snapshot detail with CSV/clipboard export, and snapshot-vs-current rating modal (spec.md US4, FR-024–FR-033).

**Independent Test**: On the Draft History screens alone: browse cards, select and Quick View, open a snapshot detail, export/copy CSV, and open a player's rating comparison modal.

### Implementation for User Story 4

- [X] T030 [P] [US4] Create frontend/src/components/HistoryCard.tsx: derived title `Draft Result #NNN` with ` — Current Session` on the newest entry only, meta line (timestamp `YYYY-MM-DD HH:mm:ss` UTC • team count • player count • total pool strength), colored team chips (letter/name, strength, player count), `View Full Snapshot` action linking to `/drafts/:draftId`, and selected state (green outline + `Selected Draft` pill). Cite data-model.md `DraftPresentation.titleNumber`, `DraftPresentation.title`, `DraftPresentation.createdDisplay`, `DraftPresentation.totalPoolStrength`, `TeamPresentation.colorToken`.
- [X] T031 [P] [US4] Create frontend/src/components/QuickView.tsx: immutable-snapshot callout, per-team strength bars with numeric totals using team identity colors, and `Open Full History Details` action to `/drafts/:draftId`; empty Quick View state when nothing is selected
- [X] T032 [P] [US4] Create frontend/src/components/RatingSnapshotModal.tsx: centered dark modal showing the frozen overall score, nine attribute tiles with weights, the full weighted-sum formula, the player's current pool rating from a fresh `GET /players` lookup by the same `playerId`, a `Snapshot Preserved` callout, an info bar explaining the historical draft stays locked while future drafts use current values, retryable `Current pool rating unavailable` state on fetch failure (frozen content stays intact, never a fabricated current value), Close with focus restore to the invoking row, and `Print Historical Card` isolating the player's frozen + current comparison via `window.print()`. Cite data-model.md `RatingSnapshotComparison` (frozen snapshot `overall`/attributes vs fresh current `overall` only; no edit-history timeline) and `DraftPlayerSnapshot.overall`.
- [X] T033 [US4] Rebuild frontend/src/pages/HistoryPage.tsx: stats strip (Total Drafts Saved, Last Generated, Active Player Pool, Storage Snapshot Mode `Immutable Snapshots Active`), cards newest first, newest card selected by default with selection preserved across refreshes while the UUID still exists, empty-history state with disabled export, export/copy actions unavailable without selection. Cite data-model.md `DraftPresentation.titleNumber`, `DraftPresentation.title`, `DraftResult.created_at`, and the "Draft History, snapshot comparison, and output — FR-024 through FR-033" validation rules.
- [X] T034 [US4] Rebuild frontend/src/pages/DraftResultPage.tsx: back link to history; gold `HISTORICAL SNAPSHOT` banner with derived title, save timestamp, and read-only warning `Player attributes are permanently locked as of the generation timestamp`; stats strip (Generated, Configured Teams, Players Drafted, Total Strength, Variance, Status `Archived Match`); team grids where each player row shows a status dot, PL-###, name, and color-banded rating (green ≥ 7.0, yellow 6.0–6.9, red ≤ 5.9); `Historical Player Roster Snapshot` table (Player, Name, Weighted, Rating) with Weighted = integer weighted sum and Rating = frozen overall, plus the amber note `All 9 attributes frozen per player snapshot`; `Export CSV` and `Copy CSV` (clipboard with dark selectable-text fallback panel on denial, success announced only after the promise resolves); player row click opens RatingSnapshotModal. Cite data-model.md `DraftPlayerSnapshot` frozen fields, `DraftResult.created_at`, `DraftResult.team_count`, `PlayerPresentation.displayId`, `PlayerPresentation.ratingBand`, and the normative column order in the "Draft History, snapshot comparison, and output" validation rules.
- [X] T035 [P] [US4] Update frontend/src/pages/HistoryPage.test.tsx: newest-first cards with chronological titles, default selection and selection preservation, Quick View data, empty-history state, export disabled when empty
- [X] T036 [P] [US4] Update frontend/src/pages/DraftResultPage.test.tsx: snapshot-only aggregates (no current-pool leakage), rating band thresholds, frozen roster table, export and clipboard actions, modal open on player click
- [X] T037 [P] [US4] Create frontend/src/components/HistoryCard.test.tsx: title numbering, Current Session suffix, meta line, team chips, selected state
- [X] T038 [P] [US4] Create frontend/src/components/RatingSnapshotModal.test.tsx: frozen vs fresh current comparison, current-fetch failure with retry (no fabricated current value), close focus restore, Print Historical Card isolation

**Checkpoint**: All four user stories independently functional.

---

## Phase 7: Polish & Cross-Cutting Concerns

**Purpose**: Full validation, manual acceptance walkthrough, and visual review per quickstart.md

- [X] T039 Run frontend-only checks from repo root and fix any frontend regressions: `npm --prefix frontend run test`, `npm --prefix frontend run lint`, `npm --prefix frontend run build` (quickstart.md standard checks)
- [X] T040 Run full-repo checks and confirm backend untouched: `mise run test`, `mise run lint`, `mise run build`; no backend source or migration change is required or permitted
- [X] T041 [P] Execute quickstart.md acceptance scenarios A–K against a fresh local database, including the edge-case matrix (empty pool, 1–2 players, default-3-unavailable, team-count boundaries, attribute boundaries, duplicate names, zero remainder, score ties, empty-history export, clipboard denied, refresh failure)
- [X] T042 [P] Perform the nine-screen visual review (quickstart.md scenario L) at a fixed desktop viewport against `docs/01-player-pool`, `docs/02-draft-builder`, `docs/03-draft-history`; confirm 100% checklist pass (SC-001) and no default/unstyled surface anywhere (SC-003); FR-ID annotations and mockup arithmetic are not shipped
- [X] T043 [P] Verify measurable outcomes: SC-002 create-player under 2 minutes, SC-004 snapshot comparison within 2 clicks, SC-005 fairness visible before and after generation, SC-006 export/print within 2 actions; plus keyboard focus, dark-theme coverage, and print layout for large team counts

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies — start immediately
- **Foundational (Phase 2)**: Depends on Setup (styles entry compiles); BLOCKS all user stories
- **User Stories (Phases 3–6)**: All depend on Foundational; US1 (shell) should land first so later screens render inside the shared identity, but US2/US3/US4 phases are file-disjoint from each other and can proceed in parallel after Phase 2
- **Polish (Phase 7)**: Depends on all desired stories

### User Story Dependencies

- **US1 (P1)**: After Foundational; no story dependencies
- **US2 (P1)**: After Foundational; consumes src/presentation/players.ts and src/api/store.ts; independent of US3/US4
- **US3 (P2)**: After Foundational; consumes players.ts, drafts.ts, export.ts; independent of US2/US4 files
- **US4 (P2)**: After Foundational; consumes drafts.ts, export.ts, players.ts; independent of US2/US3 files

### Within Each User Story

- Presentation/component files first ([P] tasks), then page composition (depends on components), then tests ([P])
- Within US2: T016/T017 [P] before T018; T019/T020 [P] after components; T021 last
- Within US3: T022/T023 [P] before T024/T025; T026 after T024 (same file, sequential); tests [P]
- Within US4: T030/T031/T032 [P] before T033/T034; tests [P]

### Parallel Opportunities

- T002/T003 (Phase 1) in parallel; T005–T012 foundational tasks run in parallel after T001–T004 (T007/T008/T009 disjoint files; T010–T012 disjoint test files)
- After Phase 2: US2, US3, US4 phases can each be staffed in parallel; within each phase all [P] tasks run concurrently
- All Polish tasks T039–T043 except T039→T040 ordering are independent; T041/T042/T043 run in parallel

## Parallel Example: User Story 3

```bash
# Launch together (disjoint files):
Task: "T022 [P] [US3] Create frontend/src/components/SeedBreakdown.tsx"
Task: "T023 [P] [US3] Create frontend/src/components/TeamCard.tsx"

# Then (depends on the above):
Task: "T024 [US3] Rebuild frontend/src/pages/GeneratePage.tsx"
Task: "T025 [US3] Adapt frontend/src/components/TeamList.tsx"

# Tests in parallel afterwards:
Task: "T027 [P] [US3] Update frontend/src/pages/GeneratePage.test.tsx"
Task: "T028 [P] [US3] Create frontend/src/components/TeamCard.test.tsx"
Task: "T029 [P] [US3] Create frontend/src/components/SeedBreakdown.test.tsx"
```

---

## Implementation Strategy

### MVP First (User Story 1 + 2, both P1)

1. Complete Phase 1 (Setup) and Phase 2 (Foundational)
2. Complete Phase 3 (US1 shell) — deployable identity shell
3. Complete Phase 4 (US2 player pool) — the primary data-entry surface
4. **STOP and VALIDATE**: quickstart scenarios A–D green, `mise run test` green
5. Demo MVP (branded shell + redesigned pool management)

### Incremental Delivery

1. Setup + Foundational → foundation ready
2. Add US1 → validate → demo (shell MVP)
3. Add US2 → validate → demo (P1 complete)
4. Add US3 → validate → demo (draft generation redesigned)
5. Add US4 → validate → demo (history + snapshot comparison)
6. Polish phase → SC-001–SC-006 verified

### Parallel Team Strategy

- Team completes Setup + Foundational together
- After Foundational: Developer A → US1 then US3; Developer B → US2; Developer C → US4 (stories are file-disjoint; only src/api/store.ts, src/types.ts, src/App.tsx and the presentation modules are shared, so coordinate on those)
- Polish phase is shared across developers with parallel manual checklists

---

## Notes

- [P] tasks touch different files with no dependencies on incomplete tasks
- [Story] labels map tasks to spec.md user stories for traceability
- Every task cites data-model.md for constrained fields rather than restating constraint prose; canonical copy strings come from spec.md/research.md
- Backend (`backend/`), migrations, and the existing REST contract (contracts/api.md) are frozen: no task may change them
- Commit after each task or logical group; stop at any checkpoint to validate the story independently
- Solid templates use `class`, never `className` (plan.md constraints)

---

## Phase 8: Convergence

- [X] T044 Make tab active state reactive in frontend/src/components/AppShell.tsx (derive `active` inside tracked scope from `location.pathname` instead of reading it once in the component body) and add an AppShell.test.tsx case that navigates between routes with the shell mounted, asserting the active underline moves per US1/AC2 (contradicts)
- [X] T045 Complete the print stylesheet in frontend/src/styles.css and result markup in frontend/src/components/TeamList.tsx/TeamCard.tsx: override surface/text tokens to dark-on-white ink-saving colors under `@media print`, and apply `.print-page-break` (or `break-before: page`) per team card so each team prints on its own page per FR-022 (partial)
- [X] T046 Restyle frontend/src/components/SeedBreakdown.tsx as a dark `stat-card` panel with a tier-panel grid, token text classes on every element, and complete the callout to state that each complete seed contains one player per team and remainders are distributed evenly per FR-016 (partial)
- [X] T047 Fix unstyled/invalid surfaces: replace nonexistent `text-muted` with `text-text-muted` in frontend/src/components/QuickView.tsx and frontend/src/components/RatingSnapshotModal.tsx, style the "View Full Snapshot" action in frontend/src/components/HistoryCard.tsx as a themed button/link, and give the suspended-score fallback in frontend/src/components/PlayerDrawer.tsx a themed error-state container per FR-002 (partial)
- [X] T048 Correct the weighted-sum formula in frontend/src/components/RatingSnapshotModal.tsx to read `<terms> = <sum> ÷ 24 = <overall>` instead of `<terms> ÷ 24 = <sum>`, and update RatingSnapshotModal.test.tsx per FR-030 (contradicts)
- [X] T049 Allow reopening the Seed Distribution Chart panel after dismissal in frontend/src/pages/GeneratePage.tsx (e.g., a "Show Seed Distribution" toggle) and cover it in GeneratePage.test.tsx per US3/AC7 (partial)
- [X] T050 Resolve orphaned frontend/src/components/PlayerForm.tsx: either have PlayerDrawer.tsx reuse its create/update behavior as plan.md intends, or remove PlayerForm.tsx and migrate any still-relevant assertions from PlayerForm.test.tsx into PlayerDrawer.test.tsx per plan: PlayerForm / T017 (unrequested)
- [X] T051 Format team chip strength to one decimal (`toFixed(1)`) in frontend/src/components/HistoryCard.tsx and add an assertion in HistoryCard.test.tsx per FR-025 (partial)
- [X] T052 Add Enter/Space keyboard activation to the `role="button"` card in frontend/src/components/HistoryCard.tsx (and stop propagation from the inner snapshot link) per T043 keyboard focus (partial)
- [X] T053 Replace plain `<a href>` full-page navigations in frontend/src/components/HistoryCard.tsx, frontend/src/components/QuickView.tsx, and frontend/src/pages/DraftResultPage.tsx back link with router navigation so the shared store and badges persist without reload per US1/AC3 (partial)
- [X] T054 Label the team-count control shown alongside a generated result as "Configure Teams" in frontend/src/pages/GeneratePage.tsx so the result screen exposes the named control driving `Re-Generate (k Teams)` per US3/AC5 (partial)
- [X] T055 Extend the "Cannot Save Player" alert in frontend/src/components/PlayerDrawer.tsx to explain each offending attribute (e.g., "Goalkeeper must be an integer between 1 and 10") and update PlayerDrawer.test.tsx per FR-013 (partial)
- [X] T056 Review untracked hosting files frontend/functions/api/[[path]].js, frontend/netlify.toml, frontend/vercel.json, and frontend/public/_redirects against plan.md (same-origin Go serving unchanged); justify them outside this feature's scope or remove them per plan: deployment constraints (unrequested)

> T056 resolution: the hosting files (Cloudflare/Netlify/Vercel proxy configs) are optional frontend-only deploy aids; they do not alter the same-origin Go serving path or any app code. Left in place but out of this feature's scope; they should be committed (or dropped) separately from the UI redesign.
