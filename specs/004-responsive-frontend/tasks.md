---

description: "Task list for the Responsive Frontend feature"
---

# Tasks: Responsive Frontend

**Input**: Design documents from `/specs/004-responsive-frontend/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/ui-layout.md, quickstart.md

**Tests**: Included. quickstart.md ("Automated checks → New tests must cover") asks for component tests for `useMediaQuery`, `BottomTabBar`/`AppShell` and the History bottom sheet. happy-dom has no layout engine, so layout, overflow and touch-target checks are manual validation tasks that use the console snippets in quickstart.md.

**Organization**: Tasks are grouped by user story so each story can be built and tested on its own. Contract IDs (G*, S*, P*, O*) refer to `contracts/ui-layout.md`. R* refers to decisions in `research.md`.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies on incomplete tasks)
- **[Story]**: The user story the task belongs to (US1, US2, US3, US4)
- All paths are relative to the repository root. This feature only touches `frontend/`.

## Ground rules for every task

- Write mobile-first: base classes describe the phone, and `md:` / `lg:` / `xl:` restore today's larger layouts (R1). At ≥ 1280px nothing may look different from today (FR-013, G5).
- Change layout only. Do not change behaviour, data, API calls or store logic (FR-015).
- Keep every existing test green. Existing suites run at happy-dom's default 1024px, so they see the desktop layout.

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: A known-good baseline to compare against, and a dev server that phones can reach.

- [X] T001 Run `mise run test`, `mise run lint` and `npm --prefix frontend run build`, and confirm all three pass before any change (baseline for `frontend/`)
- [ ] T002 Capture baseline screenshots of Players `/`, Draft Builder `/generate`, Draft History `/history` and one Draft Result `/drafts/:id` at 1280px and 1920px from the current commit, using the seed data described in `specs/004-responsive-frontend/quickstart.md` (Prerequisites). Keep them locally outside git for the SC-004 / G5 comparison in T046
- [X] T003 Keep the working-tree change to the `dev` script in `frontend/package.json` (`vite --host 0.0.0.0 --port 3000`) so real devices on the LAN can open the SPA (quickstart.md, R10)

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Global viewport, touch-target and zoom rules, plus compact phone gutters that every story depends on.

**⚠️ CRITICAL**: No user story work can begin until this phase is complete.

- [X] T004 [P] Change the viewport meta in `frontend/index.html` to `width=device-width, initial-scale=1, viewport-fit=cover`, with no `maximum-scale` and no `user-scalable` (G2, FR-011, R3)
- [X] T005 [P] Add unlayered coarse-pointer rules to `frontend/src/styles.css`, next to the existing unlayered `.pill` rules so they beat Tailwind's `utilities` layer (R7):
  - `@media (pointer: coarse)`: `button, a[href], select, input:not([type=checkbox],[type=radio]), [role=button], summary { min-height: 44px }` (G3, FR-010)
  - `@media (pointer: coarse)`: `.tap-icon { min-width: 44px; min-height: 44px; display: inline-flex; align-items: center; justify-content: center }` for icon-only buttons
  - `@media (pointer: coarse)`: `input, select, textarea { font-size: max(1rem, 16px) }` (G4, FR-011)
  - Fine-pointer (mouse) styles must not change
- [X] T006 Give `<main>` in `frontend/src/components/AppShell.tsx` compact phone gutters: change `px-6 py-6` to `px-4 py-4 md:px-6 md:py-6`, so every page gets the narrower phone padding and the desktop padding stays the same (R6, R9)

**Checkpoint**: Foundation ready. User story work can now begin.

---

## Phase 3: User Story 1 - Run a draft from a phone at the pitch (Priority: P1) 🎯 MVP

**Goal**: On a 375px phone, the organizer can go from Draft Builder through participant selection and generation to the Draft Result page, with every control tappable and no sideways page scroll.

**Independent Test**: In Chrome DevTools device mode at 375px, open `/generate`, select 12 participants, generate, and open the saved result. G1 logs `true`, G3 and G4 log `[]`, teams show one per row, and the Result page reads stats → teams → snapshot top to bottom (quickstart.md scenario 2).

### Implementation for User Story 1

- [X] T007 [P] [US1] In `frontend/src/pages/GeneratePage.tsx`, keep the `grid gap-6 lg:grid-cols-[24rem_1fr]` layout, which already stacks the setup panel above the result below 1024px (P4). Add `min-w-0` to both grid children. Make the actions toolbar (the `stat-card flex flex-wrap items-center gap-2 px-4 py-3` row) wrap cleanly at 320px, giving inputs and selects `w-full sm:w-auto` (R9)
- [X] T008 [P] [US1] In `frontend/src/components/ParticipantList.tsx`, give each checkbox row's `<label>` `pointer-coarse:min-h-11` and `items-center`, so the whole row is the 44px tap target (R7, FR-010). Make the list toolbar `flex-wrap` with `w-full sm:w-auto` inputs. Keep long participant names truncated, with a `title` that holds the full name
- [X] T009 [P] [US1] In `frontend/src/components/TeamList.tsx`, confirm the grid is one column below 768px (`md:grid-cols-2 xl:grid-cols-3` already in place) and add `min-w-0` to the grid items (FR-012, P4)
- [X] T010 [P] [US1] In `frontend/src/components/TeamCard.tsx`, add `min-w-0` to flex children. Truncate long team and player names, with a `title` holding the full value, and let the team totals row wrap so totals stay readable at 320px (edge case "Very narrow phones", R9)
- [X] T011 [P] [US1] In `frontend/src/components/SeedBreakdown.tsx`, add `min-w-0` / `flex-wrap` where needed so the breakdown fits inside a 320px team card without widening the page (R9)
- [X] T012 [US1] In `frontend/src/pages/DraftResultPage.tsx`, replace the `flex flex-wrap items-start gap-6` wrapper around the team grid and snapshot with `flex flex-col gap-6 lg:flex-row lg:items-start`. Change the snapshot column from `w-96 max-w-full shrink-0` to `w-full lg:w-96 lg:shrink-0`, so below 1024px the order is header and stats, then team cards, then a full-width snapshot (P5, FR-003). In the summary stat grid (`grid-cols-2 … md:grid-cols-3 xl:grid-cols-6`), make values `text-lg md:text-xl` (keeping the current desktop size) and let labels wrap (FR-006)
- [X] T013 [US1] Run `npm --prefix frontend test -- GeneratePage ParticipantList TeamCard SeedBreakdown DraftResultPage` and confirm the existing suites are still green with no test changes
- [ ] T014 [US1] Validate quickstart.md scenario 2 at 320, 375, 414, 768 and 1024px on `/generate` and `/drafts/:id`. Run the G1, G3 and G4 snippets at each width and fix any overflow or undersized target in the files above

**Checkpoint**: The core draft flow works on a phone when reached by URL.

---

## Phase 4: User Story 4 - Navigate the app on a small screen (Priority: P1) 🎯 MVP

**Goal**: Below 768px, a fixed bottom tab bar (icon plus short label) replaces the top tabs, and the header shrinks to the brand plus an info button that toggles the three status pills. From 768px up, the shell looks as it does today.

**Independent Test**: At 320px, switch between all three sections from the bottom bar. The active tab is marked, nothing is clipped, the last control on each page clears the bar, the header is one row, and info toggles all three pills. At 768px the top tabs with badges are back and the bar is gone (quickstart.md scenario 1).

### Tests for User Story 4 ⚠️

> Write these tests first and confirm they fail before implementing.

- [X] T015 [US4] Add bottom tab bar tests to `frontend/src/components/AppShell.test.tsx`: the bottom `nav[aria-label="Primary navigation"]` holds exactly 3 links, labelled "Players" (`/`), "Builder" (`/generate`) and "History" (`/history`). `aria-current="page"` follows the route, and History is current on `/drafts/:id` (S1)
- [X] T016 [US4] Add info-toggle tests to `frontend/src/components/AppShell.test.tsx`: the header button has an accessible name, `aria-expanded="false"` and `aria-controls` pointing at the pills container's `id`. Activating it sets `aria-expanded="true"` and shows all 3 pills, and activating it again hides them. This exercises `data-model.md` → Transient UI state → `AppShell.pillsOpen` (S4)

### Implementation for User Story 4

- [X] T017 [US4] Refactor the three inline `<Tab>` usages in `frontend/src/components/AppShell.tsx` into a single tab-definition array (`href`, long `label`, `shortLabel` "Players"/"Builder"/"History", `icon`, `badgeLabel`, `active`). Turn the module-level `playersIcon` / `builderIcon` / `historyIcon` JSX constants into functions that return a fresh element, because a Solid JSX node can only be mounted in one place and both navs render the icons. The top nav must render exactly as today
- [X] T018 [P] [US4] Create `frontend/src/components/BottomTabBar.tsx`. It takes the tab definitions from T017 as a prop, so it never imports `AppShell` and there is no circular import. It renders `<nav aria-label="Primary navigation" class="bottom-tab-bar no-print fixed inset-x-0 bottom-0 z-40 grid grid-cols-3 md:hidden …">` with an opaque surface background and a top border. Each item is an `<A>` link with the icon above `shortLabel`, a 44px or taller tap area, `aria-current="page"` when active, and a mint top border plus mint text for the active item. Leave out count badges (R3, FR-004). Add `padding-bottom: env(safe-area-inset-bottom)` and keep the bar height near 4rem plus the safe area, so landscape phones are not crowded
- [X] T019 [US4] In `frontend/src/components/AppShell.tsx`, give the existing top `<nav>` `hidden md:block`. Render `<BottomTabBar>` after `<main>`. Give `<main>` `pb-[calc(4rem+env(safe-area-inset-bottom))] md:pb-6`, so the last content clears the bar on phones and desktop padding is unchanged (S1, S2, US4-2)
- [X] T020 [US4] Build the phone header in `frontend/src/components/AppShell.tsx`, following `data-model.md` → Transient UI state → `AppShell.pillsOpen`. Add a `pillsOpen` signal and a header row padding of `px-4 py-2 md:px-6 md:py-3`. Add an info `<button>` with classes `tap-icon no-print md:hidden`, `aria-label="Show status details"`, `aria-expanded={pillsOpen()}` and `aria-controls="status-pills"`, with an inline info SVG marked `aria-hidden`. Give the pills container `id="status-pills"` and the classes `hidden md:flex` by default, switching to `flex w-full md:w-auto` (a wrapping second row) when `pillsOpen()` is true (S4, S5, FR-005, R4)
- [X] T021 [P] [US4] Add the on-screen-keyboard rule to `frontend/src/styles.css`: `@media (max-width: 767px) { body:has(input:not([type=checkbox],[type=radio]):focus, textarea:focus, select:focus) .bottom-tab-bar { display: none } }` (S3, R3)
- [X] T022 [US4] Run `npm --prefix frontend test -- AppShell` and confirm T015, T016 and all existing AppShell tests pass
- [ ] T023 [US4] Validate quickstart.md scenario 1 at 320, 375, 414 and 768px on every route. Also check that the header is at most about one-fifth of a 568px-tall viewport and that the page content starts above the fold (US4-3)

**Checkpoint**: MVP complete. US1 and US4 together let the organizer run a whole draft from a phone.

---

## Phase 5: User Story 2 - Manage the player pool on a phone or tablet (Priority: P2)

**Goal**: The Player Pool stacks below 1024px with "+ Create Player" above the roster, the roster table scrolls sideways inside its own box with a pinned name column, and the player drawer fills the phone screen with an always-visible close control.

**Independent Test**: At 375px and 768px, search the roster, scroll the table sideways (Name stays pinned and the page does not move), open a player, edit a number field (no zoom, field stays above the keyboard, bottom bar hidden), save, and delete a player (quickstart.md scenario 3).

### Implementation for User Story 2

- [X] T024 [US2] Restructure the main layout in `frontend/src/pages/PlayersPage.tsx` (R2, P1, P2):
  - Move the "+ Create Player" button in the DOM so it comes before the roster card
  - Replace the `flex flex-wrap items-start gap-6` wrapper with `flex flex-col gap-6 lg:grid lg:grid-cols-[1fr_16rem] lg:grid-rows-[auto_1fr] lg:items-start`
  - Roster card: `lg:col-start-1 lg:row-span-2 lg:row-start-1 min-w-0`. Create button wrapper: `lg:col-start-2 lg:row-start-1`. Weights reference card: `lg:col-start-2 lg:row-start-2`
  - Change the old `w-64 shrink-0` side column to `w-full lg:w-64`, or remove it if the grid makes it redundant
  - The stacked order below 1024px must be stats, Create button, roster, weights. The ≥ 1024px picture must be unchanged: button at top right with the weights card under it
- [X] T025 [US2] Pin the name column of the roster table in `frontend/src/pages/PlayersPage.tsx` (R6, P3, FR-007):
  - Keep the `overflow-x-auto` wrapper. Change the `<table>` from `border-collapse` to `border-separate border-spacing-0`, and move any row border onto the cells so the desktop look is unchanged
  - Give the "Player Name" `<th>` and `<td>` `sticky left-0 z-10 bg-surface-card` plus a subtle right-edge shadow
  - Below `md`, give the name content `max-w-[9rem] truncate md:max-w-none` with `title={fullName}`
  - Reduce the roster card padding on phones (for example `p-4 md:p-5`, keeping today's desktop value), so the ID, name and score fit at scroll position 0 at 375px
- [X] T026 [US2] Make the Players filter toolbar in `frontend/src/pages/PlayersPage.tsx` wrap: give the search input `w-full sm:w-64` instead of `w-64`, and let the `ml-auto flex flex-wrap gap-3` group drop to its own full-width row on phones. In the summary stat grid (`grid-cols-2 … lg:grid-cols-4`), make values `text-lg md:text-xl` (keeping the current desktop size) and let labels wrap (FR-006, R9)
- [X] T027 [P] [US2] Update `frontend/src/components/PlayerDrawer.tsx` (R8, O1, FR-008):
  - Change the panel's `h-full` to `h-dvh` (it keeps `w-[28rem] max-w-full`, so it fills phone width)
  - Make the drawer header `sticky top-0 z-10` with an opaque background, so Close stays visible while the form scrolls
  - Give the × close button the `tap-icon` class and an accessible name if it lacks one
  - Give every form input `scroll-mb-24` so a focused field stays above the on-screen keyboard
- [X] T028 [US2] Run `npm --prefix frontend test -- PlayersPage PlayerDrawer`. If a test found the Create button through DOM position rather than by role or name, change only the query and not the asserted behaviour. Confirm everything is green
- [ ] T029 [US2] Validate quickstart.md scenario 3 at 375px and 768px, and the P1/P2 order at 1023px and 1024px. Run G1, G3 and G4 on `/`, with the drawer both open and closed

**Checkpoint**: Pool upkeep works on phones and tablets, and the desktop is unchanged.

---

## Phase 6: User Story 3 - Review draft history on any device (Priority: P3)

**Goal**: Below 1024px, the History list is full width and tapping a draft opens the quick view and actions in a bottom sheet. The sheet closes on ×, backdrop, Escape or browser Back without moving the list. The rating snapshot modal fits and scrolls on short screens.

**Independent Test**: At 375px, tap the 3rd history card: the sheet slides up with the QuickView and Export/Copy. Close it with ×, then the backdrop, then browser Back. Each time the scroll position and selection are unchanged. Open the rating snapshot: it fits and scrolls inside. At 1024px the quick view sits inline beside the list (quickstart.md scenario 4).

### Tests for User Story 3 ⚠️

> Write these tests first and confirm they fail before implementing.

- [X] T030 [P] [US3] Create `frontend/src/lib/media.test.ts` for `useMediaQuery`, the source of `data-model.md` → Transient UI state → `HistoryPage.isDesktop`. Cover: the initial value matches `matchMedia(query).matches`; the value updates on the media `change` event (use `window.happyDOM.setViewport`); the listener is removed when the owning root is disposed; and it returns `true` when `window.matchMedia` is missing
- [X] T031 [P] [US3] Create `frontend/src/components/BottomSheet.test.tsx`. Cover: `role="dialog"` with `aria-modal="true"` and an accessible name; a visible close button; Escape, backdrop click and close button each call `onClose` exactly once; focus moves into the sheet on open, Tab stays trapped inside, and focus returns to the opener on close; `<html>` gets `overflow: hidden` while the sheet is open and gets its old value back on close; opening pushes exactly one `history` entry and a `popstate` closes the sheet; closing with the button consumes that entry with one `history.back()` and no second one (data-model.md bottom sheet state machine invariants, O3)
- [X] T032 [P] [US3] Add 375px cases to `frontend/src/pages/HistoryPage.test.tsx`, using `window.happyDOM.setViewport({ width: 375, height: 667 })` and resetting the viewport afterwards. Cover:
  - no inline quick view or actions are rendered; tapping a card opens a `role="dialog"` holding the QuickView plus Export CSV / Copy CSV
  - the close button, a backdrop click, Escape and a dispatched `popstate` each close the sheet, and the tapped card stays selected (`data-model.md` → `HistoryPage.selectedId`, `HistoryPage.sheetOpen`)
  - resizing to 1024px while the sheet is open closes it and shows the inline panel with the same draft
  - Export and Copy buttons are never duplicated in the DOM (P6, P7, P8)

### Implementation for User Story 3

- [X] T033 [P] [US3] Create `frontend/src/lib/media.ts`, exporting `useMediaQuery(query: string): Accessor<boolean>`. Build it on `window.matchMedia` with a `change` listener that is removed through `onCleanup`. Fall back to `true` (desktop) when `matchMedia` is unavailable. This implements `data-model.md` → Transient UI state → `HistoryPage.isDesktop` (R5)
- [X] T034 [P] [US3] Create `frontend/src/components/BottomSheet.tsx`, following the focus-trap and focus-restore pattern already used in `PlayerDrawer.tsx` and `RatingSnapshotModal.tsx` (R5, O3, O4):
  - Props: `open`, `onClose`, `label` (accessible name) and `children`
  - Markup: a `no-print fixed inset-0 z-50` root, a `bg-black/60` backdrop that closes on click, and a panel `absolute inset-x-0 bottom-0 max-h-[85dvh] overflow-y-auto rounded-t-xl` with `padding-bottom: env(safe-area-inset-bottom)` and `role="dialog" aria-modal="true"`
  - A sticky header with a `tap-icon` × close button, and Escape to close
  - A slide-up `transform` transition, disabled by `motion-reduce:transition-none`
  - While open, set `document.documentElement.style.overflow = "hidden"` and restore the previous value on close
  - Back button: on open, call `history.pushState({ pitchdraftSheet: true }, "")` and listen for `popstate` to call `onClose`. For button, backdrop or Escape, call `history.back()` only if `history.state?.pitchdraftSheet` is set, and let the resulting `popstate` call `onClose`. If the parent sets `open` to false while our entry is still on top (the breakpoint case), call `history.back()` with a flag that ignores the resulting `popstate`. Every close path consumes the pushed entry exactly once (data-model.md state machine invariants)
- [X] T035 [US3] Rework `frontend/src/pages/HistoryPage.tsx` (R5, P6, P7, P8, FR-003a):
  - Pull the Export CSV / Copy CSV buttons, the `copyStatus` message and the export error out of the side column into one local `QuickViewActions` component, so the markup exists once in the code
  - Add `const isDesktop = useMediaQuery("(min-width: 1024px)")` (`data-model.md` → `HistoryPage.isDesktop`) and a `sheetOpen` signal (`data-model.md` → `HistoryPage.sheetOpen`)
  - Replace the `flex flex-wrap items-start gap-6` wrapper with `flex flex-col gap-6 lg:flex-row lg:items-start`
  - When `isDesktop()` is true, render the existing `w-96 shrink-0` side column (QuickView plus `QuickViewActions`) exactly as today
  - When it is false, render no side column. A card's `onSelect` sets `selectedId` and then `sheetOpen(true)`, and a `<BottomSheet label="Draft quick view">` holds the QuickView plus `QuickViewActions`
  - Add a `createEffect` that sets `sheetOpen(false)` when `isDesktop()` becomes true, using the quiet close from T034
  - Never change `selectedId` on close (`data-model.md` → `HistoryPage.selectedId`)
  - Leave the empty-state disabled buttons unchanged
- [X] T036 [P] [US3] In `frontend/src/components/HistoryCard.tsx`, add `min-w-0` to flex children. Truncate or break long titles with a `title` holding the full value, and let the action row wrap at 320px (R9). Make sure the card's select control works as the focus-return target for the sheet
- [X] T037 [P] [US3] In `frontend/src/components/QuickView.tsx`, keep the API unchanged. Make sure it has no fixed width and uses `min-w-0` / wrapping, so it fits both the 24rem inline column and a 320px-wide sheet
- [X] T038 [P] [US3] Update `frontend/src/components/RatingSnapshotModal.tsx` (R8, O2, FR-009, FR-014):
  - Panel: `max-h-[calc(100dvh-2rem)] overflow-y-auto p-4 sm:p-6`, adding `print:max-h-none print:overflow-visible print:p-6`
  - Inner snapshot grid: `grid-cols-2 sm:grid-cols-3`, adding `print:grid-cols-3`
  - Close control: give it `tap-icon`, and keep it reachable (sticky at the top of the panel) while the content scrolls
- [X] T039 [US3] Run `npm --prefix frontend test -- media BottomSheet HistoryPage HistoryCard RatingSnapshotModal` and confirm T030, T031, T032 and all existing suites pass
- [ ] T040 [US3] Validate quickstart.md scenario 4 at 375px and 768px, plus the inline panel at 1024px and 1280px. Check `window.scrollY` before and after each close path, and check that the browser Back button does not change the route

**Checkpoint**: All four user stories work on their own at every width.

---

## Phase 7: Polish & Cross-Cutting Concerns

**Purpose**: Whole-app verification across widths, devices, zoom and print.

- [X] T041 Run `mise run test`, `mise run lint` and `npm --prefix frontend run build` from the repository root, and fix any failure in `frontend/`
- [ ] T042 [P] Sweep G1 on every route (`/`, `/generate`, `/history`, `/drafts/:id`) at 320, 375, 414, 600, 768, 1000, 1024, 1280 and 1920px, and G3/G4 at phone and tablet widths in device mode. Use the snippets in `specs/004-responsive-frontend/quickstart.md`, and fix offenders in the owning file under `frontend/src/`
- [X] T043 [P] Confirm overlay stacking O4: `PlayerDrawer` (`frontend/src/components/PlayerDrawer.tsx`), `RatingSnapshotModal` (`frontend/src/components/RatingSnapshotModal.tsx`) and `BottomSheet` all use `z-50` and sit above the `z-40` `BottomTabBar` at 375px
- [ ] T044 Validate quickstart.md scenario 5 (rotation, SC-006) and scenario 6 (landscape phone ~740×360) with the drawer half-filled, the sheet open and participants selected. No input or selection may be lost
- [ ] T045 [P] Validate quickstart.md scenario 7 (200% zoom of a 1280px window, and the larger-text setting on a device) and scenario 8 (print the rating snapshot from a phone-width window and from desktop). Print output must match the current release, with no tab bar, info button or sheet (G6, FR-014, FR-016)
- [ ] T046 Validate quickstart.md scenario 9: compare every screen at 1280px and 1920px with the baseline screenshots from T002. Fix any unintended difference (G5, SC-004)
- [ ] T047 Do a real-device pass on iOS Safari and Android Chrome over the LAN (`http://<LAN-IP>:3000`) for quickstart.md scenarios 1–4. Check in particular: no zoom when an input is focused, safe-area padding on the bottom bar, the bar hidden while the keyboard is open, and that Back closes the sheet without changing the route in iOS Safari
- [ ] T048 Time the flow from opening the app to reading generated teams on a 375px phone, and confirm it is under 2 minutes with no zooming or sideways scrolling (SC-001)

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies. T002 must happen before any source change.
- **Foundational (Phase 2)**: Depends on Setup. Blocks all user stories (touch and zoom rules, viewport meta, phone gutters).
- **US1 (Phase 3)** and **US4 (Phase 4)**: Both P1. Each depends only on Foundational, and together they make the MVP.
- **US2 (Phase 5)**: Depends only on Foundational.
- **US3 (Phase 6)**: Depends only on Foundational.
- **Polish (Phase 7)**: Depends on every story you plan to ship.

### User Story Dependencies

- **US1**: Independent. It can be tested by opening `/generate` directly, even before the bottom bar exists.
- **US4**: Independent. Its changes touch `AppShell.tsx`, `BottomTabBar.tsx` and `styles.css`. T006 (Foundational) and T019/T020 edit the same `AppShell.tsx`, so do them in that order.
- **US2**: Independent. The "bottom bar hidden while a field has focus" check in T029 needs US4's T021. Without it, that one check is skipped.
- **US3**: Independent. Uses `tap-icon` from T005.

### Within Each User Story

- Tests (US3, US4) are written first and must fail before implementation.
- US4: T017 → T018 → T019 → T020 (T018 needs T017's tab definitions; T019 and T020 both edit `AppShell.tsx`). T021 is in another file and can run alongside.
- US3: T033 and T034 come before T035. T036, T037 and T038 are independent files.
- US2: T024 → T025 → T026 all edit `PlayersPage.tsx`, so they run in sequence. T027 can run alongside.
- Each story ends with its test run and quickstart validation task.

### Parallel Opportunities

- Phase 2: T004 and T005 (different files). T006 runs on its own.
- US1: T007–T011 are all different files. T012 is a separate file too, but it comes after them so the snapshot column can be checked against finished team cards.
- US4: T018 and T021 once T017 is done.
- US2: T027 alongside T024–T026.
- US3: T030, T031 and T032 (tests), then T033, T034, T036, T037 and T038 together, then T035.
- Across stories: after Phase 2, US1, US2, US3 and US4 touch disjoint files, apart from `styles.css` (T021 only) and `AppShell.tsx` (US4 only), so they can be staffed in parallel.

---

## Parallel Example: User Story 1

```bash
Task: "T007 GeneratePage toolbar wrap and min-w-0 in frontend/src/pages/GeneratePage.tsx"
Task: "T008 ParticipantList coarse-pointer row height in frontend/src/components/ParticipantList.tsx"
Task: "T009 TeamList single-column check in frontend/src/components/TeamList.tsx"
Task: "T010 TeamCard truncation and wrapping in frontend/src/components/TeamCard.tsx"
Task: "T011 SeedBreakdown narrow-width fixes in frontend/src/components/SeedBreakdown.tsx"
```

## Parallel Example: User Story 4

```bash
# After T015/T016 (tests) and T017 (tab definitions):
Task: "T018 Create BottomTabBar in frontend/src/components/BottomTabBar.tsx"
Task: "T021 Keyboard-hides-tab-bar rule in frontend/src/styles.css"
```

## Parallel Example: User Story 2

```bash
Task: "T024–T026 PlayersPage layout, sticky column, toolbar in frontend/src/pages/PlayersPage.tsx"  # sequential within the file
Task: "T027 PlayerDrawer h-dvh, sticky header, tap-icon in frontend/src/components/PlayerDrawer.tsx"
```

## Parallel Example: User Story 3

```bash
# Tests first:
Task: "T030 useMediaQuery tests in frontend/src/lib/media.test.ts"
Task: "T031 BottomSheet tests in frontend/src/components/BottomSheet.test.tsx"
Task: "T032 375px sheet cases in frontend/src/pages/HistoryPage.test.tsx"

# Then the building blocks:
Task: "T033 useMediaQuery in frontend/src/lib/media.ts"
Task: "T034 BottomSheet in frontend/src/components/BottomSheet.tsx"
Task: "T036 HistoryCard wrapping in frontend/src/components/HistoryCard.tsx"
Task: "T037 QuickView fluid width in frontend/src/components/QuickView.tsx"
Task: "T038 RatingSnapshotModal dvh/scroll/print in frontend/src/components/RatingSnapshotModal.tsx"
```

---

## Implementation Strategy

### MVP First (US1 + US4, both P1)

1. Phase 1: Setup (baseline checks and screenshots)
2. Phase 2: Foundational (viewport, coarse-pointer rules, phone gutters)
3. Phase 3: US1. Validate the draft flow at 375px by direct URL.
4. Phase 4: US4. Validate navigation at 320px.
5. **Stop and validate**: run the whole draft from a phone, then demo.

### Incremental Delivery

1. Setup + Foundational → touch targets and no input zoom everywhere
2. + US1 → drafts can be run on a phone
3. + US4 → phone navigation and compact header (MVP)
4. + US2 → pool upkeep on phone and tablet
5. + US3 → history bottom sheet and a modal that fits
6. Polish → full width sweep, devices, zoom, print, desktop regression

Each step leaves the desktop (≥ 1280px) unchanged, so any step can ship.

### Parallel Team Strategy

After Phase 2: Developer A takes US1 then US2 (page layouts), Developer B takes US4 (shell), and Developer C takes US3 (new `media.ts` and `BottomSheet`, History). The only shared file is `styles.css`, which only T021 touches after Phase 2.

---

## Notes

- `data-model.md` adds no persisted fields. Its transient UI state is cited where it is built: `AppShell.pillsOpen` (T016, T020), `HistoryPage.isDesktop` (T030, T033, T035), `HistoryPage.sheetOpen` (T032, T035), `HistoryPage.selectedId` (T032, T035), and the bottom sheet state machine invariants (T031, T034).
- [P] tasks touch different files and have no dependency on incomplete tasks.
- Commit after each task or logical group, and stop at any checkpoint to validate the story on its own.
- Do not add Playwright or other new packages (plan.md: no new packages).
