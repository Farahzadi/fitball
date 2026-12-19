// @vitest-environment happy-dom

import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { render } from "@solidjs/web";
import { createSignal, flush } from "solid-js";
import GeneratePage from "./GeneratePage";
import * as storeMock from "../api/store";
import {
  generateDraft,
  getTeamCount,
  updateTeamCount,
} from "../api/client";
import type {
  Attributes,
  DraftHistoryEntry,
  DraftResult,
  Player,
} from "../types";

vi.mock("../api/client", async (importOriginal) => {
  const actual = await importOriginal<typeof import("../api/client")>();
  return {
    ...actual,
    generateDraft: vi.fn(),
    getTeamCount: vi.fn(),
    updateTeamCount: vi.fn(),
  };
});

vi.mock("../api/store", () => {
  const [players, setPlayers] = createSignal<Player[] | null>(null);
  const [drafts, setDrafts] = createSignal<DraftHistoryEntry[] | null>(null);
  return {
    players,
    drafts,
    playersStatus: () => "ready" as const,
    draftsStatus: () => "ready" as const,
    playersWarning: () => false,
    draftsWarning: () => false,
    initStore: vi.fn(() => Promise.resolve()),
    refreshPlayers: vi.fn(() => Promise.resolve()),
    refreshDrafts: vi.fn(() => Promise.resolve()),
    refreshDraftsAndPlayers: vi.fn(() => Promise.resolve()),
    playerBadgeLabel: () => "—",
    draftBadgeLabel: () => "—",
    newestDraftDate: () => null,
    setStore: (next: {
      players?: Player[] | null;
      drafts?: DraftHistoryEntry[] | null;
    }) => {
      if (next.players !== undefined) setPlayers(next.players);
      if (next.drafts !== undefined) setDrafts(next.drafts);
    },
  };
});

interface MockStoreShape {
  setStore: (next: {
    players?: Player[] | null;
    drafts?: DraftHistoryEntry[] | null;
  }) => void;
  refreshDraftsAndPlayers: ReturnType<typeof vi.fn>;
}

const mockStore = storeMock as unknown as MockStoreShape;
const setStore = mockStore.setStore;

function attrs(value: number): Attributes {
  return {
    strength: value,
    speed: value,
    stamina: value,
    dribble: value,
    shooting: value,
    passing: value,
    intelligence: value,
    defence: value,
    goalkeeper: value,
  };
}

// 14 players, overalls descending; ids ascend in rank order (no ties).
const OVERALLS = [8.4, 7.8, 7.8, 7.5, 7.3, 6.9, 6.5, 6.2, 6.0, 5.8, 5.5, 5.2, 4.8, 4.5]
  .map((overall, index) => {
    void index;
    return overall;
  })
  .sort((a, b) => b - a);
const NAMES = [
  "Diego Ramos", "Lucas Silva", "Marcus Vance", "Kenji Sato", "Liam O'Connor",
  "Lucas Silva", "Andre Ndoye", "Tyler Brooks", "Daniel Kim", "Chris Evans",
  "Omar Farooq", "Leo Dupont", "Victor Rossi", "Sven Lind",
];

function poolOf(count: number): Player[] {
  return Array.from({ length: count }, (_, index) => ({
    id: `00000000-0000-0000-0000-0000000000${String(index + 1).padStart(2, "0")}`,
    name: NAMES[index] ?? `Player ${index + 1}`,
    attributes: attrs(5),
    overall: OVERALLS[index] ?? 5.0,
  }));
}

/** Mirrors the backend: sorted pool chunked into seeds of k, one per team. */
function makeResult(teamCount: number, idSuffix = "a1"): DraftResult {
  const sorted = poolOf(14);
  const teams = Array.from({ length: teamCount }, (_, index) => ({
    id: `team-${index + 1}`,
    number: index + 1,
    totalStrength: 0,
    players: [] as DraftResult["teams"][number]["players"],
  }));
  sorted.forEach((player, position) => {
    const teamIndex = position % teamCount;
    teams[teamIndex]!.players.push({
      playerId: player.id,
      name: player.name,
      attributes: player.attributes,
      overall: player.overall,
    });
  });
  for (const team of teams) {
    team.totalStrength = Number(
      team.players.reduce((sum, p) => sum + p.overall, 0).toFixed(1),
    );
  }
  return {
    id: `54d9c44b-b3a9-4386-9ae6-01db6b7a1db${idSuffix}`,
    createdAt: "2026-12-14T17:11:02.000Z",
    teamCount,
    teams,
  };
}

function historyEntry(result: DraftResult): DraftHistoryEntry {
  return {
    id: result.id,
    createdAt: result.createdAt,
    teamCount: result.teamCount,
    teams: result.teams.map((team) => ({
      id: team.id,
      number: team.number,
      totalStrength: team.totalStrength,
      players: team.players.map((p) => ({
        playerId: p.playerId,
        name: p.name,
        overall: p.overall,
      })),
    })),
  };
}

let dispose: (() => void) | undefined;
let container: HTMLDivElement | undefined;

beforeEach(() => {
  setStore({ players: poolOf(14), drafts: [] });
  vi.mocked(getTeamCount).mockResolvedValue(3);
  vi.mocked(mockStore.refreshDraftsAndPlayers).mockResolvedValue(undefined);
});

afterEach(() => {
  dispose?.();
  container?.remove();
  dispose = undefined;
  container = undefined;
  Reflect.deleteProperty(window.URL, "createObjectURL");
  Reflect.deleteProperty(window.URL, "revokeObjectURL");
  vi.clearAllMocks();
});

function renderPage() {
  container = document.createElement("div");
  document.body.append(container);
  dispose = render(() => <GeneratePage />, container);
  flush();
  return container;
}

async function loaded() {
  await vi.waitFor(() => {
    flush();
    expect(container?.textContent).toContain("14 / 14 Players Selected");
  });
}

function text(): string {
  return container?.textContent ?? "";
}

function clickButton(label: string) {
  const button = Array.from(container?.querySelectorAll("button") ?? []).find(
    (candidate) => candidate.textContent?.trim() === label,
  );
  if (!button) throw new Error(`Missing button "${label}"`);
  button.dispatchEvent(new Event("click", { bubbles: true }));
  flush();
}

function buttonByLabel(label: string): HTMLButtonElement {
  const button = Array.from(container?.querySelectorAll("button") ?? []).find(
    (candidate) => candidate.getAttribute("aria-label") === label,
  );
  if (!button) throw new Error(`Missing button aria-label "${label}"`);
  return button as HTMLButtonElement;
}

function setCount(value: string) {
  const input = container?.querySelector<HTMLInputElement>(
    "#generation-team-count",
  );
  if (!input) throw new Error("Missing team-count input");
  input.value = value;
  input.dispatchEvent(new Event("input", { bubbles: true }));
  flush();
}

function countValue(): string {
  return (
    container?.querySelector<HTMLInputElement>("#generation-team-count")
      ?.value ?? ""
  );
}

describe("GeneratePage configuration", () => {
  it("initializes to the saved default, shows the Default pill and range helper", async () => {
    renderPage();
    await loaded();
    expect(countValue()).toBe("3");
    expect(text()).toContain("Default is 3 teams. Range: 2 to 14");
    await vi.waitFor(() => {
      flush();
      expect(text()).toContain("Default");
    });
    expect(text()).toContain("Deterministic Seeding Method");
    expect(text()).toContain("unique internal");
    expect(text()).toContain("ID ascending");
    expect(text()).toContain("Distributes 14 players into 3 balanced teams");
  });

  it("uses a pool-safe effective count and labels an out-of-range saved default unavailable", async () => {
    setStore({ players: poolOf(2), drafts: [] });
    renderPage();
    await vi.waitFor(() => {
      flush();
      expect(text()).toContain("Default: 3 (Unavailable)");
    });
    expect(countValue()).toBe("2");
    expect(text()).toContain("2 / 2 Players Selected");
    vi.mocked(generateDraft).mockResolvedValue(makeResult(2));
    clickButton("Generate Fair Seeded Teams");
    await vi.waitFor(() => expect(generateDraft).toHaveBeenCalledWith({ teamCount: 2 }));
    expect(updateTeamCount).not.toHaveBeenCalled();
  });

  it("bounds the steppers to 2..player count", async () => {
    renderPage();
    await loaded();
    expect(buttonByLabel("Decrease team count").disabled).toBe(false);
    clickButton("+");
    expect(countValue()).toBe("4");
    clickButton("+");
    expect(countValue()).toBe("5");
    clickButton("−");
    expect(countValue()).toBe("4");
    setCount("14");
    expect(buttonByLabel("Increase team count").disabled).toBe(true);
    setCount("2");
    expect(buttonByLabel("Decrease team count").disabled).toBe(true);
  });

  it.each(["0", "1", "-1", "2.5", "", "abc", "15"])(
    "rejects count %j without any request",
    async (value) => {
      renderPage();
      await loaded();
      setCount(value);
      clickButton("Generate Fair Seeded Teams");
      clickButton("Save default");
      await Promise.resolve();
      expect(generateDraft).not.toHaveBeenCalled();
      expect(updateTeamCount).not.toHaveBeenCalled();
      expect(text()).toContain("teamCount must be an integer between 2 and 14.");
    },
  );

  it("disables configuration with fewer than two players", async () => {
    setStore({ players: poolOf(1), drafts: [] });
    renderPage();
    await vi.waitFor(() => {
      flush();
      expect(text()).toContain("At least 2 players are required");
    });
    const input = container?.querySelector<HTMLInputElement>(
      "#generation-team-count",
    );
    expect(input?.disabled).toBe(true);
    const generate = Array.from(
      container?.querySelectorAll("button") ?? [],
    ).find((b) => b.textContent?.trim() === "Generate Fair Seeded Teams");
    expect(generate?.disabled).toBe(true);
    expect(generateDraft).not.toHaveBeenCalled();
  });

  it("saves an explicit default separately from generation", async () => {
    vi.mocked(updateTeamCount).mockResolvedValue(5);
    renderPage();
    await loaded();
    setCount("5");
    clickButton("Save default");
    await vi.waitFor(() => expect(updateTeamCount).toHaveBeenCalledWith(5));
    await vi.waitFor(() => {
      flush();
      expect(text()).toContain("Default team count saved: 5");
    });
    expect(generateDraft).not.toHaveBeenCalled();
  });
});

describe("GeneratePage seed forecast", () => {
  it("forecasts 14 players into 3 teams (four tiers of 3 plus remainder)", async () => {
    renderPage();
    await loaded();
    await vi.waitFor(() => {
      flush();
      expect(text()).toContain("Pre-Draft Seed Breakdown");
    });
    expect(text()).toContain("Seed 4");
    expect(text()).toContain("Remainder");
    expect(text()).toContain("Forecast: 2 teams of 5, 1 team of 4");
    expect(text()).toContain("Avg:");
  });

  it("forecasts 14 players into 4 teams (three tiers of 4 plus remainder)", async () => {
    renderPage();
    await loaded();
    setCount("4");
    await vi.waitFor(() => {
      flush();
      expect(text()).toContain("Forecast: 2 teams of 4, 2 teams of 3");
    });
    expect(text()).toContain("Seed 3");
    expect(text()).toContain("Distributes 14 players into 4 balanced teams");
  });
});

describe("GeneratePage generation", () => {
  it("generates using the saved default, shows banner, chips, named cards and placeholder", async () => {
    const result = makeResult(3);
    vi.mocked(generateDraft).mockResolvedValue(result);
    mockStore.refreshDraftsAndPlayers.mockImplementation(async () => {
      setStore({ drafts: [historyEntry(result)] });
    });
    renderPage();
    await loaded();
    clickButton("Generate Fair Seeded Teams");
    await vi.waitFor(() => expect(generateDraft).toHaveBeenCalledWith({}));
    await vi.waitFor(() => {
      flush();
      expect(text()).toContain("TEAM A — TITANS");
    });
    expect(text()).toContain("Fair Seeded Teams Generated");
    expect(text()).toContain("2026-12-14 17:11:02");
    expect(text()).toContain("2 teams of 5, 1 team of 4");
    expect(text()).toContain("Team Count: 3");
    expect(text()).toContain("Pool: 14 Players");
    expect(text()).toContain("Seed Tiers: 4 Complete + Remainder");
    expect(text()).toContain("Max Strength Variance:");
    expect(text()).toContain("TEAM B — ROVERS");
    expect(text()).toContain("TEAM C — ATHLETIC");
    expect(text()).toContain("No remainder player assigned");
    expect(text()).toContain("Seed Distribution Chart");
    expect(text()).toContain("1 player per seed per team");
    // member seed chips: complete tier + remainder
    expect(text()).toContain("Seed 1");
    expect(text()).toContain("Remainder");
    await vi.waitFor(() => expect(mockStore.refreshDraftsAndPlayers).toHaveBeenCalled());
  });

  it("dismisses the success banner without hiding the result", async () => {
    vi.mocked(generateDraft).mockResolvedValue(makeResult(3));
    renderPage();
    await loaded();
    clickButton("Generate Fair Seeded Teams");
    await vi.waitFor(() => {
      flush();
      expect(text()).toContain("Fair Seeded Teams Generated");
    });
    // dismiss is the × button with aria-label Dismiss (banner)
    buttonByLabel("Dismiss").dispatchEvent(new Event("click", { bubbles: true }));
    flush();
    expect(text()).not.toContain("Fair Seeded Teams Generated");
    expect(text()).toContain("TEAM A — TITANS");
  });

  it("relabels the CTA to Re-Generate (k Teams) and regenerates as a new entry", async () => {
    vi.mocked(generateDraft).mockResolvedValueOnce(makeResult(3));
    renderPage();
    await loaded();
    clickButton("Generate Fair Seeded Teams");
    await vi.waitFor(() => {
      flush();
      expect(text()).toContain("TEAM A — TITANS");
    });
    setCount("4");
    expect(
      Array.from(container?.querySelectorAll("button") ?? []).some(
        (b) => b.textContent?.trim() === "Re-Generate (4 Teams)",
      ),
    ).toBe(true);
    const second = makeResult(4, "b2");
    vi.mocked(generateDraft).mockResolvedValueOnce(second);
    mockStore.refreshDraftsAndPlayers.mockImplementation(async () => {
      setStore({ drafts: [historyEntry(second), historyEntry(makeResult(3))] });
    });
    clickButton("Re-Generate (4 Teams)");
    await vi.waitFor(() => expect(generateDraft).toHaveBeenCalledWith({ teamCount: 4 }));
    await vi.waitFor(() => {
      flush();
      expect(text()).toContain("TEAM D — WANDERERS");
    });
    expect(text()).toContain("Seed Tiers: 3 Complete + Remainder");
  });

  it("labels the count control Configure Teams and lets the seed chart be reopened", async () => {
    vi.mocked(generateDraft).mockResolvedValueOnce(makeResult(3));
    renderPage();
    await loaded();
    clickButton("Generate Fair Seeded Teams");
    await vi.waitFor(() => {
      flush();
      expect(text()).toContain("TEAM A — TITANS");
    });
    expect(text()).toContain("Configure Teams");
    buttonByLabel("Dismiss seed distribution chart").dispatchEvent(
      new Event("click", { bubbles: true }),
    );
    flush();
    expect(text()).not.toContain("Seed Distribution Chart");
    clickButton("Show Seed Distribution");
    expect(text()).toContain("Seed Distribution Chart");
  });

  it("prevents duplicate submission while generation is pending", async () => {
    let resolveGeneration: ((value: DraftResult) => void) | undefined;
    vi.mocked(generateDraft).mockImplementation(
      () =>
        new Promise<DraftResult>((resolve) => {
          resolveGeneration = resolve;
        }),
    );
    renderPage();
    await loaded();
    clickButton("Generate Fair Seeded Teams");
    clickButton("Generating…");
    expect(vi.mocked(generateDraft)).toHaveBeenCalledTimes(1);
    resolveGeneration?.(makeResult(3));
    await vi.waitFor(() => {
      flush();
      expect(text()).toContain("TEAM A — TITANS");
    });
    expect(vi.mocked(generateDraft)).toHaveBeenCalledTimes(1);
  });

  it("retains the prior result and adds no history entry when generation fails", async () => {
    vi.mocked(generateDraft).mockResolvedValueOnce(makeResult(3));
    renderPage();
    await loaded();
    clickButton("Generate Fair Seeded Teams");
    await vi.waitFor(() => {
      flush();
      expect(text()).toContain("TEAM A — TITANS");
    });
    const refreshCalls = mockStore.refreshDraftsAndPlayers.mock.calls.length;
    vi.mocked(generateDraft).mockRejectedValueOnce(new Error("boom"));
    setCount("4");
    clickButton("Re-Generate (4 Teams)");
    await vi.waitFor(() => {
      flush();
      expect(text()).toContain("Unable to generate teams. Please try again.");
    });
    expect(text()).toContain("TEAM A — TITANS");
    expect(text()).not.toContain("TEAM D — WANDERERS");
    expect(mockStore.refreshDraftsAndPlayers.mock.calls.length).toBe(refreshCalls);
  });

  it("disables export/print without a result and invokes them with one", async () => {
    const print = vi.fn();
    vi.stubGlobal("print", print);
    const createObjectURL = vi.fn(() => "blob:mock");
    const revokeObjectURL = vi.fn();
    window.URL.createObjectURL = createObjectURL;
    window.URL.revokeObjectURL = revokeObjectURL;
    vi.mocked(generateDraft).mockResolvedValue(makeResult(3));
    renderPage();
    await loaded();

    const disabledExport = Array.from(
      container?.querySelectorAll("button") ?? [],
    ).find((b) => b.textContent?.trim() === "Export Draft");
    expect(disabledExport?.disabled).toBe(true);
    const disabledPrint = Array.from(
      container?.querySelectorAll("button") ?? [],
    ).find((b) => b.textContent?.trim() === "Print Teams");
    expect(disabledPrint?.disabled).toBe(true);

    clickButton("Generate Fair Seeded Teams");
    await vi.waitFor(() => {
      flush();
      expect(text()).toContain("TEAM A — TITANS");
    });

    clickButton("Export Draft");
    expect(createObjectURL).toHaveBeenCalled();
    expect(revokeObjectURL).toHaveBeenCalled();

    clickButton("Print Teams");
    expect(print).toHaveBeenCalled();
    vi.unstubAllGlobals();
  });
});
