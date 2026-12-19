# Data Model: UI Redesign per Design Screenshots

**Phase**: 1 design  
**Source**: `spec.md` FR-001–FR-033, the nine design screenshots, and the Phase 0 presentation decisions

## Model overview

**The backend database schema and all API endpoints are UNCHANGED.** No migration, persisted column, request field, response field, or backend validation change is required. The existing `players`, `draft_results`, `draft_players`, `teams`, `team_players`, and `app_settings` tables remain the only persisted application entities. Existing Go domain generation remains authoritative for saved team memberships and snapshot overalls.

The redesign adds client-side **derived presentation values only**: PL-### display IDs, roster and draft seed labels, statistics, weighted sums, team letters/names/colors, draft titles, team averages, total pool strength, variance, rating bands, progress ratios, export rows, and transient UI state. None is a new storage key or API resource. Internal UUIDs continue to identify players and drafts in API calls; PL-### and `Draft Result #NNN` are never submitted to the server.

There remains one shared player pool represented by the `players` table. A saved `DraftResult` owns immutable player snapshots, teams, and memberships. Current player values may be read alongside a snapshot only for the explicitly labelled snapshot-versus-current comparison; they never replace frozen values.

## Fixed attributes and scoring

| Attribute | Column/API key | Roster abbreviation | Weight | Valid value |
|---|---|---|---:|---|
| Strength | `strength` | STR | 1 | Integer 1–10 |
| Speed | `speed` | SPD | 3 | Integer 1–10 |
| Stamina | `stamina` | STA | 2 | Integer 1–10 |
| Dribble | `dribble` | DRI | 3 | Integer 1–10 |
| Shooting | `shooting` | SHO | 3 | Integer 1–10 |
| Passing | `passing` | PAS | 3 | Integer 1–10 |
| Intelligence | `intelligence` | INT | 3 | Integer 1–10 |
| Defence | `defence` | DEF | 4 | Integer 1–10 |
| Goalkeeper | `goalkeeper` | GK | 2 | Integer 1–10 |

For attribute values `a_i` and fixed weights `w_i`:

- `weightedSum = Σ(a_i × w_i)`; valid range 24–240, always an integer.
- `overall = round_half_up(weightedSum / 24, 1)`; valid range 1.0–10.0.
- Weight sum is always 24 and the reference copy is `9 Attributes • Total Weight: 24`.
- Roster column sublabels show each weight as `(w:N)` beneath the attribute value; drawers show `Weight: N` chips.

The API `overall` remains authoritative for persisted current players and snapshots. The client uses the formula for live drawer preview, weighted-sum display, formula explanation, and validation of derived presentation; it never submits a computed overall. Rounding is half-up, not banker's rounding. Mockup arithmetic is not a data source.

## Persisted entities

### Player — `players` — UNCHANGED

| Field | PostgreSQL type | Existing constraints and redesign use |
|---|---|---|
| `id` | `uuid` | Primary key; internal identity used for updates, default-roster score tie-breaks, and snapshot correlation. Remains unchanged and unseen; never displayed as PL-###. |
| `name` | `text` | Required, trimmed, non-blank; duplicates allowed. Displayed unchanged in roster/history and safely escaped in CSV. |
| Nine attribute columns | `smallint` each | Existing `NOT NULL` and `1–10` checks; consumed by drawers, roster, historical modal, and exports. |
| `overall` | `numeric(3,1)` | Existing generated weighted score; used for current scores, ranks, seed tiers, and current side of snapshot comparison. |

Player create/update still supplies name and nine attributes only. Editing a player changes this table alone and never mutates a saved snapshot.

### AppSettings — `app_settings` — UNCHANGED

| Field | PostgreSQL type | Existing constraints and redesign use |
|---|---|---|
| `id` | `smallint` | Singleton row fixed to `1`; no UI identity. |
| `default_team_count` | `integer` | Existing default, initially 3 and at least 2; shown by the Default pill when valid for current pool size. |

The UI may use a local pool-safe effective count when the saved default exceeds the current pool. This does not modify `app_settings` implicitly. Explicit default updates retain the existing `2..currentPlayerCount` validation.

### DraftResult — `draft_results` — UNCHANGED

| Field | PostgreSQL type | Existing constraints and redesign use |
|---|---|---|
| `id` | `uuid` | Primary key; route/export correlation and chronological title tie-break. |
| `created_at` | `timestamptz` | Saved generation timestamp; source of shell DRAFT date, Last Generated, banner/detail timestamps, and title order. |
| `team_count` | `integer` | Exact configured count; source of Configured Teams, summary chips, and team-count metadata. |

`Draft Result #NNN` and `Current Session` are not columns. They are derived from the complete history collection as described below.

### DraftPlayerSnapshot — `draft_players` — UNCHANGED

| Field | PostgreSQL type | Existing constraints and redesign use |
|---|---|---|
| `id` | `uuid` | Draft-owned snapshot identity and membership integrity; no new UI use required. |
| `draft_result_id` | `uuid` | Owning immutable result. |
| `player_id` | `uuid` | Logical original-player reference; resolves PL-### and fresh current overall for comparison. No current-player foreign key is added. |
| `name` | `text` | Frozen generation-time name used in all historical output. |
| Nine attribute columns | `smallint` each | Frozen values used by historical table, modal, formula, and CSV. |
| `overall` | `numeric(3,1)` | Frozen score used for historical Rating, member scores, team totals, and variance. |

The client may fetch a current `players` row with the same `player_id`, but only to populate the modal's current-rating field. No historical presentation field is recomputed from that row.

### Team — `teams` — UNCHANGED

| Field | PostgreSQL type | Existing constraints and redesign use |
|---|---|---|
| `id` | `uuid` | Primary key; internal membership correlation. |
| `draft_result_id` | `uuid` | Owning result. |
| `number` | `smallint` | One-based deterministic position; maps to fixed letter/name/color and remains an export column. |

`total_strength`, letter, name, color, average, and progress ratio are not new persisted columns. API reads continue to derive `totalStrength` from member snapshot overalls; the client uses the returned value and verifies it against the member sum.

### Team membership — `team_players` — UNCHANGED

| Field | PostgreSQL type | Existing constraints and redesign use |
|---|---|---|
| `draft_result_id` | `uuid` | Keeps team and snapshot in the same result. |
| `team_id` | `uuid` | Owning team; defines saved card/member grouping. |
| `draft_player_id` | `uuid` | Assigned snapshot; each actual row produces at most one export/member row. |

Dashed placeholder rows are UI-only gaps in generated cards. They have no `team_players` row, player ID, attributes, score, seed, export row, or effect on aggregates.

## Derived presentation values

### PlayerPresentation

| Derived field | Source and rule | Scope |
|---|---|---|
| `displayId` | One-based `rosterRank`, formatted `PL-` plus at least three digits. | Default roster, reordered table views, seed breakdown, result members, snapshots, modal, CSV. |
| `rosterRank` | One-based position after `overall DESC, id ASC` over the full current pool. | PL-### derivation, roster seed, and default score sort. |
| `rosterSeed` | `floor((rosterRank - 1) / 3) + 1`. | Roster Seed column and seed filter. |
| `weightedSum` | Sum of nine value×weight terms. | Drawer formula and historical Weighted column/export. |
| `ratingBand` | Green for overall ≥ 7.0; yellow for 6.0–6.9; red for overall ≤ 5.9. | Historical rating/status styling and accessible band text. |
| `searchText` | Trimmed, case-folded current name. | Client-side substring search only. |

PL assignments are computed from default-roster ranks before search/filter/sort and do not change as visible rows reorder. The default roster therefore shows PL-### ascending while weighted scores descend. Recompute the complete mapping whenever current roster data changes, including creation or an overall-changing edit. Within a stable pool it is presentation-stable per player across all screens. IDs are not persisted storage identifiers; internal UUIDs remain unchanged and unseen except for invisible tie-break/API correlation. No deletion flow exists, so historical `playerId` correlation remains available.

### PoolStatistics

| Derived field | Rule | Empty-pool value |
|---|---|---|
| `totalPlayers` | Count of full current pool. | 0 |
| `averageRating` | Mean of current overalls, half-up to one decimal, displayed `x.x / 10.0`. | `0.0 / 10.0` |
| `topSeedBase` | Count with current overall ≥ 8.2. | 0 |
| `attributeWeighting` | Fixed nine attributes and sum 24. | `9 Attributes • Total Weight: 24` |

Filters never change these values. The seed-filter option list contains `All Seeds` and only roster seeds present in the full pool.

### TeamPresentation

| Derived field | Rule |
|---|---|
| `letter` | Team number 1–26 maps A–Z; 27–50 maps AA–AZ. |
| `name` | Fixed name by team number from research section 7; A/TITANS, B/ROVERS, C/ATHLETIC and the pinned D+ continuation. |
| `heading` | `TEAM <letter> — <NAME>`; primary UI never substitutes `TEAM <number>`. |
| `colorToken` | Repeat team-a, team-b, team-c, team-d in team-number order. |
| `playerCount` | Count actual saved members, excluding placeholders. |
| `totalStrength` | API value, equal to sum of frozen member overalls, one decimal. |
| `average` | `totalStrength / playerCount`, half-up to two decimals on generated cards. |
| `progressRatio` | `totalStrength / maximum team totalStrength` in the same result. |

Every generated team is nonempty because `2 <= teamCount <= playerCount`; no zero-denominator average or progress case is valid.

### DraftPresentation

| Derived field | Rule |
|---|---|
| `titleNumber` | One-based position in full history sorted `createdAt ASC, id ASC`; padded to at least three digits for display. |
| `title` | `Draft Result #NNN`; newest entry alone appends ` — Current Session`. |
| `createdDisplay` | UTC `YYYY-MM-DD HH:mm:ss`; exports preserve original RFC 3339 `createdAt`. |
| `totalPoolStrength` | Sum of the draft's team strengths, one decimal; equals all snapshot overalls exactly once. |
| `minimumTeamStrength` / `maximumTeamStrength` | Minimum and maximum of team totals. |
| `variance` | Maximum minus minimum, non-negative, one decimal. |
| `balanceLabel` | `Highly Balanced` only when variance ≤ 0.5; absent otherwise. |
| `seedTierSummary` | `N Complete` with zero remainder, otherwise `N Complete + Remainder`. |
| `sizeDistribution` | For remainder `r`: `r` teams of `q+1`, `k-r` teams of `q`; omit zero-count groups. |
| `filenameStem` | `pitchdraft-draft-NNN`, using titleNumber. |

Custom subtitles are not derived or persisted. `Current Session` means newest saved history entry, including after reload, not merely the last draft viewed or generated in this browser tab.

### RatingSnapshotComparison

| Derived field | Frozen source | Current source |
|---|---|---|
| Player identity | Snapshot `playerId`, frozen name, PL mapping | Current player with same UUID |
| Overall | Snapshot `overall` | Fresh `GET /players` item `overall` |
| Nine attributes/weights | Snapshot attributes + fixed weights | Not needed for historical formula; current overall only is required |
| Weighted sum/formula | Snapshot attributes + fixed weights | Not recalculated into history |
| Availability | Always present in loaded detail | Loading, loaded, or retryable unavailable state |

No previous current values, audit events, or edit-history timeline exist in this model.

## Derived entity: Seed

`Seed` remains transient and has no table, UUID, route, or POST/PUT contract. The redesign uses two context-specific derivations that must remain distinct:

### Roster Seed — FR-009

1. Use all `n` current players; never the filtered subset.
2. Sort by `overall DESC`, then canonical `player_id ASC`.
3. Each tier has at most three players.
4. Rank positions `[3(s-1)+1, 3s]` belong to Seed `s`.
5. The last tier can be partial. With one or two players, all are Seed 1; with zero players there are no tiers/filter options beyond `All Seeds`.

Roster Seed is a label for exploration and does not alter backend generation.

### Draft Seed — FR-016, FR-019, FR-023

For `n` sorted players and selected team count `k`:

1. Validate `2 <= k <= n` before forecast/generation.
2. Use the same `overall DESC, player_id ASC` order as the backend.
3. `q = floor(n/k)` complete seeds and `r = n mod k` remainder players.
4. Complete seed `s` contains positions `[s*k, (s+1)*k)` in zero-based terms and contributes one player to every team.
5. Complete member labels are Seed 1 through Seed `q`.
6. The final `r` sorted players are labelled `Remainder` and assigned by the backend one each to teams `1..r`.
7. Final sizes are `q+1` for first `r` teams and `q` for remaining teams; sizes differ by at most one.
8. Omit remainder tier, summary fragment, and placeholders when `r=0`.

Pre-draft seed averages use current overalls and the selected count. After generation, saved memberships and frozen overalls are authoritative; the UI does not reassign a historical result by rerunning the forecast.

### Worked 14-player examples

| Team count | Complete seeds | Remainder | Forecast | Summary |
|---:|---:|---:|---|---|
| 3 | 4 seeds of 3 | 2 | 2 teams of 5, 1 team of 4 | `4 Complete + Remainder` |
| 4 | 3 seeds of 4 | 2 | 2 teams of 4, 2 teams of 3 | `3 Complete + Remainder` |
| 7 | 2 seeds of 7 | 0 | 7 teams of 2 | `2 Complete` |
| 14 | 1 seed of 14 | 0 | 14 teams of 1 | `1 Complete` |

## Relationships

```text
players (one current shared pool; overall DESC + internal UUID ASC rank -> PL-### mapping)
   │
   │ current values only for snapshot-vs-current comparison
   ▼
RatingSnapshotComparison ─── reads frozen snapshot + fresh current overall

app_settings (exactly one row) ─── default input to local effective team count

draft_results 1 ─── * draft_players
      │                       │
      │                       └── frozen attributes/overall -> historical table, modal, CSV
      │
      └─── 1 ─── * teams 1 ─── * team_players * ─── 1 draft_players
                     │
                     └── team.number -> letter/name/color; members -> totals/variance/bars

complete GET /drafts history ─── chronological title numbers + newest-first cards/Quick View

current pool + selected team count ─── transient pre-draft Seed tiers/forecast
```

All client-only relationships are computed in memory from existing responses. No PL, title, seed, team name, or rating band becomes a foreign key or persisted relationship.

## Validation rules

### Shared shell and navigation — FR-001 through FR-004

- Every route, including snapshot detail and open overlays, renders the PITCHDRAFT brand, three exact context pills, and three tabs.
- Active navigation follows route ownership; `/drafts/:draftId` activates Draft History.
- Player badges use the full current pool count; history badge uses successful saved-generation count. Filtered roster size is never used.
- A failed initial count load shows unavailable, not zero. A failed refresh does not invent or discard the last successful data.
- Empty history uses `DRAFT: No saved drafts`; otherwise the shell date comes from newest `createdAt` in UTC.

### Player Pool, drawer, and edits — FR-005 through FR-014

- Name is required and non-blank after trimming; duplicates are allowed and PL-### disambiguates rows.
- Nine attributes are required integers from 1 through 10 inclusive. Blank, non-numeric, fractional, 0, 11, and other out-of-range values are invalid.
- Invalid attribute state produces exact field copy `Value must be an integer between 1 and 10`, the `Cannot Save Player` alert naming offending attributes, suspended score, and disabled submit.
- Valid attribute state produces live weighted overall and the exact validity line. Blank name may independently disable save without suspending a valid score.
- Edit prefills all current values, displays the exact amber immutability banner, and submits full replacement through existing PUT. Create uses POST.
- Backend field messages remain `<name> must be an integer between 1 and 10.`; the client maps attribute field errors to canonical FR-013 display copy.
- Search is trimmed case-insensitive substring matching; seed filter and score sort compose over the same decorated collection without changing PL assignments or pool stats.
- Successful save closes drawer and refreshes roster, badges, and statistics. Failed save preserves entered values and drawer state.
- Player edits affect future drafts only; no existing snapshot field, team, total, title, or export source is changed.

### Draft Builder and generation — FR-015 through FR-023

- Effective team count is an integer `2..n`; 1, values above `n`, zero, negatives, fractions, and non-numeric values are rejected. With fewer than two players, no generation is available.
- A persisted default outside the current valid range is labelled unavailable and not silently saved; effective local configuration uses the documented pool-safe fallback.
- Available counter always includes all current players; no per-player selection state exists.
- Forecast and generation use the same selected count. Generation request override does not implicitly update the saved default.
- Pending generation disables duplicate submission. Failure creates no local history entry and retains previous result; success creates a new immutable entry and refreshes counts.
- Team totals, averages, variance, progress, summary chips, and placeholders derive from actual result members only.
- Zero remainder hides remainder UI and placeholders. Score ties visibly state internal ID ascending tie-break.
- Export and print require a loaded result and include every actual team/member/score; regeneration never mutates the previous saved draft.

### Draft History, snapshot comparison, and output — FR-024 through FR-033

- History remains newest first for cards, while title numbering is oldest first with UUID tie-break. Total pool strength equals sum of team strengths.
- Selecting a card changes only selection/Quick View; it does not modify the draft. Empty history has no selection and disables export.
- Snapshot detail reads frozen full attributes from GET `/drafts/{draftId}` and remains read-only. Current pool reads are excluded from frozen rows, totals, and variance.
- Rating bands have exact inclusive thresholds: green ≥ 7.0, yellow 6.0–6.9, red ≤ 5.9. One-decimal displayed overall determines the band without additional rounding.
- Modal current rating comes from a fresh current pool response. Current-load failure does not block frozen content and cannot be presented as a successful comparison.
- Historical Weighted is integer weightedSum; Rating is frozen overall. Export CSV contains actual frozen attributes and memberships; clipboard text matches CSV records.
- The following column order is **normative** for every generated-draft and historical CSV download and for clipboard CSV text:
  1. `Draft Title`
  2. `Draft ID`
  3. `Generated At`
  4. `Team Number`
  5. `Team Letter`
  6. `Team Name`
  7. `Team Total Strength`
  8. `Player Display ID`
  9. `Player ID`
  10. `Player Name`
  11. `Strength`
  12. `Speed`
  13. `Stamina`
  14. `Dribble`
  15. `Shooting`
  16. `Passing`
  17. `Intelligence`
  18. `Defence`
  19. `Goalkeeper`
  20. `Weighted Sum`
  21. `Weighted Overall`
  22. `Draft Seed` (`Seed N` or `Remainder`)
  23. `Current Overall` — optional final column only for historical comparison exports; omit it from all other exports.
- CSV quotes/escapes all cells and neutralizes formula-like text. Empty history and absent snapshots cannot export. Print Historical Card requires an active snapshot player.
- Print Teams breaks large output by team and excludes controls/placeholders from exported data. Cancelling print or denying clipboard permission changes no persisted or shared data.

## State transitions

### Persisted Player — unchanged

```text
[not present] -- valid POST /players --> [current player]
[current player] -- valid PUT /players/{id} --> [current player with new values/overall]
[current player] -- invalid create/update --> [unchanged; mapped validation error]
```

Every transition leaves all historical snapshots unchanged. There is still no deleted or archived current-player state.

### Persisted DraftResult — unchanged

```text
[valid generation request]
  -- existing committed backend transaction --> [immutable saved result + snapshots + teams + memberships]
  -- validation/query/insert failure --> [no saved result]
[immutable saved result] -- later POST /drafts --> [separate new immutable saved result]
```

Regeneration is never an in-place state transition. `Archived Match` is fixed historical display copy, not a mutable backend status.

### Player drawer — transient

```text
[closed] -- Create Player --> [create / valid attributes / blank name]
[closed] -- Edit row --> [edit / prefilled valid values]
[create or edit] -- attribute edit --> [valid score] or [invalid attributes / suspended score]
[valid complete form] -- submit pending --> [saving / submit disabled]
[saving] -- success --> [closed / shared players refreshed]
[saving] -- failure --> [open with values and errors]
[create or edit] -- Cancel or successful save only --> [closed]
```

### Draft Builder — transient

```text
[loading pool/default] --> [empty unavailable] or [configuring]
[configuring] -- valid count change --> [forecast updated]
[configuring] -- generate pending --> [generating]
[generating] -- failure --> [configuring with error]
[generating] -- success --> [result visible / success banner / history refreshed]
[result visible] -- count change --> [result visible / Re-Generate (k Teams)]
[result visible] -- regenerate success --> [new result visible; old result remains in history]
[result visible] -- dismiss banner --> [result visible / banner dismissed]
```

### History and overlays — transient

```text
[history loading] --> [empty] or [newest selected / Quick View]
[card selected] -- another card --> [selected UUID changed / Quick View updated]
[card selected] -- open full details --> [snapshot detail loading]
[snapshot detail loading] --> [read-only detail] or [retryable error]
[read-only detail] -- player click --> [modal open / current rating loading]
[modal open] -- current loaded --> [snapshot + current comparison]
[modal open] -- current failed --> [snapshot visible / current unavailable / retry]
[modal open] -- Close --> [read-only detail / focus restored]
```

CSV, clipboard, and print are side-effect-only browser output states. They do not transition Player or DraftResult persistence.

## Transaction and consistency boundaries

- **Backend transactions are unchanged.** Player create/update remains a single validated write; draft generation remains one atomic database transaction writing result, snapshots, teams, and memberships.
- The redesign introduces no client-initiated multi-request persistence transaction. A generation has one POST; a later history refresh only reads the committed result. Refresh failure cannot roll back or fabricate generation and is shown separately from the saved result.
- Shared players/history collections are replaced only from successful complete responses. Derived PL, title, statistics, seeds, and metrics recompute from those canonical collections rather than being incrementally mutated independently.
- Snapshot detail is self-contained from the existing detail response. A fresh current-player request has a separate consistency boundary and is visually labelled current; it never writes to or fills missing frozen values.
- CSV serialization takes an in-memory consistent result at action time. Blob download, clipboard permission, and print dialog completion do not affect saved state.
- Focused frontend tests cover deterministic derivations, tie/remainder boundaries, empty states, and frozen/current separation. Existing backend integration tests continue to prove rollback and immutable snapshot behavior without adding migration or endpoint tests for nonexistent changes.
