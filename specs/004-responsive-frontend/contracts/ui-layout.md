# UI Layout Contract: Responsive Frontend

The frontend exposes no new API. This contract fixes the observable layout and accessibility behaviour at each width, so that tests and reviewers have a single checklist. "Phone" means < 768px, "stacked" means < 1024px. See [data-model.md](../data-model.md).

## Global

| ID | Contract |
|---|---|
| G1 | `document.documentElement.scrollWidth <= window.innerWidth` on every route at 320, 375, 414, 768, 1024, 1280 and 1920px |
| G2 | Viewport meta is `width=device-width, initial-scale=1, viewport-fit=cover`, with no `maximum-scale` or `user-scalable` |
| G3 | With `(pointer: coarse)`, every visible `button`, `a[href]`, `select`, text `input` and selectable row has a bounding box of at least 44×44px |
| G4 | With `(pointer: coarse)`, computed `font-size` of every `input`, `select` and `textarea` is at least 16px |
| G5 | At 1280px and wider, screenshots match the current release apart from the deliberate DOM-order change on Players (no visual difference) |
| G6 | Print output matches the current release. Tab bar, info button and bottom sheet never print |

## App shell

| ID | Width | Contract |
|---|---|---|
| S1 | phone | `nav[aria-label="Primary navigation"]` at the top is hidden. A `nav` with `aria-label="Primary navigation"` is fixed to the bottom with 3 links, each an icon and a label: "Players" `/`, "Builder" `/generate`, "History" `/history`. The active link has `aria-current="page"`. History is active on `/drafts/:id` |
| S2 | phone | `main` has bottom padding of at least the tab bar height plus `env(safe-area-inset-bottom)` |
| S3 | phone | When a text `input`, `textarea` or `select` has focus, the bottom tab bar is `display: none` |
| S4 | phone | The header is one row: brand plus a button with an accessible name, `aria-expanded="false"` and `aria-controls` pointing at the pills container. The pills are hidden. Activating the button sets `aria-expanded="true"` and shows all 3 pills. Activating it again hides them |
| S5 | ≥ 768px | The header and top nav match today: pills visible, info button hidden, badges shown, no bottom bar |

## Pages

| ID | Page | Width | Contract |
|---|---|---|---|
| P1 | Players | stacked | Order: stats, "+ Create Player", roster card, weights reference. Each spans the full width |
| P2 | Players | ≥ 1024px | Roster on the left, 16rem column on the right with the button above the weights (as today) |
| P3 | Players | any | The roster's own box scrolls sideways. The "Player Name" column is `position: sticky; left: 0` with an opaque background. At 375px, the ID, name and score of each row are visible at scroll position 0 |
| P4 | Builder | stacked | The setup panel (participants, team count, Generate) is above the result. Team cards are 1 column below 768px |
| P5 | Result | stacked | Order: header and summary stats, team cards, roster snapshot. Snapshot is full width |
| P6 | History | stacked | The list is full width and no quick view is rendered beside it. Tapping a card opens a `role="dialog"` bottom sheet holding the QuickView and the Export CSV / Copy CSV actions |
| P7 | History | stacked | The sheet closes on its close button, a backdrop click, Escape, or browser Back. After closing, `window.scrollY` is unchanged and the selected card stays selected |
| P8 | History | ≥ 1024px | Inline 24rem side column with QuickView and actions, as today. No sheet |

## Overlays

| ID | Component | Contract |
|---|---|---|
| O1 | PlayerDrawer | On phones the width is 100% of the viewport. The header with the Close button stays visible while the form scrolls. Height follows `dvh` |
| O2 | RatingSnapshotModal | The panel is never taller than `100dvh - 2rem`. Content scrolls inside it. The close control can always be reached |
| O3 | BottomSheet | `max-height: 85dvh`. Content scrolls inside it. It keeps focus inside while open and returns focus to the tapped card on close |
| O4 | All overlays | Stack above the bottom tab bar (z-50 over z-40) |
