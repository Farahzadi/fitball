# Implementation Plan: Match Results for Draft Sessions

**Branch**: `005-draft-match-results` | **Date**: 2026-12-20 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `/specs/005-draft-match-results/spec.md`

**Note**: This template is filled in by the `/speckit-plan` command; its definition describes the execution workflow.

## Summary

A saved draft gains matches. Each match is a finished game between two of the draft's teams, with a final score from 0 to 99 per side and optional goal scorers chosen from any player in the draft. They are stored in two new tables (`matches`, `match_goals`) whose composite foreign keys tie every team and scorer to the same draft. Match numbers come from an identity `seq` at read time, so deletes renumber automatically.

A nested REST resource, `/api/v1/drafts/{draftId}/matches`, supports list, create, replace and delete. Every call returns the full **MatchSession**: the matches, the standings (P/W/D/L/GF/GA/GD), the "Most wins" and "Most losses" highlights, and the top scorers. A pure Go domain function computes these, so all ranking and tie rules live in one tested place, and the UI updates straight from each response.

The saved draft page (`DraftResultPage`) gets a Matches section with a mobile-friendly match form in the existing `BottomSheet`. History cards, the draft payloads and the Draft Builder are unchanged.

## Technical Context

**Language/Version**: Backend Go 1.27.5. Frontend TypeScript 6.0.3 on Node.js 26.15.0 with SolidJS 2.0.5. Both are unchanged.

**Primary Dependencies**: chi v5, pgx/v5 via `database/sql`, goose/v3, Vite 8, `@solidjs/router` 2, Tailwind 4. No new packages.

**Storage**: PostgreSQL 19. One additive migration (`00004_draft_matches.sql`) creates `matches` and `match_goals` with `ON DELETE CASCADE` from `draft_results`. Existing tables are untouched.

**Testing**:
- Go `testing`: table-driven domain tests for validation and summary, plus property-style invariant checks for SC-003.
- `httptest` contract tests.
- PostgreSQL integration tests (`TEST_DATABASE_URL`) covering ordering, renumbering, rollback, cascade, cross-draft FK rejection and snapshot names.
- Vitest component tests for `MatchesSection`, `MatchForm`, `StandingsTable` and `TopScorers`.

**Target Platform**: Same as before: a Linux server, plus a same-origin SPA on desktop and phone browsers (feature 004 responsive shell).

**Project Type**: Web application (Go REST backend + SolidJS SPA).

**Performance Goals**:
- A 50-match session loads in under 2 s (SC-006). It takes 2 queries (matches, goals) plus the draft read, and the summary runs in O(matches + goals).
- A match is entered in under 20 s, or under 60 s with up to 6 scorer goals (SC-001, SC-002), helped by steppers, pre-filled teams and collapsed scorers.

**Constraints**:
- Draft snapshots are never modified (FR-009).
- There is no live match state (FR-001a).
- Results never appear on history cards or in previews (FR-010, FR-010a).
- Standings are per session and per team only (FR-015).
- There is a single trusted organizer and no new auth. Concurrent edits are last-write-wins.

**Scale/Scope**: Fewer than 50 matches per session in practice, 2 to about 6 teams, and 2 new tables, 4 new endpoints and 1 page section.

No NEEDS CLARIFICATION items remain. The spec's clarification session and [research.md](research.md) settle every design question.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

**Initial check (before Phase 0)**: `.specify/memory/constitution.md` is still the unfilled placeholder template. It defines no principles or gates, so no violations are possible. Proceed.

**Post-design re-check (after Phase 1)**: Unchanged. The design adds two tables, one nested resource and one UI section, and follows the existing layering (domain → store → httpapi; api client → page/components). Nothing conflicts with any enforceable rule.

**Gate result**: PASS.

## Project Structure

### Documentation (this feature)

```text
specs/005-draft-match-results/
├── plan.md              # This file
├── research.md          # Phase 0: API shape, numbering, integrity, summary placement, UI decisions
├── data-model.md        # Phase 1: matches, match_goals, validation table, standings rules
├── quickstart.md        # Phase 1: automated + manual validation scenarios
├── contracts/
│   └── api.md           # New /drafts/{draftId}/matches endpoints and MatchSession schema
├── checklists/          # From /speckit-specify
└── tasks.md             # Phase 2 (/speckit-tasks, not created here)
```

### Source Code (repository root)

```text
backend/
├── migrations/
│   └── 00004_draft_matches.sql       # NEW: matches, match_goals, FKs, checks, index
└── internal/
    ├── domain/
    │   ├── match.go                  # NEW: MatchInput, Match, MatchSession types; ValidateMatch; SummarizeMatches
    │   └── match_test.go             # NEW: validation table, US2/US3 scenarios, ties, invariant checks
    ├── store/
    │   ├── matches.go                # NEW: ListMatches, CreateMatch, ReplaceMatch, DeleteMatch (tx, seq order, snapshot names)
    │   └── matches_test.go           # NEW: integration: numbering, renumber, rollback, cascade, cross-draft FK, rename
    └── httpapi/
        ├── matches.go                # NEW: matchStore interface, decode (strict ints), handlers returning MatchSession
        ├── matches_test.go           # NEW: contract tests for all four routes and error codes
        └── router.go                 # Register /drafts/{draftId}/matches routes; wire matchStore

frontend/src/
├── types.ts                          # Match, MatchSide, MatchScorer, MatchInput, StandingRow, TopScorer, MatchSession
├── api/
│   ├── client.ts                     # getMatchSession, createMatch, updateMatch, deleteMatch
│   └── client.test.ts
├── presentation/
│   ├── matches.ts                    # NEW: scorer picker ordering (own team first), outcome labels, client-side pre-validation
│   └── matches.test.ts
├── components/
│   ├── MatchesSection.tsx            # NEW: list (last 10 + "Show all"), empty state, Add/Edit/Delete
│   ├── MatchesSection.test.tsx
│   ├── MatchForm.tsx                 # NEW: team pickers, score steppers, collapsible scorers; in BottomSheet/dialog
│   ├── MatchForm.test.tsx
│   ├── StandingsTable.tsx            # NEW: standings + Most wins / Most losses chips + empty hint
│   ├── StandingsTable.test.tsx
│   ├── TopScorers.tsx                # NEW
│   └── TopScorers.test.tsx
└── pages/
    ├── DraftResultPage.tsx           # Load MatchSession alongside the draft; render MatchesSection below teams
    └── DraftResultPage.test.tsx
```

**Structure Decision**: Keep the existing backend/frontend split and layering.
- **Domain**: rules (validation, outcome, standings, highlights, top scorers) are pure functions in `domain/match.go`, testable without HTTP or a database.
- **Store**: owns transactions and read ordering.
- **HTTP**: does decoding and error mapping only.
- **Frontend**: holds the latest `MatchSession` in a page-local signal and replaces it with each response. No global store is needed, because matches are only shown on the draft detail page.

## Complexity Tracking

No entries: the placeholder constitution defines no enforceable rules, so there are no violations to justify.
