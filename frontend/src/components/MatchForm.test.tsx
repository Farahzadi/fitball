// @vitest-environment happy-dom

import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { render } from "@solidjs/web";
import { flush } from "solid-js";
import MatchForm from "./MatchForm";
import { DRAFT_ID, makeDraft, matchOf, sessionOf } from "./matchFixtures";
import { ApiClientError, createMatch, updateMatch } from "../api/client";
import type { DraftResult, Match } from "../types";

vi.mock("../api/client", async (importOriginal) => {
  const actual = await importOriginal<typeof import("../api/client")>();
  return { ...actual, createMatch: vi.fn(), updateMatch: vi.fn() };
});

let dispose: (() => void) | undefined;
let container: HTMLDivElement | undefined;
const onSaved = vi.fn();
const onClose = vi.fn();

beforeEach(() => {
  vi.mocked(createMatch).mockResolvedValue(sessionOf());
  vi.mocked(updateMatch).mockResolvedValue(sessionOf());
});

afterEach(() => {
  dispose?.();
  container?.remove();
  dispose = undefined;
  container = undefined;
  vi.clearAllMocks();
});

function renderForm(draft: DraftResult, match?: Match): void {
  container = document.createElement("div");
  document.body.append(container);
  dispose = render(
    () => <MatchForm draft={draft} match={match} onSaved={onSaved} onClose={onClose} />,
    container,
  );
  flush();
}

const text = (): string => document.body.textContent ?? "";

function byLabel<T extends HTMLElement>(label: string): T {
  const element = document.querySelector<T>(`[aria-label="${label}"]`);
  if (!element) throw new Error(`Missing element labelled "${label}"`);
  return element;
}

function button(label: string): HTMLButtonElement {
  const element = Array.from(document.querySelectorAll("button")).find(
    (candidate) => candidate.textContent?.trim() === label,
  );
  if (!element) throw new Error(`Missing button "${label}"`);
  return element;
}

function click(element: HTMLElement): void {
  element.dispatchEvent(new Event("click", { bubbles: true }));
  flush();
}

function type(element: HTMLInputElement, value: string): void {
  element.value = value;
  element.dispatchEvent(new Event("input", { bubbles: true }));
  flush();
}

function choose(element: HTMLSelectElement, value: string): void {
  element.value = value;
  element.dispatchEvent(new Event("change", { bubbles: true }));
  flush();
}

function teamSelect(index: 0 | 1): HTMLSelectElement {
  const element = document.querySelector<HTMLSelectElement>(`#match-team-${index}`);
  if (!element) throw new Error("Missing team select");
  return element;
}

function scoreInput(index: 0 | 1): HTMLInputElement {
  const element = document.querySelector<HTMLInputElement>(`#match-score-${index}`);
  if (!element) throw new Error("Missing score input");
  return element;
}

async function save(label = "Save match"): Promise<void> {
  const form = button(label).closest("form");
  if (!form) throw new Error("Missing form");
  form.dispatchEvent(new Event("submit", { bubbles: true, cancelable: true }));
  await vi.waitFor(() => flush());
}

describe("MatchForm teams and scores", () => {
  it("pre-fills both pickers for a 2-team draft and saves a score in a few taps", async () => {
    renderForm(makeDraft(2));
    expect(teamSelect(0).value).toBe("t1");
    expect(teamSelect(1).value).toBe("t2");
    click(byLabel("Increase Team 1 score"));
    click(byLabel("Increase Team 1 score"));
    click(byLabel("Increase Team 2 score"));
    await save();
    await vi.waitFor(() => expect(createMatch).toHaveBeenCalledOnce());
    expect(createMatch).toHaveBeenCalledWith(DRAFT_ID, {
      sides: [
        { teamId: "t1", score: 2, scorers: [] },
        { teamId: "t2", score: 1, scorers: [] },
      ],
    });
    await vi.waitFor(() => expect(onSaved).toHaveBeenCalledWith(sessionOf()));
    expect(onClose).toHaveBeenCalled();
  });

  it("lists the draft's teams and leaves pickers empty for 3+ teams", () => {
    renderForm(makeDraft(3));
    expect(teamSelect(0).value).toBe("");
    const options = Array.from(teamSelect(0).options).map((option) => option.textContent);
    expect(options).toEqual(["Select team", "Team 1", "Team 2", "Team 3"]);
    expect(text()).not.toContain("Team is not part of this draft.");
  });

  it("blocks the same team on both sides", async () => {
    renderForm(makeDraft(3));
    choose(teamSelect(0), "t1");
    choose(teamSelect(1), "t1");
    expect(text()).toContain("A match needs two different teams.");
    await save();
    expect(createMatch).not.toHaveBeenCalled();
  });

  it("blocks empty, negative and over-99 scores with inline messages", async () => {
    renderForm(makeDraft(2));
    for (const bad of ["", "-1", "100", "1.5", "abc"]) {
      type(scoreInput(0), bad);
      expect(text()).toContain("Score must be a whole number from 0 to 99.");
      await save();
      expect(createMatch).not.toHaveBeenCalled();
    }
    type(scoreInput(0), "99");
    expect(text()).not.toContain("Score must be a whole number");
  });

  it("uses numeric inputs and clamps the steppers to 0–99", () => {
    renderForm(makeDraft(2));
    expect(scoreInput(0).getAttribute("inputmode")).toBe("numeric");
    click(byLabel("Decrease Team 1 score"));
    expect(scoreInput(0).value).toBe("0");
    type(scoreInput(0), "99");
    click(byLabel("Increase Team 1 score"));
    expect(scoreInput(0).value).toBe("99");
  });

  it("maps server field errors onto the fields and keeps the values", async () => {
    vi.mocked(createMatch).mockRejectedValue(
      new ApiClientError("One or more fields are invalid.", "VALIDATION_ERROR", 400, [
        { field: "sides[1].score", message: "Score must be a whole number from 0 to 99." },
      ]),
    );
    renderForm(makeDraft(2));
    type(scoreInput(0), "4");
    await save();
    await vi.waitFor(() => expect(text()).toContain("Score must be a whole number from 0 to 99."));
    expect(scoreInput(0).value).toBe("4");
    expect(onSaved).not.toHaveBeenCalled();
    expect(onClose).not.toHaveBeenCalled();
  });

  it("keeps its values and shows an error on a network failure", async () => {
    vi.mocked(createMatch).mockRejectedValue(
      new ApiClientError("Unable to reach the server. Check your connection and try again.", "NETWORK_ERROR", 0),
    );
    renderForm(makeDraft(2));
    type(scoreInput(1), "7");
    await save();
    await vi.waitFor(() => expect(text()).toContain("Unable to reach the server."));
    expect(scoreInput(1).value).toBe("7");
    expect(button("Save match").disabled).toBe(false);
  });
});

describe("MatchForm scorers", () => {
  it("collapses scorers behind 'Add scorers'", () => {
    renderForm(makeDraft(2));
    expect(document.querySelector("#match-scorers-0")).toBeNull();
    click(button("Add scorers"));
    expect(document.querySelector("#match-scorers-0")).not.toBeNull();
  });

  it("lists a side's own players first, then 'Other teams'", () => {
    renderForm(makeDraft(3));
    choose(teamSelect(0), "t2");
    choose(teamSelect(1), "t3");
    click(button("Add scorers"));
    click(button("Add scorer"));
    const select = byLabel<HTMLSelectElement>("Scorer 1 for Team 2");
    const groups = Array.from(select.querySelectorAll("optgroup")).map((group) => ({
      label: group.getAttribute("label"),
      names: Array.from(group.querySelectorAll("option")).map((option) => option.textContent),
    }));
    expect(groups).toEqual([
      { label: "Team 2 players", names: ["Casey", "Drew"] },
      { label: "Other teams", names: ["Alex", "Blake", "Eli", "Fran"] },
    ]);
  });

  it("submits scorers with a goals stepper", async () => {
    renderForm(makeDraft(2));
    type(scoreInput(0), "3");
    click(button("Add scorers"));
    click(button("Add scorer"));
    choose(byLabel<HTMLSelectElement>("Scorer 1 for Team 1"), "p11");
    click(byLabel("Increase goals for scorer 1 of Team 1"));
    await save();
    await vi.waitFor(() => expect(createMatch).toHaveBeenCalledOnce());
    expect(vi.mocked(createMatch).mock.calls[0]![1].sides[0]).toEqual({
      teamId: "t1",
      score: 3,
      scorers: [{ playerId: "p11", goals: 2 }],
    });
  });

  it("blocks more assigned goals than the score", async () => {
    renderForm(makeDraft(2));
    type(scoreInput(0), "1");
    click(button("Add scorers"));
    click(button("Add scorer"));
    choose(byLabel<HTMLSelectElement>("Scorer 1 for Team 1"), "p11");
    click(byLabel("Increase goals for scorer 1 of Team 1"));
    expect(text()).toContain("Assigned goals cannot exceed the team's score.");
    await save();
    expect(createMatch).not.toHaveBeenCalled();
  });

  it("blocks the same player on both sides", async () => {
    renderForm(makeDraft(2));
    type(scoreInput(0), "1");
    type(scoreInput(1), "1");
    const sides = [0, 1] as const;
    for (const index of sides) {
      click(document.querySelectorAll<HTMLButtonElement>('button[aria-controls^="match-scorers"]')[index]!);
    }
    for (const label of ["Add scorer"]) {
      for (const add of Array.from(document.querySelectorAll("button")).filter((b) => b.textContent === label)) {
        click(add);
      }
    }
    choose(byLabel<HTMLSelectElement>("Scorer 1 for Team 1"), "p11");
    choose(byLabel<HTMLSelectElement>("Scorer 1 for Team 2"), "p11");
    expect(text()).toContain("A player can only score for one side in a match.");
    await save();
    expect(createMatch).not.toHaveBeenCalled();
  });

  it("asks for a player when a scorer row is left empty", async () => {
    renderForm(makeDraft(2));
    type(scoreInput(0), "2");
    click(button("Add scorers"));
    click(button("Add scorer"));
    expect(text()).not.toContain("Choose a player.");
    await save();
    expect(text()).toContain("Choose a player.");
    expect(createMatch).not.toHaveBeenCalled();
  });

  it("removes a scorer row", () => {
    renderForm(makeDraft(2));
    click(button("Add scorers"));
    click(button("Add scorer"));
    click(byLabel("Remove scorer 1 for Team 1"));
    expect(document.querySelector('[aria-label="Scorer 1 for Team 1"]')).toBeNull();
  });

  it("pre-fills the match and its scorers when editing, and saves with updateMatch", async () => {
    const match = matchOf(
      2,
      { team: 2, score: 3, scorers: [{ playerId: "p21", name: "Casey", draftedTeamNumber: 2, goals: 2 }] },
      { team: 1, score: 1 },
    );
    renderForm(makeDraft(2), match);
    expect(teamSelect(0).value).toBe("t2");
    expect(teamSelect(1).value).toBe("t1");
    expect(scoreInput(0).value).toBe("3");
    expect(byLabel<HTMLSelectElement>("Scorer 1 for Team 2").value).toBe("p21");
    expect(byLabel<HTMLInputElement>("Goals for scorer 1 of Team 2").value).toBe("2");
    expect(text()).toContain("Edit Match 2");
    await save("Save changes");
    await vi.waitFor(() => expect(updateMatch).toHaveBeenCalledOnce());
    expect(updateMatch).toHaveBeenCalledWith(
      DRAFT_ID,
      "m2",
      {
        sides: [
          { teamId: "t2", score: 3, scorers: [{ playerId: "p21", goals: 2 }] },
          { teamId: "t1", score: 1, scorers: [] },
        ],
      },
    );
  });
});
