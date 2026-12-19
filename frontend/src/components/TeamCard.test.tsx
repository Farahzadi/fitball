// @vitest-environment happy-dom

import { afterEach, describe, expect, it } from "vitest";
import { render } from "@solidjs/web";
import { flush } from "solid-js";
import TeamCard, { type TeamCardProps } from "./TeamCard";
import { buildTeamPresentation } from "../presentation/drafts";
import type { Attributes, SnapshotPlayer, TeamPresentation } from "../types";

const MAX_TOTAL_STRENGTH = 100;

const DISPLAY_IDS: Readonly<Record<string, string>> = {
  p1: "PL-001",
  p2: "PL-002",
  p3: "PL-003",
  p4: "PL-004",
  p5: "PL-005",
  p6: "PL-006",
  p7: "PL-007",
};

const displayIdFor = (playerId: string): string => DISPLAY_IDS[playerId] ?? "";

const draftSeedFor = (playerId: string): string =>
  playerId === "p4" ? "Remainder" : "Seed 1";

function attributes(): Attributes {
  return {
    strength: 7,
    speed: 7,
    stamina: 7,
    dribble: 7,
    shooting: 7,
    passing: 7,
    intelligence: 7,
    defence: 7,
    goalkeeper: 7,
  };
}

function snapshotPlayer(
  playerId: string,
  name: string,
  overall: number,
): SnapshotPlayer {
  return { playerId, name, attributes: attributes(), overall };
}

function teamPresentation(
  number: number,
  totalStrength: number,
  players: SnapshotPlayer[],
): TeamPresentation {
  return buildTeamPresentation(
    { id: `team-${number}`, number, totalStrength, players },
    MAX_TOTAL_STRENGTH,
    () => "",
  );
}

let dispose: (() => void) | undefined;
let container: HTMLDivElement | undefined;

afterEach(() => {
  dispose?.();
  dispose = undefined;
  container?.remove();
  container = undefined;
});

function renderCard(props: TeamCardProps): HTMLDivElement {
  const element = document.createElement("div");
  document.body.append(element);
  dispose = render(() => <TeamCard {...props} />, element);
  container = element;
  flush();
  return element;
}

describe("TeamCard", () => {
  it("renders the exact headings, color tokens, and formatted metrics for teams 1–4", () => {
    const fixtures = [
      {
        number: 1,
        total: 30.4,
        players: [
          snapshotPlayer("p1", "Lucas Silva", 8.4),
          snapshotPlayer("p2", "Maya Chen", 6.8),
        ],
      },
      {
        number: 2,
        total: 28.7,
        players: [
          snapshotPlayer("p3", "Noah Patel", 7.6),
          snapshotPlayer("p4", "Ava Brown", 6.4),
        ],
      },
      {
        number: 3,
        total: 27.9,
        players: [
          snapshotPlayer("p5", "Liam Novak", 7.2),
          snapshotPlayer("p6", "Zoe Adams", 6.7),
        ],
      },
      {
        number: 4,
        total: 26.3,
        players: [snapshotPlayer("p7", "Emma Wilson", 9.1)],
      },
    ];
    const expectations = [
      {
        heading: "TEAM A — TITANS",
        token: "team-a",
        total: "30.4",
        players: 2,
        avg: "15.20",
      },
      {
        heading: "TEAM B — ROVERS",
        token: "team-b",
        total: "28.7",
        players: 2,
        avg: "14.35",
      },
      {
        heading: "TEAM C — ATHLETIC",
        token: "team-c",
        total: "27.9",
        players: 2,
        avg: "13.95",
      },
      {
        heading: "TEAM D — WANDERERS",
        token: "team-d",
        total: "26.3",
        players: 1,
        avg: "26.30",
      },
    ];

    fixtures.forEach((fixture, index) => {
      const card = renderCard({
        team: teamPresentation(fixture.number, fixture.total, fixture.players),
        largestSquad: 2,
        showPlaceholder: false,
        displayIdFor,
        draftSeedFor,
      });
      const expectation = expectations[index];

      expect(card.querySelector("h3")?.textContent).toBe(expectation.heading);

      const section = card.querySelector("section");
      expect(section?.classList.contains(`border-${expectation.token}`)).toBe(
        true,
      );
      expect(section?.classList.contains("bg-surface-card")).toBe(true);
      expect(section?.classList.contains("border-border-subtle")).toBe(true);
      expect(section?.classList.contains("rounded-lg")).toBe(true);
      expect(section?.classList.contains("border-t-4")).toBe(true);

      const text = card.textContent ?? "";
      expect(text).toContain(`Total: ${expectation.total}`);
      expect(text).toContain(`Players: ${expectation.players}`);
      expect(text).toContain(`Avg: ${expectation.avg}`);
      expect(card.querySelectorAll("[data-player-id]")).toHaveLength(
        fixture.players.length,
      );
    });
  });

  it("renders member rows with PL ids, names, one-decimal scores, and seed chips", () => {
    const team = teamPresentation(1, 15.2, [
      snapshotPlayer("p1", "Lucas Silva", 8.4),
      snapshotPlayer("p4", "Maya Chen", 6.8),
    ]);
    const card = renderCard({
      team,
      largestSquad: 2,
      showPlaceholder: false,
      displayIdFor,
      draftSeedFor,
    });

    const seeded = card.querySelector('li[data-player-id="p1"]');
    expect(seeded?.textContent).toContain("PL-001");
    expect(seeded?.textContent).toContain("Lucas Silva");
    expect(seeded?.textContent).toContain("8.4");
    expect(seeded?.querySelector(".pill")?.textContent).toBe("Seed 1");

    const remainder = card.querySelector('li[data-player-id="p4"]');
    expect(remainder?.textContent).toContain("PL-004");
    expect(remainder?.textContent).toContain("Maya Chen");
    expect(remainder?.textContent).toContain("6.8");
    expect(remainder?.querySelector(".pill")?.textContent).toBe("Remainder");
  });

  it("sizes the strength bar from progressRatio with the team color", () => {
    const team = teamPresentation(1, 84.67, [
      snapshotPlayer("p1", "Lucas Silva", 8.4),
    ]);
    const card = renderCard({
      team,
      largestSquad: 1,
      showPlaceholder: false,
      displayIdFor,
      draftSeedFor,
    });

    const bar = card.querySelector('[role="progressbar"]');
    expect(bar?.getAttribute("aria-label")).toBe(
      "Team strength 84.7% of strongest",
    );
    const inner = bar?.querySelector("div");
    expect(inner?.classList.contains("bg-team-a")).toBe(true);
    expect(inner?.style.width).toBe("84.7%");
  });

  it("renders exactly largestSquad - playerCount dashed placeholder rows when shown", () => {
    const team = teamPresentation(1, 16.3, [
      snapshotPlayer("p1", "Lucas Silva", 8.4),
      snapshotPlayer("p2", "Maya Chen", 6.8),
    ]);
    const card = renderCard({
      team,
      largestSquad: 4,
      showPlaceholder: true,
      displayIdFor,
      draftSeedFor,
    });

    const placeholders = card.querySelectorAll("li.border-dashed");
    expect(placeholders).toHaveLength(2);
    for (const row of placeholders) {
      expect(row.textContent).toBe("No remainder player assigned");
      expect(row.hasAttribute("data-player-id")).toBe(false);
    }
  });

  it("omits placeholder rows when showPlaceholder is false", () => {
    const team = teamPresentation(1, 15.2, [
      snapshotPlayer("p1", "Lucas Silva", 8.4),
      snapshotPlayer("p2", "Maya Chen", 6.8),
    ]);
    const card = renderCard({
      team,
      largestSquad: 4,
      showPlaceholder: false,
      displayIdFor,
      draftSeedFor,
    });

    expect(card.querySelectorAll("li.border-dashed")).toHaveLength(0);
    expect(card.querySelectorAll("[data-player-id]")).toHaveLength(2);
  });

  it("omits placeholder rows when the squad already matches the largest squad", () => {
    const team = teamPresentation(1, 15.2, [
      snapshotPlayer("p1", "Lucas Silva", 8.4),
      snapshotPlayer("p2", "Maya Chen", 6.8),
    ]);
    const card = renderCard({
      team,
      largestSquad: 2,
      showPlaceholder: true,
      displayIdFor,
      draftSeedFor,
    });

    expect(card.querySelectorAll("li.border-dashed")).toHaveLength(0);
    expect(card.querySelectorAll("[data-player-id]")).toHaveLength(2);
  });
});
