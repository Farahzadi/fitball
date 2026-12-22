// @vitest-environment happy-dom

import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { render } from "@solidjs/web";
import { createSignal, flush } from "solid-js";
import DraftResultPage from "./DraftResultPage";
import * as storeMock from "../api/store";
import { ApiClientError, deleteMatch, getDraftResult, getMatchSession, listPlayers } from "../api/client";
import type {
  Attributes,
  DraftHistoryEntry,
  DraftResult,
  MatchSession,
  Player,
  SnapshotPlayer,
} from "../types";

const DRAFT_ID = "54d9c44b-b3a9-4386-9ae6-01db6b7a1db9";

vi.mock("@solidjs/router", () => ({
  useParams: () => ({ draftId: DRAFT_ID }),
}));

vi.mock("../api/client", async (importOriginal) => {
  const actual = await importOriginal<typeof import("../api/client")>();
  return {
    ...actual,
    getDraftResult: vi.fn(),
    getMatchSession: vi.fn(),
    deleteMatch: vi.fn(),
    listPlayers: vi.fn(),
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

function attrs(values: Partial<Attributes> = {}): Attributes {
  return {
    strength: 5, speed: 5, stamina: 5, dribble: 5, shooting: 5,
    passing: 5, intelligence: 5, defence: 5, goalkeeper: 5,
    ...values,
  };
}

function snapshot(
  playerId: string,
  name: string,
  overall: number,
  attributes: Attributes,
): SnapshotPlayer {
  return { playerId, name, attributes, overall };
}

// Frozen snapshot: bands good 7.5 / warning 6.9 / warning 6.0 / danger 5.9.
const frozen = {
  good: snapshot("p-good", "Good Player", 7.5, attrs()),
  warningHigh: snapshot("p-warn-high", "Warn High", 6.9, attrs({
    strength: 1, speed: 2, stamina: 3, dribble: 4, shooting: 5,
    passing: 6, intelligence: 7, defence: 8, goalkeeper: 9,
  })),
  warningLow: snapshot("p-warn-low", "Warn Low", 6.0, attrs()),
  danger: snapshot("p-danger", "Danger Player", 5.9, attrs()),
};

const result: DraftResult = {
  id: DRAFT_ID,
  createdAt: "2026-12-14T15:30:45.000Z",
  teamCount: 2,
  teams: [
    {
      id: "team-1",
      number: 1,
      totalStrength: 13.5,
      players: [frozen.good, frozen.warningLow],
    },
    {
      id: "team-2",
      number: 2,
      totalStrength: 12.8,
      players: [frozen.warningHigh, frozen.danger],
    },
  ],
};

// Current pool deliberately differs: snapshot figures must not leak from it.
const currentPool: Player[] = [
  { id: "p-good", name: "Good Player Edited", attributes: attrs({ speed: 10 }), overall: 9.9 },
  { id: "p-warn-high", name: "Warn High", attributes: attrs(), overall: 9.1 },
  { id: "p-warn-low", name: "Warn Low", attributes: attrs(), overall: 1.2 },
  { id: "p-danger", name: "Danger Player", attributes: attrs(), overall: 8.8 },
];

function historyEntryFor(r: DraftResult): DraftHistoryEntry {
  return {
    id: r.id,
    createdAt: r.createdAt,
    teamCount: r.teamCount,
    teams: r.teams.map((team) => ({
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

const emptySession: MatchSession = {
  draftId: DRAFT_ID,
  matches: [],
  standings: result.teams.map((team, index) => ({
    teamId: team.id, teamNumber: team.number, position: index + 1, played: 0, won: 0,
    drawn: 0, lost: 0, goalsFor: 0, goalsAgainst: 0, goalDifference: 0,
  })),
  mostWins: [],
  mostLosses: [],
  topScorers: [],
};

let dispose: (() => void) | undefined;
let container: HTMLDivElement | undefined;
let clipboardDescriptor: PropertyDescriptor | undefined;

beforeEach(() => {
  setStore({ players: currentPool, drafts: [historyEntryFor(result)] });
  vi.mocked(getDraftResult).mockResolvedValue(result);
  vi.mocked(getMatchSession).mockResolvedValue(emptySession);
  vi.mocked(listPlayers).mockResolvedValue(currentPool);
});

afterEach(() => {
  dispose?.();
  container?.remove();
  dispose = undefined;
  container = undefined;
  if (clipboardDescriptor) {
    Object.defineProperty(navigator, "clipboard", clipboardDescriptor);
    clipboardDescriptor = undefined;
  }
  Reflect.deleteProperty(window.URL, "createObjectURL");
  Reflect.deleteProperty(window.URL, "revokeObjectURL");
  vi.clearAllMocks();
});

function stubClipboard(writeText: ReturnType<typeof vi.fn>) {
  clipboardDescriptor = Object.getOwnPropertyDescriptor(navigator, "clipboard");
  Object.defineProperty(navigator, "clipboard", {
    value: { writeText },
    configurable: true,
  });
}

function renderPage() {
  container = document.createElement("div");
  document.body.append(container);
  dispose = render(() => <DraftResultPage />, container);
  flush();
  return container;
}

async function loaded(title = "Draft Result #001") {
  await vi.waitFor(() => {
    flush();
    expect(container?.textContent).toContain(title);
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

describe("DraftResultPage", () => {
  it("renders the gold banner, stats strip, team grids and frozen roster table from the snapshot only", async () => {
    renderPage();
    await loaded();
    const body = text();

    expect(container?.querySelector('a[href="/history"]')?.textContent).toContain(
      "Back to Draft History list",
    );
    expect(body).toContain("HISTORICAL SNAPSHOT");
    expect(body).toContain("Saved on 2026-12-14 15:30:45");
    expect(body).toContain(
      "Player attributes are permanently locked as of the generation timestamp",
    );

    expect(body).toContain("Generated");
    expect(body).toContain("2026-12-14 15:30:45");
    expect(body).toContain("Configured Teams");
    expect(body).toContain("2 Teams");
    expect(body).toContain("Players Drafted");
    expect(body).toContain("Total Strength");
    expect(body).toContain("26.3");
    expect(body).toContain("Variance");
    expect(body).toContain("0.7");
    expect(body).toContain("Status");
    expect(body).toContain("Archived Match");

    expect(body).toContain("TEAM A — TITANS");
    expect(body).toContain("TEAM B — ROVERS");
    // frozen names/scores, not current pool values
    expect(body).toContain("Good Player");
    expect(body).not.toContain("Good Player Edited");
    expect(body).not.toContain("9.9");

    expect(body).toContain("Historical Player Roster Snapshot");
    expect(body).toContain("All 9 attributes frozen per player snapshot");

    // Weighted column = integer weighted sum of frozen attributes
    // (1,2,3,4,5,6,7,8,9 with weights 1,3,2,3,3,3,3,4,2 -> 129)
    const rows = Array.from(container?.querySelectorAll("tbody tr") ?? []);
    const warnRow = rows.find((row) =>
      (row.textContent ?? "").includes("Warn High"),
    );
    expect(warnRow?.textContent).toContain("129");
    expect(warnRow?.textContent).toContain("6.9");

    // rating band classes at the 5.9 / 6.0 / 6.9 / 7.0 thresholds
    const ratingClassFor = (name: string) => {
      const row = rows.find((row) =>
        (row.textContent ?? "").includes(name),
      );
      return row?.querySelectorAll("td")[3]?.className ?? "";
    };
    expect(ratingClassFor("Good Player")).toContain("text-rating-good");
    expect(ratingClassFor("Warn High")).toContain("text-rating-warning");
    expect(ratingClassFor("Warn Low")).toContain("text-rating-warning");
    expect(ratingClassFor("Danger Player")).toContain("text-rating-danger");
  });

  it("exports the frozen snapshot as CSV via a Blob download", async () => {
    const createObjectURL = vi.fn(() => "blob:mock");
    window.URL.createObjectURL = createObjectURL;
    window.URL.revokeObjectURL = vi.fn();
    renderPage();
    await loaded();
    clickButton("Export CSV");
    expect(createObjectURL).toHaveBeenCalled();
  });

  it("announces clipboard success only after the promise resolves", async () => {
    const writeText = vi.fn().mockResolvedValue(undefined);
    stubClipboard(writeText);
    renderPage();
    await loaded();
    clickButton("Copy CSV");
    await vi.waitFor(() => {
      flush();
      expect(text()).toContain("CSV copied to clipboard");
    });
    expect(writeText).toHaveBeenCalledWith(
      expect.stringContaining("Draft Title"),
    );
  });

  it("falls back to a selectable CSV panel when clipboard access is denied", async () => {
    const writeText = vi.fn().mockRejectedValue(new Error("denied"));
    stubClipboard(writeText);
    renderPage();
    await loaded();
    clickButton("Copy CSV");
    await vi.waitFor(() => {
      flush();
      const area = container?.querySelector<HTMLTextAreaElement>(
        'textarea[aria-label="CSV text"]',
      );
      expect(area?.value).toContain("Draft Title");
    });
    expect(text()).not.toContain("CSV copied to clipboard");
  });

  it("opens the rating snapshot modal on player click (one click, SC-004)", async () => {
    renderPage();
    await loaded();
    const rowButton = Array.from(
      container?.querySelectorAll("button") ?? [],
    ).find((b) =>
      b.getAttribute("aria-label")?.includes("View rating snapshot for Good Player"),
    );
    if (!rowButton) throw new Error("Missing player row button");
    rowButton.dispatchEvent(new Event("click", { bubbles: true }));
    flush();
    await vi.waitFor(() => {
      flush();
      expect(text()).toContain("Snapshot Preserved");
    });
    // frozen overall 7.5 in the modal; current 9.9 arrives via fresh fetch
    expect(text()).toContain("Frozen Overall: 7.5");
    await vi.waitFor(() => {
      flush();
      expect(text()).toContain("Current Pool Rating: 9.9");
    });
  });

  describe("matches", () => {
    const withMatch: MatchSession = {
      ...emptySession,
      matches: [
        {
          id: "m1", number: 1, loggedAt: "2026-12-20T19:41:07.120Z", outcome: "a",
          sides: [
            { teamId: "team-1", teamNumber: 1, score: 3, unknownGoals: 3, scorers: [] },
            { teamId: "team-2", teamNumber: 2, score: 1, unknownGoals: 1, scorers: [] },
          ],
        },
      ],
      mostWins: ["team-1"],
      mostLosses: ["team-2"],
    };

    it("loads the match session alongside the draft and shows Matches below the teams", async () => {
      vi.mocked(getMatchSession).mockResolvedValue(withMatch);
      renderPage();
      await loaded();
      expect(getDraftResult).toHaveBeenCalledWith(DRAFT_ID);
      expect(getMatchSession).toHaveBeenCalledWith(DRAFT_ID);
      await vi.waitFor(() => {
        flush();
        expect(text()).toContain("Match 1");
      });
      expect(text()).toContain("Most wins: Team 1");
      const section = container!.querySelector('section[aria-label="Matches"]')!;
      const teamCard = Array.from(container!.querySelectorAll("h3")).find((h) =>
        h.textContent?.includes("TEAM"),
      ) ?? container!.querySelector("h3")!;
      expect(
        teamCard.compareDocumentPosition(section) & Node.DOCUMENT_POSITION_FOLLOWING,
      ).toBeTruthy();
    });

    it("requests the draft and the matches in parallel", async () => {
      let releaseDraft: (value: DraftResult) => void = () => undefined;
      vi.mocked(getDraftResult).mockReturnValue(
        new Promise<DraftResult>((resolve) => {
          releaseDraft = resolve;
        }),
      );
      renderPage();
      expect(getMatchSession).toHaveBeenCalledWith(DRAFT_ID);
      releaseDraft(result);
      await loaded();
    });

    it("replaces the shown session with the one a delete returns", async () => {
      vi.mocked(getMatchSession).mockResolvedValue(withMatch);
      vi.mocked(deleteMatch).mockResolvedValue(emptySession);
      renderPage();
      await vi.waitFor(() => {
        flush();
        expect(text()).toContain("Match 1");
      });
      clickButton("Delete");
      clickButton("Delete match");
      await vi.waitFor(() => {
        flush();
        expect(text()).toContain("No matches logged yet");
      });
      expect(deleteMatch).toHaveBeenCalledWith(DRAFT_ID, "m1");
    });

    it("keeps the draft visible and offers a retry when matches fail to load", async () => {
      vi.mocked(getMatchSession).mockRejectedValueOnce(
        new ApiClientError("Unable to reach the server.", "NETWORK_ERROR", 0),
      );
      renderPage();
      await loaded();
      await vi.waitFor(() => {
        flush();
        expect(text()).toContain("Unable to reach the server.");
      });
      expect(text()).toContain("Good Player");
      vi.mocked(getMatchSession).mockResolvedValue(withMatch);
      clickButton("Retry loading matches");
      await vi.waitFor(() => {
        flush();
        expect(text()).toContain("Match 1");
      });
      expect(text()).not.toContain("Unable to reach the server.");
    });
  });
});
