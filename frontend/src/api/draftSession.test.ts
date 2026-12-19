import { beforeEach, describe, expect, it } from "vitest";
import { flush } from "solid-js";
import {
  clearSelection,
  preview,
  resetDraftSession,
  savedDraft,
  selectAll,
  selectedIds,
  setPreview,
  setSavedDraft,
  togglePlayer,
} from "./draftSession";
import type { DraftPreview, DraftResult } from "../types";

const samplePreview: DraftPreview = {
  teamCount: 2,
  generatedAt: "2026-12-19T18:02:11.402Z",
  balanceGap: 0,
  balanceWithinLimit: true,
  teams: [],
};

beforeEach(() => {
  resetDraftSession();
  flush();
});

describe("draft session", () => {
  it("starts with no players selected and no preview", () => {
    expect(selectedIds().size).toBe(0);
    expect(preview()).toBeNull();
  });

  it("toggles, selects all and clears", () => {
    togglePlayer("a");
    togglePlayer("b");
    flush();
    expect([...selectedIds()]).toEqual(["a", "b"]);
    togglePlayer("a");
    flush();
    expect([...selectedIds()]).toEqual(["b"]);
    selectAll(["a", "b", "c"]);
    flush();
    expect(selectedIds().size).toBe(3);
    clearSelection();
    flush();
    expect(selectedIds().size).toBe(0);
  });

  it("discards the saved state when a new preview replaces the old one", () => {
    setPreview(samplePreview);
    setSavedDraft({ id: "saved" } as DraftResult);
    flush();
    expect(savedDraft()?.id).toBe("saved");
    setPreview({ ...samplePreview, balanceGap: 0.4 });
    flush();
    expect(savedDraft()).toBeNull();
    expect(preview()?.balanceGap).toBe(0.4);
  });
});
