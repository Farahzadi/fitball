import { useNavigate } from "@solidjs/router";
import {
  createEffect,
  createMemo,
  createSignal,
  For,
  Show,
} from "solid-js";
import {
  attendance,
  attendanceWarning,
  refreshAttendance,
  resetWeeklyAttendance,
  updatePlayerAttendance,
} from "../api/attendance";
import { canManage } from "../api/auth";
import { ApiClientError } from "../api/client";
import { selectAll, setPreview } from "../api/draftSession";
import { players, refreshPlayers } from "../api/store";
import { buildPlayerPresentations, ratingBandOf } from "../presentation/players";
import type { RatingBand } from "../types";

type AttendanceFilter = "all" | "present" | "absent";

const BAND_DOT_CLASS: Readonly<Record<RatingBand, string>> = {
  good: "bg-rating-good",
  warning: "bg-rating-warning",
  danger: "bg-rating-danger",
};

export default function AttendancePage() {
  const navigate = useNavigate();
  const [search, setSearch] = createSignal("");
  const [filter, setFilter] = createSignal<AttendanceFilter>("all");
  const [pendingIds, setPendingIds] = createSignal<ReadonlySet<string>>(
    new Set(),
  );
  const [confirmReset, setConfirmReset] = createSignal(false);
  const [resetting, setResetting] = createSignal(false);
  const [refreshing, setRefreshing] = createSignal(false);
  const [error, setError] = createSignal<string | null>(null);
  const [notice, setNotice] = createSignal<string | null>(null);

  createEffect(
    () => true,
    () => {
      if (players() === null) {
        void refreshPlayers();
      }
      if (attendance() === null) {
        void refreshAttendance();
      }
    },
  );

  const pool = createMemo(() => players() ?? []);
  const presentations = createMemo(() => buildPlayerPresentations(pool()));

  // Alphabetical order makes it instant for any player to find their own name.
  const alphabetical = createMemo(() =>
    [...presentations()].sort((a, b) => {
      const cmp = a.name.toLowerCase().localeCompare(b.name.toLowerCase());
      return cmp !== 0 ? cmp : a.id.localeCompare(b.id);
    }),
  );

  const presentSet = createMemo(
    () => new Set(attendance()?.presentPlayerIds ?? []),
  );

  const presentPlayers = createMemo(() =>
    alphabetical().filter((p) => presentSet().has(p.id)),
  );

  const presentAverage = createMemo(() => {
    const list = presentPlayers();
    if (list.length === 0) {
      return 0;
    }
    const sum = list.reduce((acc, p) => acc + p.overall, 0);
    return sum / list.length;
  });

  const visible = createMemo(() => {
    const query = search().trim().toLowerCase();
    const activeFilter = filter();
    const present = presentSet();
    return alphabetical().filter((player) => {
      const isPresent = present.has(player.id);
      if (activeFilter === "present" && !isPresent) {
        return false;
      }
      if (activeFilter === "absent" && isPresent) {
        return false;
      }
      if (query !== "" && !player.searchText.includes(query)) {
        return false;
      }
      return true;
    });
  });

  const handleToggle = async (playerId: string, playerName: string) => {
    if (pendingIds().has(playerId)) {
      return;
    }
    const nextPresent = !presentSet().has(playerId);
    setError(null);
    setNotice(null);
    setPendingIds((cur) => {
      const copy = new Set(cur);
      copy.add(playerId);
      return copy;
    });
    try {
      await updatePlayerAttendance(playerId, nextPresent);
      setNotice(
        nextPresent
          ? `${playerName} marked as Present.`
          : `${playerName} unmarked from attendance.`,
      );
    } catch (caught) {
      setError(
        caught instanceof ApiClientError
          ? (caught.globalMessage ?? caught.message)
          : "Unable to update attendance. Please try again.",
      );
    } finally {
      setPendingIds((cur) => {
        const copy = new Set(cur);
        copy.delete(playerId);
        return copy;
      });
    }
  };

  const handleRefresh = async () => {
    if (refreshing()) {
      return;
    }
    setRefreshing(true);
    setError(null);
    try {
      await Promise.all([refreshPlayers(), refreshAttendance()]);
    } finally {
      setRefreshing(false);
    }
  };

  const handleDraftPresent = () => {
    const ids = presentPlayers().map((p) => p.id);
    if (ids.length < 2) {
      return;
    }
    selectAll(ids);
    setPreview(null);
    navigate("/generate");
  };

  const handleResetConfirm = async () => {
    if (resetting()) {
      return;
    }
    setResetting(true);
    setError(null);
    setNotice(null);
    try {
      await resetWeeklyAttendance();
      setConfirmReset(false);
      setNotice("Attendance list reset for this week.");
    } catch (caught) {
      setError(
        caught instanceof ApiClientError
          ? (caught.globalMessage ?? caught.message)
          : "Unable to reset attendance. Please try again.",
      );
    } finally {
      setResetting(false);
    }
  };

  return (
    <section class="flex flex-col gap-6">
      <div class="stat-card flex flex-col gap-3 p-5">
        <div class="flex flex-wrap items-start justify-between gap-3">
          <div>
            <h1 class="text-xl font-semibold text-text-primary md:text-2xl">
              This Week&apos;s Game Attendance
            </h1>
            <p class="mt-1 text-sm text-text-secondary">
              If you can make it to this week&apos;s football game, check your
              name below to mark yourself as{" "}
              <strong class="font-semibold text-text-primary">Present</strong>{" "}
              so we know who&apos;s coming and can organize the teams
              accordingly.
            </p>
          </div>
          <button
            type="button"
            disabled={refreshing()}
            onClick={() => void handleRefresh()}
            class="rounded-lg border border-border-strong px-3 py-1.5 text-sm text-text-secondary hover:text-text-primary disabled:opacity-50"
          >
            {refreshing() ? "Refreshing…" : "Refresh"}
          </button>
        </div>

        <div class="grid grid-cols-2 gap-4 border-t border-border-subtle pt-4 md:grid-cols-3">
          <div>
            <p class="text-xs text-text-secondary md:text-sm">Present</p>
            <p class="mt-1 text-lg font-semibold text-accent-mint md:text-xl tabular-nums">
              {presentPlayers().length} / {alphabetical().length}
            </p>
          </div>
          <div>
            <p class="text-xs text-text-secondary md:text-sm">Not Marked</p>
            <p class="mt-1 text-lg font-semibold text-text-primary md:text-xl tabular-nums">
              {Math.max(0, alphabetical().length - presentPlayers().length)}
            </p>
          </div>
          <div class="col-span-2 md:col-span-1">
            <p class="text-xs text-text-secondary md:text-sm">
              Present Avg Rating
            </p>
            <p class="mt-1 text-lg font-semibold text-text-primary md:text-xl tabular-nums">
              {presentPlayers().length > 0
                ? `${presentAverage().toFixed(1)} / 10.0`
                : "—"}
            </p>
          </div>
        </div>

        <Show when={canManage()}>
          <div class="flex flex-wrap items-center gap-2 border-t border-border-subtle pt-4">
            <button
              type="button"
              disabled={presentPlayers().length < 2}
              onClick={handleDraftPresent}
              class="rounded-lg bg-accent-mint px-4 py-2 text-sm font-semibold text-accent-on-mint disabled:cursor-not-allowed disabled:opacity-50"
            >
              Draft Present Players ({presentPlayers().length})
            </button>
            <Show
              when={!confirmReset()}
              fallback={
                <div class="flex flex-wrap items-center gap-2">
                  <span class="text-xs text-warning-text">
                    Clear all Present marks?
                  </span>
                  <button
                    type="button"
                    disabled={resetting()}
                    onClick={() => void handleResetConfirm()}
                    class="rounded-lg bg-rating-danger px-3 py-1.5 text-sm font-medium text-white disabled:opacity-50"
                  >
                    {resetting() ? "Resetting…" : "Confirm Reset"}
                  </button>
                  <button
                    type="button"
                    onClick={() => setConfirmReset(false)}
                    class="rounded-lg border border-border-strong px-3 py-1.5 text-sm text-text-secondary hover:text-text-primary"
                  >
                    Cancel
                  </button>
                </div>
              }
            >
              <button
                type="button"
                disabled={presentPlayers().length === 0}
                onClick={() => setConfirmReset(true)}
                class="rounded-lg border border-border-strong px-3 py-2 text-sm text-text-secondary hover:text-text-primary disabled:opacity-50"
              >
                Reset Week
              </button>
            </Show>
          </div>
        </Show>
      </div>

      <Show when={attendanceWarning()}>
        <p
          role="status"
          class="rounded-lg border border-border-subtle bg-surface-card px-4 py-2 text-sm text-text-secondary"
        >
          Unable to refresh attendance. Showing the last loaded list.
        </p>
      </Show>
      <Show when={error()}>
        {(message) => (
          <p role="alert" class="text-sm text-error-text">
            {message()}
          </p>
        )}
      </Show>
      <Show when={notice()}>
        {(message) => (
          <p role="status" class="text-sm text-rating-good">
            {message()}
          </p>
        )}
      </Show>

      <div class="grid gap-6 lg:grid-cols-[1fr_18rem] lg:items-start">
        <div class="stat-card min-w-0 p-4 md:p-5">
          <div class="flex flex-wrap items-center justify-between gap-3">
            <h2 class="text-lg font-semibold text-text-primary">
              Player Check-In
            </h2>
            <div class="flex flex-wrap gap-1.5" role="group" aria-label="Filter attendance">
              <button
                type="button"
                onClick={() => setFilter("all")}
                class={
                  filter() === "all"
                    ? "rounded-full bg-accent-mint px-3 py-1 text-xs font-semibold text-accent-on-mint"
                    : "rounded-full border border-border-subtle px-3 py-1 text-xs text-text-secondary hover:text-text-primary"
                }
              >
                All ({alphabetical().length})
              </button>
              <button
                type="button"
                onClick={() => setFilter("present")}
                class={
                  filter() === "present"
                    ? "rounded-full bg-accent-mint px-3 py-1 text-xs font-semibold text-accent-on-mint"
                    : "rounded-full border border-border-subtle px-3 py-1 text-xs text-text-secondary hover:text-text-primary"
                }
              >
                Present ({presentPlayers().length})
              </button>
              <button
                type="button"
                onClick={() => setFilter("absent")}
                class={
                  filter() === "absent"
                    ? "rounded-full bg-accent-mint px-3 py-1 text-xs font-semibold text-accent-on-mint"
                    : "rounded-full border border-border-subtle px-3 py-1 text-xs text-text-secondary hover:text-text-primary"
                }
              >
                Not Marked (
                {Math.max(0, alphabetical().length - presentPlayers().length)})
              </button>
            </div>
          </div>

          <div class="mt-3">
            <input
              type="search"
              placeholder="Find your name..."
              aria-label="Search attendance roster"
              value={search()}
              onInput={(event) => setSearch(event.currentTarget.value)}
              class="w-full rounded-lg border border-border-subtle bg-surface-inset px-3 py-2 text-text-primary placeholder:text-text-muted focus:border-accent-mint focus:outline-none sm:w-72"
            />
          </div>

          <Show
            when={players() !== null && attendance() !== null}
            fallback={
              <p class="mt-4 text-text-secondary">Loading attendance…</p>
            }
          >
            <Show
              when={alphabetical().length > 0}
              fallback={
                <p class="mt-4 text-text-secondary">
                  No players have been added yet.
                </p>
              }
            >
              <ul class="mt-4 divide-y divide-border-subtle rounded-lg border border-border-subtle">
                <For each={visible()}>
                  {(player) => {
                    const isPresent = () => presentSet().has(player.id);
                    const isPending = () => pendingIds().has(player.id);
                    const band = ratingBandOf(player.overall);
                    return (
                      <li class="flex items-center justify-between gap-3 px-3 py-2.5 transition-colors hover:bg-surface-inset">
                        <label class="flex min-w-0 flex-1 cursor-pointer items-center gap-3">
                          <input
                            type="checkbox"
                            aria-label={`Mark ${player.name} as Present`}
                            checked={isPresent()}
                            disabled={isPending()}
                            onChange={() =>
                              void handleToggle(player.id, player.name)
                            }
                            class="h-4 w-4 shrink-0 accent-accent-mint"
                          />
                          <span
                            aria-hidden="true"
                            class={`h-2 w-2 shrink-0 rounded-full ${BAND_DOT_CLASS[band]}`}
                          />
                          <span class="min-w-0 flex-1 truncate font-medium text-text-primary">
                            {player.name}
                          </span>
                          <span class="hidden text-xs text-text-muted sm:inline">
                            {player.displayId}
                          </span>
                          <span class="text-xs font-semibold tabular-nums text-text-secondary">
                            {player.overall.toFixed(1)}
                          </span>
                        </label>
                        <button
                          type="button"
                          disabled={isPending()}
                          onClick={() =>
                            void handleToggle(player.id, player.name)
                          }
                          class={
                            isPresent()
                              ? "shrink-0 rounded-full bg-accent-mint px-3 py-1 text-xs font-semibold text-accent-on-mint disabled:opacity-50"
                              : "shrink-0 rounded-full border border-border-strong px-3 py-1 text-xs text-text-secondary hover:text-text-primary disabled:opacity-50"
                          }
                        >
                          {isPending()
                            ? "Saving…"
                            : isPresent()
                              ? "Present ✓"
                              : "Mark Present"}
                        </button>
                      </li>
                    );
                  }}
                </For>
              </ul>
              <Show when={visible().length === 0}>
                <p class="mt-4 text-sm text-text-secondary">
                  No players match your filter.
                </p>
              </Show>
            </Show>
          </Show>
        </div>

        <aside class="stat-card w-full p-4 md:p-5">
          <h3 class="font-semibold text-text-primary">
            Coming This Week ({presentPlayers().length})
          </h3>
          <Show
            when={presentPlayers().length > 0}
            fallback={
              <p class="mt-2 text-sm text-text-secondary">
                No one has marked Present yet.
              </p>
            }
          >
            <ol class="mt-3 flex flex-col gap-1.5 text-sm">
              <For each={presentPlayers()}>
                {(player, index) => (
                  <li class="flex items-center justify-between gap-2 border-b border-border-subtle pb-1.5 last:border-b-0 last:pb-0">
                    <span class="truncate text-text-primary">
                      {index() + 1}. {player.name}
                    </span>
                    <span class="shrink-0 text-xs tabular-nums text-text-secondary">
                      {player.overall.toFixed(1)}
                    </span>
                  </li>
                )}
              </For>
            </ol>
          </Show>
        </aside>
      </div>
    </section>
  );
}
