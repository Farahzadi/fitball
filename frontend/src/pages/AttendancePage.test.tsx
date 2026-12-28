// @vitest-environment happy-dom

import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { render } from "@solidjs/web";
import { createSignal, flush } from "solid-js";
import AttendancePage from "./AttendancePage";
import * as storeMock from "../api/store";
import * as clientMock from "../api/client";
import { resetAuthForTest, setAuthStateForTest } from "../api/auth";
import { setAttendanceForTest } from "../api/attendance";
import { resetDraftSession, selectedIds } from "../api/draftSession";
import type { Attributes, DraftHistoryEntry, Player } from "../types";

const navigateMock = vi.fn();

vi.mock("@solidjs/router", async (importOriginal) => {
  const actual = await importOriginal<typeof import("@solidjs/router")>();
  return {
    ...actual,
    useNavigate: () => navigateMock,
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

function attrs(v: number): Attributes {
  return {
    strength: v,
    speed: v,
    stamina: v,
    dribble: v,
    shooting: v,
    passing: v,
    intelligence: v,
    defence: v,
    goalkeeper: v,
  };
}

const pool: Player[] = [
  { id: "11111111-1111-1111-1111-111111111111", name: "Hadi", attributes: attrs(9), overall: 9.0 },
  { id: "22222222-2222-2222-2222-222222222222", name: "Aliha", attributes: attrs(7), overall: 7.2 },
  { id: "33333333-3333-3333-3333-333333333333", name: "Javad", attributes: attrs(8), overall: 8.0 },
];

let dispose: (() => void) | undefined;
let container: HTMLDivElement | undefined;

function renderPage() {
  container = document.createElement("div");
  document.body.append(container);
  dispose = render(() => <AttendancePage />, container);
  flush();
}

beforeEach(() => {
  setStore({ players: pool, drafts: [] });
  setAttendanceForTest({ presentPlayerIds: [], entries: [] });
  resetAuthForTest();
  resetDraftSession();
  navigateMock.mockReset();
});

afterEach(() => {
  dispose?.();
  container?.remove();
  dispose = undefined;
  container = undefined;
  vi.restoreAllMocks();
});

describe("AttendancePage", () => {
  it("allows read-only viewers to mark themselves Present while hiding admin controls", async () => {
    setAuthStateForTest({
      role: "viewer",
      restricted: true,
      canManage: false,
      canToggleAttendance: true,
    });
    const toggleSpy = vi
      .spyOn(clientMock, "setPlayerAttendance")
      .mockResolvedValue({
        presentPlayerIds: ["11111111-1111-1111-1111-111111111111"],
        entries: [
          {
            playerId: "11111111-1111-1111-1111-111111111111",
            markedAt: "2026-12-27T10:00:00Z",
          },
        ],
      });

    renderPage();
    expect(container?.textContent).not.toContain("Draft Present Players");
    expect(container?.textContent).not.toContain("Reset Week");

    const checkbox = container?.querySelector<HTMLInputElement>(
      'input[aria-label="Mark Hadi as Present"]',
    );
    expect(checkbox).not.toBeNull();
    checkbox!.click();
    await Promise.resolve();
    await Promise.resolve();
    flush();

    expect(toggleSpy).toHaveBeenCalledWith(
      "11111111-1111-1111-1111-111111111111",
      true,
    );
    expect(container?.textContent).toContain("Hadi marked as Present.");
  });

  it("lets admins load present players into Draft Builder and reset the week", async () => {
    setAuthStateForTest({
      role: "admin",
      restricted: true,
      canManage: true,
      canToggleAttendance: true,
    });
    setAttendanceForTest({
      presentPlayerIds: [
        "11111111-1111-1111-1111-111111111111",
        "22222222-2222-2222-2222-222222222222",
      ],
      entries: [
        {
          playerId: "11111111-1111-1111-1111-111111111111",
          markedAt: "2026-12-27T10:00:00Z",
        },
        {
          playerId: "22222222-2222-2222-2222-222222222222",
          markedAt: "2026-12-27T10:01:00Z",
        },
      ],
    });
    const clearSpy = vi
      .spyOn(clientMock, "clearAttendance")
      .mockResolvedValue({ presentPlayerIds: [], entries: [] });

    renderPage();
    const draftBtn = Array.from(container?.querySelectorAll("button") ?? []).find(
      (b) => b.textContent?.includes("Draft Present Players (2)"),
    );
    expect(draftBtn).not.toBeUndefined();
    draftBtn!.click();
    flush();

    expect(Array.from(selectedIds()).sort()).toEqual([
      "11111111-1111-1111-1111-111111111111",
      "22222222-2222-2222-2222-222222222222",
    ]);
    expect(navigateMock).toHaveBeenCalledWith("/generate");

    const resetBtn = Array.from(container?.querySelectorAll("button") ?? []).find(
      (b) => b.textContent?.trim() === "Reset Week",
    );
    resetBtn!.click();
    flush();

    const confirmBtn = Array.from(container?.querySelectorAll("button") ?? []).find(
      (b) => b.textContent?.trim() === "Confirm Reset",
    );
    confirmBtn!.click();
    await Promise.resolve();
    await Promise.resolve();
    flush();

    expect(clearSpy).toHaveBeenCalledOnce();
    expect(container?.textContent).toContain("Attendance list reset");
  });
});
