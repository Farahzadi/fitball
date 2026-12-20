import { For, Show } from "solid-js";
import Link from "./Link";
import type {
  HistoryDraftPresentation,
  TeamColorToken,
} from "../presentation/drafts";
import { roundHalfUp } from "../presentation/players";

// research.md §7: chips/bars repeat the four-color sequence by team number.
const TEAM_BAR_BG: Readonly<Record<TeamColorToken, string>> = {
  "team-a": "bg-team-a",
  "team-b": "bg-team-b",
  "team-c": "bg-team-c",
  "team-d": "bg-team-d",
};

export interface QuickViewProps {
  draft: HistoryDraftPresentation | null;
}

export default function QuickView(props: QuickViewProps) {
  const maxTeamTotal = (): number => {
    const draft = props.draft;
    if (!draft || draft.teams.length === 0) {
      return 0;
    }
    return Math.max(...draft.teams.map((team) => team.totalStrength));
  };

  // research.md §8: bar width scales to the largest team total in the entry.
  const widthPercent = (total: number): number => {
    const max = maxTeamTotal();
    if (max <= 0) {
      return 0;
    }
    return roundHalfUp((total / max) * 100, 1);
  };

  return (
    <aside class="no-print flex min-w-0 flex-col gap-4 rounded-lg border border-border-subtle bg-surface-card p-4 md:p-5">
      <Show
        when={props.draft}
        keyed
        fallback={
          <p class="text-sm text-text-muted">Select a draft to see details</p>
        }
      >
        {(draft) => (
          <>
            <p class="rounded-md border border-gold-border bg-gold-bg px-3 py-2 text-sm text-gold-text">
              Immutable snapshot — attributes and teams are locked at
              generation time.
            </p>
            <ul class="flex flex-col gap-3">
              <For each={draft.teams}>
                {(team) => (
                  <li class="flex flex-col gap-1.5">
                    <div class="flex items-baseline justify-between gap-2">
                      <span class="text-sm text-text-secondary">
                        {team.letter} {team.name}
                      </span>
                      <span class="text-sm font-medium text-text-primary">
                        {roundHalfUp(team.totalStrength, 1).toFixed(1)}
                      </span>
                    </div>
                    <div class="h-2 w-full overflow-hidden rounded-full bg-surface-inset">
                      <div
                        class={`h-2 rounded-full ${TEAM_BAR_BG[team.colorToken]}`}
                        style={{ width: `${widthPercent(team.totalStrength)}%` }}
                      />
                    </div>
                  </li>
                )}
              </For>
            </ul>
            <Link
              href={`/drafts/${draft.id}`}
              class="inline-flex items-center justify-center rounded-md bg-accent-soft px-3 py-2 text-sm font-medium text-accent-soft-text"
            >
              Open Full History Details
            </Link>
          </>
        )}
      </Show>
    </aside>
  );
}
