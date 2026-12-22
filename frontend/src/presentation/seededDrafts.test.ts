import { describe, expect, it } from "vitest";
import type { Attributes, DraftPreview, DraftResult, SnapshotPlayer } from "../types";
import {
  draftSeedLabels,
  previewAsDraftResult,
  previewFilenameStemOf,
  remainderTeamNumbers,
  saveRequestOf,
} from "./drafts";

const attrs: Attributes = {
  strength: 5, speed: 5, stamina: 5, dribble: 5, shooting: 5,
  passing: 5, intelligence: 5, defence: 5, goalkeeper: 5,
};

function player(id: string, overall: number, seed?: number | null): SnapshotPlayer {
  return { playerId: id, name: id, attributes: attrs, overall, seed };
}

// 5 players, 2 teams: seeds {a,b}, {c,d}, remainder e. The tied players b
// and c straddle the seed boundary; the random draw put c in seed 1.
const preview: DraftPreview = {
  teamCount: 2,
  generatedAt: "2026-12-19T18:02:11.402Z",
  balanceGap: 0,
  balanceWithinLimit: true,
  teams: [
    { number: 1, totalStrength: 20, players: [player("a", 9, 1), player("b", 7, 2)] },
    { number: 2, totalStrength: 19, players: [player("c", 7, 1), player("d", 6, 2), player("e", 4, 0)] },
  ],
};

describe("draftSeedLabels", () => {
  it("uses stored seeds, so random tie order is labeled as drafted", () => {
    const labels = draftSeedLabels(previewAsDraftResult(preview));
    expect(labels.get("c")).toBe("Seed 1");
    expect(labels.get("b")).toBe("Seed 2");
    expect(labels.get("e")).toBe("Remainder");
  });

  it("derives labels for legacy drafts without seeds", () => {
    const legacy: DraftResult = {
      id: "legacy",
      createdAt: "2026-12-14T12:00:00.000Z",
      teamCount: 2,
      teams: [
        { id: "t1", number: 1, totalStrength: 0, players: [player("a", 9, null), player("c", 7, null)] },
        { id: "t2", number: 2, totalStrength: 0, players: [player("b", 7), player("d", 6), player("e", 4)] },
      ],
    };
    const labels = draftSeedLabels(legacy);
    expect(labels.get("a")).toBe("Seed 1");
    expect(labels.get("b")).toBe("Seed 1");
    expect(labels.get("c")).toBe("Seed 2");
    expect(labels.get("e")).toBe("Remainder");
  });
});

describe("preview helpers", () => {
  it("finds the teams that actually received a remainder player", () => {
    expect(remainderTeamNumbers(previewAsDraftResult(preview))).toEqual([2]);
  });

  it("shapes a preview like a result without changing teams", () => {
    const result = previewAsDraftResult(preview);
    expect(result.createdAt).toBe(preview.generatedAt);
    expect(result.teams.map((team) => team.players.map((p) => p.playerId))).toEqual([
      ["a", "b"],
      ["c", "d", "e"],
    ]);
  });

  it("builds the save request from exactly the shown teams", () => {
    expect(saveRequestOf(preview)).toEqual({
      teamCount: 2,
      teams: [
        { number: 1, players: [
          { playerId: "a", seed: 1, attributes: attrs },
          { playerId: "b", seed: 2, attributes: attrs },
        ] },
        { number: 2, players: [
          { playerId: "c", seed: 1, attributes: attrs },
          { playerId: "d", seed: 2, attributes: attrs },
          { playerId: "e", seed: 0, attributes: attrs },
        ] },
      ],
    });
  });

  it("names preview exports after the generation time", () => {
    expect(previewFilenameStemOf(preview.generatedAt)).toBe("pitchdraft-preview-20261219-180211");
  });
});
