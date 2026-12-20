import { Show, createEffect } from "solid-js";
import type { JSX } from "@solidjs/web";

const FOCUSABLE_SELECTOR =
  'button:not([disabled]), [href], input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])';

const HISTORY_MARKER = "pitchdraftSheet";

export interface BottomSheetProps {
  open: boolean;
  onClose: () => void;
  /** Accessible name of the dialog. */
  label: string;
  children?: JSX.Element;
}

interface SheetProps {
  onClose: () => void;
  label: string;
  children?: JSX.Element;
}

function Sheet(props: SheetProps) {
  let panelRef: HTMLDivElement | undefined;
  let closeRef: HTMLButtonElement | undefined;

  const handleKeyDown = (event: KeyboardEvent): void => {
    if (event.key !== "Tab" || panelRef === undefined) {
      return;
    }
    const focusables = Array.from(
      panelRef.querySelectorAll<HTMLElement>(FOCUSABLE_SELECTOR),
    );
    if (focusables.length === 0) {
      return;
    }
    const first = focusables[0]!;
    const last = focusables[focusables.length - 1]!;
    const active = document.activeElement;
    const inside = active !== null && panelRef.contains(active);
    if (event.shiftKey && (!inside || active === first)) {
      event.preventDefault();
      last.focus();
    } else if (!event.shiftKey && (!inside || active === last)) {
      event.preventDefault();
      first.focus();
    }
  };

  // Run-once setup; the returned cleanup runs when the sheet unmounts.
  createEffect(
    () => true,
    () => {
      const previousFocus =
        document.activeElement instanceof HTMLElement
          ? document.activeElement
          : null;
      const html = document.documentElement;
      const previousOverflow = html.style.overflow;
      html.style.overflow = "hidden";

      // One history entry per open sheet, so Back closes the sheet instead of
      // leaving the page. Every close path consumes that entry exactly once:
      // a popstate means the browser already did; any other close lets the
      // cleanup below call history.back().
      history.pushState({ [HISTORY_MARKER]: true }, "");
      let entryPending = true;
      const onPopState = (): void => {
        entryPending = false;
        props.onClose();
      };
      const onDocumentKeyDown = (event: KeyboardEvent): void => {
        if (event.key === "Escape") {
          event.preventDefault();
          props.onClose();
        }
      };
      window.addEventListener("popstate", onPopState);
      document.addEventListener("keydown", onDocumentKeyDown);

      closeRef?.focus();

      return () => {
        window.removeEventListener("popstate", onPopState);
        document.removeEventListener("keydown", onDocumentKeyDown);
        html.style.overflow = previousOverflow;
        if (entryPending) {
          entryPending = false;
          const state = history.state as Record<string, unknown> | null;
          if (state !== null && state[HISTORY_MARKER] === true) {
            history.back();
          }
        }
        if (previousFocus !== null && previousFocus.isConnected) {
          previousFocus.focus();
        }
      };
    },
  );

  return (
    <div class="no-print fixed inset-0 z-50" onKeyDown={handleKeyDown}>
      <div
        data-testid="sheet-backdrop"
        class="absolute inset-0 bg-black/60"
        aria-hidden="true"
        onClick={() => props.onClose()}
      />
      <div
        ref={panelRef}
        role="dialog"
        aria-modal="true"
        aria-label={props.label}
        class="sheet-panel absolute inset-x-0 bottom-0 max-h-[85dvh] overflow-y-auto rounded-t-xl border-t border-border-subtle bg-surface-base pb-[env(safe-area-inset-bottom)] shadow-xl"
      >
        <div class="sticky top-0 z-10 flex items-center justify-between gap-3 border-b border-border-subtle bg-surface-base px-4 py-2">
          <h2 class="text-base font-semibold text-text-primary">
            {props.label}
          </h2>
          <button
            ref={closeRef}
            type="button"
            aria-label="Close"
            class="tap-icon text-text-secondary hover:text-text-primary"
            onClick={() => props.onClose()}
          >
            ×
          </button>
        </div>
        <div class="flex flex-col gap-3 p-4">{props.children}</div>
      </div>
    </div>
  );
}

/** Phone-only modal sheet anchored to the bottom of the viewport. */
export default function BottomSheet(props: BottomSheetProps) {
  return (
    <Show when={props.open}>
      <Sheet onClose={() => props.onClose()} label={props.label}>
        {props.children}
      </Sheet>
    </Show>
  );
}
