# Research: Responsive Frontend

Phase 0 output for [plan.md](plan.md). Each entry records a decision, why it was chosen, and what else was considered. No `NEEDS CLARIFICATION` items remain.

## R1. Breakpoints

- **Decision**: Use Tailwind 4's default breakpoints unchanged. `md` (768px) is the phone/tablet line, `lg` (1024px) is the side-panel switch point, and `xl` (1280px) is desktop. Write layout mobile-first: base classes describe the phone, `md:`/`lg:` add the larger layouts.
- **Rationale**: The defaults already match the spec's size classes and the fixed 1024px switch point. The codebase already uses `md:`, `lg:` and `xl:` (`GeneratePage` uses `lg:grid-cols-[24rem_1fr]`, `TeamList` uses `md:grid-cols-2 xl:grid-cols-3`), so nothing new is needed in `@theme`.
- **Alternatives considered**: Custom `--breakpoint-*` tokens named `phone`/`tablet`. Rejected because they duplicate the defaults and would make existing classes inconsistent. Container queries. Rejected because every panel's layout depends on the viewport (FR-003 requires the same switch point on every screen), not on its container.

## R2. Side-panel layouts (FR-003)

- **Decision**: Replace `flex flex-wrap` + fixed-width side columns with `flex flex-col lg:flex-row` (or `grid lg:grid-cols-[…]`) on Players, History and Draft Result. Side columns become `w-full lg:w-64` / `lg:w-96`, with `lg:shrink-0`. The Draft Builder already stacks below `lg`, so it keeps its grid.
- **Rationale**: With `flex-wrap`, a `flex-1 min-w-0` main column has a basis of 0, so the side column never wraps. That is why tablets get a squeezed table today. Explicit stacking below `lg` fixes this and gives one switch point.
- **Players page order**: Below `lg` the order is "+ Create Player", then the roster, then the weights reference. The organizer should not have to scroll past 40 rows to add a player. To make this work, move the button in the DOM to before the roster card. At `lg` and up, a grid (`lg:grid-cols-[1fr_16rem] lg:grid-rows-[auto_1fr]`) puts the button at the top right and the weights card under it, as today. The desktop picture is unchanged. Keyboard focus order now reaches the button before the table, which matches the reading order on phones.
- **Alternatives considered**: CSS `order` with `display: contents`. Rejected because the visual order would differ from the focus order (WCAG 2.4.3).

## R3. Phone navigation: bottom tab bar (FR-004)

- **Decision**: `AppShell` renders two navs from one tab list. The current top nav gets `hidden md:block`. A new `BottomTabBar` gets `md:hidden fixed inset-x-0 bottom-0 z-40`, a 3-column grid, an icon above a short label ("Players", "Builder", "History"), `aria-current="page"` on the active item, and a mint top-border/text for it. Count badges are left out of the bottom bar, as the spec allows, because the section pages show the same counts in their stat cards.
- **Safe areas**: Add `viewport-fit=cover` to the viewport meta and `padding-bottom: env(safe-area-inset-bottom)` to the bar. Below `md`, `main` gets `padding-bottom: calc(4rem + env(safe-area-inset-bottom))` so the last content clears the bar (US4-2).
- **Keyboard (edge case)**: Pure CSS. Inside `@media (max-width: 767px)`, `body:has(input:not([type=checkbox],[type=radio]):focus, textarea:focus, select:focus) .bottom-tab-bar { display: none }`. `:has()` is supported in all target browsers (last two majors, including iOS Safari).
- **Overlays**: The bar uses `z-40`. The drawer, modal and bottom sheet use `z-50` and a backdrop, so the bar is always underneath them.
- **Print**: `no-print`, same as the current nav.
- **Alternatives considered**: Detecting the keyboard with the `visualViewport` resize event. Rejected because it needs JS, is heuristic, and varies by browser. The focus-based CSS rule is deterministic. A hamburger menu was rejected during clarification.

## R4. Phone header with an info toggle (FR-005)

- **Decision**: Below `md` the header row shows the brand and an info button. The pills container is `hidden md:flex` by default and becomes `flex` (wrapping onto a second row) when a local `pillsOpen` signal is true. The button has `aria-label="Show status details"`, `aria-expanded`, `aria-controls` pointing at the pills container, and the `md:hidden` class. Header padding drops to `px-4 py-2` on phones so the header stays well under 20% of a 568px-tall viewport.
- **Rationale**: Simple, accessible disclosure. Desktop markup and visuals don't change.
- **Alternatives considered**: A popover or tooltip. Rejected because it needs extra positioning logic for no gain.

## R5. History quick view as a bottom sheet (FR-003a)

- **Decision**: Add a `useMediaQuery("(min-width: 1024px)")` helper (`src/lib/media.ts`) built on `window.matchMedia` with a `change` listener, cleaned up on dispose. It falls back to `true` (desktop) when `matchMedia` is missing. `HistoryPage` keeps `selectedId` as the source of truth and adds a `sheetOpen` signal.
  - `isDesktop()`: render the existing inline side column (QuickView plus the Export/Copy actions), exactly as today.
  - `!isDesktop()`: render nothing beside the list. Tapping a card sets `selectedId` and `sheetOpen=true`. A new `BottomSheet` component then renders the same QuickView and actions block.
  - The actions block is pulled out into a small local component, so it exists once in the code and is mounted in only one place at a time. Tests never see duplicate buttons.
- **`BottomSheet` component**: `fixed inset-0 z-50`. A backdrop that closes on click. A panel `absolute inset-x-0 bottom-0 max-h-[85dvh] overflow-y-auto rounded-t-xl` with `padding-bottom: env(safe-area-inset-bottom)`. A visible close button (44×44). `role="dialog"`, `aria-modal`, Escape to close, and the same focus trap and focus restore pattern that `PlayerDrawer` and `RatingSnapshotModal` already use. A slide-up `transform` transition that `motion-reduce:transition-none` turns off.
- **Back button**: On open, call `history.pushState({ pitchdraftSheet: true }, "")` (same URL). A `popstate` listener closes the sheet. Closing with the button, backdrop or Escape calls `history.back()` when the top entry is ours, so the history stack stays clean. `@solidjs/router` sees a `popstate` to the same pathname and does not change route. Verify this with a component test, and manually in iOS Safari.
- **Scroll position (US3-3)**: The sheet is a fixed overlay, so the list behind it does not move. While it is open, set `overflow: hidden` on `<html>`. This keeps `scrollTop`, unlike the `position: fixed` body trick. Restore it on close.
- **Crossing the breakpoint (rotation)**: If `isDesktop()` becomes true while the sheet is open, close the sheet without calling `history.back()` (the inline panel now shows the selection) and pop our state entry quietly. If `isDesktop()` becomes false, nothing opens automatically. Selection is kept either way (SC-006).
- **Alternatives considered**: A CSS-only solution that renders both placements and hides one. Rejected because it would duplicate interactive controls and IDs in the DOM. The `<dialog>` element. Rejected to stay consistent with the two existing hand-rolled dialogs and their tests.

## R6. Roster table with a pinned name column (FR-007)

- **Decision**: Keep the `overflow-x-auto` wrapper. Change the table to `border-separate border-spacing-0`, because sticky cells lose their borders with `border-collapse` in Chromium. Give the "Player Name" `th`/`td` the classes `sticky left-0 z-10 bg-surface-card`, plus a right-edge shadow to show the pin. Below `md`, names get `max-w-[9rem] truncate` and a `title` holding the full name. Reduce horizontal padding on phones (`main px-4`, card `p-4`) so the ID, name and score fit in the first ~311px at 375px.
- **Rationale**: The table stays a table, as clarified. The sticky cell stays in view after the ID column scrolls under it. The table box scrolls sideways, but the page does not (FR-002).
- **Alternatives considered**: Pinning both ID and Name. Rejected because it uses too much width at 320px. Moving Name to the first column. Rejected because it changes the desktop picture (SC-004).

## R7. Touch targets (FR-010) and input zoom (FR-011)

- **Decision**: Add unlayered rules to `styles.css` (unlayered CSS beats Tailwind's `utilities` layer, the same way the existing `.pill` rules work):
  - `@media (pointer: coarse) { button, a[href], select, input:not([type=checkbox],[type=radio]), [role=button], summary { min-height: 44px } }`, plus `min-width: 44px` on icon-only buttons through a `.tap-icon` class (drawer ×, sheet ×, header info button).
  - Checkbox rows in `ParticipantList` get `pointer-coarse:min-h-11` on their `<label>`. The whole row is the target, not the 16px box.
  - `@media (pointer: coarse) { input, select, textarea { font-size: max(1rem, 16px) } }` stops iOS Safari from zooming on focus. Fine-pointer desktops keep `text-sm`.
  - The viewport meta stays free of `maximum-scale` and `user-scalable=no`, so pinch-zoom keeps working.
- **Rationale**: `pointer: coarse` matches the spec's "on touch devices" wording, and Chrome DevTools device mode emulates it, so SC-003 can be checked at phone and tablet widths. Desktop mouse users see no change (SC-004).
- **Alternatives considered**: Adding `min-h-11` to every control one at a time. Rejected because it is easy to miss controls. Increasing sizes for every pointer type. Rejected because it would change desktop visuals.

## R8. Modals, drawer and overlays on short screens (FR-008, FR-009)

- **Decision**:
  - `RatingSnapshotModal` panel: `max-h-[calc(100dvh-2rem)] overflow-y-auto p-4 sm:p-6`, and the inner snapshot grid becomes `grid-cols-2 sm:grid-cols-3`. Add `print:max-h-none print:overflow-visible print:p-6` and `print:grid-cols-3` so print output is identical (FR-014).
  - `PlayerDrawer`: it is already `w-[28rem] max-w-full`, so it fills the width on phones. Change `h-full` to `h-dvh`. Make the header `sticky top-0` so the close control is always visible (FR-008). Enlarge the × to a 44px `.tap-icon`. Give inputs `scroll-margin-bottom: 6rem` so `scrollIntoView` keeps a focused field above the keyboard.
- **Rationale**: `dvh` follows the visible viewport when mobile browser toolbars and the keyboard appear. It is supported in all target browsers.
- **Alternatives considered**: JS viewport-height variables. Not needed in 2026 browsers.

## R9. Narrow-width content (edge cases, FR-006, FR-012, FR-016)

- **Decision**: Use `min-w-0` on flex children and `break-words`/`truncate` with a `title` on long names (history card titles, team names, participant names already truncate). Stat grids stay `grid-cols-2` below `lg`, with `text-lg md:text-xl` values and wrapping labels. Toolbar rows (`GeneratePage` actions, Players filters) become `flex-wrap` with `w-full sm:w-auto` inputs. Team cards and the result grid already go to one column below `md`.
- **Zoom**: 200% desktop zoom of a 1280px window is equivalent to a 640px layout, so it falls under the phone rules above. Use only `rem` and `px` sizes from Tailwind, and add no fixed heights except overlays, which scroll inside.

## R10. Verification approach

- **Decision**:
  - **Automated (Vitest + happy-dom)**: happy-dom implements `matchMedia` against its window size (default 1024×768) and offers `window.happyDOM.setViewport({ width })`. New tests cover `useMediaQuery`, the `BottomTabBar` (labels, `aria-current`), the header info toggle (`aria-expanded`, pills shown and hidden), and the History sheet: it opens on tap below 1024, closes on button, backdrop, Escape and `popstate`, keeps the selection, and shows the inline panel at 1024. Existing tests keep running at the default 1024px, which means desktop layout, so they need no changes.
  - **Layout (manual, scripted)**: happy-dom has no layout engine. Do overflow and touch-target checks in Chrome DevTools device mode at 320, 375, 414, 768, 1024, 1280 and 1920 using the console snippets in [quickstart.md](quickstart.md). Do a real-device pass on iOS Safari and Android Chrome over the LAN (`npm run dev` already binds `0.0.0.0` in the working tree).
- **Alternatives considered**: Adding Playwright for automated viewport and screenshot tests. Deferred, because the repo has no e2e infrastructure and it adds browser downloads to CI. It is a good follow-up if responsive regressions happen.
