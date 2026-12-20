# Implementation Plan: Responsive Frontend

**Branch**: `004-responsive-frontend` | **Date**: 2026-12-20 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `/specs/004-responsive-frontend/spec.md`

**Note**: This template is filled in by the `/speckit-plan` command; its definition describes the execution workflow.

## Summary

Every existing screen should work from 320px phones up to 1920px desktops. The desktop picture and all behaviour stay the same. This is a frontend-only, layout-only change, written mobile-first with Tailwind 4's default breakpoints: `md` 768px (phone/tablet), `lg` 1024px (side-panel switch) and `xl` 1280px (desktop).

- **Shell**: Below 768px, the top tabs give way to a fixed bottom tab bar (icon plus short label, safe-area aware, hidden while a text field has focus). The header shrinks to the brand and an info button that toggles the three status pills.
- **Side panels**: Players, Draft Builder and Draft Result stack below 1024px and sit side by side from 1024px up. Below 1024px, the Draft History quick view moves into a new `BottomSheet` dialog. The sheet closes on its × button, a backdrop tap, Escape or browser Back, and keeps both the selection and the scroll position.
- **Roster table**: Stays a table that scrolls sideways inside its own box, with a sticky "Player Name" column.
- **Touch and zoom**: Unlayered `@media (pointer: coarse)` rules give 44px touch targets and 16px form text, so desktop mouse users see no change. Pinch-zoom stays enabled.
- **Overlays**: Use `dvh` sizing and scroll inside themselves on short screens. Print rules keep print output identical.

See [research.md](research.md) for the decisions behind each point.

## Technical Context

**Language/Version**: TypeScript 6.0.3 on Node.js 26.15.0. SolidJS 2.0.5 (unchanged). The Go backend is untouched.

**Primary Dependencies**: Vite 8, `@solidjs/router` 2, Tailwind CSS 4.3 (default breakpoints, `pointer-coarse:`/`print:`/`motion-reduce:` variants). No new packages.

**Storage**: N/A. No persisted or API data changes. New state is transient UI signals only (see [data-model.md](data-model.md)).

**Testing**: Vitest 5 with happy-dom 21 component tests (`matchMedia` and `happyDOM.setViewport` for viewport-dependent behaviour). Layout, overflow and touch-target checks are done manually in Chrome DevTools device mode with the console snippets in [quickstart.md](quickstart.md), plus a real-device pass on iOS Safari and Android Chrome.

**Target Platform**: The last two major versions of Safari (macOS and iOS), Chrome (desktop and Android), Firefox and Edge. All of them support `:has()`, `dvh` and `env(safe-area-inset-*)`.

**Project Type**: Web application (Go REST backend + SolidJS SPA). This feature only touches `frontend/`.

**Performance Goals**: No measurable change. Layout is CSS-only except one `matchMedia` listener on History. Re-flow on rotation is immediate (no JS layout work).

**Constraints**: No sideways page scrolling at any width from 320px to 1920px. The side-panel switch is fixed at 1024px on every screen. Desktop (≥ 1280px) must look the same as today. Print output must be unchanged. No behaviour or data changes. Touch targets ≥ 44px on coarse pointers. Pinch-zoom stays enabled.

**Scale/Scope**: 4 routes (Players, Draft Builder, Draft History, Draft Result), 1 shell, 3 overlays (`PlayerDrawer`, `RatingSnapshotModal`, new `BottomSheet`). Roughly 12 files touched and 3 new files (`BottomTabBar`, `BottomSheet`, `lib/media.ts`) plus tests. Must handle 40+ players and 6+ teams.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

**Initial check (before Phase 0)**: `.specify/memory/constitution.md` is still the unfilled placeholder template. It defines no principles or gates, so nothing can be violated. Proceed.

**Post-design re-check (after Phase 1)**: Unchanged. The design adds no projects, dependencies, services or data, and nothing conflicts with an enforceable rule.

**Gate result**: PASS.

## Project Structure

### Documentation (this feature)

```text
specs/004-responsive-frontend/
├── plan.md              # This file
├── research.md          # Phase 0: breakpoints, tab bar, sheet, sticky table, touch/zoom decisions
├── data-model.md        # Phase 1: size classes, transient UI state, sheet state machine
├── quickstart.md        # Phase 1: automated checks, console snippets, manual scenarios per width
├── contracts/
│   └── ui-layout.md     # Phase 1: observable layout/a11y contract per width (G*, S*, P*, O*)
├── checklists/
│   └── requirements.md  # From /speckit-specify
└── tasks.md             # Phase 2 output (/speckit-tasks, not created here)
```

### Source Code (repository root)

```text
frontend/
├── index.html                         # viewport-fit=cover
└── src/
    ├── styles.css                     # coarse-pointer touch/zoom rules, tab-bar keyboard rule, .tap-icon
    ├── lib/
    │   ├── media.ts                   # NEW: useMediaQuery (matchMedia signal)
    │   └── media.test.ts              # NEW
    ├── components/
    │   ├── AppShell.tsx               # compact phone header + info toggle; top nav md+ only; main padding
    │   ├── AppShell.test.tsx          # + toggle and bottom-bar cases
    │   ├── BottomTabBar.tsx           # NEW: phone-only fixed nav (shares tab definitions with AppShell)
    │   ├── BottomSheet.tsx            # NEW: dialog, focus trap, Escape/backdrop/Back close, scroll lock
    │   ├── BottomSheet.test.tsx       # NEW
    │   ├── PlayerDrawer.tsx           # h-dvh, sticky header, 44px close, scroll-margin on inputs
    │   ├── RatingSnapshotModal.tsx    # max-h + inner scroll, phone padding/grid, print resets
    │   ├── ParticipantList.tsx        # coarse-pointer row height, wrapping toolbar
    │   ├── HistoryCard.tsx            # wrapping/truncating title and actions
    │   ├── QuickView.tsx              # unchanged API; works both inline and in the sheet
    │   ├── TeamCard.tsx / TeamList.tsx / SeedBreakdown.tsx  # verify, minor min-w-0/wrap fixes
    └── pages/
        ├── PlayersPage.tsx            # lg grid, Create button first in DOM, sticky name column, phone padding
        ├── GeneratePage.tsx           # toolbar wrapping; already stacks below lg
        ├── HistoryPage.tsx            # isDesktop → inline panel vs BottomSheet; sheetOpen signal
        ├── HistoryPage.test.tsx       # + 375px sheet cases
        └── DraftResultPage.tsx        # flex-col lg:flex-row; full-width snapshot when stacked
```

**Structure Decision**: Keep the existing web-app layout (`backend/` + `frontend/`). All changes stay in `frontend/`. New reusable pieces follow the existing folders: components in `src/components/`, and a small non-UI helper in a new `src/lib/`, kept separate from `src/presentation/` because that folder holds domain formatting.

## Complexity Tracking

No constitution violations, so nothing to justify.
