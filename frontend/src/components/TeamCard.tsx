import { createMemo, For } from "solid-js";
import type { TeamPresentation } from "../types";
import type { TeamColorToken } from "../presentation/drafts";
import { roundHalfUp } from "../presentation/players";

// FR-019: each result card carries a team-colored top border and a
// team-colored strength bar. The tokens come from styles.css @theme
// (--color-team-a … --color-team-d). The side and bottom borders stay
// border-subtle; in the generated stylesheet `border-team-*` sorts after
// `border-border-subtle`, so the side/bottom overrides pin those edges.
const BORDER_COLOR_CLASSES: Readonly<Record<TeamColorToken, string>> = {
  "team-a": "border-team-a",
  "team-b": "border-team-b",
  "team-c": "border-team-c",
  "team-d": "border-team-d",
};

const BAR_COLOR_CLASSES: Readonly<Record<TeamColorToken, string>> = {
  "team-a": "bg-team-a",
  "team-b": "bg-team-b",
  "team-c": "bg-team-c",
  "team-d": "bg-team-d",
};

const EMPTY_DISPLAY_ID: (playerId: string) => string = () => "";
const REMAINDER_SEED: (playerId: string) => string = () => "Remainder";

export interface TeamCardProps {
  team: TeamPresentation;
  /** Squad size of the largest generated team; drives placeholder rows. */
  largestSquad: number;
  /** When true, squads smaller than `largestSquad` show dashed placeholder rows. */
  showPlaceholder: boolean;
  /** Resolves a member's PL-### display identity; defaults to "". */
  displayIdFor?: (playerId: string) => string;
  /** Resolves a member's "Seed N" / "Remainder" label; defaults to "Remainder". */
  draftSeedFor?: (playerId: string) => string;
}

export default function TeamCard(props: TeamCardProps) {
  // Derivations read props, so they must live in tracked scopes:
  // createMemo keeps the reactive read where the renderer can observe it.
  const displayIdFor = createMemo(() => props.displayIdFor ?? EMPTY_DISPLAY_ID);
  const draftSeedFor = createMemo(() => props.draftSeedFor ?? REMAINDER_SEED);
  const progressPercent = createMemo(() =>
    roundHalfUp(props.team.progressRatio * 100, 1),
  );
  const placeholderCount = createMemo(() =>
    props.showPlaceholder && props.team.playerCount < props.largestSquad
      ? props.largestSquad - props.team.playerCount
      : 0,
  );
  const placeholderRows = createMemo(() => {
    const count = placeholderCount();
    return count > 0 ? Array.from({ length: count }, (_, index) => index) : [];
  });

  return (
    <section
      class={[
        "rounded-lg border border-t-4 bg-surface-card border-border-subtle print:break-inside-avoid print-page-break",
        "border-x-border-subtle border-b-border-subtle",
        BORDER_COLOR_CLASSES[props.team.colorToken],
      ].join(" ")}
    >
      <div class="min-w-0 p-4">
        <h3 class="text-base font-bold tracking-wide text-text-primary">
          {props.team.heading}
        </h3>
        <p class="mt-1 flex flex-wrap gap-x-1 text-sm text-text-secondary">
          Total:{" "}
          <span class="font-semibold text-text-primary">
            {props.team.totalStrength.toFixed(1)}
          </span>
          {" · "}Players:{" "}
          <span class="font-semibold text-text-primary">
            {props.team.playerCount}
          </span>
          {" · "}Avg:{" "}
          <span class="font-semibold text-text-primary">
            {props.team.average.toFixed(2)}
          </span>
        </p>
        <div class="mt-3">
          <div
            role="progressbar"
            aria-label={`Team strength ${progressPercent()}% of strongest`}
            aria-valuenow={progressPercent()}
            aria-valuemin={0}
            aria-valuemax={100}
            class="h-2 overflow-hidden rounded-full bg-surface-inset"
          >
            <div
              class={`h-full rounded-full ${BAR_COLOR_CLASSES[props.team.colorToken]}`}
              style={{ width: `${progressPercent()}%` }}
            />
          </div>
        </div>
        <ul class="mt-3">
          <For each={props.team.players}>
            {(player) => (
              <li
                data-player-id={player.playerId}
                class="flex items-center gap-3 py-2 text-sm"
              >
                <span class="w-14 shrink-0 text-text-muted tabular-nums">
                  {displayIdFor()(player.playerId)}
                </span>
                <span class="min-w-0 flex-1 truncate text-text-primary" title={player.name}>
                  {player.name}
                </span>
                <span class="text-text-secondary tabular-nums">
                  {player.overall.toFixed(1)}
                </span>
                <span class="pill">{draftSeedFor()(player.playerId)}</span>
              </li>
            )}
          </For>
          <For each={placeholderRows()}>
            {() => (
              <li class="border border-dashed border-border-subtle px-3 py-2 text-sm text-text-muted">
                No remainder player assigned
              </li>
            )}
          </For>
        </ul>
      </div>
    </section>
  );
}
