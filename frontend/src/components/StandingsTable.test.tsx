// @vitest-environment happy-dom

import { afterEach, describe, expect, it } from "vitest";
import { render } from "@solidjs/web";
import { flush } from "solid-js";
import StandingsTable from "./StandingsTable";
import { matchOf, sessionOf } from "./matchFixtures";
import type { MatchSession } from "../types";

let dispose: (() => void) | undefined;
let container: HTMLDivElement | undefined;

afterEach(() => {
  dispose?.();
  container?.remove();
  dispose = undefined;
  container = undefined;
});

function renderTable(session: MatchSession): HTMLDivElement {
  container = document.createElement("div");
  document.body.append(container);
  dispose = render(() => <StandingsTable session={session} />, container);
  flush();
  return container;
}

const played = sessionOf(
  [matchOf(1, { team: 1, score: 3 }, { team: 2, score: 1 })],
  {
    standings: [
      { teamId: "t1", teamNumber: 1, position: 1, played: 1, won: 1, drawn: 0, lost: 0, goalsFor: 3, goalsAgainst: 1, goalDifference: 2 },
      { teamId: "t3", teamNumber: 3, position: 2, played: 0, won: 0, drawn: 0, lost: 0, goalsFor: 0, goalsAgainst: 0, goalDifference: 0 },
      { teamId: "t2", teamNumber: 2, position: 3, played: 1, won: 0, drawn: 0, lost: 1, goalsFor: 1, goalsAgainst: 3, goalDifference: -2 },
    ],
    mostWins: ["t1"],
    mostLosses: ["t2"],
  },
);

describe("StandingsTable", () => {
  it("shows position, P, W, D, L, GF, GA and GD for every team", () => {
    const root = renderTable(played);
    const headers = Array.from(root.querySelectorAll("thead th")).map((th) => th.textContent?.trim());
    expect(headers).toEqual(["#", "Team", "P", "W", "D", "L", "GF", "GA", "GD"]);
    const rows = Array.from(root.querySelectorAll("tbody tr")).map((row) =>
      Array.from(row.children).map((cell) => cell.textContent?.trim()),
    );
    expect(rows).toEqual([
      ["1", "Team 1", "1", "1", "0", "0", "3", "1", "+2"],
      ["2", "Team 3", "0", "0", "0", "0", "0", "0", "0"],
      ["3", "Team 2", "1", "0", "0", "1", "1", "3", "-2"],
    ]);
    expect(root.querySelectorAll('tbody th[scope="row"]')).toHaveLength(3);
  });

  it("names every tied team in the highlight chips", () => {
    const root = renderTable({
      ...played,
      mostWins: ["t1", "t3"],
      mostLosses: ["t2", "t3"],
    });
    expect(root.textContent).toContain("Most wins: Team 1, Team 3");
    expect(root.textContent).toContain("Most losses: Team 2, Team 3");
  });

  it("shows no chips and a hint when there are no matches", () => {
    const root = renderTable(sessionOf());
    expect(root.textContent).toContain("Results appear once matches are logged");
    expect(root.textContent).not.toContain("Most wins");
    expect(root.textContent).not.toContain("Most losses");
    expect(root.querySelectorAll("tbody tr")).toHaveLength(3);
  });

  it("shows no chips when every match is a draw", () => {
    const root = renderTable(
      sessionOf([matchOf(1, { team: 1, score: 1 }, { team: 2, score: 1 })]),
    );
    expect(root.textContent).not.toContain("Most wins");
    expect(root.textContent).not.toContain("Most losses");
    expect(root.textContent).not.toContain("Results appear once matches are logged");
  });
});
