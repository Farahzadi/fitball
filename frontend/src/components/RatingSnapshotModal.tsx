import { For, Show, createEffect, createMemo, createSignal } from "solid-js";
import { listPlayers } from "../api/client";
import { formatUtcDisplay } from "../presentation/drafts";
import {
  ATTRIBUTE_META,
  TOTAL_WEIGHT,
  roundHalfUp,
  weightedSum,
} from "../presentation/players";
import type { CurrentRatingState, Player, SnapshotPlayer } from "../types";

// data-model.md RatingSnapshotComparison: frozen snapshot overall/attributes
// versus a fresh GET /players current overall only; no edit-history timeline.
const FOCUSABLE_SELECTOR =
  'button:not([disabled]), [href], input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])';

export interface RatingSnapshotModalProps {
  snapshot: SnapshotPlayer;
  title: string;
  savedAt: string;
  onClose: () => void;
}

export default function RatingSnapshotModal(props: RatingSnapshotModalProps) {
  const [currentState, setCurrentState] = createSignal<CurrentRatingState>({
    status: "loading",
  });

  let panelRef: HTMLDivElement | undefined;
  let closeButtonRef: HTMLButtonElement | undefined;
  let restoreTarget: HTMLElement | null = null;
  let previousOverflow = "";

  const lookupCurrent = async (): Promise<void> => {
    setCurrentState({ status: "loading" });
    try {
      const players = await listPlayers();
      const current = players.find(
        (player) => player.id === props.snapshot.playerId,
      );
      if (!current) {
        setCurrentState({ status: "unavailable" });
        return;
      }
      setCurrentState({ status: "loaded", current });
    } catch {
      // Frozen content remains intact; never fabricate a current value.
      setCurrentState({ status: "unavailable" });
    }
  };

  const handleDocumentKeydown = (event: KeyboardEvent): void => {
    if (event.key === "Escape") {
      event.preventDefault();
      props.onClose();
    }
  };

  const handlePanelKeydown = (event: KeyboardEvent): void => {
    if (event.key !== "Tab") {
      return;
    }
    const panel = panelRef;
    if (!panel) {
      return;
    }
    const focusable = Array.from(
      panel.querySelectorAll<HTMLElement>(FOCUSABLE_SELECTOR),
    );
    if (focusable.length === 0) {
      return;
    }
    const first = focusable[0]!;
    const last = focusable[focusable.length - 1]!;
    const active = document.activeElement;
    if (event.shiftKey && (active === first || !panel.contains(active))) {
      event.preventDefault();
      last.focus();
    } else if (!event.shiftKey && (active === last || !panel.contains(active))) {
      event.preventDefault();
      first.focus();
    }
  };

  const handlePrint = (): void => {
    // research.md §14: printing is best-effort; cancelling changes no state.
    if (!props.snapshot) {
      return;
    }
    try {
      window.print();
    } catch {
      // Ignore print failures; the dialog remains usable.
    }
  };

  // Solid 2.0 lifecycle: onMount no longer exists. A run-once effect replaces
  // the onMount + onCleanup pairing — setup runs after the first flush, and
  // the returned cleanup runs on owner disposal.
  createEffect(
    () => true,
    () => {
      const active = document.activeElement;
      restoreTarget = active instanceof HTMLElement ? active : null;
      previousOverflow = document.body.style.overflow;
      document.body.style.overflow = "hidden";
      document.addEventListener("keydown", handleDocumentKeydown);
      closeButtonRef?.focus();
      void lookupCurrent();
      return () => {
        document.removeEventListener("keydown", handleDocumentKeydown);
        document.body.style.overflow = previousOverflow;
        if (restoreTarget && restoreTarget.isConnected) {
          restoreTarget.focus();
        }
      };
    },
  );

  const loadedCurrent = (): Player | null => {
    const state = currentState();
    return state.status === "loaded" ? state.current : null;
  };

  const weightedTotal = createMemo(() =>
    weightedSum(props.snapshot.attributes),
  );
  const formulaParts = createMemo(() =>
    ATTRIBUTE_META.map(
      (meta) => `${props.snapshot.attributes[meta.key]}×${meta.weight}`,
    ).join(" + "),
  );

  return (
    <div class="print-modal fixed inset-0 z-50 flex items-center justify-center bg-black/60 p-4">
      <div
        ref={panelRef}
        role="dialog"
        aria-modal="true"
        aria-labelledby="rating-snapshot-modal-title"
        onKeyDown={handlePanelKeydown}
        class="flex max-h-[calc(100dvh-2rem)] w-full max-w-2xl flex-col gap-5 overflow-y-auto rounded-xl border border-border-subtle bg-surface-card p-4 shadow-xl sm:p-6 print:max-h-none print:overflow-visible print:p-6"
      >
        <header class="flex flex-col gap-1">
          <h2
            id="rating-snapshot-modal-title"
            class="text-lg font-semibold text-text-primary"
          >
            {props.title}
          </h2>
          <p class="text-xs text-text-muted">
            Saved at {formatUtcDisplay(props.savedAt)}
          </p>
          <p class="text-sm text-text-secondary">
            Player: {props.snapshot.name}
          </p>
        </header>

        <section aria-label="Frozen snapshot" class="flex flex-col gap-3">
          <h3 class="text-base font-semibold text-text-primary">
            Frozen Overall: {props.snapshot.overall.toFixed(1)}
          </h3>
          <div class="grid grid-cols-2 gap-2 sm:grid-cols-3 print:grid-cols-3">
            <For each={ATTRIBUTE_META}>
              {(meta) => (
                <div class="flex flex-col gap-1 rounded-md border border-border-subtle bg-surface-inset p-2">
                  <span class="text-xs text-text-muted">{meta.label}</span>
                  <span class="text-base font-semibold text-text-primary">
                    {props.snapshot.attributes[meta.key]}
                  </span>
                  <span class="pill self-start">Weight: {meta.weight}</span>
                </div>
              )}
            </For>
          </div>
          <p class="text-xs text-text-secondary">
            {formulaParts()} = {weightedTotal()} ÷ {TOTAL_WEIGHT} ={" "}
            {props.snapshot.overall.toFixed(1)}
          </p>
          <p class="rounded-md bg-success-bg px-3 py-2 text-sm font-medium text-rating-good">
            Snapshot Preserved
          </p>
        </section>

        <section aria-label="Current pool rating" class="flex flex-col gap-3">
          <Show when={currentState().status === "loading"}>
            <p class="text-sm text-text-muted">Loading current pool rating…</p>
          </Show>
          <Show when={loadedCurrent()} keyed>
            {(player) => (
              <p class="text-sm text-text-primary">
                Current Pool Rating: {roundHalfUp(player.overall, 1).toFixed(1)}
              </p>
            )}
          </Show>
          <Show when={currentState().status === "unavailable"}>
            <div class="flex items-center justify-between gap-3 rounded-md border border-border-subtle bg-surface-inset px-3 py-2">
              <p class="text-sm text-text-secondary">
                Current pool rating unavailable
              </p>
              <button
                type="button"
                class="rounded-md bg-accent-soft px-3 py-1.5 text-sm font-medium text-accent-soft-text"
                onClick={() => void lookupCurrent()}
              >
                Retry
              </button>
            </div>
          </Show>
        </section>

        <p class="rounded-md bg-warning-bg px-3 py-2 text-sm text-warning-text">
          This historical draft stays locked. Future drafts use the player's
          current rating.
        </p>

        <footer class="no-print sticky bottom-0 -mb-4 flex justify-end gap-3 bg-surface-card py-2 sm:-mb-6">
          <button
            ref={closeButtonRef}
            type="button"
            class="rounded-md border border-border-strong px-4 py-2 text-sm font-medium text-text-primary"
            onClick={() => props.onClose()}
          >
            Close
          </button>
          <button
            type="button"
            class="rounded-md bg-accent-soft px-4 py-2 text-sm font-medium text-accent-soft-text"
            onClick={handlePrint}
          >
            Print Historical Card
          </button>
        </footer>
      </div>
    </div>
  );
}
