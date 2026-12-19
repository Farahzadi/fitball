# Phase 0 Research: UI Redesign per Design Screenshots

**Date**: 2026-12-15  
**Feature**: `002-screenshot-ui-redesign`

All technical-context and mockup-conflict questions are resolved below. `spec.md` is authoritative where a screenshot contains different copy, arithmetic, theme treatment, or interaction hints. Tailwind packages must be version-matched and locked in the frontend lockfile; no styling dependency tracks an unversioned latest release.

## 1. Tailwind version and Vite integration

**Decision**: Use Tailwind CSS v4 with the matching `@tailwindcss/vite` v4 plugin. Register that plugin in the existing Vite configuration beside the Solid plugin, and use one frontend CSS entry containing the Tailwind import, CSS-first `@theme` tokens, minimal global element defaults, and print rules. Import the entry once from the Solid bootstrap. Use Tailwind utilities through Solid's `class` attribute. Pin the selected v4 releases in `package.json` and `package-lock.json`.

Do not add PostCSS or Autoprefixer configuration for the preferred path: the v4 Vite plugin owns Tailwind processing. Do not introduce CSS Modules, styled-components, a React component library, or a second design-token system. Small dynamic values such as chart lengths use inline custom properties or width values while colors, spacing, typography, states, and layout remain tokenized utilities.

**Rationale**: The app has no existing CSS, so v4's CSS-first configuration is the smallest greenfield setup and avoids legacy configuration compatibility work. The first-party Vite plugin matches the existing build tool, emits production CSS through the current Vite build, and requires no separate style build task. Utility composition suits the nine closely related screens and shared shell without a runtime styling dependency.

**Alternatives considered**:
- **Tailwind CSS v3**: Supported fallback if v4 cannot run on the pinned Vite/Node toolchain. Use version-matched `tailwindcss` v3, `postcss`, and `autoprefixer`; a `tailwind.config` with `content` covering `index.html` and `src/**/*.{ts,tsx}`; a `postcss.config`; and a `theme.extend` token map. Keep the same token names and component markup so a fallback does not change visual requirements. This adds configuration and is not preferred.
- **Handwritten global CSS**: Avoids a dependency but duplicates responsive, state, print, and utility conventions and makes consistent token use harder across nine screens.
- **Component/CSS-in-JS library**: Adds runtime and theming concepts without satisfying the explicit Tailwind constraint.

## 2. Canonical dark theme and Tailwind token scheme

**Decision**: Use the green-tinted `#0B1512` background variant everywhere; do not mix in the `#0D1117` mockup variant. Define semantic CSS-first Tailwind theme tokens under `@theme`, with `--color-*` names so normal color utilities resolve consistently. Use the following canonical palette as the visual checklist reference:

| Semantic token | Canonical value | Use |
|---|---|---|
| `--color-surface-base` | `#0B1512` | Application background. |
| `--color-surface-card` | `#16211E` | Cards, tables, drawers, modals, sidebar surfaces. |
| `--color-surface-inset` | `#0E1814` | Inputs, inset rows, tracks, recessed areas. |
| `--color-border-subtle` | `#26332D` | Default card, row, input, and divider borders. |
| `--color-border-strong` | `#30363D` | Raised/secondary control borders and stronger separators. |
| `--color-text-primary` | `#F0F4F1` | Headings, values, primary copy. |
| `--color-text-secondary` | `#9DB0A5` | Metadata, helper copy, inactive navigation. |
| `--color-text-muted` | `#6E7F76` | Placeholders and least-emphasis labels; not essential tiny text. |
| `--color-accent-mint` | `#2EE6A0` | Brand accent, active underline, primary action, focus accent. |
| `--color-accent-on-mint` | `#06231A` | Text/icons on mint fills. |
| `--color-accent-soft` | `#123527` | Accent pill and selected soft background. |
| `--color-accent-soft-text` | `#4ADEA5` | Text on accent-soft backgrounds. |
| `--color-rating-good` | `#34D399` | Score/rating green, ≥ 7.0. |
| `--color-rating-warning` | `#EAB308` | Score/rating yellow, 6.0–6.9. |
| `--color-rating-danger` | `#EF4444` | Score/rating red, ≤ 5.9; invalid field border. |
| `--color-success-bg` | `#123B29` | Generation success banner. |
| `--color-warning-bg` | `#3A2E10` | Dark-theme amber warning/edit/frozen-attribute banner. |
| `--color-warning-text` | `#E8B84B` | Amber warning text/icon. |
| `--color-gold-bg` | `#2E2410` | Historical snapshot banner. |
| `--color-gold-text` | `#E8B34B` | Historical snapshot heading/warning. |
| `--color-gold-border` | `#6B5426` | Historical snapshot border. |
| `--color-error-bg` | `#3A1717` | Dark adaptation of the red alert background. |
| `--color-error-text` | `#FCA5A5` | Error alert and field-error copy. |
| `--color-error-border` | `#7F1D1D` | Error alert border; field errors use rating-danger. |
| `--color-team-a` | `#6D66F0` | Team A chip/chart identity. |
| `--color-team-b` | `#3B82F6` | Team B chip/chart identity. |
| `--color-team-c` | `#22C55E` | Team C chip/chart identity. |
| `--color-team-d` | `#F97316` | Team D chip/chart identity. |

Use existing Tailwind spacing, sizing, radius, typography, shadow, and opacity scales unless a screenshot requires a semantic extension. Define reusable component classes only for repeated primitives such as pills, stat cards, and table cells; keep page composition in utilities. Focus rings use accent-mint plus a surface offset. Never communicate rating, selection, error, or team identity through color alone: retain text, icons, labels, outlines, or status dots.

All drawer and modal mockups that appear light-themed are rendered with the same dark tokens. FR-002 overrides those light screenshot treatments. Printed output may use the ink-saving rules decided in section 14 because it is paper output, not a second interactive application theme.

**Rationale**: One semantic palette removes screenshot drift and gives every route and overlay the same contrast behavior. Mint `#2EE6A0` preserves the requested accent more accurately than substituting Tailwind emerald-400 `#34D399`; emerald remains useful for the rating-good band. Dark error adaptations preserve hierarchy without introducing a light alert into the dark UI.

**Alternatives considered**:
- **Tailwind default slate/emerald only**: Faster but does not reproduce the green-tinted surfaces or mint identity closely enough.
- **Two background variants by route**: Rejected; FR-002 requires one visual theme and SC-003 requires unified surfaces.
- **Light overlays from mockups**: Rejected explicitly; they would break theme consistency and focus/context continuity.
- **Light red `#FEE2E2` / `#B91C1C` alert verbatim**: Rejected on dark surfaces; the semantic dark error tokens carry the same meaning with appropriate contrast.

## 3. Shared shell, route ownership, pills, and count badges

**Decision**: Put the brand, top-bar context pills, and three-tab navigation in one shared shell around the existing router outlet. Preserve `/`, `/generate`, `/history`, and `/drafts/:draftId`. `/` activates Player Pool, `/generate` activates Draft Builder, and both history routes activate Draft History. Every tab has an icon, mint active text and underline, and a count badge. Player Pool and Draft Builder show current player count; Draft History shows saved draft count. Use `0 Players`/`1 Player`/`N Players` and `0 Saved Drafts`/`1 Saved Draft`/`N Saved Drafts` grammar.

The canonical top-bar copy is:
- `Feature branch: 002-screenshot-ui-redesign` — choose `Feature branch:` over `branch:` everywhere.
- `DRAFT: <latest saved draft date>` using an unambiguous `YYYY-MM-DD` UTC calendar date; use `DRAFT: No saved drafts` for empty history.
- `Single Organizer (No Login Required)` exactly as specified.

Use one shared reactive query/state owner for players and history summaries. Initial navigation loads both collections; successful create/update refreshes players, and successful generation refreshes both the latest result and history. Badges derive from those same collections, not page-local lengths or filtered results. A refresh failure retains the last successful collection with a visible refresh warning; before the first successful load a badge shows an em dash rather than a fabricated zero. Selected draft and transient overlay state do not alter badge counts.

**Rationale**: A single shell satisfies FR-001–FR-004 and prevents three screens from drifting in brand, pill copy, or badge behavior. Deriving counts from canonical responses makes updates immediate after mutations without reload and avoids filtered roster counts leaking into navigation.

**Alternatives considered**:
- **Per-page header and independent fetches**: Rejected because count and active-state drift is likely and requests are duplicated.
- **Browser-local count increments only**: Rejected because it can diverge after failures, reloads, or another view's mutation.
- **`branch:` pill or screenshot-specific old branch names**: Rejected in favor of one canonical current-feature label.
- **DRAFT date from the current clock**: Rejected because it would not represent draft status; newest saved `createdAt` has an API basis.

## 4. Shell composition, overlays, and desktop interaction states

**Decision**: Use a consistent content maximum width, horizontal page gutters, card radius, and vertical rhythm across all three screens. Tables use sticky header treatment only where it does not obscure drawer/modal content; wide attribute tables scroll horizontally within their panel while preserving the first identity columns where practical. Empty, loading, error, populated, selected, disabled, and dismiss states are designed for every data panel rather than leaving unstyled fallback text.

Create/edit uses a right-side drawer; rating comparison uses a centered modal. Both use surface-card, dark scrim, accent focus ring, labelled title, close control, Escape handling, initial focus, focus containment, background scroll lock, and focus restoration to the invoking control. Save/print actions remain reachable when content scrolls. Destructive confirmation is unnecessary because this feature has no deletion. Drawers close without mutation on Cancel; a successful save closes and refreshes shared data. A failed save stays open with entered values and errors intact.

Desktop-first means usable at ordinary laptop widths and larger, with horizontal table scrolling and wrapping card grids as needed. No separate mobile navigation or mobile-optimized layout is planned. Inline SVG icons use accessible labels or are hidden when adjacent text supplies the label; no icon dependency is needed.

**Rationale**: Shared interaction behavior is necessary for a coherent redesign and makes keyboard/error states testable. Native browser and Solid composition provide the required behavior without a UI framework.

**Alternatives considered**:
- **Route-level create/edit pages**: Would lose roster context and not match the drawer references.
- **Light scrim or unstyled native dialog**: Would violate FR-002 and produce inconsistent focus treatment.
- **Full responsive/mobile redesign**: Out of scope under the spec assumptions; basic wrapping is retained only to avoid unusable desktop-narrow layouts.

## 5. PL-### display identity and roster ordering

**Decision**: Derive PL-### from the player's one-based rank position in the default roster order: weighted overall descending, with internal UUID ascending as the deterministic tie-break. Pad to at least three digits: rank 1 is `PL-001`, rank 14 is `PL-014`, and rank 1000 naturally becomes `PL-1000`. Thus the default roster displays PL-### strictly ascending top-to-bottom while scores descend. Internal identifiers remain unchanged and unseen by users; never expose the UUID as display copy and never send PL-### to the API.

Compute this default-roster rank mapping from the full current pool whenever roster data changes, including player creation or an edit that changes weighted overall. Within a stable pool, the mapping is presentation-stable per player across the roster, seed breakdown, generated team cards, history snapshots, exports, and rating modal; those views resolve a snapshot's `playerId` through the same mapping. Player deletion is out of scope, so every saved `playerId` has a current mapping. Recomputed IDs remain presentation labels rather than storage keys and do not alter frozen names, attributes, scores, teams, or totals.

Search, seed filtering, and weighted-score sorting operate on a decorated copy and never renumber players: each visible row keeps its default-roster PL value while the table view reorders. Use trimmed, case-insensitive name substring search with locale-insensitive normalization limited to case folding; do not sort by name. The seed filter uses default-roster ranks and canonical roster seeds from section 6. Duplicate names remain separate rows and are distinguishable by PL-### everywhere.

**Rationale**: This directly implements FR-007's roster-order derivation with no backend change and matches the reference roster's ascending PL sequence over descending weighted scores. A deterministic weighted-rank mapping keeps labels stable per player across screens while the pool is unchanged and across local search/filter/sort operations; internal UUID is used only for the invisible tie-break and API correlation.

**Alternatives considered**:
- **Sequential IDs persisted on the server**: Requires schema/API changes and violates the presentation-only assumption.
- **IDs derived from raw API `id ASC` response order**: Does not match the mockup's ascending PL sequence over score-descending rows.
- **IDs reassigned after each visible sort/filter**: Makes duplicate-name identification unstable and contradicts the default-roster rank basis.
- **Browser-local monotonic sequence**: Introduces device-specific identity and persistence not requested by the spec.
- **Snapshot-local display IDs**: Would make the same player change identity between current pool and history; the shared default-roster rank mapping is consistent under the no-deletion scope.

## 6. Roster seeds, statistics, filter options, and score presentation

**Decision**: Maintain two explicitly different seed derivations:
1. **Roster Seed (FR-009)**: Sort the full current pool by weighted overall descending, then internal UUID ascending. Rank positions 1–3 are Seed 1, 4–6 Seed 2, and so on; roster seed is `floor((rank - 1) / 3) + 1`. A final tier may contain fewer than three players. If the pool has fewer than three players, all players form Seed 1. Seed filter options are the tiers present in the full pool plus `All Seeds`.
2. **Draft Seed (FR-016/FR-019/FR-023)**: For team count `k`, each complete tier has `k` players using the same deterministic ordering. With `n` players, `q = floor(n/k)` complete tiers and `r = n mod k` remainder players. Complete tier number is `floor((rank - 1) / k) + 1`; the final `r` players have the chip label `Remainder`.

Choose `Remainder` over `Remainder (Assigned)` for every member chip. Omit the remainder tier, `+ Remainder` summary fragment, and dashed placeholder rows when `r = 0`. For `r > 0`, forecast `r` teams of `q+1` and `k-r` teams of `q`; describe larger squads first. Per-tier average is the mean of member overalls, rounded half-up to one decimal. Draft tier average panels use only the current pool and selected `k` before generation; saved result memberships remain authoritative after generation.

Player Pool stats always use the full pool, never visible filter results: Total Players is `n`; Average Rating is the arithmetic mean of current overalls rounded half-up to one decimal and formatted `x.x / 10.0`, with empty value `0.0 / 10.0`; Top Seed Base counts overall ≥ 8.2; Attribute Weighting is exactly `9 Attributes • Total Weight: 24`. Roster weighted scores and all formula results use one decimal. Rating bands are green ≥ 7.0, yellow 6.0–6.9, red ≤ 5.9.

**Rationale**: The roster's fixed groups of three and the draft's team-count-sized groups serve different purposes in the spec and must not share a hard-coded tier size. Pure derivation from current responses gives deterministic forecasts without persisting seeds. Omitting zero-remainder UI satisfies the edge cases and avoids misleading labels.

**Alternatives considered**:
- **Use team-count tiers on the roster**: Violates FR-009's explicit top-3 grouping.
- **Use groups of three during generation**: Violates the existing deterministic generation algorithm and would disagree with saved memberships.
- **Filter-first statistics**: Makes the stats strip change meaning during search and fails the full-pool summary intent.
- **`Remainder (Assigned)`**: Longer and redundant; `Remainder` is selected as canonical copy.

## 7. Team identity, team colors, draft titles, and Current Session

**Decision**: Use named team cards everywhere: `TEAM A — TITANS`, `TEAM B — ROVERS`, `TEAM C — ATHLETIC`, and the fixed continuation below. Never use `TEAM 1` as the primary heading; retain team number internally and in export metadata for API correlation. Team letters run A–Z for numbers 1–26 and AA–AZ for numbers 27–50, covering the established maximum 50-player/50-team boundary. Names are deterministic by team number, not randomized or stored:

| Number | Letter | Name | Number | Letter | Name |
|---:|---|---|---:|---|---|
| 1 | A | TITANS | 26 | Z | LEGENDS |
| 2 | B | ROVERS | 27 | AA | STRIKERS |
| 3 | C | ATHLETIC | 28 | AB | DEFENDERS |
| 4 | D | WANDERERS | 29 | AC | DYNAMOS |
| 5 | E | UNITED | 30 | AD | SPARTANS |
| 6 | F | CITY | 31 | AE | GLADIATORS |
| 7 | G | RANGERS | 32 | AF | JETS |
| 8 | H | ROYALS | 33 | AG | METEORS |
| 9 | I | EAGLES | 34 | AH | HAWKS |
| 10 | J | FALCONS | 35 | AI | PANTHERS |
| 11 | K | LIONS | 36 | AJ | COBRAS |
| 12 | L | WOLVES | 37 | AK | BISON |
| 13 | M | BEARS | 38 | AL | MUSTANGS |
| 14 | N | SHARKS | 39 | AM | CYCLONES |
| 15 | O | STORM | 40 | AN | SENTINELS |
| 16 | P | COMETS | 41 | AO | PIONEERS |
| 17 | Q | THUNDER | 42 | AP | CRUSADERS |
| 18 | R | BLAZE | 43 | AQ | AVENGERS |
| 19 | S | VORTEX | 44 | AR | GUARDIANS |
| 20 | T | PHOENIX | 45 | AS | WARRIORS |
| 21 | U | DRAGONS | 46 | AT | REBELS |
| 22 | V | KNIGHTS | 47 | AU | OLYMPIC |
| 23 | W | PIRATES | 48 | AV | INFINITY |
| 24 | X | GALAXY | 49 | AW | VELOCITY |
| 25 | Y | CHAMPIONS | 50 | AZ | HORIZON |

Chip/chart colors repeat the four-color sequence violet `#6D66F0`, blue `#3B82F6`, green `#22C55E`, orange `#F97316` by team number. Text always includes letter and name so repeated colors do not reduce identification. Progress and Quick View bars use the same identity color and include numeric totals.

Derive `Draft Result #NNN` by ordering all history entries oldest first using `createdAt ASC, id ASC`, assigning one-based numbers, and padding to at least three digits. Display cards newest first using the API order while retaining those chronological numbers. There is no deletion API, so numbering does not acquire gaps in normal use. The newest saved draft alone receives the suffix `— Current Session`; all older cards use only `Draft Result #NNN`. Mockup subtitles such as `4-Team Test`, `Pre-Weekend Match`, and `Initial Test Run` are not shipped because editable/custom titles are out of scope. Use the same derived title in Quick View, snapshot banner, exports, and filenames.

**Rationale**: Fixed identities satisfy the named-team assumption and remain reproducible from existing team numbers. Chronological title numbering has a deterministic API basis even though titles are not persisted. Restricting Current Session to the newest entry gives it stable meaning after reload and avoids extra browser-session state.

**Alternatives considered**:
- **Team numbers as primary names**: Rejected; the named scheme is the spec assumption and clearest result reference.
- **Random names/colors**: Breaks repeatability and screenshot consistency.
- **Newest-first title numbering**: Would renumber every old draft after generation; chronological numbering avoids that churn.
- **Last browser-generated draft as Current Session**: Has no durable meaning after reload and can disagree with newest saved history.
- **Persisted titles or subtitle editor**: Requires API/schema changes and is explicitly out of scope.

## 8. Team metrics, variance, bars, placeholders, and result summaries

**Decision**: Derive each team total from the API-provided member overalls and verify it agrees with `totalStrength`; do not recalculate saved overalls from current players. Team average is `totalStrength / playerCount`, rounded half-up to two decimals for the result-card `Avg:` display. Total pool strength is the sum of team strengths, rounded/displayed to one decimal. Max Strength Variance is `max(team totalStrength) - min(team totalStrength)`, displayed to one decimal together with the numeric minimum and maximum team totals. Apply `Highly Balanced` only when variance ≤ 0.5; otherwise display the numeric variance without a balance label. Do not copy mockup arithmetic or the historical `±0.25` presentation; variance is a non-negative difference.

Strength bars scale each team total against the largest team total in that result, with the largest at 100%; include the exact total in text. A result has at least two nonempty teams, so the scale cannot be zero. On generated team cards, add dashed placeholder rows only to squads smaller than the largest squad and only when the result has a remainder. Placeholder copy states that no remainder was assigned and gives the squad size; placeholders have no player identity or score and are excluded from all aggregates/exports. Historical team grids do not invent placeholder members.

Generation summary chips are Team Count, Pool, Seed Tiers, and Max Strength Variance. Seed Tiers reads `N Complete` when `r=0` and `N Complete + Remainder` otherwise. The success banner is dismissible, green, and contains `Fair Seeded Teams Generated`, saved `createdAt`, and the team-size distribution. Dismissal hides only the banner, not the result or history entry.

**Rationale**: These formulas implement FR-018–FR-020 and FR-032 without trusting erroneous screenshot arithmetic. Deriving from snapshot members preserves immutability and makes all result/history views consistent.

**Alternatives considered**:
- **Average/variance from current pool**: Violates historical snapshot semantics.
- **Standard deviation or percentage variance**: Not specified; max minus min is required.
- **Always show Highly Balanced**: Would contradict the ≤ 0.5 threshold.
- **Placeholder rows for every unequal historical grid**: Adds fake roster entries; placeholders are limited to generated result explanation as required by FR-019.

## 9. Drawer scoring, client validation, and server error-string reconciliation

**Decision**: Reuse the nine fixed attributes and weights from the backend contract. The create drawer starts with valid integer values and a blank name; edit prefills the selected current player. Each attribute has a slider and editable numeric value display from 1 through 10, its `Weight: N` chip, and a field-error region. Live weighted overall is `(Σ attribute × weight) / 24`, rounded half-up to one decimal, accompanied by the full weighted-sum formula and `Live Weighted Overall Score` label. The valid state includes `✓ Valid rating range (all attributes 1–10)`.

If any attribute is blank, fractional, non-numeric, below 1, or above 10, show a red field border and the exact design message `Value must be an integer between 1 and 10`. Show `Cannot Save Player` in a dark red alert naming every offending attribute by its full display name, set live score to `Calculation suspended due to invalid attribute`, and disable Save Player/Save Changes. Name validation remains separate: a blank name disables submission and shows its name error but does not suspend an otherwise valid attribute score. Values 1 and 10 are valid; 0, 11, and decimals are invalid.

The backend ships field messages in the form `<name> must be an integer between 1 and 10.` and those strings remain unchanged. Client-side validation owns the FR-013 design copy before submission. If a server validation response still occurs, map `attributes.<name>` to the same field and display the canonical design message instead of the shipped server field sentence. Preserve the server error code and general message for diagnostics/global handling; do not rewrite the API envelope or claim the server returned design copy. The edit drawer always includes `Modifying this player will not affect past saved drafts in History.` and uses `Save Changes`; create uses `Save Player`.

**Rationale**: Client validation gives the exact required UX while preserving the deployed backend contract. Keeping one scoring implementation for create/edit preview prevents divergent formula rendering. Server field mapping still handles bypassed client checks or stale submissions safely.

**Alternatives considered**:
- **Change backend messages to FR-013 wording**: Unnecessary backend churn and would break existing message-based contract tests.
- **Show raw server field strings in the drawer**: Fails the specified design copy.
- **Calculate a score using clamped invalid values**: Hides errors and produces a misleading preview; suspension is required.
- **Disable all validation until submit**: Does not provide the explicit live invalid state shown in the reference screen.

## 10. Draft configuration, defaults, generation, and regeneration state

**Decision**: The Draft Configuration card uses the existing default from `GET /settings/team-count` and a separate local effective team count. For at least two players, the effective count must be an integer in `2..n`; steppers and direct input enforce that range. If the persisted default is in range, initialize to it and show a `Default` pill/reset action. If it is out of range, initialize to 2, keep the input bounded, show `Default: <saved> (Unavailable)` plus helper text explaining the pool-safe local fallback, and do not silently write a new default. With fewer than two players, disable input and generation and show the at-least-two-players explanation.

`Available Players for Draft` always reads `n / n Players Selected`; all pool players participate and no selection checkboxes are added. Generation submits only the local effective `teamCount` to `POST /drafts`, so one-off generation/regeneration does not silently rewrite the persisted default. Explicit default-setting behavior, if retained from the existing UI, continues through `PUT /settings/team-count` and is separate from generation.

Before generation, use the selected count for Pre-Draft Seed Breakdown and distribution caption. The method explanation states weighted overall descending and internal ID ascending tie-break. Initial CTA is `Generate Fair Seeded Teams`. On a result screen, changing Configure Teams updates only the requested local count and CTA to `Re-Generate (<k> Teams)`. Submission creates a new result, banner, and history entry; it never updates the old result. Disable repeat submission while a request is pending. On failure, retain the prior result and configuration, show the mapped error, and add no local history entry. On success, replace the visible result and refresh shared players/history summaries as needed.

**Rationale**: The backend already supports default and override behavior. Separating local effective count prevents the migration-provided default 3 from violating input bounds when only two players exist, without an implicit settings mutation. Existing POST semantics guarantee every regeneration is immutable history.

**Alternatives considered**:
- **Persist every stepper change as default**: Conflates one-off regeneration with settings and adds unnecessary writes.
- **Allow invalid counts through to the server**: Conflicts with bounded-input edge cases; server validation remains a second line of defense.
- **Clamp to the player count silently**: Hides why the persisted default was not used; an explicit unavailable-default helper is clearer.
- **Replace the previous history entry on regeneration**: Violates immutable draft behavior and FR-021.

## 11. History selection, snapshot detail, and live current-rating comparison

**Decision**: History cards remain newest first. Select the newest card by default when history is nonempty; preserve the selected UUID across refreshes when it still exists. Selected styling is a green outline plus `Selected Draft` pill. Quick View derives its per-team bars from the selected history entry and links to `/drafts/:draftId`. Empty history shows zero stats, no selectable card, an empty Quick View, and unavailable export actions.

Snapshot detail uses only `GET /drafts/{draftId}` for frozen team/member/attribute values. Its gold banner, Generated stats, `Archived Match` status, roster table, and exports never join current attributes. The Historical Player Roster Snapshot table defines `Weighted` as the integer weighted-sum numerator `Σ(attribute × weight)` and `Rating` as the frozen weighted overall to one decimal with its green/yellow/red band. This gives the two columns distinct, useful meanings and avoids reproducing nonsensical screenshot cell text.

Clicking any snapshot player opens the rating modal in one click. It shows frozen overall, weighted sum, all nine attributes and weights, and formula from the detail response. On open, refresh `GET /players` and resolve the same `playerId` for current overall; this is the only current value used in comparison. `Snapshot Preserved` and the info bar explain that historical data stays locked and future drafts use current values. No edit timeline is shown. If current loading fails, retain all frozen content and show a retryable `Current pool rating unavailable` state rather than substituting a cached or fabricated current value. Close restores focus to the player row; `Print Historical Card` prints only that player's frozen and current comparison content.

**Rationale**: Existing detail responses contain all frozen data, while a fresh current-pool read satisfies FR-031. Keeping snapshot and current sources separate prevents accidental history mutation or misleading comparisons.

**Alternatives considered**:
- **Use current players for historical rows**: Violates immutability.
- **Use history-list compact players for the modal**: Lacks all nine attributes; detail endpoint is required.
- **Treat current pool values as an edit history**: Explicitly out of scope; only latest current versus frozen is shown.
- **Duplicate overall in both Weighted and Rating columns**: Less informative; weighted-sum numerator plus banded overall gives each specified column a clear role.

## 12. CSV serialization and Blob download

**Decision**: Serialize exports entirely in the browser from the visible generated draft or immutable snapshot detail. Use one deterministic tabular row per actual player membership; omit placeholders. Include draft title, draft UUID, RFC 3339 `createdAt`, team number, letter, name, team total, player display ID, original player UUID, frozen/current-generation name, all nine attributes, integer weighted sum, weighted overall, and draft seed/`Remainder` label. Historical exports additionally may include current overall only as a clearly separate comparison column; frozen columns remain the source of team and rating output. Column order is fixed by the normative ordered column list in `data-model.md` under the Draft History, snapshot comparison, and output validation rules.

Use UTF-8 CSV with a UTF-8 BOM for spreadsheet compatibility, CRLF row endings, comma delimiters, RFC 4180 quoting, doubled embedded quotes, and locale-independent decimal points/ISO timestamps. Protect against spreadsheet formula injection by prefixing an apostrophe to any trimmed text cell beginning with `=`, `+`, `-`, `@`, tab, or carriage return; this applies especially to player and team names. Generate a `Blob` with `text/csv;charset=utf-8`, download through a temporary object URL, then revoke the URL. Filename format is `pitchdraft-draft-NNN.csv`, using the derived zero-padded title number. Generated Draft Builder `Export Draft` downloads this CSV. History provides separate `Export CSV` and `Copy CSV` actions using the same serialization.

Disable export when no generated result/snapshot exists and when history is empty. Serialization and download do not mutate shared query data, create a draft, or contact an external service. Show a local error if browser download creation fails.

**Rationale**: Existing responses already contain every required field. Browser-native Blob output satisfies FR-022/FR-029/FR-033 without backend changes. A single serializer prevents CSV and clipboard content from diverging and addresses real spreadsheet safety concerns for user-entered names.

**Alternatives considered**:
- **Server-generated CSV endpoint**: New API work is unnecessary and outside the feature scope.
- **JSON export**: Not the requested historical CSV/clipboard affordance and less directly shareable in spreadsheets.
- **Naive string joining**: Breaks on commas, quotes, newlines, Unicode, and formula-like names.
- **Exporting visible table columns only**: Omits required teams/players/scores or frozen attributes and produces context-dependent files.

## 13. Clipboard behavior and failure recovery

**Decision**: `Copy CSV` uses `navigator.clipboard.writeText` with exactly the Blob export's CSV text, excluding the BOM because it is unnecessary for clipboard text. Request it only from a direct user action, disable the action while pending, and announce `CSV copied to clipboard` on success. Clipboard access requires a secure context and permission; on denial or unavailability, open a dark copy panel containing the same CSV in a selectable read-only text area with `Select CSV Text` guidance so keyboard copy remains possible. Do not use deprecated `document.execCommand`, transmit data elsewhere, or report success before the promise resolves.

**Rationale**: The modern asynchronous clipboard API is the smallest browser-native implementation. A selectable fallback preserves functionality in local/permission-restricted contexts without silently degrading data or security.

**Alternatives considered**:
- **Clipboard-only with error toast**: Leaves the required copy affordance unusable when permission is denied.
- **Deprecated execCommand fallback**: Avoided because it is obsolete and inconsistent with modern browser security.
- **Server clipboard proxy**: Impossible for a user's local clipboard and unnecessary.

## 14. Print Teams and Print Historical Card

**Decision**: Use `window.print()` from the existing result or modal route, with Tailwind `print:` variants and a small `@media print` stylesheet. Print Teams includes derived draft title, generation timestamp, summary metrics, every named team, every actual player with PL-###/score/seed or `Remainder`, totals, averages, and variance; hide navigation, drawers, buttons, banners with transient controls, Quick View, and unrelated panels. Use page-break avoidance within a team where it fits and page breaks per team for large team counts so no team heading is orphaned and rows remain readable. Print content expands overflow areas instead of clipping them.

Printed paper output uses an ink-saving white background, dark text, visible borders, and text labels rather than depending on background graphics. Interactive screens remain dark under FR-002. Print Historical Card isolates the active player's frozen score/attributes/formula and current comparison, with snapshot title and timestamp; it does not print the entire obscured history page. Closing/cancelling the browser print dialog changes no application state. Print actions are disabled without a loaded result or active player snapshot.

**Rationale**: Browser print is sufficient for FR-022/FR-030/FR-033 and needs no backend rendering service. Dedicated print rules are essential for large teams, overflow tables, and readable output that does not rely on dark background ink.

**Alternatives considered**:
- **Print the entire unmodified screen**: Includes navigation/controls and clips wide content.
- **Server PDF generation**: New dependency/API surface with no spec requirement.
- **Dark full-page printing**: Wastes ink and often loses backgrounds due browser settings; paper output is not an interactive app surface.
- **New popup document**: Adds popup-blocking and duplicated markup concerns; current-view print isolation is simpler.

## 15. Formatting, empty/error states, and visual verification

**Decision**: Use one presentation formatting policy: API timestamps remain RFC 3339 UTC; detailed metadata uses `YYYY-MM-DD HH:mm:ss` UTC, the shell DRAFT pill uses its UTC date, and exports retain the original RFC 3339 value. Never parse a displayed rounded value back into a number for calculations. Loading uses dark skeleton/status text; initial errors use an inline dark alert with retry; mutation errors remain near their originating drawer/configuration action. Empty pools show zeroed stats, a roster empty state, and no available players in Draft Builder. Empty history shows zeros and disables export.

Verify all nine reference images side by side at the same desktop viewport using a checklist for brand/pills/tabs, stats, table/drawer fields, seed forecast, result metrics/cards, history selection/Quick View, gold snapshot detail, and modal comparison. Mockup FR-ID annotations are not UI copy. Spec copy and formulas override arithmetic errors and placeholder/nonsensical cell values. Keyboard focus, validation, empty/error states, export content, and print layout receive checks beyond static visual similarity.

**Rationale**: Consistent formatting and explicit non-happy paths prevent the redesign from leaving default browser or contradictory states. A screenshot checklist directly supports SC-001 and SC-003, while functional checks prove the redesign does not merely reproduce pixels.

**Alternatives considered**:
- **Browser-locale date/number formatting everywhere**: Produces inconsistent screenshots and CSV across machines; fixed UTC and decimal formats are deterministic.
- **Visual review only**: Cannot prove live badges, immutability, validation, exports, or print.
- **Shipping FR-ID annotations from screenshots**: Explicitly excluded by the spec assumptions.

## Reference sources

- Feature authority: `specs/002-screenshot-ui-redesign/spec.md` (FR-001–FR-033, SC-001–SC-006, edge cases, assumptions).
- Nine design references: `docs/01-player-pool/`, `docs/02-draft-builder/`, and `docs/03-draft-history/`.
- Existing API/data decisions: `specs/001-football-draft-teams/contracts/api.md` and `specs/001-football-draft-teams/data-model.md`.
- Tailwind CSS v4 installation and Vite plugin: <https://tailwindcss.com/docs/installation/using-vite>
- Tailwind CSS v4 CSS-first theme variables: <https://tailwindcss.com/docs/theme>
- Tailwind CSS v3 configuration fallback: <https://v3.tailwindcss.com/docs/configuration>
- SolidJS components, JSX, and class attributes: <https://docs.solidjs.com/concepts/components-and-jsx>
- Solid Router: <https://docs.solidjs.com/routing/solid-router/>
- MDN Blob and object URLs: <https://developer.mozilla.org/en-US/docs/Web/API/Blob>, <https://developer.mozilla.org/en-US/docs/Web/API/URL/createObjectURL_static>
- MDN Clipboard API: <https://developer.mozilla.org/en-US/docs/Web/API/Clipboard/writeText>
- MDN browser printing and print CSS: <https://developer.mozilla.org/en-US/docs/Web/API/Window/print>, <https://developer.mozilla.org/en-US/docs/Web/CSS/@media>
- CSV record conventions: RFC 4180, <https://www.rfc-editor.org/rfc/rfc4180>
