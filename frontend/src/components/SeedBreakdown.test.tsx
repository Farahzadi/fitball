// @vitest-environment happy-dom

import { afterEach, describe, expect, it } from "vitest";
import { render } from "@solidjs/web";
import { flush } from "solid-js";
import SeedBreakdown from "./SeedBreakdown";
import { buildSeedBreakdown } from "../presentation/drafts";
import type {
  Attributes,
  PlayerPresentation,
  SeedBreakdown as SeedBreakdownModel,
} from "../types";

const baseAttributes: Attributes = {
  strength: 5,
  speed: 5,
  stamina: 5,
  dribble: 5,
  shooting: 5,
  passing: 5,
  intelligence: 5,
  defence: 5,
  goalkeeper: 5,
};

function makePlayer(rank: number, overall: number): PlayerPresentation {
  return {
    id: `player-${rank}`,
    name: `Player ${rank}`,
    attributes: baseAttributes,
    overall,
    rosterRank: rank,
    displayId: `PL-${String(rank).padStart(3, "0")}`,
    rosterSeed: Math.floor((rank - 1) / 3) + 1,
    weightedSum: 120,
    ratingBand: "good",
    searchText: `player ${rank}`,
  };
}

function rankedPlayers(overalls: number[]): PlayerPresentation[] {
  return overalls.map((overall, index) => makePlayer(index + 1, overall));
}

let dispose: (() => void) | undefined;
let container: HTMLDivElement | undefined;

afterEach(() => {
  dispose?.();
  dispose = undefined;
  container?.remove();
  container = undefined;
});

function renderPanel(
  breakdown: SeedBreakdownModel,
  teamCount: number,
): HTMLElement {
  container = document.createElement("div");
  document.body.append(container);
  dispose = render(
    () => <SeedBreakdown breakdown={breakdown} teamCount={teamCount} />,
    container,
  );
  flush();
  return container;
}

describe("SeedBreakdown", () => {
  it("renders four complete tiers, a remainder panel, forecast, averages, and member rows for 14 players into 3 teams", () => {
    const overalls = [
      10, 9.5, 9, 8.5, 8, 7.5, 7, 6.5, 6, 5.5, 5, 4.5, 4, 3.5,
    ];
    const breakdown = buildSeedBreakdown(rankedPlayers(overalls), 3);
    expect(breakdown.complete).toHaveLength(4);
    expect(breakdown.remainder?.members).toHaveLength(2);

    const text = renderPanel(breakdown, 3).textContent ?? "";
    expect(text).toContain("Pre-Draft Seed Breakdown");
    for (let seed = 1; seed <= 4; seed += 1) {
      expect(text).toContain(`Seed ${seed}`);
    }
    expect(text).not.toContain("Seed 5");
    expect(text).toContain("Remainder");
    expect(text).toContain("Forecast: 2 teams of 5, 1 team of 4");

    expect(text).toContain("Avg: 9.5");
    expect(text).toContain("Avg: 8.0");
    expect(text).toContain("Avg: 6.5");
    expect(text).toContain("Avg: 5.0");
    expect(text).toContain("Avg: 3.8");

    for (let rank = 1; rank <= 14; rank += 1) {
      expect(text).toContain(`PL-${String(rank).padStart(3, "0")}`);
    }
    expect(text).toContain("PL-001 · Player 1 · 10.0");
    expect(text).toContain("PL-014 · Player 14 · 3.5");
    expect(text).toContain(
      "Ordered by weighted overall descending. Tied players are ordered at random when teams are generated, so they may land in either seed.",
    );
  });

  it("omits the remainder panel and any remainder mention for 14 players into 7 teams", () => {
    const overalls = [
      10, 9.5, 9, 8.5, 8, 7.5, 7, 6.5, 6, 5.5, 5, 4.5, 4, 3.5,
    ];
    const breakdown = buildSeedBreakdown(rankedPlayers(overalls), 7);
    expect(breakdown.complete).toHaveLength(2);
    expect(breakdown.remainder).toBeNull();

    const text = renderPanel(breakdown, 7).textContent ?? "";
    expect(text).toContain("Seed 1");
    expect(text).toContain("Seed 2");
    expect(text).not.toContain("Seed 3");
    expect(text).toContain("Forecast: 7 teams of 2");
    expect(text).not.toContain("Remainder");
  });

  it("renders a single complete tier without remainder for 14 players into 14 teams", () => {
    const overalls = [
      10, 9.5, 9, 8.5, 8, 7.5, 7, 6.5, 6, 5.5, 5, 4.5, 4, 3.5,
    ];
    const breakdown = buildSeedBreakdown(rankedPlayers(overalls), 14);
    expect(breakdown.complete).toHaveLength(1);
    expect(breakdown.remainder).toBeNull();

    const text = renderPanel(breakdown, 14).textContent ?? "";
    expect(text).toContain("Seed 1");
    expect(text).not.toContain("Seed 2");
    expect(text).toContain("Forecast: 14 teams of 1");
    expect(text).not.toContain("Remainder");
  });

  it("rounds tier averages half-up to one decimal", () => {
    // (6.2 + 6.5) / 2 = 6.35 -> 6.4; (6.0 + 7.0) / 2 = 6.5 -> 6.5.
    const breakdown = buildSeedBreakdown(
      rankedPlayers([6.2, 6.5, 6.0, 7.0]),
      2,
    );
    expect(breakdown.complete).toHaveLength(2);
    expect(breakdown.remainder).toBeNull();

    const text = renderPanel(breakdown, 2).textContent ?? "";
    expect(text).toContain("Avg: 6.4");
    expect(text).toContain("Avg: 6.5");
  });

  it("shows No players available when the breakdown holds no members", () => {
    const breakdown: SeedBreakdownModel = {
      complete: [],
      remainder: null,
      q: 0,
      r: 0,
    };
    const text = renderPanel(breakdown, 3).textContent ?? "";
    expect(text).toContain("No players available");
    expect(text).not.toContain("Forecast:");
  });
});
