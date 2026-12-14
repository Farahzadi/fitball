// @vitest-environment happy-dom

import { afterEach, expect, it, vi } from "vitest";
import { render } from "@solidjs/web";
import { flush } from "solid-js";
import DraftResultPage from "./DraftResultPage";
import { getDraftResult } from "../api/client";
import type { DraftResult } from "../types";

vi.mock("@solidjs/router", () => ({ useParams: () => ({ draftId: "54d9c44b-b3a9-4386-9ae6-01db6b7a1db9" }) }));
vi.mock("../api/client", async (importOriginal) => ({
  ...(await importOriginal<typeof import("../api/client")>()),
  getDraftResult: vi.fn(),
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

it("opens immutable full nine-attribute snapshots rather than current player values", async () => {
  const result: DraftResult = {
    id: "54d9c44b-b3a9-4386-9ae6-01db6b7a1db9",
    createdAt: "2026-12-14T12:34:56.123Z",
    teamCount: 2,
    teams: [{
      id: "team", number: 1, totalStrength: 1400,
      players: [{
        playerId: "player", name: "Historical name", overall: 1400,
        attributes: { strength: 1, speed: 2, stamina: 3, dribble: 4, shooting: 5, passing: 6, intelligence: 7, defence: 8, goalkeeper: 9 },
      }],
    }],
  };
  vi.mocked(getDraftResult).mockResolvedValue(result);
  container = document.createElement("div");
  document.body.append(container);
  dispose = render(() => <DraftResultPage />, container);
  flush();
  await vi.waitFor(() => {
    flush();
    expect(container?.textContent).toContain("Historical name");
  });
  expect(getDraftResult).toHaveBeenCalledWith(result.id);
  expect(container?.textContent).not.toContain("Edited current name");
  expect(container?.textContent).toContain("Goalkeeper9");
  expect(container?.textContent).toContain("Overall: 1400");
  expect(container?.textContent).toContain("Total strength: 1400");
});
