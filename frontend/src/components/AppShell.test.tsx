// @vitest-environment happy-dom

import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { render } from "@solidjs/web";
import { createSignal, flush } from "solid-js";
import AppShell from "./AppShell";
import * as storeMock from "../api/store";
import { resetAuthForTest, setAuthStateForTest } from "../api/auth";
import { setAttendanceForTest } from "../api/attendance";
import type { DraftHistoryEntry, Player } from "../types";

vi.mock("@solidjs/router", async (importOriginal) => {
  const actual = await importOriginal<typeof import("@solidjs/router")>();
  const [pathname, setPathname] = createSignal("/");
  return {
    ...actual,
    useLocation: () => ({
      get pathname() {
        return pathname();
      },
    }),
    useNavigate: () => () => undefined,
    setMockPathname: setPathname,
  };
});

vi.mock("../api/store", () => {
  const [players, setPlayers] = createSignal<Player[] | null>(null);
  const [drafts, setDrafts] = createSignal<DraftHistoryEntry[] | null>(null);

  const playerBadgeLabel = (): string => {
    const list = players();
    if (list === null) return "—";
    if (list.length === 0) return "0 Players";
    if (list.length === 1) return "1 Player";
    return `${list.length} Players`;
  };

  const draftBadgeLabel = (): string => {
    const list = drafts();
    if (list === null) return "—";
    if (list.length === 0) return "0 Saved Drafts";
    if (list.length === 1) return "1 Saved Draft";
    return `${list.length} Saved Drafts`;
  };

  const newestDraftDate = (): string | null => {
    const list = drafts();
    if (list === null || list.length === 0) return null;
    return list[0].createdAt;
  };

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
    playerBadgeLabel,
    draftBadgeLabel,
    newestDraftDate,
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

const routerMock = (await import("@solidjs/router")) as unknown as {
  setMockPathname: (path: string) => void;
};
const routerState = {
  set pathname(path: string) {
    routerMock.setMockPathname(path);
  },
};

const setStore = (storeMock as unknown as MockStoreShape).setStore;

const attributes = {
  strength: 5,
  speed: 5,
  stamina: 5,
  dribble: 5,
  shooting: 5,
  passing: 5,
  intelligence: 5,
  defence: 5,
  goalkeeper: 5,
};

function player(id: string): Player {
  return { id, name: `Player ${id}`, attributes, overall: 6.1 };
}

function draftEntry(id: string, createdAt: string): DraftHistoryEntry {
  return { id, createdAt, teamCount: 2, teams: [] };
}

let dispose: (() => void) | undefined;
let container: HTMLDivElement | undefined;

function renderShell() {
  container = document.createElement("div");
  document.body.append(container);
  dispose = render(() => <AppShell />, container);
  flush();
}

function link(href: string): HTMLAnchorElement | null {
  return container?.querySelector<HTMLAnchorElement>(`a[href="${href}"]`) ?? null;
}

beforeEach(() => {
  routerState.pathname = "/";
  setStore({ players: null, drafts: null });
  resetAuthForTest();
  setAttendanceForTest(null);
});

afterEach(() => {
  dispose?.();
  dispose = undefined;
  container?.remove();
  container = undefined;
  vi.clearAllMocks();
});

describe("brand and context pills", () => {
  it("renders the PITCHDRAFT wordmark and the feature branch and organizer pills", () => {
    renderShell();
    const text = container?.textContent ?? "";
    expect(text).toContain("PITCHDRAFT");
    expect(text).toContain("Feature branch: 002-screenshot-ui-redesign");
    expect(text).toContain("Single Organizer (No Login Required)");
  });

  it("shows the newest saved draft date formatted as UTC YYYY-MM-DD", () => {
    setStore({
      drafts: [
        draftEntry("newest", "2026-12-15T23:30:00.000Z"),
        draftEntry("older", "2026-12-10T08:00:00.000Z"),
      ],
    });
    renderShell();
    expect(container?.textContent).toContain("DRAFT: 2026-12-15");
    expect(container?.textContent).not.toContain("DRAFT: 2026-12-10");
  });

  it('shows "DRAFT: No saved drafts" when history is loaded and empty', () => {
    setStore({ drafts: [] });
    renderShell();
    expect(container?.textContent).toContain("DRAFT: No saved drafts");
  });

  it('shows "DRAFT: —" before drafts have loaded', () => {
    setStore({ drafts: null });
    renderShell();
    expect(container?.textContent).toContain("DRAFT: —");
    expect(container?.textContent).not.toContain("DRAFT: No saved drafts");
  });
  it("shows Read-Only Viewer or Admin Access pill when restricted", () => {
    setAuthStateForTest({
      role: "viewer",
      restricted: true,
      canManage: false,
      canToggleAttendance: true,
    });
    renderShell();
    expect(container?.textContent).toContain("Read-Only Viewer");

    setAuthStateForTest({
      role: "admin",
      restricted: true,
      canManage: true,
      canToggleAttendance: true,
    });
    flush();
    expect(container?.textContent).toContain("Admin Access");
  });
});

describe("tab navigation", () => {
  it("renders the four tabs with labels", () => {
    renderShell();
    const text = container?.textContent ?? "";
    expect(text).toContain("Player Pool");
    expect(text).toContain("Attendance");
    expect(text).toContain("Draft Builder");
    expect(text).toContain("Draft History");
  });

  it("marks Player Pool active on /", () => {
    renderShell();
    expect(link("/")?.classList.contains("text-accent-mint")).toBe(true);
    expect(link("/")?.classList.contains("border-accent-mint")).toBe(true);
    expect(link("/generate")?.classList.contains("text-text-secondary")).toBe(true);
    expect(link("/history")?.classList.contains("text-text-secondary")).toBe(true);
  });

  it("marks Draft Builder active on /generate", () => {
    routerState.pathname = "/generate";
    renderShell();
    expect(link("/generate")?.classList.contains("text-accent-mint")).toBe(true);
    expect(link("/")?.classList.contains("text-text-secondary")).toBe(true);
  });

  it("marks Draft History active on /history", () => {
    routerState.pathname = "/history";
    renderShell();
    expect(link("/history")?.classList.contains("text-accent-mint")).toBe(true);
    expect(link("/")?.classList.contains("text-text-secondary")).toBe(true);
  });

  it("marks Draft History active on /drafts/:id", () => {
    routerState.pathname = "/drafts/abc";
    renderShell();
    expect(link("/history")?.classList.contains("text-accent-mint")).toBe(true);
    expect(link("/")?.classList.contains("text-text-secondary")).toBe(true);
  });
});

describe("tab navigation reactivity", () => {
  it("moves the active underline when the route changes with the shell mounted", () => {
    renderShell();
    expect(link("/")?.classList.contains("border-accent-mint")).toBe(true);
    routerState.pathname = "/generate";
    flush();
    expect(link("/generate")?.classList.contains("border-accent-mint")).toBe(true);
    expect(link("/")?.classList.contains("border-accent-mint")).toBe(false);
    routerState.pathname = "/drafts/abc";
    flush();
    expect(link("/history")?.classList.contains("border-accent-mint")).toBe(true);
    expect(link("/generate")?.classList.contains("border-accent-mint")).toBe(false);
  });
});

describe("count badges", () => {
  it("shows player count grammar on Player Pool and Draft Builder", () => {
    setStore({ players: [player("p1")] });
    renderShell();
    expect(container?.textContent).toContain("1 Player");
    setStore({ players: [player("p1"), player("p2")] });
    flush();
    expect(container?.textContent).toContain("2 Players");
    expect(container?.textContent).not.toContain("1 Player");
  });

  it("shows saved draft count grammar on Draft History", () => {
    setStore({ drafts: [draftEntry("d1", "2026-12-14T12:00:00.000Z")] });
    renderShell();
    expect(link("/history")?.textContent).toContain("1 Saved Draft");
    expect(link("/")?.textContent).not.toContain("1 Saved Draft");
  });

  it("shows zero counts for loaded empty collections", () => {
    setStore({ players: [], drafts: [] });
    renderShell();
    expect(container?.textContent).toContain("0 Players");
    expect(container?.textContent).toContain("0 Saved Drafts");
  });

  it("shows em dash badges before collections load", () => {
    setStore({ players: null, drafts: null });
    renderShell();
    expect(link("/")?.textContent).toContain("—");
    expect(link("/history")?.textContent).toContain("—");
  });

  it("updates badges reactively without reloading", () => {
    setStore({ players: [], drafts: [] });
    renderShell();
    expect(container?.textContent).toContain("0 Players");
    expect(container?.textContent).toContain("0 Saved Drafts");
    setStore({
      players: [player("p1"), player("p2"), player("p3")],
      drafts: [draftEntry("d1", "2026-12-14T12:00:00.000Z")],
    });
    flush();
    expect(container?.textContent).toContain("3 Players");
    expect(container?.textContent).toContain("1 Saved Draft");
  });
});

describe("bottom tab bar", () => {
  function bottomNav(): HTMLElement | null {
    return (
      Array.from(
        container?.querySelectorAll<HTMLElement>(
          'nav[aria-label="Primary navigation"]',
        ) ?? [],
      ).find((nav) => nav.classList.contains("bottom-tab-bar")) ?? null
    );
  }

  it("holds four short-labelled links", () => {
    renderShell();
    const links = Array.from(bottomNav()?.querySelectorAll("a") ?? []);
    expect(links.map((a) => a.getAttribute("href"))).toEqual([
      "/",
      "/attendance",
      "/generate",
      "/history",
    ]);
    expect(links.map((a) => a.textContent?.trim())).toEqual([
      "Players",
      "Attend",
      "Builder",
      "History",
    ]);
  });

  it("marks the current route with aria-current", () => {
    routerState.pathname = "/generate";
    renderShell();
    const current = Array.from(bottomNav()?.querySelectorAll("a") ?? []).filter(
      (a) => a.getAttribute("aria-current") === "page",
    );
    expect(current.map((a) => a.getAttribute("href"))).toEqual(["/generate"]);
  });

  it("keeps History current on a draft result route", () => {
    routerState.pathname = "/drafts/abc";
    renderShell();
    const history = bottomNav()?.querySelector('a[href="/history"]');
    expect(history?.getAttribute("aria-current")).toBe("page");
  });
});

describe("status info toggle", () => {
  function infoButton(): HTMLButtonElement | null {
    return (
      container?.querySelector<HTMLButtonElement>("button[aria-controls]") ??
      null
    );
  }

  it("starts collapsed and toggles the pills container", () => {
    renderShell();
    const button = infoButton();
    expect(button).not.toBeNull();
    expect(button?.getAttribute("aria-label")).toBeTruthy();
    expect(button?.getAttribute("aria-expanded")).toBe("false");
    const pills = container?.querySelector<HTMLElement>(
      `#${button?.getAttribute("aria-controls")}`,
    );
    expect(pills).not.toBeNull();
    expect(pills?.querySelectorAll(".pill")).toHaveLength(3);
    expect(pills?.classList.contains("hidden")).toBe(true);

    button?.click();
    flush();
    expect(button?.getAttribute("aria-expanded")).toBe("true");
    expect(pills?.classList.contains("hidden")).toBe(false);

    button?.click();
    flush();
    expect(button?.getAttribute("aria-expanded")).toBe("false");
    expect(pills?.classList.contains("hidden")).toBe(true);
  });
});
