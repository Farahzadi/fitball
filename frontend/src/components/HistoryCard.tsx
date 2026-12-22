import { For } from "solid-js";
import Link from "./Link";
import type {
  HistoryDraftPresentation,
  TeamColorToken,
} from "../presentation/drafts";

export interface HistoryCardProps {
  draft: HistoryDraftPresentation;
  selected: boolean;
  onSelect: () => void;
}

// Full literal class strings per token so Tailwind's source scanner can
// generate the team color utilities (FR-025 colored team chips).
const TEAM_CHIP_CLASS: Record<TeamColorToken, string> = {
  "team-a": "border border-team-a bg-team-a/20 text-text-secondary",
  "team-b": "border border-team-b bg-team-b/20 text-text-secondary",
  "team-c": "border border-team-c bg-team-c/20 text-text-secondary",
  "team-d": "border border-team-d bg-team-d/20 text-text-secondary",
};

const CHIP_BASE_CLASS = "rounded-full px-2 py-0.5 text-xs leading-5";

function cardClass(selected: boolean): string {
  return [
    "bg-surface-card border border-border-subtle rounded-lg p-4 text-left",
    selected ? "border-accent-mint ring-2 ring-accent-mint/40" : "",
  ].join(" ");
}

function chipClass(token: TeamColorToken): string {
  return `${TEAM_CHIP_CLASS[token]} ${CHIP_BASE_CLASS}`;
}

export default function HistoryCard(props: HistoryCardProps) {
  return (
    <div
      role="button"
      tabindex={0}
      class={cardClass(props.selected)}
      onClick={() => props.onSelect()}
      onKeyDown={(event) => {
        if (event.target !== event.currentTarget) return;
        if (event.key === "Enter" || event.key === " ") {
          event.preventDefault();
          props.onSelect();
        }
      }}
    >
      <div class="flex flex-wrap items-center justify-between gap-2">
        <h3 class="min-w-0 break-words text-base font-semibold text-text-primary">
          {props.draft.title}
        </h3>
        {props.selected ? (
          <span class="rounded-full bg-accent-soft px-2 py-0.5 text-xs leading-4 text-accent-soft-text">
            Selected Draft
          </span>
        ) : null}
      </div>
      <p class="mt-1 text-sm text-text-secondary">
        {props.draft.createdDisplay} • {props.draft.teamCount} teams •{" "}
        {props.draft.teams.reduce(
          (sum, team) => sum + team.playerCount,
          0,
        )}{" "}
        players • Pool {props.draft.totalPoolStrength.toFixed(1)}
      </p>
      <div class="mt-3 flex flex-wrap gap-2">
        <For each={props.draft.teams}>
          {(team) => (
            <span class={chipClass(team.colorToken)}>
              {team.letter} {team.name} · {team.totalStrength.toFixed(1)} ·{" "}
              {team.playerCount}p
            </span>
          )}
        </For>
      </div>
      <div class="mt-3">
        <Link
          href={`/drafts/${props.draft.id}`}
          class="inline-flex items-center rounded-md bg-accent-soft px-3 py-1.5 text-sm font-medium text-accent-soft-text hover:bg-accent-mint hover:text-accent-on-mint"
          onClick={(event) => event.stopPropagation()}
        >
          View Full Snapshot
        </Link>
      </div>
    </div>
  );
}
