// @vitest-environment happy-dom

import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { render } from "@solidjs/web";
import { createSignal, flush } from "solid-js";
import GeneratePage from "./GeneratePage";
import * as storeMock from "../api/store";
import {
  ApiClientError,
  getTeamCount,
  previewDraft,
  saveDraft,
  updateTeamCount,
} from "../api/client";
import { resetDraftSession } from "../api/draftSession";
import type {
  Attributes,
  DraftHistoryEntry,
  DraftPreview,
  DraftResult,
  Player,
} from "../types";

vi.mock("../api/client", async (importOriginal) => {
  const actual = await importOriginal<typeof import("../api/client")>();
  return {
    ...actual,
    previewDraft: vi.fn(),
    saveDraft: vi.fn(),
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

/**
 * A randomized-looking preview of the first `count` pool players: seeds are
 * chunks of `teamCount` in rank order, rotated by `shift` across teams, and
 * remainder players go to the last teams.
 */
function makePreview(teamCount: number, count = 14, shift = 0): DraftPreview {
  const sorted = poolOf(count);
  const teams = Array.from({ length: teamCount }, (_, index) => ({
    number: index + 1,
    totalStrength: 0,
    players: [] as DraftPreview["teams"][number]["players"],
  }));
  const complete = Math.floor(count / teamCount) * teamCount;
  sorted.forEach((player, position) => {
    const seed = position < complete ? Math.floor(position / teamCount) + 1 : 0;
    const teamIndex =
      seed === 0
        ? teamCount - 1 - (position - complete)
        : (position + shift) % teamCount;
    teams[teamIndex]!.players.push({
      playerId: player.id,
      name: player.name,
      attributes: player.attributes,
      overall: player.overall,
      seed,
    });
  });
  for (const team of teams) {
    team.totalStrength = Number(
      team.players.reduce((sum, p) => sum + p.overall, 0).toFixed(1),
    );
  }
  return {
    teamCount,
    generatedAt: "2026-12-19T18:02:11.000Z",
    balanceGap: 0.4,
    balanceWithinLimit: true,
    teams,
  };
}

function savedFrom(preview: DraftPreview, idSuffix = "a1"): DraftResult {
  return {
    id: `54d9c44b-b3a9-4386-9ae6-01db6b7a1db${idSuffix}`,
    createdAt: "2026-12-19T18:05:00.000Z",
    teamCount: preview.teamCount,
    teams: preview.teams.map((team) => ({ ...team, id: `team-${team.number}` })),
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
  resetDraftSession();
  flush();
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
    expect(container?.textContent).toContain("0 of 14 selected");
  });
  await vi.waitFor(() => expect(getTeamCount).toHaveBeenCalled());
  await Promise.resolve();
  flush();
}

/** Loads the page and selects the whole pool. */
async function loadedWithAll() {
  await loaded();
  clickButton("Select all");
  await vi.waitFor(() => {
    flush();
    expect(text()).toContain("14 of 14 selected");
  });
}

function checkbox(id: string): HTMLInputElement {
  const box = container?.querySelector<HTMLInputElement>(
    `input[data-player-id="${id}"]`,
  );
  if (!box) throw new Error(`missing checkbox ${id}`);
  return box;
}

function toggle(id: string) {
  checkbox(id).dispatchEvent(new Event("change", { bubbles: true }));
  flush();
}

function button(label: string): HTMLButtonElement | undefined {
  return Array.from(container?.querySelectorAll("button") ?? []).find(
    (candidate) => candidate.textContent?.trim() === label,
  );
}

async function generated(preview: DraftPreview) {
  vi.mocked(previewDraft).mockResolvedValueOnce(preview);
  clickButton(button("Generate again") ? "Generate again" : "Generate Teams");
  await vi.waitFor(() => {
    flush();
    expect(text()).toContain("TEAM A — TITANS");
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

describe("GeneratePage participants", () => {
  it("starts with nobody selected and blocks generation", async () => {
    renderPage();
    await loaded();
    expect(text()).toContain("0 of 14 selected");
    expect(text()).toContain("At least 2 players must be selected to generate teams.");
    expect(button("Generate Teams")?.disabled).toBe(true);
    expect(
      container?.querySelector<HTMLInputElement>("#generation-team-count")?.disabled,
    ).toBe(true);
    expect(previewDraft).not.toHaveBeenCalled();
  });

  it("counts selected players and forecasts seeds from them only", async () => {
    renderPage();
    await loaded();
    for (const player of poolOf(9)) {
      toggle(player.id);
    }
    await vi.waitFor(() => {
      flush();
      expect(text()).toContain("9 of 14 selected");
    });
    expect(text()).toContain("Forecast: 3 teams of 3");
    expect(text()).toContain("Distributes 9 players into 3 balanced teams");
    expect(text()).toContain("Range: 2 to 9");
  });

  it("selects all and clears", async () => {
    renderPage();
    await loadedWithAll();
    clickButton("Clear selection");
    await vi.waitFor(() => {
      flush();
      expect(text()).toContain("0 of 14 selected");
    });
  });

  it("keeps the selection when the page is opened again in the same session", async () => {
    renderPage();
    await loaded();
    toggle(poolOf(3)[2]!.id);
    toggle(poolOf(3)[0]!.id);
    await vi.waitFor(() => {
      flush();
      expect(text()).toContain("2 of 14 selected");
    });
    dispose?.();
    container?.remove();
    renderPage();
    await loaded().catch(() => undefined);
    await vi.waitFor(() => {
      flush();
      expect(text()).toContain("2 of 14 selected");
    });
    expect(checkbox(poolOf(1)[0]!.id).checked).toBe(true);
  });

  it("drops players that leave the pool from the count", async () => {
    renderPage();
    await loadedWithAll();
    setStore({ players: poolOf(12) });
    await vi.waitFor(() => {
      flush();
      expect(text()).toContain("12 of 12 selected");
    });
  });

  it("lists players added to the pool unselected", async () => {
    renderPage();
    await loadedWithAll();
    setStore({ players: [...poolOf(14), { ...poolOf(1)[0]!, id: "new-player", name: "Newcomer" }] });
    await vi.waitFor(() => {
      flush();
      expect(text()).toContain("14 of 15 selected");
    });
    expect(checkbox("new-player").checked).toBe(false);
  });
});

describe("GeneratePage configuration", () => {
  it("initializes to the saved default, shows the Default pill, range helper and randomized note", async () => {
    renderPage();
    await loadedWithAll();
    expect(countValue()).toBe("3");
    expect(text()).toContain("Default is 3 teams. Range: 2 to 14");
    expect(text()).toContain("Default");
    expect(text()).toContain("Randomized Seeding");
    expect(text()).toContain("assigned to teams at random");
    expect(text()).toContain("each generation gives a new result");
    expect(text()).not.toContain("Deterministic");
    expect(text()).toContain("Distributes 14 players into 3 balanced teams");
  });

  it("falls back to 2 when the saved default exceeds the selection", async () => {
    renderPage();
    await loaded();
    const [first, second] = poolOf(2);
    toggle(first!.id);
    toggle(second!.id);
    await vi.waitFor(() => {
      flush();
      expect(text()).toContain("Default: 3 (Unavailable)");
    });
    expect(countValue()).toBe("2");
    vi.mocked(previewDraft).mockResolvedValue(makePreview(2, 2));
    clickButton("Generate Teams");
    await vi.waitFor(() =>
      expect(previewDraft).toHaveBeenCalledWith({
        playerIds: [first!.id, second!.id],
        teamCount: 2,
      }),
    );
    expect(updateTeamCount).not.toHaveBeenCalled();
  });

  it("bounds the steppers to 2..selected count", async () => {
    renderPage();
    await loadedWithAll();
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
      await loadedWithAll();
      setCount(value);
      clickButton("Generate Teams");
      clickButton("Save default");
      await Promise.resolve();
      expect(previewDraft).not.toHaveBeenCalled();
      expect(updateTeamCount).not.toHaveBeenCalled();
      expect(text()).toContain("teamCount must be an integer between 2 and 14.");
    },
  );

  it("names the selected count in the range error", async () => {
    renderPage();
    await loaded();
    for (const player of poolOf(3)) {
      toggle(player.id);
    }
    setCount("4");
    clickButton("Generate Teams");
    await Promise.resolve();
    expect(previewDraft).not.toHaveBeenCalled();
    expect(text()).toContain("teamCount must be an integer between 2 and 3.");
  });

  it("disables configuration with fewer than two players in the pool", async () => {
    setStore({ players: poolOf(1), drafts: [] });
    renderPage();
    await vi.waitFor(() => {
      flush();
      expect(text()).toContain("At least 2 players must be selected");
    });
    const input = container?.querySelector<HTMLInputElement>(
      "#generation-team-count",
    );
    expect(input?.disabled).toBe(true);
    expect(button("Generate Teams")?.disabled).toBe(true);
    expect(previewDraft).not.toHaveBeenCalled();
  });

  it("saves an explicit default separately from generation", async () => {
    vi.mocked(updateTeamCount).mockResolvedValue(5);
    renderPage();
    await loadedWithAll();
    setCount("5");
    clickButton("Save default");
    await vi.waitFor(() => expect(updateTeamCount).toHaveBeenCalledWith(5));
    await vi.waitFor(() => {
      flush();
      expect(text()).toContain("Default team count saved: 5");
    });
    expect(previewDraft).not.toHaveBeenCalled();
  });
});

describe("GeneratePage seed forecast", () => {
  it("forecasts 14 players into 3 teams (four tiers of 3 plus remainder)", async () => {
    renderPage();
    await loadedWithAll();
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
    await loadedWithAll();
    setCount("4");
    await vi.waitFor(() => {
      flush();
      expect(text()).toContain("Forecast: 2 teams of 4, 2 teams of 3");
    });
    expect(text()).toContain("Seed 3");
    expect(text()).toContain("Distributes 14 players into 4 balanced teams");
  });
});

describe("GeneratePage preview", () => {
  it("previews the selected players without saving", async () => {
    renderPage();
    await loadedWithAll();
    await generated(makePreview(3));
    expect(previewDraft).toHaveBeenCalledWith({
      playerIds: poolOf(14).map((player) => player.id),
      teamCount: 3,
    });
    expect(text()).toContain("Randomized Teams Generated");
    expect(text()).toContain("Preview — not saved");
    expect(text()).toContain("2 teams of 5, 1 team of 4");
    expect(text()).toContain("Team Count: 3");
    expect(text()).toContain("Pool: 14 Players");
    expect(text()).toContain("Seed Tiers: 4 Complete + Remainder");
    expect(text()).toContain("Balance Gap: 0.4 (within 1.0)");
    expect(text()).toContain("Max Strength Variance:");
    expect(text()).toContain("TEAM B — ROVERS");
    expect(text()).toContain("TEAM C — ATHLETIC");
    expect(text()).toContain("No remainder player assigned");
    expect(text()).toContain("Seed Distribution Chart");
    expect(text()).toContain("Remainder distributed to Team B, Team C.");
    expect(text()).toContain("at random within each seed");
    expect(text()).toContain("Seed 1");
    expect(button("Save draft")?.disabled).toBe(false);
    expect(saveDraft).not.toHaveBeenCalled();
    expect(mockStore.refreshDraftsAndPlayers).not.toHaveBeenCalled();
  });

  it("offers no match logging in the Draft Builder preview (FR-010)", async () => {
    renderPage();
    await loadedWithAll();
    await generated(makePreview(3));
    const content = text().toLowerCase();
    expect(content).not.toContain("add match");
    expect(content).not.toContain("standings");
    expect(content).not.toContain("top scorers");
    expect(container?.querySelector('section[aria-label="Matches"]')).toBeNull();
  });

  it("shows only the selected players in a partial-selection preview", async () => {
    renderPage();
    await loaded();
    for (const player of poolOf(9)) {
      toggle(player.id);
    }
    await generated(makePreview(3, 9));
    expect(text()).toContain("Pool: 9 Players");
    expect(text()).toContain("3 teams of 3");
    const teamsText = text().slice(text().indexOf("TEAM A — TITANS"));
    expect(teamsText).not.toContain("Sven Lind");
    expect(teamsText).toContain("Daniel Kim");
  });

  it("says when the 1.0 balance target was not reachable", async () => {
    renderPage();
    await loadedWithAll();
    await generated({ ...makePreview(3), balanceGap: 2.3, balanceWithinLimit: false });
    expect(text()).toContain("Balance Gap: 2.3 (1.0 target not reachable for this selection)");
  });

  it("replaces the preview on Generate again without saving", async () => {
    renderPage();
    await loadedWithAll();
    await generated(makePreview(3));
    expect(button("Generate again")).toBeDefined();
    setCount("4");
    await generated(makePreview(4, 14, 1));
    await vi.waitFor(() => {
      flush();
      expect(text()).toContain("TEAM D — WANDERERS");
    });
    expect(previewDraft).toHaveBeenLastCalledWith({
      playerIds: poolOf(14).map((player) => player.id),
      teamCount: 4,
    });
    expect(text()).toContain("Seed Tiers: 3 Complete + Remainder");
    expect(saveDraft).not.toHaveBeenCalled();
  });

  it("dismisses the banner without hiding the result", async () => {
    renderPage();
    await loadedWithAll();
    await generated(makePreview(3));
    buttonByLabel("Dismiss").dispatchEvent(new Event("click", { bubbles: true }));
    flush();
    expect(text()).not.toContain("Randomized Teams Generated");
    expect(text()).toContain("TEAM A — TITANS");
  });

  it("labels the count control Configure Teams and lets the seed chart be reopened", async () => {
    renderPage();
    await loadedWithAll();
    await generated(makePreview(3));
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
    let resolveGeneration: ((value: DraftPreview) => void) | undefined;
    vi.mocked(previewDraft).mockImplementation(
      () =>
        new Promise<DraftPreview>((resolve) => {
          resolveGeneration = resolve;
        }),
    );
    renderPage();
    await loadedWithAll();
    clickButton("Generate Teams");
    clickButton("Generating…");
    expect(vi.mocked(previewDraft)).toHaveBeenCalledTimes(1);
    resolveGeneration?.(makePreview(3));
    await vi.waitFor(() => {
      flush();
      expect(text()).toContain("TEAM A — TITANS");
    });
    expect(vi.mocked(previewDraft)).toHaveBeenCalledTimes(1);
  });

  it("keeps the prior preview when generation fails", async () => {
    renderPage();
    await loadedWithAll();
    await generated(makePreview(3));
    vi.mocked(previewDraft).mockRejectedValueOnce(new Error("boom"));
    setCount("4");
    clickButton("Generate again");
    await vi.waitFor(() => {
      flush();
      expect(text()).toContain("Unable to generate teams. Please try again.");
    });
    expect(text()).toContain("TEAM A — TITANS");
    expect(text()).not.toContain("TEAM D — WANDERERS");
    expect(text()).toContain("14 of 14 selected");
  });
});

describe("GeneratePage save", () => {
  it("saves exactly the previewed teams once and reports the history entry", async () => {
    const preview = makePreview(3);
    const saved = savedFrom(preview);
    vi.mocked(saveDraft).mockResolvedValue(saved);
    mockStore.refreshDraftsAndPlayers.mockImplementation(async () => {
      setStore({ drafts: [historyEntry(saved)] });
    });
    renderPage();
    await loadedWithAll();
    await generated(preview);
    clickButton("Save draft");
    await vi.waitFor(() => {
      flush();
      expect(text()).toContain("Saved to History (2026-12-19 18:05:00)");
    });
    expect(saveDraft).toHaveBeenCalledWith({
      teamCount: 3,
      teams: preview.teams.map((team) => ({
        number: team.number,
        players: team.players.map((player) => ({
          playerId: player.playerId,
          seed: player.seed,
          attributes: player.attributes,
        })),
      })),
    });
    expect(text()).toContain("Draft #001");
    expect(button("Saved ✓")?.disabled).toBe(true);
    expect(mockStore.refreshDraftsAndPlayers).toHaveBeenCalled();
    clickButton("Saved ✓");
    expect(saveDraft).toHaveBeenCalledTimes(1);
    // The saved teams match the preview: seed labels come from stored seeds.
    expect(text()).toContain("Remainder distributed to Team B, Team C.");
  });

  it("re-enables saving for the next generated preview", async () => {
    const preview = makePreview(3);
    vi.mocked(saveDraft).mockResolvedValue(savedFrom(preview));
    renderPage();
    await loadedWithAll();
    await generated(preview);
    clickButton("Save draft");
    await vi.waitFor(() => {
      flush();
      expect(button("Saved ✓")).toBeDefined();
    });
    await generated(makePreview(3, 14, 2));
    await vi.waitFor(() => {
      flush();
      expect(button("Save draft")?.disabled).toBe(false);
    });
    expect(text()).toContain("Preview — not saved");
  });

  it("keeps the unsaved preview and explains a stale-ratings conflict", async () => {
    vi.mocked(saveDraft).mockRejectedValueOnce(
      new ApiClientError(
        "Player ratings changed since this preview was generated. Generate again to get an up-to-date draft.",
        "STALE_PREVIEW",
        409,
        [{ field: "teams[0].players[0].playerId", message: "Ratings changed." }],
      ),
    );
    renderPage();
    await loadedWithAll();
    await generated(makePreview(3));
    clickButton("Save draft");
    await vi.waitFor(() => {
      flush();
      expect(text()).toContain("Player ratings changed since this preview was generated.");
    });
    expect(text()).toContain("Preview — not saved");
    expect(button("Save draft")?.disabled).toBe(false);
    expect(mockStore.refreshDraftsAndPlayers).not.toHaveBeenCalled();
  });

  it("lets the same preview be retried after a failed save", async () => {
    const preview = makePreview(3);
    vi.mocked(saveDraft)
      .mockRejectedValueOnce(new Error("offline"))
      .mockResolvedValueOnce(savedFrom(preview));
    renderPage();
    await loadedWithAll();
    await generated(preview);
    clickButton("Save draft");
    await vi.waitFor(() => {
      flush();
      expect(text()).toContain("Unable to save the draft. Please try again.");
    });
    clickButton("Save draft");
    await vi.waitFor(() => {
      flush();
      expect(button("Saved ✓")).toBeDefined();
    });
    expect(vi.mocked(saveDraft).mock.calls[0]).toEqual(vi.mocked(saveDraft).mock.calls[1]);
    expect(previewDraft).toHaveBeenCalledTimes(1);
  });

  it("disables export/print without a preview and invokes them with one", async () => {
    const print = vi.fn();
    vi.stubGlobal("print", print);
    const createObjectURL = vi.fn(() => "blob:mock");
    const revokeObjectURL = vi.fn();
    window.URL.createObjectURL = createObjectURL;
    window.URL.revokeObjectURL = revokeObjectURL;
    renderPage();
    await loadedWithAll();
    expect(button("Export Draft")?.disabled).toBe(true);
    expect(button("Print Teams")?.disabled).toBe(true);

    await generated(makePreview(3));
    clickButton("Export Draft");
    expect(createObjectURL).toHaveBeenCalled();
    expect(revokeObjectURL).toHaveBeenCalled();
    clickButton("Print Teams");
    expect(print).toHaveBeenCalled();
    vi.unstubAllGlobals();
  });
});
