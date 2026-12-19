# Research: Randomized Drafts from a Selected Player Pool

**Phase**: 0 | **Feature**: `003-randomized-pool-draft` | **Date**: 2026-12-19

The Technical Context has no NEEDS CLARIFICATION items. The stack is inherited from features 001/002. The decisions below settle the design questions the spec leaves open.

## R1. Random source and testability

- **Decision**: `domain.GenerateDraft(players []Player, teamCount int, rng *rand.Rand)` uses `math/rand/v2`. The HTTP/store layer builds one `rand.New(rand.NewChaCha8(seed))` per request, with a 32-byte seed read from `crypto/rand`. Tests pass `rand.New(rand.NewPCG(1, 2))`-style fixed sources.
- **Rationale**: Injecting the RNG keeps the domain function pure and deterministic under test (feature 001's table tests still work, given a fixed seed), while production draws are unpredictable and independent per generation (FR-016). A per-request source avoids shared mutable state across goroutines. The stdlib is enough.
- **Alternatives considered**: The global `rand.Shuffle` cannot be seeded in tests. Doing the randomness in the frontend would let the client choose teams and would duplicate the seeding rules in two languages. A server-generated seed returned to the client is not needed, because the spec says reproduction is via saved history only.

## R2. Random tie order (FR-013)

- **Decision**: Fisher–Yates shuffle a copy of the selected players, then `sort.SliceStable` by overall descending.
- **Rationale**: A stable sort over a uniformly shuffled input gives a uniformly random order within each run of equal overall, and needs no comparator tricks. Ties that straddle a seed boundary are then resolved at random.
- **Alternatives considered**: A random key per player as a secondary sort key is equivalent but more code. Keeping the UUID tie-break is explicitly superseded by the spec.

## R3. Within-seed assignment (FR-014, FR-015)

- **Decision**: For each complete seed, draw a random permutation of team indexes `0..k-1` and give seed member `j` to team `perm[j]`. For the partial seed of `r` players, draw a random permutation and use its first `r` entries, so each goes to a distinct team.
- **Rationale**: Each team gets exactly one player per complete seed, each player is equally likely to land on each team, and sizes differ by at most one. This directly satisfies SC-003/SC-005.

## R4. Balance limit and bounded retries (FR-015a, FR-015b)

- **Decision**: Work in integer tenths: an overall of `6.5` becomes `65`. The balance gap is `max(teamTotal) − min(teamTotal)`, counting only complete-seed members. Accept the first attempt with `gap ≤ 10`. Stop after `MaxBalanceAttempts = 1000` and return the attempt with the smallest gap; on equal gaps keep the earliest, so seeded tests stay deterministic. Steps R2 and R3 (tie order and seed permutation) are both re-drawn on every attempt.
- **Rationale**: Integer tenths avoid float drift at exactly 1.0. Rejection sampling keeps every accepted assignment equally likely among the valid ones, so team-fairness statistics (SC-005) hold whenever the limit is reachable. One attempt is O(n), so 1,000 attempts for 50 players is well under a millisecond (SC-006). For typical 12–30-player pools with scores spread across 1–10, a single random draw usually lands within 1.0. A thousand draws make a miss extremely unlikely, which covers SC-005a's 99% target; a statistical test asserts it on fixed seeds.
- **Alternatives considered**: (a) Snake/greedy balancing is deterministic and biased, which defeats FR-014. (b) Local-search swaps after a random draw break the "every team equally likely" property. (c) Enumerating all assignments is combinatorially infeasible. (d) Making the attempt cap configurable is out of scope; the limit is fixed by the spec.
- **Measured (implementation)**: Typical pools of 12–30 players with 2–4 teams were simulated with realistic attributes (`draft_stats_test.go`). About 96.8% of drafts came within 1.0. The misses were almost all pools where no split within 1.0 exists: extra searches of up to 200,000 draws found one in only 2 of 65 cases. Most were 4 teams with only 3 complete seeds. Of the pools that can be balanced, 99.9% were balanced on the first generation. SC-005a's "99% of typical drafts" therefore depends on what pools look like, not on the search. The test asserts ≥ 99% of *balanceable* pools and logs the raw rate.
- **Output**: The preview response includes `balanceGap` (one decimal place) and `balanceWithinLimit` (bool), so the UI can say when the 1.0 target was not reachable (User Story 2, scenario 8).

## R5. Preview vs. save: where does the unsaved preview live?

- **Decision**: Stateless server. `POST /drafts/preview` returns the full preview: teams, snapshot players with attributes, and each player's `seed`. `POST /drafts` receives the assignment back (`teamCount` plus, per team, `playerId`, `seed` and `attributes` for each player). Inside one transaction the server:
  1. Loads those players `FOR SHARE`.
  2. Rejects unknown or duplicate ids (`400`).
  3. Validates the structure: team numbers `1..k` each once, sizes differ ≤ 1, each complete seed has exactly one player per team, remainder players sit on distinct teams, and seeds are ordered by overall.
  4. Compares each submitted `attributes` with the current row. Any mismatch returns `409 STALE_PREVIEW` and nothing is written.
  5. Inserts the draft with the current names and the matching attributes.
- **Rationale**: "Saves exactly the shown teams" (FR-017a) holds without server-side session storage, TTLs or preview IDs. The stale check prevents silently saving ratings that differ from the preview. Validating the structure stops a malformed client from storing a draft that breaks the seed rules. Saving never re-randomizes: the server only persists what it was given. A failed save leaves the preview on screen for retry (edge case "Saving fails").
- **Alternatives considered**: (a) A server-side preview cache keyed by preview ID needs in-memory or DB state, eviction and restart handling, which is overkill for one organizer. (b) An HMAC-signed preview token is tamper-proof, but there is a single trusted organizer and it adds key management. (c) Persisting previews as "unsaved" drafts would need a status column and cleanup, and would contradict "discarded previews never appear in history".
- **Name changes**: A player renamed between preview and save is not stale. The snapshot takes the current name, because the ratings that drove the balance are unchanged.

## R6. Storing seed labels (FR-017c, US2 scenario 6)

- **Decision**: Add a nullable `draft_players.seed smallint` (`1..q` for complete seeds, `0` for the remainder) in migration `00003`. `SnapshotPlayer` gains `seed` (JSON `number | null`). The frontend `draftSeedLabels` uses the stored seed when present and falls back to the old derivation (overall DESC, playerId ASC) for legacy drafts where it is `null`.
- **Rationale**: With random tie order, re-deriving seeds from overalls can mislabel tied players at a seed boundary, so a saved draft could show a different seed breakdown than its preview. Storing the seed makes viewing exact and never re-randomized. The column is nullable, so existing drafts are unaffected.
- **Alternatives considered**: Deriving labels at view time causes mislabels on ties. Storing seeds as a separate table adds needless joins.

## R7. Participant selection state (FR-002, FR-003)

- **Decision**: Add a module-level Solid store `frontend/src/api/draftSession.ts` holding `selectedIds: Set<string>` (signal), `preview: DraftPreview | null`, and `savedDraftId: string | null`. It is initialized empty at module load, so it resets on every reload and survives route changes. An effect intersects `selectedIds` with the current `players()` ids whenever the pool refreshes, so removed ids drop out (defensive: the API has no player deletion today). New pool players are never added automatically.
- **Rationale**: It matches the existing `api/store.ts` pattern and needs no persistence. `localStorage` would violate "reset on fresh load".
- **Alternatives considered**: Keeping it in component-local signals loses the selection on navigation (violates FR-003). URL query params make for ugly URLs with up to 50 ids.

## R8. Preview lifetime across navigation

- **Decision**: The unsaved preview is kept in `draftSession` across in-app navigation and discarded on reload or on the next Generate (FR-017b). There is no "unsaved changes" warning, per the spec.
- **Rationale**: It costs nothing extra (same store as R7) and avoids losing a result the organizer liked just because they opened the Players tab.

## R9. Team-count default vs. selection

- **Decision**: The effective team count is the saved default when `2 ≤ default ≤ selectedCount`, otherwise `2` (and the input is disabled while `selectedCount < 2`). The stored default is never changed by this fallback. `PUT /settings/team-count` keeps validating against the **pool** size (unchanged contract), because the default is not tied to a particular selection.
- **Rationale**: This follows the spec edge case "Saved default team count larger than the current selection" and the existing pool-safe fallback logic in `GeneratePage.tsx`.

## R10. Contract compatibility

- **Decision**: Change `POST /drafts` in place (v1). Its old semantics (generate from the whole pool and save) are removed, and an empty body now returns `400 INVALID_JSON`. Add `POST /drafts/preview`. `GET /drafts` and `GET /drafts/{id}` are unchanged apart from the additive `seed` field.
- **Rationale**: The SPA is the only consumer and ships with the server, and the old behavior is exactly what the spec supersedes (auto-save and whole-pool generation). A `/v2` prefix would be unjustified ceremony for one client.

## R11. UI copy and controls (FR-018, FR-019, User Story 3)

- **Decision**: Replace the "Deterministic Seeding Method" panel with "Randomized Seeding": *"Players are ranked by weighted overall into seeds. Within each seed, players are assigned to teams at random, and each generation gives a new result. Teams are kept within 1.0 point of each other when possible."* The CTA reads "Generate Teams", and "Generate again" once a preview exists. A "Save draft" button sits next to Export/Print on the preview. After saving it becomes a disabled "Saved ✓" until the next generation. The banner reads "Preview — not saved" before saving and "Saved to History (timestamp) • Draft #NNN" after. Export and print are available for both preview and saved results; an unsaved export uses the filename stem `pitchdraft-preview-YYYYMMDD-HHMMSS`.
