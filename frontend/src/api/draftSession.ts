// Session-scoped Draft Builder state (feature 003, research R7/R8).
//
// Module-level signals live for the app session: they survive route changes
// and reset on a fresh load, so no players are selected on load (FR-002/003)
// and an unsaved preview is discarded on reload (FR-017b). Nothing here is
// persisted.

import { createSignal } from "solid-js";
import type { DraftPreview, DraftResult } from "../types";

const [selectedIds, setSelectedIds] = createSignal<ReadonlySet<string>>(
  new Set(),
);
const [preview, setPreviewSignal] = createSignal<DraftPreview | null>(null);
const [savedDraft, setSavedDraft] = createSignal<DraftResult | null>(null);

export { selectedIds, preview, savedDraft, setSavedDraft };

export function isSelected(playerId: string): boolean {
  return selectedIds().has(playerId);
}

// Functional updates build on the pending value, so several toggles in one
// batch are all kept.
export function togglePlayer(playerId: string): void {
  setSelectedIds((current) => {
    const next = new Set(current);
    if (next.has(playerId)) {
      next.delete(playerId);
    } else {
      next.add(playerId);
    }
    return next;
  });
}

export function selectAll(playerIds: readonly string[]): void {
  setSelectedIds(new Set(playerIds));
}

export function clearSelection(): void {
  setSelectedIds(new Set<string>());
}

/** Shows a new preview, discarding the previous one and its saved state. */
export function setPreview(next: DraftPreview | null): void {
  setPreviewSignal(next);
  setSavedDraft(null);
}

/** Test helper: restores the fresh-load state. */
export function resetDraftSession(): void {
  clearSelection();
  setPreview(null);
}
