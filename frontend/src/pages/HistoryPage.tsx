import {
  createEffect,
  createMemo,
  createSignal,
  For,
  Show,
} from "solid-js";
import { getDraftResult } from "../api/client";
import {
  drafts,
  draftsStatus,
  draftsWarning,
  players,
  refreshDrafts,
  refreshPlayers,
} from "../api/store";
import BottomSheet from "../components/BottomSheet";
import HistoryCard from "../components/HistoryCard";
import QuickView from "../components/QuickView";
import {
  buildDraftPresentation,
  buildDraftPresentations,
} from "../presentation/drafts";
import {
  clipboardCsvText,
  downloadDraftCsv,
} from "../presentation/export";
import { draftSeedLabels } from "../presentation/drafts";
import { buildPlayerPresentations } from "../presentation/players";
import { useMediaQuery } from "../lib/media";
import type { DraftResult } from "../types";

export default function HistoryPage() {
  const [selectedId, setSelectedId] = createSignal<string | null>(null);
  const [exportError, setExportError] = createSignal<string | null>(null);
  const [copyStatus, setCopyStatus] = createSignal<string | null>(null);
  const [copyFallback, setCopyFallback] = createSignal<string | null>(null);
  const [copyPending, setCopyPending] = createSignal(false);
  const [sheetOpen, setSheetOpen] = createSignal(false);
  const isDesktop = useMediaQuery("(min-width: 1024px)");

  // The inline panel replaces the sheet once the viewport is wide enough.
  createEffect(
    () => isDesktop(),
    (desktop) => {
      if (desktop) {
        setSheetOpen(false);
      }
    },
  );

  createEffect(
    () => true,
    () => {
      if (drafts() === null) {
        void refreshDrafts();
      }
      if (players() === null) {
        void refreshPlayers();
      }
    },
  );

  const displayIdFor = createMemo(() => {
    const byId = new Map(
      buildPlayerPresentations(players() ?? []).map((presentation) => [
        presentation.id,
        presentation.displayId,
      ]),
    );
    return (playerId: string) => byId.get(playerId) ?? "";
  });

  const presentations = createMemo(() =>
    buildDraftPresentations(drafts() ?? [], displayIdFor()),
  );

  // Newest selected by default; selection preserved across refreshes while
  // the UUID still exists, otherwise falls back to the newest entry.
  createEffect(
    () => presentations(),
    (list) => {
      const current = selectedId();
      if (!list.some((entry) => entry.id === current)) {
        setSelectedId(list[0]?.id ?? null);
      }
    },
  );

  const selectedDraft = createMemo(
    () =>
      presentations().find((entry) => entry.id === selectedId()) ?? null,
  );

  const loadSelectedResult = async (): Promise<{
    result: DraftResult;
    titleNumber: number;
    isNewest: boolean;
  } | null> => {
    const selected = selectedDraft();
    if (selected === null) {
      return null;
    }
    const result = await getDraftResult(selected.id);
    return {
      result,
      titleNumber: selected.titleNumber,
      isNewest: selected.title.includes("Current Session"),
    };
  };

  const exportSelected = async () => {
    setExportError(null);
    setCopyStatus(null);
    setCopyFallback(null);
    try {
      const loaded = await loadSelectedResult();
      if (loaded === null) {
        return;
      }
      const presentation = buildDraftPresentation(
        loaded.result,
        loaded.titleNumber,
        loaded.isNewest,
        displayIdFor(),
      );
      const labels = draftSeedLabels(loaded.result);
      downloadDraftCsv(presentation, {
        playerRowFor: (_teamNumber, player) => ({
          displayId: displayIdFor()(player.playerId),
          draftSeed: labels.get(player.playerId) ?? "",
        }),
      });
    } catch {
      setExportError("Unable to export the selected draft. Please try again.");
    }
  };

  const copySelected = async () => {
    if (copyPending()) {
      return;
    }
    setExportError(null);
    setCopyStatus(null);
    setCopyFallback(null);
    setCopyPending(true);
    try {
      const loaded = await loadSelectedResult();
      if (loaded === null) {
        return;
      }
      const presentation = buildDraftPresentation(
        loaded.result,
        loaded.titleNumber,
        loaded.isNewest,
        displayIdFor(),
      );
      const labels = draftSeedLabels(loaded.result);
      const text = clipboardCsvText(presentation, {
        playerRowFor: (_teamNumber, player) => ({
          displayId: displayIdFor()(player.playerId),
          draftSeed: labels.get(player.playerId) ?? "",
        }),
      });
      if (navigator.clipboard?.writeText) {
        await navigator.clipboard.writeText(text);
        setCopyStatus("CSV copied to clipboard");
      } else {
        setCopyFallback(text);
      }
    } catch {
      try {
        const loaded = await loadSelectedResult().catch(() => null);
        if (loaded !== null) {
          const presentation = buildDraftPresentation(
            loaded.result,
            loaded.titleNumber,
            loaded.isNewest,
            displayIdFor(),
          );
          const labels = draftSeedLabels(loaded.result);
          setCopyFallback(
            clipboardCsvText(presentation, {
              playerRowFor: (_teamNumber, player) => ({
                displayId: displayIdFor()(player.playerId),
                draftSeed: labels.get(player.playerId) ?? "",
              }),
            }),
          );
          return;
        }
      } catch {
        // fall through to the error below
      }
      setExportError("Unable to copy the selected draft. Please try again.");
    } finally {
      setCopyPending(false);
    }
  };

  const QuickViewActions = () => (
    <>
      <div class="flex flex-wrap gap-2">
        <button
          type="button"
          disabled={selectedDraft() === null || copyPending()}
          onClick={() => void exportSelected()}
          class="rounded-lg border border-border-strong px-3 py-1.5 text-sm text-text-secondary hover:text-text-primary disabled:opacity-50"
        >
          Export CSV
        </button>
        <button
          type="button"
          disabled={selectedDraft() === null || copyPending()}
          onClick={() => void copySelected()}
          class="rounded-lg border border-border-strong px-3 py-1.5 text-sm text-text-secondary hover:text-text-primary disabled:opacity-50"
        >
          {copyPending() ? "Copying…" : "Copy CSV"}
        </button>
      </div>
      <Show when={copyStatus()}>
        {(message) => (
          <p role="status" class="text-sm text-rating-good">
            {message()}
          </p>
        )}
      </Show>
      <Show when={exportError()}>
        {(message) => (
          <p role="alert" class="text-sm text-error-text">
            {message()}
          </p>
        )}
      </Show>
      <Show when={copyFallback()}>
        {(csv) => (
          <div class="flex flex-col gap-2 rounded-lg border border-border-subtle bg-surface-card p-3">
            <p class="text-sm text-text-secondary">
              Select CSV Text and copy it manually:
            </p>
            <textarea
              readonly
              aria-label="CSV text"
              value={csv()}
              rows={6}
              class="w-full rounded border border-border-subtle bg-surface-inset px-2 py-1 text-xs text-text-primary"
            />
          </div>
        )}
      </Show>
    </>
  );

  const playerPoolLabel = () => {
    const pool = players();
    return pool === null ? "—" : `${pool.length} Players`;
  };

  return (
    <section class="flex flex-col gap-6">
      <h1 class="text-2xl font-semibold text-text-primary">Draft History</h1>

      <div class="stat-card grid grid-cols-2 gap-4 p-4 md:p-5 lg:grid-cols-4">
        <div>
          <p class="text-sm text-text-secondary">Total Drafts Saved</p>
          <p class="mt-1 text-lg font-semibold md:text-xl text-text-primary">
            {drafts()?.length ?? 0}
          </p>
        </div>
        <div>
          <p class="text-sm text-text-secondary">Last Generated</p>
          <p class="mt-1 text-lg font-semibold md:text-xl text-text-primary">
            {presentations()[0]?.createdDisplay ?? "—"}
          </p>
        </div>
        <div>
          <p class="text-sm text-text-secondary">Active Player Pool</p>
          <p class="mt-1 text-lg font-semibold md:text-xl text-text-primary">
            {playerPoolLabel()}
          </p>
        </div>
        <div>
          <p class="text-sm text-text-secondary">Storage Snapshot Mode</p>
          <p class="mt-1 text-lg font-semibold md:text-xl text-text-primary">
            Immutable Snapshots Active
          </p>
        </div>
      </div>

      <Show when={draftsWarning()}>
        <p
          role="status"
          class="rounded-lg border border-border-subtle bg-surface-card px-4 py-2 text-sm text-text-secondary"
        >
          Unable to refresh draft history. Showing the last loaded drafts.
        </p>
      </Show>

      <Show
        when={drafts() !== null}
        fallback={
          draftsStatus() === "error" ? (
            <p role="alert" class="text-sm text-error-text">
              Unable to load draft history.{" "}
              <button
                type="button"
                class="underline"
                onClick={() => void refreshDrafts()}
              >
                Retry
              </button>
            </p>
          ) : (
            <p class="text-text-secondary">Loading history…</p>
          )
        }
      >
        <Show
          when={presentations().length > 0}
          fallback={
            <div class="flex flex-col gap-3">
              <p class="text-text-secondary">No drafts have been saved.</p>
              <div class="flex gap-2">
                <button
                  type="button"
                  disabled
                  class="rounded-lg border border-border-strong px-3 py-1.5 text-sm text-text-secondary opacity-50"
                >
                  Export CSV
                </button>
                <button
                  type="button"
                  disabled
                  class="rounded-lg border border-border-strong px-3 py-1.5 text-sm text-text-secondary opacity-50"
                >
                  Copy CSV
                </button>
              </div>
            </div>
          }
        >
          <div class="flex flex-col gap-6 lg:flex-row lg:items-start">
            <div class="flex min-w-0 flex-1 flex-col gap-4">
              <For each={presentations()}>
                {(draft) => (
                  <HistoryCard
                    draft={draft}
                    selected={selectedId() === draft.id}
                    onSelect={() => {
                      setSelectedId(draft.id);
                      if (!isDesktop()) {
                        setSheetOpen(true);
                      }
                    }}
                  />
                )}
              </For>
            </div>
            <Show when={isDesktop()}>
              <div class="flex w-96 max-w-full shrink-0 flex-col gap-3">
                <QuickView draft={selectedDraft()} />
                <QuickViewActions />
              </div>
            </Show>
            <BottomSheet
              open={!isDesktop() && sheetOpen()}
              onClose={() => setSheetOpen(false)}
              label="Draft quick view"
            >
              <QuickView draft={selectedDraft()} />
              <QuickViewActions />
            </BottomSheet>
          </div>
        </Show>
      </Show>
    </section>
  );
}
