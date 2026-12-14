// @vitest-environment happy-dom

import { afterEach, expect, it, vi } from "vitest";
import { render } from "@solidjs/web";
import { flush } from "solid-js";
import HistoryPage from "./HistoryPage";
import { listDraftHistory } from "../api/client";
import type { DraftHistoryEntry } from "../types";

vi.mock("../api/client", async (importOriginal) => ({
  ...(await importOriginal<typeof import("../api/client")>()),
  listDraftHistory: vi.fn(),
}));

let dispose: (() => void) | undefined;
let container: HTMLDivElement | undefined;
afterEach(() => {
  dispose?.();
  container?.remove();
  dispose = undefined;
  container = undefined;
  vi.clearAllMocks();
});

it("renders every timestamped result newest first with memberships and totals", async () => {
  const entry = (id: string, createdAt: string, name: string): DraftHistoryEntry => ({
    id, createdAt, teamCount: 2,
    teams: [{ id: `${id}-team`, number: 1, totalStrength: 1400, players: [{ playerId: `${id}-player`, name, overall: 1400 }] }],
  });
  vi.mocked(listDraftHistory).mockResolvedValue([
    entry("newest", "2026-12-14T12:34:56.123Z", "New player"),
    entry("oldest", "2026-12-13T12:34:56.123Z", "Old player"),
  ]);
  container = document.createElement("div");
  document.body.append(container);
  dispose = render(() => <HistoryPage />, container);
  flush();
  await vi.waitFor(() => {
    flush();
    expect(container?.textContent).toContain("New player");
  });
  const text = container?.textContent ?? "";
  expect(text.indexOf("newest")).toBeLessThan(text.indexOf("oldest"));
  expect(text).toContain("2026-12-14T12:34:56.123Z");
  expect(text).toContain("2026-12-13T12:34:56.123Z");
  expect(text).toContain("Total strength: 1400");
  expect(container?.querySelector('a[href="/drafts/newest"]')).not.toBeNull();
});
