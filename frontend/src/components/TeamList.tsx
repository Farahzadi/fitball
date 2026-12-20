import { For } from "solid-js";
import type { TeamPresentation } from "../types";
import TeamCard from "./TeamCard";

export interface TeamListProps {
  teams: TeamPresentation[];
  /** Squad size of the largest generated team; drives placeholder rows. */
  largestSquad: number;
  /** When true, squads smaller than `largestSquad` show dashed placeholder rows. */
  showPlaceholder: boolean;
  /** Resolves a member's PL-### display identity; defaults to "". */
  displayIdFor?: (playerId: string) => string;
  /** Resolves a member's "Seed N" / "Remainder" label; defaults to "Remainder". */
  draftSeedFor?: (playerId: string) => string;
}

/**
 * T025: composes named TeamCard grids from a result's teams. Only actual
 * members render as data; dashed placeholders are rendered by TeamCard and
 * never included in aggregates or exports.
 */
export default function TeamList(props: TeamListProps) {
  return (
    <div class="grid min-w-0 gap-4 md:grid-cols-2 xl:grid-cols-3">
      <For each={props.teams}>
        {(team) => (
          <TeamCard
            team={team}
            largestSquad={props.largestSquad}
            showPlaceholder={props.showPlaceholder}
            displayIdFor={props.displayIdFor}
            draftSeedFor={props.draftSeedFor}
          />
        )}
      </For>
    </div>
  );
}
