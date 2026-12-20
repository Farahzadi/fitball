# Quickstart: Validate the Responsive Frontend

Contract: [contracts/ui-layout.md](contracts/ui-layout.md). State: [data-model.md](data-model.md). Decisions: [research.md](research.md).

## Prerequisites

```sh
mise install && mise run install
mise run dev             # API on localhost:8080, SPA on port 3000
```

Seed data: at least 40 players (for long-roster checks) with one very long name (e.g. "Maximiliano Alessandro Fernández-Oyelaran"), and at least 3 saved drafts, one of them with 6 teams.

For real devices, open `http://<your-LAN-IP>:3000` on a phone on the same network. The working-tree `dev` script binds `0.0.0.0`.

## Automated checks

```sh
mise run test            # vitest, including the new responsive component tests
mise run lint
npm --prefix frontend run build
```

New tests must cover:

- `useMediaQuery`: initial value, updates on `change`, listener removed on dispose, `true` fallback without `matchMedia`.
- `BottomTabBar` / `AppShell`: 3 labelled links, `aria-current` follows the route (History active on `/drafts/:id`), info button toggles `aria-expanded` and the pills.
- `HistoryPage` at 375px (`window.happyDOM.setViewport({ width: 375, height: 667 })`): no inline quick view. Tap opens the sheet. Close button, backdrop, Escape and `popstate` each close it. Selection is kept. Resizing to 1024 shows the inline panel and closes the sheet.
- Existing suites stay green unchanged (they run at happy-dom's default 1024px).

## Browser console snippets (Chrome DevTools device mode)

Page-level horizontal overflow (G1). This must log `true`:

```js
document.documentElement.scrollWidth <= innerWidth
```

Touch targets below 44px (G3). Run with device mode on, which emulates a coarse pointer. This must log an empty array:

```js
[...document.querySelectorAll('button,a[href],select,input:not([type=checkbox]):not([type=radio]),label:has(input[type=checkbox])')]
  .filter(e => e.offsetParent && (r => r.width < 44 || r.height < 44)(e.getBoundingClientRect()))
```

Input font size (G4). This must log an empty array:

```js
[...document.querySelectorAll('input,select,textarea')].filter(e => parseFloat(getComputedStyle(e).fontSize) < 16)
```

## Manual scenarios

Run each one at **320, 375, 414, 768, 1024, 1280 and 1920px**, and run G1 on every route at each width.

1. **Navigate (US4)**, 320px: a bottom bar with Players, Builder and History is visible and not clipped, and the active tab is marked. Scroll to the end of each page: the last control sits above the bar. The header is one row. Info shows all 3 pills, and info again hides them. At 768px the top tabs with badges are back and the bottom bar is gone.
2. **Run a draft (US1)**, 375px: Builder → select 12 participants (rows easy to tap) → Generate. The setup panel is above, and teams show one per row with names and totals readable. Open the saved result: stats, then teams, then snapshot, top to bottom. Time from app open to reading teams is under 2 minutes (SC-001).
3. **Pool upkeep (US2)**, 375px and 768px: "+ Create Player" is above the roster. Scroll the table sideways: Name stays pinned and the page doesn't move sideways. The long name is truncated, and its full value appears on hover or long-press (title). Open the drawer: it is full width, Close is always visible, and focusing a number field doesn't zoom and stays above the keyboard. The bottom bar is hidden while the field has focus. Save, then delete a player.
4. **History (US3)**, 375px: cards are full width. Tap the 3rd card: the sheet slides up with the quick view and Export/Copy. Close it with ×, then the backdrop, then the browser Back button. Each time, the list scroll position and the selected card are unchanged. Open the rating snapshot: the modal fits and scrolls inside. At 1024px the quick view sits beside the list.
5. **Rotation (SC-006)**, phone and tablet: rotate with the drawer half-filled, the sheet open, and participants selected. No input or selection is lost. At ≥ 1024px landscape, the sheet is replaced by the inline panel showing the same draft.
6. **Landscape phone** (~740×360): the drawer, modal and sheet scroll inside, and the bar stays compact.
7. **Zoom (FR-016)**: desktop 1280px window at 200% zoom shows no overlap or clipping. Same with the iOS/Android larger-text setting.
8. **Print (FR-014)**: print the rating snapshot from a phone-width window and from desktop. Both outputs match the current release, with no tab bar.
9. **Desktop regression (SC-004)**: at 1280 and 1920px, compare every screen side by side with `main` (e.g. `git stash` or a second worktree). There should be no visible differences.
