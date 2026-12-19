// @vitest-environment happy-dom

import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { render } from "@solidjs/web";
import { createSignal, flush } from "solid-js";
import PlayersPage from "./PlayersPage";
import * as storeMock from "../api/store";
import type { Attributes, DraftHistoryEntry, Player } from "../types";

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
}

const setStore = (storeMock as unknown as MockStoreShape).setStore;

function attrs(base: number): Attributes {
  return {
    strength: base,
    speed: base,
    stamina: base,
    dribble: base,
    shooting: base,
    passing: base,
    intelligence: base,
    defence: base,
    goalkeeper: base,
  };
}

const pool: Player[] = [
  { id: "90000000-0000-0000-0000-000000000009", name: "Diego Ramos", attributes: attrs(9), overall: 8.4 },
  { id: "11111111-1111-1111-1111-111111111111", name: "Lucas Silva", attributes: attrs(8), overall: 7.8 },
  { id: "22222222-2222-2222-2222-222222222222", name: "Marcus Vance", attributes: attrs(8), overall: 7.8 },
  { id: "33333333-3333-3333-3333-333333333333", name: "Kenji Sato", attributes: attrs(7), overall: 7.5 },
  { id: "44444444-4444-4444-4444-444444444444", name: "Lucas Silva", attributes: attrs(7), overall: 6.9 },
  { id: "55555555-5555-5555-5555-555555555555", name: "Tyler Brooks", attributes: attrs(6), overall: 6.2 },
  { id: "66666666-6666-6666-6666-666666666666", name: "Sven Lind", attributes: attrs(5), overall: 5.0 },
];

let dispose: (() => void) | undefined;
let container: HTMLDivElement | undefined;

beforeEach(() => {
  setStore({ players: pool, drafts: [] });
});

afterEach(() => {
  dispose?.();
  container?.remove();
  dispose = undefined;
  container = undefined;
  vi.clearAllMocks();
});

function renderPage() {
  container = document.createElement("div");
  document.body.append(container);
  dispose = render(() => <PlayersPage />, container);
  flush();
  return container;
}

function text(): string {
  return container?.textContent ?? "";
}

function setSearch(value: string) {
  const input = container?.querySelector<HTMLInputElement>(
    'input[placeholder="Search players..."]',
  );
  if (!input) throw new Error("Missing search input");
  input.value = value;
  input.dispatchEvent(new Event("input", { bubbles: true }));
  flush();
}

function setSeedFilter(value: string) {
  const select = container?.querySelector<HTMLSelectElement>(
    'select[aria-label="Filter by seed"]',
  );
  if (!select) throw new Error("Missing seed filter");
  select.value = value;
  select.dispatchEvent(new Event("change", { bubbles: true }));
  flush();
}

function clickButton(label: string) {
  const button = Array.from(container?.querySelectorAll("button") ?? []).find(
    (candidate) => candidate.textContent?.trim() === label,
  );
  if (!button) throw new Error(`Missing button ${label}`);
  button.dispatchEvent(new Event("click", { bubbles: true }));
  flush();
}

function rowTexts(): string[] {
  return Array.from(container?.querySelectorAll("tbody tr") ?? []).map((row) =>
    (row.textContent ?? "").replace(/\s+/g, " ").trim(),
  );
}

describe("PlayersPage", () => {
  it("renders the stats strip, roster columns with weight sublabels, and weights reference", () => {
    renderPage();
    const body = text();
    expect(body).toContain("Total Players");
    expect(body).toContain("7");
    expect(body).toContain("Average Rating");
    // mean of 8.4,7.8,7.8,7.5,6.9,6.2,5.0 = 49.6/7 ≈ 7.0857 -> 7.1
    expect(body).toContain("7.1 / 10.0");
    expect(body).toContain("Top Seed Base");
    expect(body).toContain("1 Player (Score ≥ 8.2)");
    expect(body).toContain("Attribute Weighting");
    expect(body).toContain("9 Attributes • Total Weight: 24");

    for (const header of [
      "ID #",
      "Player Name",
      "Score",
      "Seed",
      "STR",
      "SPD",
      "STA",
      "DRI",
      "SHO",
      "PAS",
      "INT",
      "DEF",
      "GK",
      "Actions",
    ]) {
      expect(body).toContain(header);
    }
    // weight sublabels under attribute values
    expect(body).toContain("(w:1)");
    expect(body).toContain("(w:3)");
    expect(body).toContain("(w:2)");
    expect(body).toContain("(w:4)");

    expect(body).toContain("Attribute Weights Reference");
    for (const label of [
      "Strength",
      "Speed",
      "Stamina",
      "Dribble",
      "Shooting",
      "Passing",
      "Intelligence",
      "Defence",
      "Goalkeeper",
    ]) {
      expect(body).toContain(label);
    }
    expect(body).toContain("Sum");
    expect(body).toContain("= 24");

    const rows = rowTexts();
    expect(rows).toHaveLength(7);
    expect(rows[0]).toContain("PL-001");
    expect(rows[0]).toContain("Diego Ramos");
    expect(rows[0]).toContain("8.4");
    // duplicate names distinguished by PL id; tie-break by internal id ASC
    expect(rows[1]).toContain("PL-002");
    expect(rows[1]).toContain("Lucas Silva");
    expect(rows[2]).toContain("PL-003");
    expect(rows[2]).toContain("Marcus Vance");
    expect(rows[4]).toContain("PL-005");
    expect(rows[4]).toContain("Lucas Silva");
    // internal UUIDs never displayed
    expect(body).not.toContain("11111111-1111");
  });

  it("search is trimmed case-insensitive substring and never renumbers PL ids or stats", () => {
    renderPage();
    setSearch("  LUCAS ");
    const rows = rowTexts();
    expect(rows).toHaveLength(2);
    expect(rows[0]).toContain("PL-002");
    expect(rows[1]).toContain("PL-005");
    // stats still describe the full pool
    expect(text()).toContain("Total Players");
    expect(text()).toContain("7");
    expect(text()).toContain("7.1 / 10.0");
  });

  it("seed filter options come from the full pool and filtering composes with search", () => {
    renderPage();
    const select = container?.querySelector<HTMLSelectElement>(
      'select[aria-label="Filter by seed"]',
    );
    const optionTexts = Array.from(select?.querySelectorAll("option") ?? []).map(
      (option) => option.textContent?.trim(),
    );
    expect(optionTexts).toEqual(["All Seeds", "Seed 1", "Seed 2", "Seed 3"]);

    setSeedFilter("2");
    let rows = rowTexts();
    expect(rows).toHaveLength(3);
    expect(rows[0]).toContain("PL-004");
    expect(rows[2]).toContain("PL-006");

    setSearch("lucas");
    rows = rowTexts();
    expect(rows).toHaveLength(1);
    expect(rows[0]).toContain("PL-005");

    // stats unchanged under filters
    expect(text()).toContain("7.1 / 10.0");
  });

  it("offers the Weighted Score (High to Low) sort control", () => {
    renderPage();
    const select = container?.querySelector<HTMLSelectElement>(
      'select[aria-label="Sort roster"]',
    );
    expect(select).not.toBeNull();
    expect(select?.querySelector("option")?.textContent?.trim()).toBe(
      "Weighted Score (High to Low)",
    );
    // default order is score descending
    const rows = rowTexts();
    expect(rows[0]).toContain("8.4");
    expect(rows[6]).toContain("5.0");
  });

  it("shows the empty-pool state", () => {
    setStore({ players: [] });
    renderPage();
    expect(text()).toContain("No players have been added.");
    expect(text()).toContain("Total Players");
    expect(text()).toContain("0.0 / 10.0");
    const select = container?.querySelector<HTMLSelectElement>(
      'select[aria-label="Filter by seed"]',
    );
    const optionTexts = Array.from(select?.querySelectorAll("option") ?? []).map(
      (option) => option.textContent?.trim(),
    );
    expect(optionTexts).toEqual(["All Seeds"]);
  });

  it("opens the create drawer from + Create Player", () => {
    renderPage();
    clickButton("+ Create Player");
    expect(text()).toContain("Create Player");
    expect(text()).toContain("Live Weighted Overall Score");
    clickButton("Cancel");
  });

  it("opens the edit drawer prefilled with the amber banner and Save Changes", () => {
    renderPage();
    const editButtons = Array.from(
      container?.querySelectorAll("tbody button") ?? [],
    );
    expect(editButtons.length).toBe(7);
    editButtons[1]!.dispatchEvent(new Event("click", { bubbles: true }));
    flush();
    expect(text()).toContain("Edit Player");
    expect(text()).toContain(
      "Modifying this player will not affect past saved drafts in History.",
    );
    expect(text()).toContain("Save Changes");
    clickButton("Cancel");
  });
});
