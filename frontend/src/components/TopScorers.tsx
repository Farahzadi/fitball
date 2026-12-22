import { For, Show } from "solid-js";
import type { TopScorer } from "../types";

export interface TopScorersProps {
  topScorers: TopScorer[];
}

/** Session top scorers; renders nothing when no scorers were recorded. */
export default function TopScorers(props: TopScorersProps) {
  return (
    <Show when={props.topScorers.length > 0}>
      <div class="stat-card flex flex-col gap-2 p-4">
        <h3 class="font-semibold text-text-primary">Top scorers</h3>
        <ol class="flex flex-col">
          <For each={props.topScorers}>
            {(scorer) => (
              <li class="flex items-center gap-3 border-b border-border-subtle py-2 text-sm last:border-b-0">
                <span class="w-6 tabular-nums text-text-secondary">
                  {scorer.position}
                </span>
                <span class="text-text-primary">{scorer.name}</span>
                <span class="ml-auto font-semibold tabular-nums text-text-primary">
                  {scorer.goals} {scorer.goals === 1 ? "goal" : "goals"}
                </span>
              </li>
            )}
          </For>
        </ol>
      </div>
    </Show>
  );
}
