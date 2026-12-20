# Feature Specification: Responsive Frontend

**Feature Branch**: `004-responsive-frontend`

**Created**: 2026-12-20

**Status**: Draft

**Input**: User description: "make the frontend responsive"

## Clarifications

### Session 2026-12-20

- Q: On phones, how should the player roster show the attribute columns that don't fit on screen? → A: Keep the table. It scrolls sideways inside its own box, with the player name column pinned in place.
- Q: On phones, how should the main navigation between Player Pool, Draft Builder and Draft History look? → A: Move the navigation to a fixed tab bar at the bottom of the screen on phones, with an icon and a short label for each section.
- Q: On phones, what should happen when the organizer taps a draft in Draft History? → A: The quick view opens in a panel that slides up from the bottom, can be closed, and leaves the list where it was.
- Q: On tablets (768–1279px wide), should the side panels sit next to the main content as on desktop, or stack below it as on phones? → A: Stack under 1024px wide, and sit side by side from 1024px up, with the same switch point on every screen.
- Q: On phones, what should the header show besides the PITCHDRAFT brand? → A: The brand plus an info button. Tapping the button reveals all three status pills (feature branch, draft date, single organizer).

## User Scenarios & Testing *(mandatory)*

The organizer runs PitchDraft from whatever device is at hand: a laptop at home, but often a phone or tablet at the pitch, right before kickoff. Today the screens were built for desktop first (spec 002 put mobile out of scope). On narrow screens, side panels, wide tables, the header and the navigation tabs squeeze the content or spill off the side. This feature makes every existing screen usable from small phones up to large desktops, with no change to what the app does.

### User Story 1 - Run a draft from a phone at the pitch (Priority: P1)

Standing at the pitch with a phone, the organizer opens the Draft Builder, picks today's participants, generates teams and reads the result to the players.

**Why this priority**: This is the core job of the app and the moment when a phone is the only device present. If it fails on a phone, the organizer cannot use the app where it matters most.

**Independent Test**: On a 375px-wide viewport, go from the Draft Builder through participant selection, generation and the draft result page. Every control is reachable and every team roster is readable, with no sideways scrolling of the page.

**Acceptance Scenarios**:

1. **Given** a phone-sized screen (375px wide), **When** the organizer opens the Draft Builder, **Then** the participant selection and the generation controls are stacked vertically, both are fully visible within the screen width, and no part of the page needs sideways scrolling.
2. **Given** a phone-sized screen, **When** the organizer adds or removes participants, **Then** each add, remove and selection control can be tapped accurately without zooming.
3. **Given** a phone-sized screen, **When** teams are generated, **Then** each team is shown full-width, one after another, with every player name and the team totals readable without zooming.
4. **Given** a phone-sized screen showing a draft result, **When** the organizer scrolls the page, **Then** the summary statistics, the team cards and the historical roster snapshot all appear in a logical top-to-bottom order, none side by side in a way that cuts any of them off.

---

### User Story 2 - Manage the player pool on a phone or tablet (Priority: P2)

The organizer adds a new player, edits ratings or looks up a player's score and seed while away from a desk.

**Why this priority**: Pool upkeep is frequent but less time-critical than running the draft. It is also the screen with the widest content (the roster table with many attribute columns), so it needs particular care.

**Independent Test**: On 375px and 768px viewports, search the roster, open a player, edit their ratings in the player panel, save, and delete a player.

**Acceptance Scenarios**:

1. **Given** a phone-sized screen, **When** the organizer views the Player Pool, **Then** the summary statistics wrap into a compact grid and each player's name and score are visible without sideways scrolling.
2. **Given** a phone-sized screen, **When** the roster has more columns than fit, **Then** the roster table scrolls sideways inside its own box while the player name column stays pinned in view, and the page itself never scrolls sideways.
3. **Given** a phone-sized screen, **When** the organizer opens a player to add or edit them, **Then** the player panel fills the screen width, every field and button can be used, and the panel can be closed with a clearly visible control.
4. **Given** a phone-sized screen, **When** the organizer focuses a text or number field, **Then** the page does not zoom in on its own and the field stays visible above the on-screen keyboard.

---

### User Story 3 - Review draft history on any device (Priority: P3)

The organizer browses past drafts, opens a draft's quick view, and views or prints the rating snapshot.

**Why this priority**: History is looked at less often, but it uses the same side-panel layout as other screens, and it should be just as usable on a phone.

**Independent Test**: On 375px, 768px and 1280px viewports, open Draft History, select a draft, use the quick view actions, and open the rating snapshot modal.

**Acceptance Scenarios**:

1. **Given** a phone-sized screen, **When** the organizer opens Draft History, **Then** the history cards are listed full-width, with no quick view squeezed beside them.
2. **Given** a phone-sized screen, **When** the organizer taps a draft, **Then** its quick view and actions open in a panel that slides up from the bottom of the screen.
3. **Given** the bottom quick-view panel is open on a phone, **When** the organizer closes it (with a visible close control, by tapping outside it, or with the browser's back action), **Then** the panel goes away and the history list is still at the same scroll position.
4. **Given** a phone-sized screen, **When** the organizer opens the rating snapshot, **Then** the modal fits within the screen, its content scrolls inside the modal if it is taller than the screen, and it can be closed.

---

### User Story 4 - Navigate the app on a small screen (Priority: P1)

On any screen, the organizer moves between Player Pool, Draft Builder and Draft History and can see which section is active.

**Why this priority**: Navigation is shared by every screen. If the header or tabs overflow, the organizer cannot reach any feature, so this ships with Story 1.

**Independent Test**: On a 320px viewport, switch between all three sections using the primary navigation and confirm the active section is clear.

**Acceptance Scenarios**:

1. **Given** a 320px-wide screen, **When** any page loads, **Then** a tab bar fixed to the bottom of the screen shows all three sections, each with an icon and a short label, and none is cut off.
2. **Given** a phone-sized screen with the bottom tab bar showing, **When** the organizer scrolls to the end of any page, **Then** the last content and controls on the page are not hidden behind the tab bar.
3. **Given** a phone-sized screen, **When** any page loads, **Then** the header shows only the brand and an info button on one row, takes no more than about one-fifth of the visible height, and the page content starts above the fold.
4. **Given** a phone-sized screen, **When** the organizer taps the header's info button, **Then** all three status pills appear, and tapping the button again hides them.
5. **Given** any screen size, **When** the organizer is on a section, **Then** the active section is visually marked, and the count badges stay readable or are left out without losing meaning.

---

### Edge Cases

- **Very narrow phones (320px)**: All content stays within the screen. Long player names, long team names and wide numbers wrap or are shortened with the full value still available, instead of pushing the layout wider.
- **Rotation**: Turning a phone or tablet between portrait and landscape re-flows the layout right away. No entered data, open panel or selected draft is lost.
- **Landscape phones (short height)**: Modals and the player panel stay usable when the screen is only about 360px tall; their content scrolls inside them. The bottom tab bar stays compact so it does not crowd out the page.
- **On-screen keyboard and overlays**: The bottom tab bar does not cover a focused form field while the on-screen keyboard is open. It sits underneath open modals, the player panel and the Draft History quick-view panel, never on top of them.
- **Large rosters and many teams**: With 40+ players or 6+ teams, phone screens stay usable by scrolling vertically, with no layout breakage.
- **Browser zoom / larger text**: At 200% browser zoom on desktop, or with the device's larger-text setting on, content re-flows instead of overlapping or being clipped.
- **Print**: Printing (for example the rating snapshot) gives the same output as today, whatever the screen size of the device printing. The bottom tab bar never appears in print.
- **Between breakpoints**: Widths between the named sizes (for example 600px or 1000px) never produce overlapping or clipped content.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: Every screen (Player Pool, Draft Builder, Draft History, Draft Result) MUST be fully usable at viewport widths from 320px up to at least 1920px.
- **FR-002**: At no supported width may the page itself scroll sideways. Wide content such as tables may scroll sideways only inside its own bounded area.
- **FR-003**: Layouts that place a side panel next to main content (the Draft Builder setup panel and the Draft Result roster snapshot) MUST stack vertically below 1024px wide, in an order that follows the task flow, and MUST sit side by side from 1024px up. Every screen MUST use this same 1024px switch point.
- **FR-003a**: Below 1024px wide, the Draft History quick view MUST open in a panel that slides up from the bottom when a draft is tapped. It MUST be closable with a visible close control, by tapping outside it, and with the browser's back action, and closing it MUST leave the history list at the same scroll position. If its content is taller than the panel, the content MUST scroll inside the panel. From 1024px up, the quick view stays in its current side panel next to the list.
- **FR-004**: On phone-sized screens, the primary navigation MUST be a tab bar fixed to the bottom of the screen. It MUST show all three sections, each with an icon and a short label, without clipping at 320px width, and MUST clearly show the active section. Page content MUST NOT be hidden behind the bar. On tablet and desktop widths, the current top tabs stay as they are.
- **FR-005**: On phone-sized screens, the header MUST show only the brand and an info button on a single row, so that page content begins in the first screenful. Tapping the info button MUST reveal all three status pills (feature branch, draft date, single organizer) and tapping it again MUST hide them. The info button MUST have an accessible name and MUST show whether the pills are revealed. On tablet and desktop widths, the pills stay visible in the header as they are today.
- **FR-006**: Summary statistic groups MUST re-flow into fewer columns on smaller screens, with no value truncated in a way that hides its meaning.
- **FR-007**: On screens too narrow for the full roster table, the table MUST scroll sideways inside its own box, and the player name column MUST stay pinned in view while it scrolls. On a 375px-wide screen, each player's name and score MUST be visible without scrolling. All other columns, including row actions, MUST be reachable by scrolling the table.
- **FR-008**: The player panel (add or edit player) MUST take the full screen width on phone-sized screens and MUST always show a close control.
- **FR-009**: Modals MUST fit within the visible screen on all supported sizes and MUST scroll their content internally when it is taller than the screen.
- **FR-010**: Every interactive control (buttons, links, tabs, toggles, inputs, list rows that can be selected) MUST have a touch target of at least 44×44 CSS pixels on touch devices.
- **FR-011**: Form fields MUST NOT cause the browser to zoom in on its own when focused on mobile devices, and users MUST still be able to pinch-zoom the page.
- **FR-012**: Team cards and roster lists MUST show as one column on phone-sized screens and use more columns as width allows.
- **FR-013**: At desktop widths (1280px and wider), the layout and visual design MUST match the current desktop experience, with no regressions.
- **FR-014**: Print output MUST stay as it is today.
- **FR-015**: All existing features MUST work the same at every supported width. Responsiveness changes layout only, not behaviour or data.
- **FR-016**: Content MUST re-flow without overlap or clipping at 200% browser zoom.

### Key Entities

This feature adds or changes no data. It changes only how existing screens are laid out.

- **Screen size class**: An informal grouping used for testing and layout decisions: *phone* (320–767px wide), *tablet* (768–1279px wide), *desktop* (1280px and wider). Side panels follow their own switch point at 1024px, which falls inside the tablet range: stacked below it and side by side from it up.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: On a 375px-wide phone, an organizer can go from opening the app to reading generated teams in under 2 minutes, without zooming or scrolling sideways.
- **SC-002**: 100% of screens show zero page-level sideways scrolling at the reference widths 320, 375, 414, 768, 1024, 1280 and 1920px.
- **SC-003**: 100% of interactive controls meet the 44×44px minimum touch target on phone and tablet widths.
- **SC-004**: At 1280px and wider, a side-by-side visual comparison with the current release shows no unintended layout differences on any screen.
- **SC-005**: Every existing user flow (add, edit and delete a player; generate a draft; view, select and print history) can be completed on phone, tablet and desktop widths with no step blocked.
- **SC-006**: Rotating a device between portrait and landscape loses no in-progress input or selection in 100% of tested flows.

## Assumptions

- The organizer uses a current mobile or desktop browser (the last two major versions of Safari, Chrome, Firefox and Edge, including iOS Safari and Android Chrome).
- "Responsive" means re-flowing the existing screens. It does not mean a separate mobile app, an installable/offline app, or new mobile-only features such as swipe gestures.
- Size classes are phone (<768px), tablet (768–1279px) and desktop (≥1280px), which matches common industry breakpoints. The 1024px side-panel switch point is fixed (see Clarifications). The other breakpoint values may be tuned during planning as long as the requirements hold at every width.
- The current visual style (colours, typography, dark theme, branding) is kept. Only spacing, sizing and arrangement adapt per screen size.
- On phones, the roster stays a table rather than switching to cards or expandable rows. Users reach the extra columns by scrolling the table sideways inside its box, with the name column pinned (see Clarifications).
- On phones, all three header pills, including the development "Feature branch" pill, stay available behind the info button, so no information is removed (see Clarifications).
- Accessibility beyond touch targets, zoom and re-flow (for example a full screen-reader audit) is not in scope, but existing accessibility must not regress.
- No backend or data changes are needed.
