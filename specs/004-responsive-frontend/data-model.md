# Data Model: Responsive Frontend

Phase 1 output for [plan.md](plan.md).

This feature adds or changes **no persisted data, API fields or store entities**. The backend, `src/types.ts` and `src/api/*` are untouched. The only new state is transient, UI-only and local to components.

## Screen size class (derived, not stored)

| Class | Width | Tailwind | Used for |
|---|---|---|---|
| phone | < 768px | base (no prefix) | Bottom tab bar, compact header with info toggle, full-width drawer, compact padding |
| tablet | 768–1279px | `md:` | Top nav and header pills as on desktop. Side panels stack below 1024px |
| side-panel switch | ≥ 1024px | `lg:` | Side panels sit beside main content. History quick view is inline instead of in a bottom sheet |
| desktop | ≥ 1280px | `xl:` | Must look the same as the current release (SC-004) |

CSS media queries handle almost all of this. JS reads only the 1024px switch, through `useMediaQuery("(min-width: 1024px)")`, and only on History, to choose between the inline panel and the sheet.

## Transient UI state

| State | Owner | Type | Initial | Transitions | Notes |
|---|---|---|---|---|---|
| `pillsOpen` | `AppShell` | `boolean` | `false` | Toggled by the info button | Only has an effect below `md`. Ignored at larger widths (pills always shown) |
| `isDesktop` | `HistoryPage` (via `useMediaQuery`) | `() => boolean` | `matchMedia` result, or `true` if unavailable | Updates on the media `change` event (resize, rotation) | Read-only signal |
| `sheetOpen` | `HistoryPage` | `boolean` | `false` | See the state machine below | Only meaningful while `!isDesktop()` |
| `selectedId` | `HistoryPage` (existing) | `string \| null` | Newest draft | Unchanged from today | Kept across sheet open and close and across breakpoint changes |

### Bottom sheet state machine (History, below 1024px)

```text
           tap card (sets selectedId, pushState)
 Closed ───────────────────────────────────────▶ Open
   ▲                                              │
   │  close button / backdrop / Escape            │
   │     → history.back() → popstate ─────────────┤
   │  browser Back → popstate ────────────────────┤
   │  viewport becomes ≥1024px (quiet close) ─────┘
   └──────────────────────────────────────────────
```

Invariants:

- At most one history entry is pushed per open. Every close path consumes it exactly once.
- Closing never changes `selectedId` or the page scroll position.
- The tab bar (z-40) is always under the sheet (z-50).
