# Implementation Plan: UI Redesign per Design Screenshots

**Branch**: `002-screenshot-ui-redesign` | **Date**: 2026-12-15 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `/specs/002-screenshot-ui-redesign/spec.md`

**Note**: This template is filled in by the `/speckit.plan` command; its definition describes the execution workflow.

## Summary

Restyle the existing PITCHDRAFT single-organizer SPA to match the nine reference screens in `docs/`: three Player Pool views, three Draft Builder views, and three Draft History views. Keep the four existing routes and the complete Go/PostgreSQL API unchanged. A shared SolidJS application shell supplies the PITCHDRAFT brand, context pills, icon tabs, active underlines, and reactive count badges on every screen. Player Pool adds derived display IDs, roster seeds, statistics, search/filter/sort, and dark create/edit drawers with live weighted scoring and explicit validation. Draft Builder adds team-count-aware seed forecasts, named result cards, balance metrics, regeneration, export, and print. Draft History adds derived titles, selectable cards and Quick View, immutable snapshot detail, CSV/clipboard export, and snapshot-versus-current rating comparison in a modal and printable historical card.

Use Tailwind CSS v4 through its matching `@tailwindcss/vite` plugin as the sole styling system. Define one CSS-first dark, green-tinted token theme with a mint accent, reusable surface/text/status/team colors, and print overrides. All PL-### IDs, seed labels, team identities, draft titles, aggregates, variance, rating bands, and export rows are deterministic client-side presentations of existing API data. No internal UUID, persisted score, saved membership, backend validation string, database schema, or API payload changes.

## Technical Context

**Language/Version**: Existing TypeScript frontend on Node.js 26.15.0 LTS; SolidJS 2.0.5; Vite 8.4.3. Existing backend Go 1.27.5 remains untouched.

**Primary Dependencies**: `solid-js` 2.0.5, `@solidjs/router` 2.0.1, Vite 8.4.3, `@solidjs/vite-plugin` 3.0.1, Tailwind CSS v4, and the version-matched `@tailwindcss/vite` v4 plugin. Lock the selected Tailwind packages in `frontend/package-lock.json`; do not add a component framework or CSS-in-JS runtime.

**Storage**: Existing PostgreSQL 19 schema and API-owned immutable snapshots, unchanged. Browser state holds only transient filters, drawer/modal visibility, selected history draft, the latest generated result, and shared query data. No browser database, account state, editable draft title, or new persisted presentation field is introduced.

**Testing**: Existing Vitest 5.1.2 and happy-dom Solid component/API-client tests, extended with focused presentation-derivation, interaction, export-serialization, and route-state coverage. Existing Go tests remain regression checks. Manual browser walkthrough covers all nine screenshots, export/clipboard/print, accessibility states, edge cases, and the six success criteria.

**Target Platform**: Existing Linux development environment and modern desktop browsers. Same-origin Go production serving and Vite `/api` development proxy remain unchanged. Layout is desktop-first; mobile optimization is explicitly out of scope.

**Project Type**: Frontend-only visual and interaction redesign within the existing Go REST + SolidJS web application. Work comprises Tailwind integration, shared UI composition, deterministic presentation derivations, and browser-native export/print behavior.

**Performance Goals**: Preserve immediate client-side roster filtering for the established target of up to 50 players; keep create-player completion under 2 minutes (SC-002); make snapshot comparison available in at most 2 clicks (SC-004); expose fairness metrics before and after generation (SC-005); make result export or print available in at most 2 actions (SC-006).

**Constraints**: Tailwind CSS is mandatory. FR-002 requires one dark visual theme with mint-green accent on every surface, including drawers, modals, banners, and tables. Solid templates use `class`, not `className`. Duplicate names remain valid and are distinguished by PL-###. Attribute values remain integers 1–10 and scores use weighted sum ÷ 24 rounded half-up to one decimal. Team count remains 2..player count, every generation creates a new immutable history entry, and no backend work or network export service is permitted. Clipboard requires browser capability handling; print uses a print-friendly stylesheet with page breaks per team.

**Scale/Scope**: Nine reference views across Player Pool, Draft Builder, Draft History, and snapshot detail/modal states; one shared pool and local history at the existing scale. No player deletion, per-player draft selection, editable titles, edit-history timeline, authentication, mobile optimization, new API endpoint, migration, or backend validation change.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

**Initial check (before Phase 0)**: `.specify/memory/constitution.md` exists only as an unfilled spec-kit placeholder template. No principles have been ratified, so no constitution gates apply and no violation is possible. The mandatory Tailwind constraint, spec requirements, and existing architecture remain the governing constraints. Proceed to research.

**Post-design re-check (after Phase 1)**: The constitution remains an untouched, unfilled placeholder template with no ratified principles or enforceable gates. Research, data model, consumed API contract, and quickstart preserve the existing backend, immutable history, deterministic generation, and single-organizer boundaries. No conflict or unjustified complexity was introduced.

**Gate result**: PASS; the placeholder constitution defines no applicable gates and no violations require justification.

## Project Structure

### Documentation (this feature)

```text
specs/002-screenshot-ui-redesign/
├── spec.md              # Authoritative stories, FR-001–FR-033, SC-001–SC-006
├── plan.md              # This file (/speckit.plan command output)
├── research.md          # Phase 0 styling, presentation, export, and mockup decisions
├── data-model.md        # Phase 1 unchanged persistence and derived presentation model
├── quickstart.md        # Phase 1 setup, automated checks, and acceptance walkthrough
├── contracts/
│   └── api.md           # Existing REST v1 interface consumed without modification
└── tasks.md             # Phase 2 output (/speckit.tasks command - NOT created here)

docs/
├── 01-player-pool/      # Roster, create drawer, edit validation reference screens
├── 02-draft-builder/    # Configuration, three-team, and four-team reference screens
└── 03-draft-history/    # History list, snapshot detail, rating modal reference screens
```

### Source Code (repository root)

```text
mise.toml                     # Existing tool pins and root validation tasks; no backend changes

frontend/
├── package.json              # Add version-matched Tailwind v4 Vite styling packages
├── package-lock.json         # Lock the complete frontend dependency graph
├── vite.config.ts            # Register @tailwindcss/vite beside the Solid plugin
├── index.html                # Existing document metadata and application mount
├── tsconfig.json             # Existing strict TypeScript configuration
└── src/
    ├── index.tsx             # Import the single Tailwind/theme stylesheet entry
    ├── styles.css            # Tailwind import, CSS-first theme tokens, global and print rules
    ├── App.tsx               # Shared PITCHDRAFT shell and routed content
    ├── router.ts             # Existing /, /generate, /history, /drafts/:draftId routes
    ├── types.ts              # Existing API types plus client-only presentation/view types
    ├── api/
    │   ├── client.ts         # Existing typed endpoint access and error mapping
    │   └── client.test.ts    # Existing transport regressions; no contract expansion
    ├── presentation/
    │   ├── players.ts        # PL-###, weighted sums, roster ranks/seeds, stats, rating bands
    │   ├── drafts.ts         # Draft seeds, titles, team identities, aggregates, variance
    │   └── export.ts         # Deterministic CSV rows, safe serialization, download names
    ├── components/
    │   ├── AppShell.tsx      # Brand, context pills, navigation icons, active and badge states
    │   ├── PlayerForm.tsx    # Existing form behavior adapted for dark drawer presentation
    │   ├── PlayerForm.test.tsx
    │   ├── PlayerDrawer.tsx  # Create/edit drawer, sliders, live score, validation states
    │   ├── TeamList.tsx      # Existing result composition adapted to named team cards
    │   ├── TeamCard.tsx      # Strength metrics, member rows, chips, placeholders, progress
    │   ├── SeedBreakdown.tsx # Pre-draft tiers, averages, remainder, forecast, explanation
    │   ├── HistoryCard.tsx   # Derived title, metadata, chips, selected state
    │   ├── QuickView.tsx     # Immutable callout and per-team strength bars
    │   └── RatingSnapshotModal.tsx # Frozen/current comparison and historical-card print
    └── pages/
        ├── PlayersPage.tsx   # Stats, toolbar, weighted roster, weights reference, drawer
        ├── GeneratePage.tsx  # Configuration, forecast, generation/regeneration, export/print
        ├── HistoryPage.tsx   # Stats, selectable cards, Quick View, live badges
        └── DraftResultPage.tsx # Gold historical detail, roster table, export, modal

backend/                      # Existing Go API, domain, store, tests, and migrations: unchanged
scripts/                      # Existing local database helpers: unchanged
```

**Structure Decision**: Keep one existing frontend package and place redesign logic beside its current routed pages and components. Add a small presentation layer for pure, reusable derivations and export serialization so pages do not diverge on PL-###, seeds, titles, score formatting, or variance. Add one Tailwind CSS entry and token source instead of per-component stylesheets. Reuse `api/client.ts` and all existing API types as the server boundary. The source tree shows planned component responsibilities, not a requirement to create additional abstraction for one-off markup. Backend files and migrations require no edits.

## Complexity Tracking

> **Fill ONLY if Constitution Check has violations that must be justified**

No entries: the constitution remains an unfilled placeholder with no ratified principles or gates, and the frontend-only redesign introduces no constitution violation. Presentation helpers are included to keep deterministic display rules consistent and testable, not to add a second domain or persistence layer.
