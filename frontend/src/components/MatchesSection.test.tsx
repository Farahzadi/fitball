// @vitest-environment happy-dom

import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { render } from "@solidjs/web";
import { createSignal, flush } from "solid-js";
import MatchesSection from "./MatchesSection";
import { DRAFT_ID, makeDraft, matchOf, sessionOf } from "./matchFixtures";
import { ApiClientError, deleteMatch } from "../api/client";
import type { MatchSession } from "../types";

vi.mock("../api/client", async (importOriginal) => {
  const actual = await importOriginal<typeof import("../api/client")>();
  return { ...actual, createMatch: vi.fn(), updateMatch: vi.fn(), deleteMatch: vi.fn() };
});

let dispose: (() => void) | undefined;
let container: HTMLDivElement | undefined;
const onSession = vi.fn();

afterEach(() => {
  dispose?.();
  container?.remove();
  dispose = undefined;
  container = undefined;
  vi.clearAllMocks();
});

function renderSection(session: MatchSession, teamCount = 3): HTMLDivElement {
  container = document.createElement("div");
  document.body.append(container);
  dispose = render(
    () => <MatchesSection draft={makeDraft(teamCount)} session={session} onSession={onSession} />,
    container,
  );
  flush();
  return container;
}

const text = (): string => document.body.textContent ?? "";

function button(label: string): HTMLButtonElement {
  const element = Array.from(document.querySelectorAll("button")).find(
    (candidate) => candidate.textContent?.trim() === label || candidate.getAttribute("aria-label") === label,
  );
  if (!element) throw new Error(`Missing button "${label}"`);
  return element;
}

function click(element: HTMLElement): void {
  element.dispatchEvent(new Event("click", { bubbles: true }));
  flush();
}

function manyMatches(count: number) {
  return Array.from({ length: count }, (_, index) =>
    matchOf(index + 1, { team: 1, score: index % 4 }, { team: 2, score: 1 }),
  );
}

describe("MatchesSection list", () => {
  it("shows the empty state with an Add match action", () => {
    renderSection(sessionOf());
    expect(text()).toContain("No matches logged yet");
    click(button("Add match"));
    expect(document.querySelector('[role="dialog"]')).not.toBeNull();
    expect(text()).toContain("Add match");
  });

  it("renders matches in order with score, winner marker and draw label", () => {
    renderSection(
      sessionOf([
        matchOf(1, { team: 1, score: 3 }, { team: 2, score: 1 }),
        matchOf(2, { team: 2, score: 2 }, { team: 3, score: 2 }),
        matchOf(3, { team: 3, score: 0 }, { team: 1, score: 4 }),
      ]),
    );
    const items = Array.from(document.querySelectorAll('ol[aria-label="Match list"] > li'));
    expect(items.map((item) => item.querySelector("h4")?.textContent)).toEqual([
      "Match 1", "Match 2", "Match 3",
    ]);
    const scores = items.map((item) => item.querySelector("[aria-label^='Score']")?.textContent);
    expect(scores).toEqual(["3 – 1", "2 – 2", "0 – 4"]);
    const labels = items.map((item) => item.querySelector(".pill")?.textContent);
    expect(labels).toEqual(["Team 1 won", "Draw", "Team 1 won"]);
    expect(items[0]!.textContent).toContain("Team 1 ★");
    expect(items[1]!.textContent).not.toContain("★");
  });

  it("shows only the last 10 matches with a 'Show all' toggle", () => {
    renderSection(sessionOf(manyMatches(12)));
    const numbers = () =>
      Array.from(document.querySelectorAll('ol[aria-label="Match list"] > li h4')).map((heading) => heading.textContent);
    expect(numbers()).toHaveLength(10);
    expect(numbers()[0]).toBe("Match 3");
    expect(numbers()[9]).toBe("Match 12");
    click(button("Show all 12 matches"));
    expect(numbers()).toHaveLength(12);
    expect(numbers()[0]).toBe("Match 1");
    click(button("Show last 10 matches"));
    expect(numbers()).toHaveLength(10);
  });

  it("offers no toggle for 10 matches or fewer", () => {
    renderSection(sessionOf(manyMatches(10)));
    expect(document.body.textContent).not.toContain("Show all");
  });

  it("opens the form pre-filled when editing", () => {
    renderSection(sessionOf([matchOf(1, { team: 2, score: 5 }, { team: 3, score: 4 })]));
    click(button("Edit Match 1"));
    expect(document.querySelector<HTMLSelectElement>("#match-team-0")!.value).toBe("t2");
    expect(document.querySelector<HTMLInputElement>("#match-score-0")!.value).toBe("5");
    expect(document.querySelector<HTMLInputElement>("#match-score-1")!.value).toBe("4");
    expect(text()).toContain("Edit Match 1");
  });
});

describe("MatchesSection delete", () => {
  const session = sessionOf([
    matchOf(1, { team: 1, score: 3 }, { team: 2, score: 1 }),
    matchOf(2, { team: 2, score: 2 }, { team: 3, score: 2 }),
  ]);

  beforeEach(() => {
    vi.mocked(deleteMatch).mockResolvedValue(sessionOf([matchOf(1, { team: 2, score: 2 }, { team: 3, score: 2 })]));
  });

  it("asks for confirmation, then hands the returned Session to onSession", async () => {
    renderSection(session);
    click(button("Delete Match 1"));
    expect(deleteMatch).not.toHaveBeenCalled();
    expect(document.querySelector('[role="alertdialog"]')).not.toBeNull();
    expect(document.activeElement?.textContent).toBe("Cancel");
    click(button("Delete match"));
    await vi.waitFor(() => expect(deleteMatch).toHaveBeenCalledWith(DRAFT_ID, "m1"));
    await vi.waitFor(() => expect(onSession).toHaveBeenCalledOnce());
    expect(onSession.mock.calls[0]![0].matches).toHaveLength(1);
    await vi.waitFor(() => {
      flush();
      expect(document.querySelector('[role="alertdialog"]')).toBeNull();
    });
  });

  it("does nothing when the confirmation is cancelled", () => {
    renderSection(session);
    click(button("Delete Match 2"));
    click(button("Cancel"));
    expect(document.querySelector('[role="alertdialog"]')).toBeNull();
    expect(deleteMatch).not.toHaveBeenCalled();
  });

  it("shows an error and keeps the confirmation when deleting fails", async () => {
    vi.mocked(deleteMatch).mockRejectedValue(
      new ApiClientError("Match not found.", "MATCH_NOT_FOUND", 404),
    );
    renderSection(session);
    click(button("Delete Match 1"));
    click(button("Delete match"));
    await vi.waitFor(() => {
      flush();
      expect(text()).toContain("Match not found.");
    });
    expect(onSession).not.toHaveBeenCalled();
  });
});

describe("MatchesSection standings and scorers", () => {
  it("renders the standings above the list and re-renders from a new Session", () => {
    const [session, setSession] = createSignal(sessionOf());
    container = document.createElement("div");
    document.body.append(container);
    dispose = render(
      () => <MatchesSection draft={makeDraft(3)} session={session()} onSession={onSession} />,
      container,
    );
    flush();
    expect(text()).toContain("Results appear once matches are logged");

    setSession(
      sessionOf([matchOf(1, { team: 1, score: 3 }, { team: 2, score: 1 })], {
        mostWins: ["t1"],
        mostLosses: ["t2"],
        standings: [
          { teamId: "t1", teamNumber: 1, position: 1, played: 1, won: 1, drawn: 0, lost: 0, goalsFor: 3, goalsAgainst: 1, goalDifference: 2 },
          { teamId: "t3", teamNumber: 3, position: 2, played: 0, won: 0, drawn: 0, lost: 0, goalsFor: 0, goalsAgainst: 0, goalDifference: 0 },
          { teamId: "t2", teamNumber: 2, position: 3, played: 1, won: 0, drawn: 0, lost: 1, goalsFor: 1, goalsAgainst: 3, goalDifference: -2 },
        ],
      }),
    );
    flush();
    expect(text()).toContain("Most wins: Team 1");
    expect(text()).toContain("Most losses: Team 2");
    const standings = document.querySelector("table")!;
    const list = document.querySelector('ol[aria-label="Match list"]')!;
    expect(standings.compareDocumentPosition(list) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
  });

  it("lists scorers, marks players from another team and shows unknown goals", () => {
    renderSection(
      sessionOf([
        matchOf(
          1,
          {
            team: 1,
            score: 3,
            scorers: [
              { playerId: "p11", name: "Alex", draftedTeamNumber: 1, goals: 2 },
              { playerId: "p31", name: "Eli", draftedTeamNumber: 3, goals: 1 },
            ],
          },
          { team: 2, score: 1 },
        ),
      ], {
        topScorers: [
          { playerId: "p11", name: "Alex", goals: 2, position: 1 },
          { playerId: "p31", name: "Eli", goals: 1, position: 2 },
        ],
      }),
    );
    const match = document.querySelector('ol[aria-label="Match list"] > li')!.textContent!;
    expect(match).toContain("Alex ×2");
    expect(match).toContain("Eli ×1");
    expect(match).toContain("(drafted into Team 3)");
    expect(match).not.toContain("Alex ×2 (drafted");
    expect(match).toContain("Unknown scorer ×1");
    expect(text()).toContain("Top scorers");
  });

  it("shows only the score for a match without scorers", () => {
    renderSection(sessionOf([matchOf(1, { team: 1, score: 3 }, { team: 2, score: 1 })]));
    expect(text()).not.toContain("Unknown scorer");
    expect(text()).not.toContain("Top scorers");
  });
});
