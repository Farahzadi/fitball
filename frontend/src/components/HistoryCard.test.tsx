// @vitest-environment happy-dom

import { afterEach, describe, expect, it, vi } from "vitest";
import { render } from "@solidjs/web";
import { flush } from "solid-js";
import HistoryCard from "./HistoryCard";
import type { HistoryCardProps } from "./HistoryCard";
import type {
  HistoryDraftPresentation,
  HistoryTeamPresentation,
} from "../presentation/drafts";
import type { HistoryPlayer } from "../types";

let dispose: (() => void) | undefined;
let container: HTMLDivElement | undefined;

afterEach(() => {
  dispose?.();
  container?.remove();
  dispose = undefined;
  container = undefined;
  vi.clearAllMocks();
});

const noop = (): void => undefined;

function historyPlayers(count: number): HistoryPlayer[] {
  return Array.from({ length: count }, (_, index) => ({
    playerId: `p-${index + 1}`,
    name: `Player ${index + 1}`,
    overall: 4.5,
  }));
}

function historyTeam(
  overrides: Partial<HistoryTeamPresentation> = {},
): HistoryTeamPresentation {
  return {
    id: "team-1",
    number: 1,
    letter: "A",
    name: "TITANS",
    heading: "TEAM A — TITANS",
    colorToken: "team-a",
    playerCount: 4,
    totalStrength: 9,
    average: 2.25,
    progressRatio: 1,
    players: historyPlayers(4),
    ...overrides,
  };
}

function historyDraft(
  overrides: Partial<HistoryDraftPresentation> = {},
): HistoryDraftPresentation {
  return {
    id: "draft-001",
    createdAt: "2026-12-14T12:34:56.000Z",
    createdDisplay: "2026-12-14 12:34:56",
    teamCount: 2,
    titleNumber: 1,
    title: "Draft Result #001 — Current Session",
    totalPoolStrength: 17.5,
    minimumTeamStrength: 8.5,
    maximumTeamStrength: 9,
    variance: 0.5,
    balanceLabel: "Highly Balanced",
    seedTierSummary: "3 Complete + Remainder",
    sizeDistribution: "1 team of 4, 1 team of 3",
    filenameStem: "pitchdraft-draft-001",
    teams: [
      historyTeam(),
      historyTeam({
        id: "team-2",
        number: 2,
        letter: "B",
        name: "ROVERS",
        heading: "TEAM B — ROVERS",
        colorToken: "team-b",
        playerCount: 3,
        totalStrength: 8.5,
        average: 2.83,
        progressRatio: 0.94,
        players: historyPlayers(3),
      }),
    ],
    ...overrides,
  };
}

function renderCard(props: HistoryCardProps): HTMLDivElement {
  container = document.createElement("div");
  document.body.append(container);
  dispose = render(() => <HistoryCard {...props} />, container);
  flush();
  return container;
}

function cardElement(): Element | null | undefined {
  return container?.querySelector('[role="button"]');
}

describe("HistoryCard", () => {
  it("renders the draft title as-is including the Current Session suffix", () => {
    renderCard({ draft: historyDraft(), selected: false, onSelect: noop });
    expect(container?.querySelector("h3")?.textContent).toBe(
      "Draft Result #001 — Current Session",
    );
  });

  it("renders older draft titles without the Current Session suffix", () => {
    const draft = historyDraft({
      titleNumber: 2,
      title: "Draft Result #002",
      createdDisplay: "2026-12-13 09:00:00",
    });
    renderCard({ draft, selected: false, onSelect: noop });
    expect(container?.textContent).toContain("Draft Result #002");
    expect(container?.textContent).not.toContain("Current Session");
  });

  it("renders the meta line with timestamp, team count, player count, and pool strength", () => {
    const draft = historyDraft({ totalPoolStrength: 18 });
    renderCard({ draft, selected: false, onSelect: noop });
    expect(container?.textContent).toContain(
      "2026-12-14 12:34:56 • 2 teams • 7 players • Pool 18.0",
    );
  });

  it("renders a colored chip per team with letter, name, strength, and player count", () => {
    renderCard({ draft: historyDraft(), selected: false, onSelect: noop });
    const text = container?.textContent ?? "";
    expect(text).toContain("A TITANS · 9.0 · 4p");
    expect(text).toContain("B ROVERS · 8.5 · 3p");
    const chips = Array.from(container?.querySelectorAll("span") ?? []);
    const teamAChip = chips.find((chip) =>
      chip.classList.contains("border-team-a"),
    );
    expect(teamAChip?.classList.contains("bg-team-a/20")).toBe(true);
    const teamBChip = chips.find((chip) =>
      chip.classList.contains("border-team-b"),
    );
    expect(teamBChip?.classList.contains("bg-team-b/20")).toBe(true);
  });

  it("shows the selected classes and Selected Draft pill when selected", () => {
    renderCard({ draft: historyDraft(), selected: true, onSelect: noop });
    const card = cardElement();
    expect(card?.classList.contains("border-accent-mint")).toBe(true);
    expect(card?.classList.contains("ring-2")).toBe(true);
    expect(card?.classList.contains("ring-accent-mint/40")).toBe(true);
    expect(container?.textContent).toContain("Selected Draft");
  });

  it("omits the selected classes and Selected Draft pill when not selected", () => {
    renderCard({ draft: historyDraft(), selected: false, onSelect: noop });
    const card = cardElement();
    expect(card?.classList.contains("bg-surface-card")).toBe(true);
    expect(card?.classList.contains("border-border-subtle")).toBe(true);
    expect(card?.classList.contains("border-accent-mint")).toBe(false);
    expect(card?.classList.contains("ring-2")).toBe(false);
    expect(card?.classList.contains("ring-accent-mint/40")).toBe(false);
    expect(container?.textContent).not.toContain("Selected Draft");
  });

  it("calls onSelect when the card is clicked", () => {
    const onSelect = vi.fn();
    renderCard({ draft: historyDraft(), selected: false, onSelect });
    cardElement()?.dispatchEvent(
      new MouseEvent("click", { bubbles: true }),
    );
    expect(onSelect).toHaveBeenCalledTimes(1);
  });

  it("selects via Enter and Space but not when the snapshot link is activated", () => {
    const onSelect = vi.fn();
    renderCard({ draft: historyDraft(), selected: false, onSelect });
    for (const key of ["Enter", " "]) {
      cardElement()?.dispatchEvent(
        new KeyboardEvent("keydown", { key, bubbles: true, cancelable: true }),
      );
    }
    expect(onSelect).toHaveBeenCalledTimes(2);
    container
      ?.querySelector("a")
      ?.dispatchEvent(new MouseEvent("click", { bubbles: true, cancelable: true }));
    expect(onSelect).toHaveBeenCalledTimes(2);
  });

  it("links View Full Snapshot to the draft detail route", () => {
    const draft = historyDraft({ id: "draft-abc-123" });
    renderCard({ draft, selected: false, onSelect: noop });
    const link = container?.querySelector('a[href="/drafts/draft-abc-123"]');
    expect(link).not.toBeNull();
    expect(link?.textContent).toContain("View Full Snapshot");
  });

  it("shows no match results or summaries on the card (FR-010a)", () => {
    renderCard({ draft: historyDraft(), selected: false, onSelect: noop });
    const content = (container?.textContent ?? "").toLowerCase();
    for (const word of ["match", "standing", "most wins", "most losses", "top scorer"]) {
      expect(content).not.toContain(word);
    }
  });
});
