# Quickstart: Validate Randomized Drafts from a Selected Pool

Contracts: [contracts/api.md](contracts/api.md). Model: [data-model.md](data-model.md).

## Prerequisites

```sh
mise install && mise run install
mise run db-setup        # first time only
mise run migrate         # applies 00003_draft_player_seed
mise run dev             # API on localhost:8080, SPA on http://127.0.0.1:3000
```

Create at least 12 players with spread-out ratings (Players page), and one extra pair of players with identical attributes.

## Automated checks

```sh
mise run test            # go test ./... and vitest
mise run lint
```

They must cover:

| Area | Expected |
|---|---|
| `domain` seeded tables | One player per complete seed per team; sizes differ ≤ 1; remainder on distinct teams; only the given players appear |
| `domain` ties | Tied players across a seed boundary land in either seed across different RNG seeds |
| `domain` balance | Gap ≤ 1.0 when reachable; an unreachable case (one 10.0 and several 1.0 players) returns the best gap with `withinLimit=false` and no error |
| `domain` stats (SC-004) | 12 players / 3 teams: ≥ 95% of 1,000 runs of 10 consecutive generations contain at least two distinct assignments |
| `domain` stats (SC-005) | 1,000 generations: each complete-seed player is on each team 25–42% of the time |
| `domain` stats (SC-005a) | Typical random pools of 12–30 players: ≥ 99% have gap ≤ 1.0 |
| `httpapi` | Preview: 400s for duplicate, unknown and malformed ids and bad counts; 200 shape. Save: 201, 400 `INVALID_DRAFT`, 409 `STALE_PREVIEW` |
| `store` integration | Preview writes no rows; save writes one complete graph with seeds; stale save and forced failure roll back; legacy rows return `seed: null` |
| Frontend | Empty selection on load; count label; select all and clear; search doesn't change selection; Generate disabled < 2; Save once; Generate again replaces the preview without saving |

## Manual end-to-end scenarios

1. **Empty start (US1-1)**: Reload, then open Draft Builder. All players are listed unchecked, the page shows "0 of N selected", and Generate is disabled.
2. **Pick participants (US1-2/3)**: Tick 9 of 12. The page shows "9 of 12 selected" and the seed preview shows 3 seeds of 3 (team count 3). Generate: the preview shows exactly the 9 players, the Pool chip reads 9, and History is unchanged.
3. **Search and bulk actions (US1-4/5)**: Type part of a name; the list filters and the count is unchanged. Clear the search; the earlier ticks remain. "Select all" gives N of N, and "Clear selection" gives 0 of N.
4. **Validation (US1-6/7)**: With 1 selected, Generate is blocked with the ≥ 2 message. With 3 selected, a team count of 4 is blocked with a message naming 2..3.
5. **Randomness (US2-2, US3-2)**: With 12 selected and 3 teams, click "Generate again" about 5 times. Assignments differ between clicks, every team has one player per seed, and History stays unchanged.
6. **Remainders (US2-3/4)**: With 10 selected and 3 teams, one team has 4 players, and across generations it is not always Team A. With 11 selected, two different teams have 4.
7. **Balance note (US2-7/8)**: In a typical preview, the variance chip shows ≤ 1.0 (complete-seed gap). Select one 10.0 player and three 1.0 players with 2 teams; the preview still appears and notes that the 1.0 target was not reachable.
8. **Save (FR-017a)**: Click "Save draft". The banner shows the saved timestamp and draft number, the button becomes "Saved ✓" (disabled), and History gains exactly one entry with 9 players. Open it: the teams and seed labels match the preview, and reloading the page doesn't change them (US2-6).
9. **Stale save**: Generate, edit one selected player's rating in another tab, then click Save. The error says ratings changed, nothing is added to History, and the preview stays.
10. **Session lifetime (FR-003, FR-017b)**: Navigate to Players and back; the selection and unsaved preview are kept. Reload; the selection is empty and the preview is gone.
11. **New player while open**: Add a player in another tab and refresh the pool; the new player appears unchecked.
12. **Timing (SC-001/SC-006)**: With 50 players, select all and generate. The response arrives in well under 5 s (check the Network tab).

## API smoke test (optional)

```sh
IDS=$(curl -s localhost:8080/api/v1/players | jq -c '[.players[0:9][].id]')
curl -s -XPOST localhost:8080/api/v1/drafts/preview -H 'Content-Type: application/json' \
  -d "{\"playerIds\":$IDS,\"teamCount\":3}" | jq '{balanceGap, balanceWithinLimit, sizes: [.teams[].players | length]}'
# Expect sizes [3,3,3]; rerun to see different memberships; GET /api/v1/drafts count unchanged.
```
