// @vitest-environment happy-dom

import { afterEach, describe, expect, it, vi } from "vitest";
import { render } from "@solidjs/web";
import { flush } from "solid-js";
import GeneratePage from "./GeneratePage";
import {
  generateDraft,
  getTeamCount,
  listPlayers,
  updateTeamCount,
} from "../api/client";
import type { DraftResult, Player } from "../types";

vi.mock("../api/client", async (importOriginal) => {
  const actual = await importOriginal<typeof import("../api/client")>();
  return {
    ...actual,
    generateDraft: vi.fn(),
    getTeamCount: vi.fn(),
    updateTeamCount: vi.fn(),
    listPlayers: vi.fn(),
  };
});

const draft: DraftResult = {
  id: "54d9c44b-b3a9-4386-9ae6-01db6b7a1db9",
  createdAt: "2026-12-14T12:34:56.123Z",
  teamCount: 3,
  teams: [1, 2, 3].map((number) => ({
    id: `b53a28de-b4a8-45a7-8984-f0d5a44178c${number}`,
    number,
    totalStrength: 1510 * number,
    players: [{
      playerId: `6a67b9b2-489f-4e43-a391-9c84ea7d8b0${number}`,
      name: `Player ${number}`,
      attributes: { strength: 50, speed: 60, stamina: 55, dribble: 65, shooting: 70, passing: 60, intelligence: 75, defence: 80, goalkeeper: 20 },
      overall: 1510 * number,
    }],
  })),
};

let dispose: (() => void) | undefined;
let container: HTMLDivElement | undefined;
afterEach(() => {
  dispose?.();
  container?.remove();
  dispose = undefined;
  container = undefined;
  vi.clearAllMocks();
});

function renderPage(defaultCount = 3, playerCount = 9) {
  vi.mocked(getTeamCount).mockResolvedValue(defaultCount);
  vi.mocked(listPlayers).mockResolvedValue(
    Array.from({ length: playerCount }, (_, index) => ({ id: String(index) } as Player)),
  );
  container = document.createElement("div");
  document.body.append(container);
  dispose = render(() => <GeneratePage />, container);
  flush();
  return container;
}

async function loaded() {
  await vi.waitFor(() => {
    flush();
    expect(container?.textContent).toContain("Players in pool: 9");
  });
}

function clickButton(label: string) {
  const button = Array.from(container?.querySelectorAll("button") ?? []).find(
    (candidate) => candidate.textContent === label,
  );
  if (!button) throw new Error(`Missing button ${label}`);
  button.dispatchEvent(new Event("click", { bubbles: true }));
  flush();
}

function setCount(value: string) {
  const input = container?.querySelector<HTMLInputElement>("#generation-team-count");
  if (!input) throw new Error("Missing team-count input");
  input.value = value;
  input.dispatchEvent(new Event("input", { bubbles: true }));
  flush();
}

describe("GeneratePage", () => {
  it("uses the initial default of three and renders saved memberships and totals", async () => {
    vi.mocked(generateDraft).mockResolvedValue(draft);
    renderPage();
    await loaded();
    expect(container?.textContent).toContain("Default team count: 3");
    clickButton("Generate teams");
    await vi.waitFor(() => expect(generateDraft).toHaveBeenCalledWith({}));
    await vi.waitFor(() => {
      flush();
      expect(container?.textContent).toContain("Team 3");
      expect(container?.textContent).toContain("Player 3");
      expect(container?.textContent).toContain("Total strength: 4530");
    });
  });

  it("loads and saves a non-three default, then uses it after remount", async () => {
    vi.mocked(updateTeamCount).mockResolvedValue(5);
    vi.mocked(generateDraft).mockResolvedValue({ ...draft, teamCount: 5 });
    renderPage(4);
    await loaded();
    expect(container?.textContent).toContain("Default team count: 4");
    setCount("5");
    clickButton("Save default");
    await vi.waitFor(() => expect(updateTeamCount).toHaveBeenCalledWith(5));
    await vi.waitFor(() => {
      flush();
      expect(container?.textContent).toContain("Default team count saved: 5");
    });
    clickButton("Generate teams");
    await vi.waitFor(() => expect(generateDraft).toHaveBeenCalledWith({}));

    dispose?.();
    container?.remove();
    dispose = undefined;
    renderPage(5);
    await loaded();
    expect(container?.textContent).toContain("Default team count: 5");
    expect(container?.querySelector<HTMLInputElement>("#generation-team-count")?.value).toBe("5");
  });

  it("uses a generation-only override without rewriting the saved default", async () => {
    vi.mocked(generateDraft).mockResolvedValue({ ...draft, teamCount: 4 });
    renderPage(3);
    await loaded();
    setCount("4");
    clickButton("Generate teams");
    await vi.waitFor(() => expect(generateDraft).toHaveBeenCalledWith({ teamCount: 4 }));
    expect(updateTeamCount).not.toHaveBeenCalled();
    expect(container?.textContent).toContain("Default team count: 3");
  });

  it.each(["0", "1", "-1", "2.5", "10"])(
    "rejects count %s without generation/settings requests or pool changes",
    async (value) => {
      renderPage(3);
      await loaded();
      setCount(value);
      clickButton("Generate teams");
      clickButton("Save default");
      await Promise.resolve();
      expect(generateDraft).not.toHaveBeenCalled();
      expect(updateTeamCount).not.toHaveBeenCalled();
      expect(container?.textContent).toContain("teamCount must be an integer between 2 and 9.");
      expect(container?.textContent).toContain("Players in pool: 9");
      expect(listPlayers).toHaveBeenCalledOnce();
    },
  );

  it("rejects generation for fewer than two players without a request", async () => {
    vi.mocked(getTeamCount).mockResolvedValue(3);
    vi.mocked(listPlayers).mockResolvedValue([{ id: "one" } as Player]);
    container = document.createElement("div");
    document.body.append(container);
    dispose = render(() => <GeneratePage />, container);
    flush();
    await vi.waitFor(() => {
      flush();
      expect(container?.textContent).toContain("Players in pool: 1");
    });
    clickButton("Generate teams");
    expect(generateDraft).not.toHaveBeenCalled();
    expect(container?.textContent).toContain("At least 2 players are required to generate teams.");
  });
});
