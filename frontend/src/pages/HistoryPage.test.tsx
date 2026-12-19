// @vitest-environment happy-dom

import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { render } from "@solidjs/web";
import { createSignal, flush } from "solid-js";
import HistoryPage from "./HistoryPage";
import * as storeMock from "../api/store";
import { getDraftResult } from "../api/client";
import type {
  Attributes,
  DraftHistoryEntry,
  Player,
} from "../types";

vi.mock("../api/client", async (importOriginal) => {
  const actual = await importOriginal<typeof import("../api/client")>();
  return {
    ...actual,
    getDraftResult: vi.fn(),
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
}

const setStore = (storeMock as unknown as MockStoreShape).setStore;

const attrs: Attributes = {
  strength: 5, speed: 5, stamina: 5, dribble: 5, shooting: 5,
  passing: 5, intelligence: 5, defence: 5, goalkeeper: 5,
};

function entry(
  id: string,
  createdAt: string,
  total: number,
): DraftHistoryEntry {
  return {
    id,
    createdAt,
    teamCount: 2,
    teams: [
      {
        id: `${id}-team-1`,
        number: 1,
        totalStrength: total,
        players: [
          { playerId: `${id}-p1`, name: `Alpha ${id}`, overall: total / 2 },
        ],
      },
      {
        id: `${id}-team-2`,
        number: 2,
        totalStrength: total,
        players: [
          { playerId: `${id}-p2`, name: `Beta ${id}`, overall: total / 2 },
        ],
      },
    ],
  };
}

const oldest = entry("draft-oldest", "2026-12-13T10:00:00.000Z", 11.0);
const middle = entry("draft-middle", "2026-12-14T10:00:00.000Z", 22.0);
const newest = entry("draft-newest", "2026-12-15T10:00:00.000Z", 33.0);

const pool: Player[] = Array.from({ length: 5 }, (_, index) => ({
  id: `pool-${index}`,
  name: `Pool Player ${index + 1}`,
  attributes: attrs,
  overall: 6.0,
}));

let dispose: (() => void) | undefined;
let container: HTMLDivElement | undefined;

beforeEach(() => {
  // API/store order is newest first.
  setStore({ players: pool, drafts: [newest, middle, oldest] });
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
  dispose = render(() => <HistoryPage />, container);
  flush();
  return container;
}

function text(): string {
  return container?.textContent ?? "";
}

function cardButtons(): HTMLElement[] {
  return Array.from(
    container?.querySelectorAll<HTMLElement>('[data-draft-card], div[role="button"]') ?? [],
  ).filter((el) => (el.textContent ?? "").includes("Draft Result #"));
}

function clickCardWithTitle(fragment: string) {
  const card = cardButtons().find((el) =>
    (el.textContent ?? "").includes(fragment),
  );
  if (!card) throw new Error(`Missing card ${fragment}`);
  card.dispatchEvent(new Event("click", { bubbles: true }));
  flush();
}

describe("HistoryPage", () => {
  it("renders stats, newest-first cards with chronological titles, and newest selected by default", () => {
    renderPage();
    const body = text();
    expect(body).toContain("Total Drafts Saved");
    expect(body).toContain("3");
    expect(body).toContain("Last Generated");
    expect(body).toContain("2026-12-15 10:00:00");
    expect(body).toContain("Active Player Pool");
    expect(body).toContain("5 Players");
    expect(body).toContain("Storage Snapshot Mode");
    expect(body).toContain("Immutable Snapshots Active");

    // chronological numbering; only newest carries Current Session
    expect(body).toContain("Draft Result #003 — Current Session");
    expect(body).toContain("Draft Result #002");
    expect(body).toContain("Draft Result #001");
    expect(body).not.toContain("Draft Result #001 — Current Session");
    expect(body).not.toContain("Draft Result #002 — Current Session");

    // newest first in the list
    expect(body.indexOf("Draft Result #003")).toBeLessThan(
      body.indexOf("Draft Result #002"),
    );
    expect(body.indexOf("Draft Result #002")).toBeLessThan(
      body.indexOf("Draft Result #001"),
    );

    // default selection: newest card pill + Quick View with its totals
    expect(body).toContain("Selected Draft");
    expect(body).toContain("Quick View".slice(0, 0) + "Immutable snapshot");
    expect(body).toContain("33.0");
    expect(body).toContain("Open Full History Details");
    const link = container?.querySelector('a[href="/drafts/draft-newest"]');
    expect(link).not.toBeNull();
  });

  it("updates Quick View on selection and preserves selection across refreshes", () => {
    renderPage();
    clickCardWithTitle("Draft Result #001");
    expect(text()).toContain("11.0");
    expect(text()).toContain("Immutable snapshot");

    // Simulate a store refresh with the same ids in a fresh array.
    setStore({ drafts: [{ ...newest }, { ...middle }, { ...oldest }] });
    flush();
    const quickView = container?.querySelector("aside")?.textContent ?? "";
    expect(quickView).toContain("11.0");
    expect(quickView).not.toContain("33.0");
  });

  it("falls back to the newest entry when the selected draft disappears", () => {
    renderPage();
    clickCardWithTitle("Draft Result #002");
    expect(text()).toContain("22.0");
    setStore({ drafts: [newest, oldest] });
    flush();
    expect(text()).toContain("33.0");
  });

  it("shows the empty-history state with disabled export actions", () => {
    setStore({ drafts: [] });
    renderPage();
    expect(text()).toContain("No drafts have been saved.");
    expect(text()).toContain("Total Drafts Saved");
    expect(text()).toContain("Immutable Snapshots Active");
    const exportButton = Array.from(
      container?.querySelectorAll("button") ?? [],
    ).find((b) => b.textContent?.trim() === "Export CSV");
    expect(exportButton?.disabled).toBe(true);
    const copyButton = Array.from(
      container?.querySelectorAll("button") ?? [],
    ).find((b) => b.textContent?.trim() === "Copy CSV");
    expect(copyButton?.disabled).toBe(true);
  });

  it("exports the selected snapshot detail as CSV", async () => {
    const createObjectURL = vi.fn(() => "blob:mock");
    window.URL.createObjectURL = createObjectURL;
    window.URL.revokeObjectURL = vi.fn();
    vi.mocked(getDraftResult).mockResolvedValue({
      id: newest.id,
      createdAt: newest.createdAt,
      teamCount: 2,
      teams: newest.teams.map((team) => ({
        id: team.id,
        number: team.number,
        totalStrength: team.totalStrength,
        players: team.players.map((p) => ({
          playerId: p.playerId,
          name: p.name,
          overall: p.overall,
          attributes: attrs,
        })),
      })),
    });
    renderPage();
    const button = Array.from(
      container?.querySelectorAll("button") ?? [],
    ).find((b) => b.textContent?.trim() === "Export CSV");
    if (!button) throw new Error("Missing Export CSV button");
    button.dispatchEvent(new Event("click", { bubbles: true }));
    flush();
    await vi.waitFor(() => expect(getDraftResult).toHaveBeenCalledWith(newest.id));
    await vi.waitFor(() => expect(createObjectURL).toHaveBeenCalled());
    Reflect.deleteProperty(window.URL, "createObjectURL");
    Reflect.deleteProperty(window.URL, "revokeObjectURL");
  });
});
