# Implementation Plan: Football Draft Team Builder

**Branch**: `001-football-draft-teams` | **Date**: 2026-12-14 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `/specs/001-football-draft-teams/spec.md`

**Note**: This template is filled in by the `/speckit.plan` command; its definition describes the execution workflow.

## Summary

Build a single-organizer web application with one shared, manually maintained player pool and deterministic seeded team generation. A Go/chi API owns validation, fixed-weight scoring, settings, generation, and immutable history; PostgreSQL stores current players separately from draft-owned player snapshots, teams, and memberships. A SolidJS/Vite SPA provides player create/edit, team-count configuration, generation, and history views through a typed same-origin API client.

Generation sorts a copy of the pool by weighted overall descending and UUID ascending, forms complete seeds containing `teamCount` players plus a possible partial final seed, assigns one player per complete seed to each team, and distributes remainder players one per team. A pure Go domain function makes this behavior table-testable. One PostgreSQL transaction writes each complete result and generation-time snapshots, so later player edits cannot alter history and failures cannot expose partial teams.

## Technical Context

**Language/Version**: Backend Go 1.27.5; frontend TypeScript on Node.js 26.15.0 LTS; SolidJS 2.0.5. Root tooling uses mise 2026.12.8 conventions.

**Primary Dependencies**: chi v5.5.0 (`net/http` handlers); pgx/v5 v5.13.0 through `database/sql`; goose/v3 v3.30.2; Vite 8.4.3; `@solidjs/vite-plugin` 3.0.1; `@solidjs/router` 2.0.1.

**Storage**: PostgreSQL 19.0 via `DATABASE_URL`; goose SQL migrations; generated stored player overall; relational immutable draft snapshots. One `players` table is the only shared pool—no pool entity.

**Testing**: Go `testing`, `httptest`, table-driven domain tests, and PostgreSQL integration tests against a dedicated test database; frontend Vitest 5.1.2 with Solid component/API-client tests; manual mise quickstart for end-to-end acceptance and timing checks.

**Target Platform**: Linux development/server environment and modern desktop browser; Go serves the built SPA and `/api/v1` under one origin in production, while Vite proxies `/api` to Go in development.

**Project Type**: Web application with Go REST backend and SolidJS browser frontend.

**Performance Goals**: Generation and rendered results complete in under 5 seconds for up to 50 players (SC-002); player creation is completable in under 2 minutes (SC-001).

**Constraints**: Single trusted organizer, no accounts/login; manual player entry only; no player deletion or bulk import; duplicate names allowed; every attribute is an integer 1–10 and every overall score is a weighted average rounded half up to one decimal place, 1.0–10.0; team count defaults to 3 and must be 2..player count; generation is deterministic and atomic; saved results are immutable snapshots. Bind development services to localhost by default and do not expose the unauthenticated service to untrusted networks.

**Scale/Scope**: One organizer, one shared pool, target draft size up to 50 players, complete locally persisted history, four main frontend routes (Players, Generate, History, Draft Result). Matches, schedules, competition management, and multi-user authorization are out of scope.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

**Initial check (before Phase 0)**: The constitution is a placeholder, no gates applied, no violations possible. Proceed directly to research.

**Post-design re-check (after Phase 1)**: No change. The constitution remains an untouched placeholder template, so there are no enforceable principles or gates and no violations to justify. Research, data model, API contract, and quickstart introduce no constitution conflict.

**Gate result**: PASS; proceed because no violations are possible.

## Project Structure

### Documentation (this feature)

```text
specs/001-football-draft-teams/
├── plan.md              # This file (/speckit.plan command output)
├── research.md          # Phase 0 output (/speckit.plan command)
├── data-model.md        # Phase 1 output (/speckit.plan command)
├── quickstart.md        # Phase 1 output (/speckit.plan command)
├── contracts/
│   └── api.md           # REST v1 external interface
└── tasks.md             # Phase 2 output (/speckit.tasks command - NOT created by /speckit.plan)
```

### Source Code (repository root)

```text
mise.toml                     # Pinned Go/Node tools and shared task catalog

backend/
├── go.mod
├── cmd/
│   ├── server/
│   │   └── main.go           # Configuration, DB, HTTP lifecycle, SPA serving
│   └── migrate/
│       └── main.go           # Embedded goose migration runner
├── internal/
│   ├── domain/
│   │   ├── player.go         # Attributes, weights, validation, player types
│   │   ├── draft.go          # Draft/team/snapshot types and generation
│   │   └── draft_test.go     # Ordering, seeds, ties, remainders, totals
│   ├── httpapi/
│   │   ├── router.go         # /api/v1 routes and middleware
│   │   ├── players.go
│   │   ├── drafts.go
│   │   ├── settings.go
│   │   ├── errors.go         # Stable JSON error envelope
│   │   └── *_test.go         # Contract and validation tests
│   └── store/
│       ├── postgres.go       # database/sql + pgx connection and transactions
│       ├── players.go
│       ├── drafts.go         # Atomic snapshot/team/membership persistence
│       ├── settings.go
│       └── *_test.go         # PostgreSQL integration tests
└── migrations/
    └── 00001_initial.sql     # Schema, constraints, indexes, default setting

frontend/
├── package.json
├── package-lock.json
├── index.html
├── vite.config.ts            # Solid plugin and /api development proxy
├── tsconfig.json
└── src/
    ├── index.tsx
    ├── App.tsx
    ├── router.ts
    ├── types.ts
    ├── api/
    │   ├── client.ts         # Typed fetch wrapper and error mapping
    │   └── client.test.ts
    ├── components/
    │   ├── PlayerForm.tsx
    │   ├── PlayerForm.test.tsx
    │   └── TeamList.tsx
    └── pages/
        ├── PlayersPage.tsx
        ├── GeneratePage.tsx
        ├── HistoryPage.tsx
        └── DraftResultPage.tsx

scripts/                      # Longer local-only db setup/reset helpers, if needed
```

**Structure Decision**: Use one backend Go module and one frontend Vite package in a single web-application repository. Domain generation has no HTTP/database imports; HTTP handlers translate the documented REST contract; the Postgres store owns persistence and transactions; the frontend isolates API transport from routed pages and components. Root mise tasks orchestrate both sides and database operations. Test files live beside their packages, with database integration tests explicitly targeting the dedicated test database.

## Complexity Tracking

> **Fill ONLY if Constitution Check has violations that must be justified**

No entries: the placeholder constitution defines no enforceable rules, and there are no violations to justify.
