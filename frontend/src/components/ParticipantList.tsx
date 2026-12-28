import { createMemo, createSignal, For, Show } from "solid-js";
import type { PlayerPresentation } from "../types";

export interface ParticipantListProps {
  /** The whole player pool, in roster order. */
  players: PlayerPresentation[];
  selected: ReadonlySet<string>;
  onToggle: (playerId: string) => void;
  onSelectAll: () => void;
  onClear: () => void;
  presentCount?: number;
  onSelectPresent?: () => void;
  disabled?: boolean;
}

/**
 * Lets the organizer choose which pool players take part in the next draft
 * (FR-001, FR-004–FR-006). Searching filters the visible rows by name only;
 * it never changes the selection.
 */
export default function ParticipantList(props: ParticipantListProps) {
  const [search, setSearch] = createSignal("");

  const selectedCount = createMemo(
    () => props.players.filter((player) => props.selected.has(player.id)).length,
  );

  const visible = createMemo(() => {
    const query = search().trim().toLowerCase();
    return query === ""
      ? props.players
      : props.players.filter((player) => player.searchText.includes(query));
  });

  return (
    <section aria-labelledby="participants-heading" class="mt-5">
      <div class="flex items-center justify-between gap-2">
        <h3
          id="participants-heading"
          class="text-sm font-semibold text-text-primary"
        >
          Players in This Draft
        </h3>
        <p
          class="text-sm text-text-secondary"
          aria-live="polite"
          data-testid="selected-count"
        >
          {selectedCount()} of {props.players.length} selected
        </p>
      </div>

      <Show
        when={props.players.length > 0}
        fallback={
          <p class="mt-2 text-sm text-text-muted">
            No players in the pool yet. Add players on the Players page.
          </p>
        }
      >
        <div class="mt-2 flex flex-wrap items-center gap-2">
          <input
            type="search"
            placeholder="Search players..."
            aria-label="Search participants"
            value={search()}
            onInput={(event) => setSearch(event.currentTarget.value)}
            class="min-w-0 flex-1 rounded-lg border border-border-subtle bg-surface-inset px-3 py-1.5 text-sm text-text-primary placeholder:text-text-muted focus:border-accent-mint focus:outline-none"
          />
          <Show when={props.onSelectPresent && (props.presentCount ?? 0) > 0}>
            <button
              type="button"
              onClick={() => props.onSelectPresent?.()}
              disabled={props.disabled}
              class="rounded-lg border border-accent-mint px-2.5 py-1.5 text-xs font-medium text-accent-mint hover:bg-accent-soft disabled:opacity-50"
            >
              Use present ({props.presentCount})
            </button>
          </Show>
          <button
            type="button"
            onClick={() => props.onSelectAll()}
            disabled={props.disabled || selectedCount() === props.players.length}
            class="rounded-lg border border-border-strong px-2.5 py-1.5 text-xs text-text-secondary hover:text-text-primary disabled:opacity-50"
          >
            Select all
          </button>
          <button
            type="button"
            onClick={() => props.onClear()}
            disabled={props.disabled || selectedCount() === 0}
            class="rounded-lg border border-border-strong px-2.5 py-1.5 text-xs text-text-secondary hover:text-text-primary disabled:opacity-50"
          >
            Clear selection
          </button>
        </div>

        <ul class="mt-2 max-h-72 overflow-y-auto rounded-lg border border-border-subtle">
          <For each={visible()}>
            {(player) => (
              <li class="border-b border-border-subtle last:border-b-0">
                <label class="flex cursor-pointer items-center gap-3 px-3 py-1.5 text-sm hover:bg-surface-inset pointer-coarse:min-h-11">
                  <input
                    type="checkbox"
                    data-player-id={player.id}
                    checked={props.selected.has(player.id)}
                    disabled={props.disabled}
                    onChange={() => props.onToggle(player.id)}
                    class="accent-accent-mint"
                  />
                  <span class="min-w-0 flex-1 truncate text-text-primary" title={player.name}>
                    {player.name}
                  </span>
                  <span class="text-xs text-text-muted">{player.displayId}</span>
                  <span class="w-8 text-right tabular-nums text-text-secondary">
                    {player.overall.toFixed(1)}
                  </span>
                </label>
              </li>
            )}
          </For>
        </ul>
        <Show when={visible().length === 0}>
          <p class="mt-2 text-sm text-text-muted">No players match your search.</p>
        </Show>
      </Show>
    </section>
  );
}
