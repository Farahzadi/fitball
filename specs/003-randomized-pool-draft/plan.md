# Implementation Plan: Randomized Drafts from a Selected Player Pool

**Branch**: `003-randomized-pool-draft` | **Date**: 2026-12-19 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `/specs/003-randomized-pool-draft/spec.md`

**Note**: This template is filled in by the `/speckit-plan` command; its definition describes the execution workflow.

## Summary

The Draft Builder gains a participant list (search, select all, clear, "N of M selected") whose selection lives in a session-scoped frontend store and starts empty on every app load. Generation is split into two API calls:

1. `POST /api/v1/drafts/preview` takes the selected `playerIds` and a team count, runs a pure, randomized Go domain function, and returns an **unsaved** `DraftPreview`. Nothing is written to the database.
2. `POST /api/v1/drafts` (changed contract) takes the previewed team assignment and saves it atomically as an immutable `DraftResult`, with the save time as `createdAt`. It rejects the save with `409 STALE_PREVIEW` if any previewed player's ratings changed in the meantime, so a saved draft always matches the preview the organizer saw.

The domain function shuffles the selected players before a stable sort by overall (random tie order), splits them into seeds, and shuffles each complete seed across teams. It sends the partial final seed to distinct random teams. It accepts the first draw whose balance gap (max − min team total over complete-seed players, in integer tenths) is ≤ 10, i.e. ≤ 1.0 point. After 1,000 attempts it keeps the draw with the smallest gap. The random source is injected (`*rand.Rand`), so tests are seeded and repeatable. Production uses a `math/rand/v2` ChaCha8 source seeded from `crypto/rand`.

Each draft player snapshot now stores its seed (`seed` column, nullable for legacy drafts). Seed labels therefore reflect the actual random tie order instead of being re-derived from a fixed tie-break.

## Technical Context

**Language/Version**: Backend Go 1.27.5; frontend TypeScript 6.0.3 on Node.js 26.15.0; SolidJS 2.0.5 (unchanged from features 001/002).

**Primary Dependencies**: chi v5, pgx/v5 via `database/sql`, goose/v3, Vite 8, `@solidjs/router` 2, Tailwind 4. New: Go stdlib `math/rand/v2` only, no new third-party packages.

**Storage**: PostgreSQL 19. One additive migration (`00003_draft_player_seed.sql`) adds a nullable `draft_players.seed smallint`. Previews and participant selection are not persisted.

**Testing**: Go `testing` with table-driven, seeded-RNG domain tests plus statistical tests for SC-004/SC-005/SC-005a, `httptest` contract tests, and PostgreSQL integration tests for save/stale/rollback. Vitest component tests for the participant list, selection store, and preview/save flow.

**Target Platform**: Same as 001: Linux server and a modern desktop browser, same-origin SPA plus `/api/v1`.

**Project Type**: Web application (Go REST backend + SolidJS SPA).

**Performance Goals**: Preview generation for ≤ 50 selected players in under 5 s (SC-006). In practice it is < 50 ms, since 1,000 attempts × 50 players is trivial. Selecting players and generating takes under 30 s of organizer time (SC-001).

**Constraints**: Seed rules from 001 stay in force (one player per complete seed per team; sizes differ by ≤ 1). The balance limit is fixed at 1.0 and not configurable. A preview can be saved at most once. Saving never re-randomizes. Generation is stateless on the server. The selection resets on reload. There are no new auth concerns (single trusted organizer).

**Scale/Scope**: One organizer, pool ≤ 50 players in practice, a single Draft Builder screen reworked. History and result pages are unchanged apart from reading stored seed labels.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

**Initial check (before Phase 0)**: `.specify/memory/constitution.md` is still the unfilled placeholder template. It defines no principles or gates, so no violations are possible. Proceed.

**Post-design re-check (after Phase 1)**: Unchanged. The design adds one endpoint, changes one request body, and adds one nullable column. Nothing conflicts with any enforceable rule.

**Gate result**: PASS.

## Project Structure

### Documentation (this feature)

```text
specs/003-randomized-pool-draft/
├── plan.md              # This file
├── research.md          # Phase 0: randomness, balance, preview/save design decisions
├── data-model.md        # Phase 1: Participant Selection, Draft Preview, seed column
├── quickstart.md        # Phase 1: validation scenarios
├── contracts/
│   └── api.md           # Delta to specs/001 REST contract (preview + save)
├── checklists/          # From /speckit-specify
└── tasks.md             # Phase 2 (/speckit-tasks, not created here)
```

### Source Code (repository root)

```text
backend/
├── internal/
│   ├── domain/
│   │   ├── draft.go            # GenerateDraft → randomized, takes *rand.Rand + selected players; DraftPreview type; balance gap
│   │   ├── draft_test.go       # Seeded-RNG tables, seed invariants, ties, remainders, fallback-to-best
│   │   └── draft_stats_test.go # Statistical SC-004/SC-005/SC-005a checks (fixed seeds)
│   ├── httpapi/
│   │   ├── drafts.go           # POST /drafts/preview; POST /drafts takes SaveDraftRequest
│   │   ├── router.go           # Register /drafts/preview
│   │   └── drafts_test.go      # Contract tests: unknown/duplicate ids, count range, stale, shape
│   └── store/
│       ├── drafts.go           # PlayersByIDs, SaveDraft (validate + stale check + atomic insert), seed column read/write
│       └── drafts_test.go      # Integration: save, stale 409, rollback, legacy null seed
└── migrations/
    └── 00003_draft_player_seed.sql

frontend/src/
├── api/
│   ├── client.ts               # previewDraft(), saveDraft() replace generateDraft()
│   ├── draftSession.ts         # NEW session store: selectedIds, current preview, saved state
│   └── draftSession.test.ts
├── components/
│   ├── ParticipantList.tsx     # NEW: checkbox list, search, select all / clear, count
│   └── ParticipantList.test.tsx
├── pages/
│   ├── GeneratePage.tsx        # Selection-driven count/seed preview; Generate / Generate again / Save draft
│   └── GeneratePage.test.tsx
├── presentation/drafts.ts      # draftSeedLabels prefers stored seed; preview presentation without title number
└── types.ts                    # DraftPreview, SavePlayerRef, seed on SnapshotPlayer
```

**Structure Decision**: Keep the existing backend/frontend split and layering. Randomized generation stays a pure domain function with an injected RNG, so it is testable without HTTP or a database. The HTTP layer adds one route. The store owns the save transaction and the stale check. On the frontend, a small module-level session store (like `api/store.ts`) holds the selection and the current preview, so both survive route changes and reset on reload (FR-003, FR-017b).

## Complexity Tracking

No entries: the placeholder constitution defines no enforceable rules, so there are no violations to justify.
