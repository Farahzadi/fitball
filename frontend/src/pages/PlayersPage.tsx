import {
  createEffect,
  createMemo,
  createSignal,
  For,
  Show,
} from "solid-js";
import { canManage } from "../api/auth";
import { players, playersWarning, refreshPlayers } from "../api/store";
import PlayerDrawer from "../components/PlayerDrawer";
import {
  ATTRIBUTE_META,
  buildPlayerPresentations,
  computePoolStatistics,
  rosterSeedOptions,
} from "../presentation/players";
import type { Player } from "../types";

type DrawerState =
  | { mode: "create" }
  | { mode: "edit"; player: Player };

const ALL_SEEDS = "all";

export default function PlayersPage() {
  const [search, setSearch] = createSignal("");
  const [seedFilter, setSeedFilter] = createSignal(ALL_SEEDS);
  const [sortOrder, setSortOrder] = createSignal("weighted-desc");
  const [drawer, setDrawer] = createSignal<DrawerState | null>(null);

  createEffect(
    () => true,
    () => {
      if (players() === null) {
        void refreshPlayers();
      }
    },
  );

  const pool = createMemo(() => players() ?? []);
  const presentations = createMemo(() => buildPlayerPresentations(pool()));
  const statistics = createMemo(() => computePoolStatistics(pool()));
  const seedOptions = createMemo(() => rosterSeedOptions(presentations()));

  // Search/filter/sort operate on a decorated copy: PL-### assignments and
  // pool statistics are derived from the full pool and never renumbered.
  const visible = createMemo(() => {
    const query = search().trim().toLowerCase();
    const seed = seedFilter();
    return presentations().filter((presentation) => {
      if (query !== "" && !presentation.searchText.includes(query)) {
        return false;
      }
      if (seed !== ALL_SEEDS && presentation.rosterSeed !== Number(seed)) {
        return false;
      }
      return true;
    });
  });

  const openEdit = (playerId: string) => {
    const player = pool().find((candidate) => candidate.id === playerId);
    if (player) {
      setDrawer({ mode: "edit", player });
    }
  };

  return (
    <section class="flex flex-col gap-6">
      <Show when={playersWarning()}>
        <p
          role="status"
          class="rounded-lg border border-border-subtle bg-surface-card px-4 py-2 text-sm text-text-secondary"
        >
          Unable to refresh players. Showing the last loaded pool.
        </p>
      </Show>

      <div class="stat-card grid grid-cols-2 gap-4 p-5 lg:grid-cols-4">
        <div>
          <p class="text-sm text-text-secondary">Total Players</p>
          <p class="mt-1 text-lg font-semibold md:text-xl text-text-primary">
            {statistics().totalPlayers}
          </p>
        </div>
        <div>
          <p class="text-sm text-text-secondary">Average Rating</p>
          <p class="mt-1 text-lg font-semibold md:text-xl text-text-primary">
            {statistics().averageRating.toFixed(1)} / 10.0
          </p>
        </div>
        <div>
          <p class="text-sm text-text-secondary">Top Seed Base</p>
          <p class="mt-1 text-lg font-semibold md:text-xl text-text-primary">
            {statistics().topSeedBase}{" "}
            {statistics().topSeedBase === 1 ? "Player" : "Players"} (Score ≥
            8.2)
          </p>
        </div>
        <div>
          <p class="text-sm text-text-secondary">Attribute Weighting</p>
          <p class="mt-1 text-lg font-semibold md:text-xl text-text-primary">
            {statistics().attributeWeighting}
          </p>
        </div>
      </div>

      <Show when={!canManage()}>
        <p
          role="status"
          class="rounded-lg border border-border-subtle bg-surface-card px-4 py-2 text-sm text-text-secondary"
        >
          Read-only mode: you can view all player ratings and mark yourself
          Present on the Attendance tab.
        </p>
      </Show>

      <div class="flex flex-col gap-6 lg:grid lg:grid-cols-[1fr_16rem] lg:grid-rows-[auto_1fr] lg:items-start">
        <Show when={canManage()}>
          <div class="lg:col-start-2 lg:row-start-1 lg:flex lg:justify-end">
            <button
              type="button"
              onClick={() => setDrawer({ mode: "create" })}
              class="w-full rounded-lg bg-accent-mint px-4 py-2 font-medium text-accent-on-mint lg:w-auto"
            >
              + Create Player
            </button>
          </div>
        </Show>
        <div class="stat-card min-w-0 p-4 md:p-5 lg:col-start-1 lg:row-span-2 lg:row-start-1">
          <h2 class="text-lg font-semibold text-text-primary">Player Roster</h2>

          <div class="mt-3 flex flex-wrap items-center gap-3">
            <input
              type="search"
              placeholder="Search players..."
              aria-label="Search players"
              value={search()}
              onInput={(event) => setSearch(event.currentTarget.value)}
              class="w-full rounded-lg border border-border-subtle bg-surface-inset px-3 py-2 sm:w-64 text-text-primary placeholder:text-text-muted focus:border-accent-mint focus:outline-none"
            />
            <div class="flex w-full flex-wrap gap-3 sm:ml-auto sm:w-auto">
              <select
                aria-label="Filter by seed"
                value={seedFilter()}
                onChange={(event) => setSeedFilter(event.currentTarget.value)}
                class="rounded-lg border border-border-subtle bg-surface-inset px-3 py-2 text-text-primary"
              >
                <option value={ALL_SEEDS}>All Seeds</option>
                <For each={seedOptions()}>
                  {(seed) => <option value={String(seed)}>Seed {seed}</option>}
                </For>
              </select>
              <select
                aria-label="Sort roster"
                value={sortOrder()}
                onChange={(event) => setSortOrder(event.currentTarget.value)}
                class="rounded-lg border border-border-subtle bg-surface-inset px-3 py-2 text-text-primary"
              >
                <option value="weighted-desc">
                  Weighted Score (High to Low)
                </option>
              </select>
            </div>
          </div>

          <Show
            when={players() !== null}
            fallback={<p class="mt-4 text-text-secondary">Loading players…</p>}
          >
            <Show
              when={pool().length > 0}
              fallback={
                <p class="mt-4 text-text-secondary">
                  No players have been added.
                </p>
              }
            >
              <div class="mt-4 overflow-x-auto">
                <table class="w-full border-separate border-spacing-0">
                  <thead>
                    <tr>
                      <th class="table-cell">ID #</th>
                      <th class="table-cell sticky left-0 z-10 bg-surface-card shadow-[1px_0_0_var(--color-border-subtle)]">Player Name</th>
                      <th class="table-cell">Score</th>
                      <th class="table-cell">Seed</th>
                      <For each={ATTRIBUTE_META}>
                        {(meta) => <th class="table-cell">{meta.abbr}</th>}
                      </For>
                      <Show when={canManage()}>
                        <th class="table-cell">Actions</th>
                      </Show>
                    </tr>
                  </thead>
                  <tbody>
                    <For each={visible()}>
                      {(presentation) => (
                        <tr>
                          <td class="table-cell whitespace-nowrap text-text-primary">
                            {presentation.displayId}
                          </td>
                          <td class="table-cell whitespace-nowrap text-text-primary sticky left-0 z-10 bg-surface-card shadow-[1px_0_0_var(--color-border-subtle)]">
                            <span
                              class="block max-w-[9rem] truncate md:max-w-none"
                              title={presentation.name}
                            >
                              {presentation.name}
                            </span>
                          </td>
                          <td class="table-cell text-text-primary tabular-nums">
                            {presentation.overall.toFixed(1)}
                          </td>
                          <td class="table-cell tabular-nums">
                            {presentation.rosterSeed}
                          </td>
                          <For each={ATTRIBUTE_META}>
                            {(meta) => (
                              <td class="table-cell text-center tabular-nums">
                                <span class="block text-text-primary">
                                  {presentation.attributes[meta.key]}
                                </span>
                                <span class="block text-xs text-text-muted">
                                  (w:{meta.weight})
                                </span>
                              </td>
                            )}
                          </For>
                          <Show when={canManage()}>
                            <td class="table-cell">
                              <button
                                type="button"
                                aria-label={`Edit ${presentation.name} ${presentation.displayId}`}
                                onClick={() => openEdit(presentation.id)}
                                class="rounded-lg border border-border-strong px-3 py-1 text-sm text-text-secondary hover:text-text-primary"
                              >
                                Edit
                              </button>
                            </td>
                          </Show>
                        </tr>
                      )}
                    </For>
                  </tbody>
                </table>
              </div>
              <Show when={visible().length === 0}>
                <p class="mt-4 text-text-secondary">
                  No players match your search.
                </p>
              </Show>
            </Show>
          </Show>
        </div>

        <aside class="stat-card w-full p-5 lg:col-start-2 lg:row-start-2 lg:w-64">
            <h3 class="font-semibold text-text-primary">
              Attribute Weights Reference
            </h3>
            <dl class="mt-3 flex flex-col gap-2">
              <For each={ATTRIBUTE_META}>
                {(meta) => (
                  <div class="flex items-baseline justify-between text-sm">
                    <dt class="text-text-secondary">{meta.label}</dt>
                    <dd class="text-text-primary tabular-nums">{meta.weight}</dd>
                  </div>
                )}
              </For>
              <div class="mt-1 flex items-baseline justify-between border-t border-border-subtle pt-2 text-sm font-semibold">
                <dt class="text-text-primary">Sum</dt>
                <dd class="text-text-primary">= 24</dd>
              </div>
            </dl>
        </aside>
      </div>

      <Show when={drawer()} keyed>
        {(state) => {
          const current: DrawerState = state;
          return (
            <PlayerDrawer
              mode={current.mode}
              player={current.mode === "edit" ? current.player : null}
              onClose={() => setDrawer(null)}
            />
          );
        }}
      </Show>
    </section>
  );
}
