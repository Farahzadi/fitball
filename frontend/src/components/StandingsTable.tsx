import { For, Show } from "solid-js";
import { teamLabel } from "../presentation/matches";
import type { MatchSession } from "../types";

export interface StandingsTableProps {
  session: MatchSession;
}

const COLUMNS = [
  { label: "P", title: "Played" },
  { label: "W", title: "Won" },
  { label: "D", title: "Drawn" },
  { label: "L", title: "Lost" },
  { label: "GF", title: "Goals for" },
  { label: "GA", title: "Goals against" },
  { label: "GD", title: "Goal difference" },
] as const;

function signed(value: number): string {
  return value > 0 ? `+${value}` : String(value);
}

/** Per-session team standings with "Most wins" / "Most losses" highlights. */
export default function StandingsTable(props: StandingsTableProps) {
  const teamNumbers = (teamIds: string[]): string =>
    teamIds
      .map((id) => props.session.standings.find((row) => row.teamId === id))
      .filter((row) => row !== undefined)
      .map((row) => teamLabel(row.teamNumber))
      .join(", ");

  return (
    <div class="stat-card flex flex-col gap-3 p-4">
      <h3 class="font-semibold text-text-primary">Standings</h3>

      <Show
        when={props.session.matches.length > 0}
        fallback={
          <p class="text-sm text-text-secondary">
            Results appear once matches are logged
          </p>
        }
      >
        <div class="flex flex-wrap gap-2">
          <Show when={props.session.mostWins.length > 0}>
            <span class="pill">
              Most wins: {teamNumbers(props.session.mostWins)}
            </span>
          </Show>
          <Show when={props.session.mostLosses.length > 0}>
            <span class="rounded-full bg-error-bg px-2.5 py-0.5 text-xs leading-5 text-error-text">
              Most losses: {teamNumbers(props.session.mostLosses)}
            </span>
          </Show>
        </div>
      </Show>

      <div class="overflow-x-auto">
        <table class="w-full min-w-max border-collapse">
          <thead>
            <tr>
              <th scope="col" class="table-cell">#</th>
              <th scope="col" class="table-cell">Team</th>
              <For each={COLUMNS}>
                {(column) => (
                  <th scope="col" class="table-cell text-right" title={column.title}>
                    <abbr title={column.title} class="no-underline">
                      {column.label}
                    </abbr>
                  </th>
                )}
              </For>
            </tr>
          </thead>
          <tbody>
            <For each={props.session.standings}>
              {(row) => (
                <tr>
                  <td class="table-cell tabular-nums">{String(row.position)}</td>
                  <th
                    scope="row"
                    class="table-cell font-semibold text-text-primary"
                  >
                    {teamLabel(row.teamNumber)}
                  </th>
                  <td class="table-cell text-right tabular-nums">{String(row.played)}</td>
                  <td class="table-cell text-right tabular-nums">{String(row.won)}</td>
                  <td class="table-cell text-right tabular-nums">{String(row.drawn)}</td>
                  <td class="table-cell text-right tabular-nums">{String(row.lost)}</td>
                  <td class="table-cell text-right tabular-nums">{String(row.goalsFor)}</td>
                  <td class="table-cell text-right tabular-nums">
                    {String(row.goalsAgainst)}
                  </td>
                  <td class="table-cell text-right tabular-nums">
                    {signed(row.goalDifference)}
                  </td>
                </tr>
              )}
            </For>
          </tbody>
        </table>
      </div>
    </div>
  );
}
