import { For } from "solid-js";
import { sizeDistributionOf } from "../presentation/drafts";
import type { PlayerPresentation, SeedBreakdown, SeedTier } from "../types";

export interface SeedBreakdownProps {
  breakdown: SeedBreakdown;
  teamCount: number;
}

function oneDecimal(value: number): string {
  return value.toFixed(1);
}

function memberRowText(member: PlayerPresentation): string {
  return `${member.displayId} · ${member.name} · ${oneDecimal(member.overall)}`;
}

function totalPlayerCount(
  complete: SeedTier[],
  remainder: SeedTier | null,
): number {
  return (
    complete.reduce((sum, tier) => sum + tier.members.length, 0) +
    (remainder === null ? 0 : remainder.members.length)
  );
}

interface TierPanelProps {
  heading: string;
  average: number;
  members: PlayerPresentation[];
}

function TierPanel(props: TierPanelProps) {
  return (
    <section class="rounded-lg border border-border-subtle bg-surface-inset p-3">
      <h3 class="text-sm font-semibold text-text-primary">{props.heading}</h3>
      <p class="text-xs text-text-muted">Avg: {oneDecimal(props.average)}</p>
      <ul class="mt-2 flex flex-col gap-1">
        <For each={props.members}>
          {(member) => (
            <li class="text-sm text-text-secondary tabular-nums">
              {memberRowText(member)}
            </li>
          )}
        </For>
      </ul>
    </section>
  );
}

export default function SeedBreakdown(props: SeedBreakdownProps) {
  return (
    <div class="stat-card p-5">
      <h2 class="text-lg font-semibold text-text-primary">
        Pre-Draft Seed Breakdown
      </h2>
      <div class="mt-4 grid min-w-0 gap-3 sm:grid-cols-2 xl:grid-cols-3">
      <For each={props.breakdown.complete}>
        {(tier) => (
          <TierPanel
            heading={`Seed ${tier.seedNumber}`}
            average={tier.average}
            members={tier.members}
          />
        )}
      </For>
      {props.breakdown.remainder === null ? null : (
        <TierPanel
          heading="Remainder"
          average={props.breakdown.remainder.average}
          members={props.breakdown.remainder.members}
        />
      )}
      </div>
      <p class="mt-4 rounded-md bg-accent-soft px-3 py-2 text-sm text-accent-soft-text">
        Each complete seed contains one player per team — tier size equals the
        team count ({props.teamCount}).
        {props.breakdown.remainder === null
          ? ""
          : " Remainder players are distributed evenly across teams, so team sizes differ by at most 1."}
      </p>
      <p class="mt-3 text-sm font-medium text-text-primary">
        {(() => {
          const totalPlayers = totalPlayerCount(
            props.breakdown.complete,
            props.breakdown.remainder,
          );
          return totalPlayers > 0
            ? `Forecast: ${sizeDistributionOf(totalPlayers, props.teamCount)}`
            : "No players available";
        })()}
      </p>
      <p class="mt-1 text-xs text-text-muted">
        Ordered by weighted overall descending. Tied players are ordered at
        random when teams are generated, so they may land in either seed.
      </p>
    </div>
  );
}
