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
    <section class="rounded border border-border-subtle bg-surface-card p-4">
      <h3 class="text-text-primary">{props.heading}</h3>
      <p>Avg: {oneDecimal(props.average)}</p>
      <ul>
        <For each={props.members}>
          {(member) => <li>{memberRowText(member)}</li>}
        </For>
      </ul>
    </section>
  );
}

export default function SeedBreakdown(props: SeedBreakdownProps) {
  return (
    <div>
      <h2 class="text-text-primary">Pre-Draft Seed Breakdown</h2>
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
      <p class="text-text-secondary">
        Each complete seed contributes exactly one player to every team — tier
        size equals the team count ({props.teamCount}).
      </p>
      <p>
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
      <p class="text-text-secondary">
        Deterministic order: weighted overall descending, ties broken by
        internal ID ascending.
      </p>
    </div>
  );
}
