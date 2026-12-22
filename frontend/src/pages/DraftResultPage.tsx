import { useParams } from "@solidjs/router";
import {
  createEffect,
  createMemo,
  createSignal,
  For,
  Show,
} from "solid-js";
import { ApiClientError, getDraftResult, getMatchSession } from "../api/client";
import { drafts, players } from "../api/store";
import MatchesSection from "../components/MatchesSection";
import RatingSnapshotModal from "../components/RatingSnapshotModal";
import {
  buildDraftPresentation,
  buildDraftPresentations,
  draftSeedLabels,
} from "../presentation/drafts";
import {
  clipboardCsvText,
  downloadDraftCsv,
} from "../presentation/export";
import type { PlayerRowResolver } from "../presentation/export";
import Link from "../components/Link";
import {
  buildPlayerPresentations,
  ratingBandOf,
  weightedSum,
} from "../presentation/players";
import type {
  DraftResult,
  MatchSession,
  RatingBand,
  SnapshotPlayer,
} from "../types";

const BAND_TEXT_CLASS: Readonly<Record<RatingBand, string>> = {
  good: "text-rating-good",
  warning: "text-rating-warning",
  danger: "text-rating-danger",
};

const BAND_DOT_CLASS: Readonly<Record<RatingBand, string>> = {
  good: "bg-rating-good",
  warning: "bg-rating-warning",
  danger: "bg-rating-danger",
};

const BAND_LABEL: Readonly<Record<RatingBand, string>> = {
  good: "green",
  warning: "yellow",
  danger: "red",
};

export default function DraftResultPage() {
  const params = useParams<{ draftId: string }>();
  const [draft, setDraft] = createSignal<DraftResult | null>(null);
  const [loading, setLoading] = createSignal(true);
  const [error, setError] = createSignal<string | null>(null);
  const [session, setSession] = createSignal<MatchSession | null>(null);
  const [sessionError, setSessionError] = createSignal<string | null>(null);
  const [selectedPlayer, setSelectedPlayer] =
    createSignal<SnapshotPlayer | null>(null);
  const [exportError, setExportError] = createSignal<string | null>(null);
  const [copyStatus, setCopyStatus] = createSignal<string | null>(null);
  const [copyFallback, setCopyFallback] = createSignal<string | null>(null);
  const [copyPending, setCopyPending] = createSignal(false);

  // A failed match load never hides the draft, and can be retried.
  const loadSession = async (draftId: string): Promise<void> => {
    setSessionError(null);
    try {
      const loaded = await getMatchSession(draftId);
      if (params.draftId === draftId) {
        setSession(loaded);
      }
    } catch (caught) {
      if (params.draftId === draftId) {
        setSessionError(
          caught instanceof ApiClientError
            ? (caught.globalMessage ?? caught.message)
            : "Unable to load matches. Please try again.",
        );
      }
    }
  };

  createEffect(
    () => params.draftId,
    (draftId) => {
      void (async () => {
        setLoading(true);
        setError(null);
        setDraft(null);
        setSession(null);
        setSelectedPlayer(null);
        const sessionLoad = loadSession(draftId);
        try {
          setDraft(await getDraftResult(draftId));
        } catch (caught) {
          setError(
            caught instanceof ApiClientError
              ? (caught.globalMessage ?? caught.message)
              : "Unable to load the saved draft. Please try again.",
          );
        } finally {
          setLoading(false);
        }
        await sessionLoad;
      })();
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

  const presentation = createMemo(() => {
    const current = draft();
    if (current === null) {
      return null;
    }
    const history = drafts();
    let titleNumber = 1;
    let isNewest = true;
    if (history !== null) {
      const found = buildDraftPresentations(history, displayIdFor()).find(
        (entry) => entry.id === current.id,
      );
      if (found) {
        titleNumber = found.titleNumber;
        isNewest = found.title.includes("Current Session");
      }
    }
    return buildDraftPresentation(
      current,
      titleNumber,
      isNewest,
      displayIdFor(),
    );
  });

  const seedLabels = createMemo(() => {
    const current = draft();
    return current === null ? new Map<string, string>() : draftSeedLabels(current);
  });

  const playerRowFor: PlayerRowResolver = (_teamNumber, player) => ({
    displayId: displayIdFor()(player.playerId),
    draftSeed: seedLabels().get(player.playerId) ?? "",
  });

  const rosterRows = createMemo(() => {
    const current = presentation();
    return current === null ? [] : current.teams.flatMap((team) => team.players);
  });

  const exportCsv = () => {
    const current = presentation();
    if (current === null) {
      return;
    }
    setExportError(null);
    setCopyStatus(null);
    setCopyFallback(null);
    try {
      downloadDraftCsv(current, { playerRowFor });
    } catch {
      setExportError("Unable to export draft. Please try again.");
    }
  };

  const copyCsv = async () => {
    const current = presentation();
    if (current === null || copyPending()) {
      return;
    }
    setExportError(null);
    setCopyStatus(null);
    setCopyFallback(null);
    const csv = clipboardCsvText(current, { playerRowFor });
    if (navigator.clipboard?.writeText === undefined) {
      setCopyFallback(csv);
      return;
    }
    setCopyPending(true);
    try {
      await navigator.clipboard.writeText(csv);
      setCopyStatus("CSV copied to clipboard");
    } catch {
      setCopyFallback(csv);
    } finally {
      setCopyPending(false);
    }
  };

  return (
    <section class="flex flex-col gap-6">
      <Link
        href="/history"
        class="no-print w-fit rounded-lg border border-border-strong px-3 py-1.5 text-sm text-text-secondary hover:text-text-primary"
      >
        ← Back to Draft History list
      </Link>

      <Show when={loading()}>
        <p class="text-text-secondary">Loading saved draft…</p>
      </Show>
      <Show when={error()}>
        {(message) => (
          <p role="alert" class="text-sm text-error-text">
            {message()}
          </p>
        )}
      </Show>

      <Show when={presentation()}>
        {(current) => (
          <>
            <div class="rounded-lg border border-gold-border bg-gold-bg px-4 py-3">
              <p class="font-semibold text-gold-text">
                HISTORICAL SNAPSHOT — {current().title} • Saved on{" "}
                {current().createdDisplay}
              </p>
              <p class="mt-1 text-sm text-gold-text">
                Read-Only Snapshot: Player attributes are permanently locked
                as of the generation timestamp. Later player pool edits do
                not affect this history record.
              </p>
            </div>

            <div class="stat-card grid grid-cols-2 gap-4 p-5 md:grid-cols-3 xl:grid-cols-6">
              <div>
                <p class="text-sm text-text-secondary">Generated</p>
                <p class="mt-1 text-sm font-semibold text-text-primary md:text-base">
                  {current().createdDisplay}
                </p>
              </div>
              <div>
                <p class="text-sm text-text-secondary">Configured Teams</p>
                <p class="mt-1 text-sm font-semibold text-text-primary md:text-base">
                  {current().teamCount} Teams
                </p>
              </div>
              <div>
                <p class="text-sm text-text-secondary">Players Drafted</p>
                <p class="mt-1 text-sm font-semibold text-text-primary md:text-base">
                  {rosterRows().length}
                </p>
              </div>
              <div>
                <p class="text-sm text-text-secondary">Total Strength</p>
                <p class="mt-1 text-sm font-semibold text-text-primary md:text-base">
                  {current().totalPoolStrength.toFixed(1)}
                </p>
              </div>
              <div>
                <p class="text-sm text-text-secondary">Variance</p>
                <p class="mt-1 text-sm font-semibold text-text-primary md:text-base">
                  {current().variance.toFixed(1)}
                </p>
              </div>
              <div>
                <p class="text-sm text-text-secondary">Status</p>
                <p class="mt-1 text-sm font-semibold text-text-primary md:text-base">
                  Archived Match
                </p>
              </div>
            </div>

            <div class="flex flex-col gap-6 lg:flex-row lg:items-start">
              <div class="grid min-w-0 flex-1 gap-4 md:grid-cols-2">
                <For each={current().teams}>
                  {(team) => (
                    <div class="stat-card p-4">
                      <h3 class="font-semibold text-text-primary">
                        {team.heading}
                      </h3>
                      <p class="mt-1 text-sm text-text-secondary">
                        Strength: {team.totalStrength.toFixed(1)} |{" "}
                        {team.playerCount} players
                      </p>
                      <ul class="mt-2 flex flex-col">
                        <For each={team.players}>
                          {(player) => {
                            const band = ratingBandOf(player.overall);
                            return (
                              <li>
                                <button
                                  type="button"
                                  aria-label={`View rating snapshot for ${player.name}`}
                                  onClick={() => setSelectedPlayer(player)}
                                  class="flex w-full items-center gap-2 border-b border-border-subtle py-2 text-left text-sm last:border-b-0"
                                >
                                  <span
                                    aria-hidden="true"
                                    title={`Rating band: ${BAND_LABEL[band]}`}
                                    class={`h-2 w-2 shrink-0 rounded-full ${BAND_DOT_CLASS[band]}`}
                                  />
                                  <span class="text-text-primary">
                                    {displayIdFor()(player.playerId)}:{" "}
                                    {player.name}
                                  </span>
                                  <span
                                    class={`ml-auto font-semibold tabular-nums ${BAND_TEXT_CLASS[band]}`}
                                  >
                                    {player.overall.toFixed(1)}
                                  </span>
                                </button>
                              </li>
                            );
                          }}
                        </For>
                      </ul>
                    </div>
                  )}
                </For>
              </div>

              <div class="stat-card w-full p-4 lg:w-96 lg:shrink-0">
                <h3 class="font-semibold text-text-primary">
                  Historical Player Roster Snapshot
                </h3>
                <table class="mt-3 w-full border-collapse">
                  <thead>
                    <tr>
                      <th class="table-cell">Player</th>
                      <th class="table-cell">Name</th>
                      <th class="table-cell">Weighted</th>
                      <th class="table-cell">Rating</th>
                    </tr>
                  </thead>
                  <tbody>
                    <For each={rosterRows()}>
                      {(player) => {
                        const band = ratingBandOf(player.overall);
                        return (
                          <tr>
                            <td class="table-cell whitespace-nowrap text-text-primary">
                              {displayIdFor()(player.playerId)}
                            </td>
                            <td class="table-cell text-text-primary">
                              {player.name}
                            </td>
                            <td class="table-cell tabular-nums">
                              {weightedSum(player.attributes)}
                            </td>
                            <td
                              class={`table-cell font-semibold tabular-nums ${BAND_TEXT_CLASS[band]}`}
                            >
                              {player.overall.toFixed(1)}
                            </td>
                          </tr>
                        );
                      }}
                    </For>
                  </tbody>
                </table>
                <p class="mt-3 rounded-md bg-warning-bg px-3 py-2 text-sm text-warning-text">
                  All 9 attributes frozen per player snapshot
                </p>
                <div class="no-print mt-3 flex gap-2">
                  <button
                    type="button"
                    onClick={exportCsv}
                    class="rounded-lg border border-border-strong px-3 py-1.5 text-sm text-text-secondary hover:text-text-primary"
                  >
                    Export CSV
                  </button>
                  <button
                    type="button"
                    disabled={copyPending()}
                    onClick={() => void copyCsv()}
                    class="rounded-lg border border-border-strong px-3 py-1.5 text-sm text-text-secondary hover:text-text-primary disabled:opacity-50"
                  >
                    {copyPending() ? "Copying…" : "Copy CSV"}
                  </button>
                </div>
                <Show when={copyStatus()}>
                  {(message) => (
                    <p role="status" class="mt-2 text-sm text-rating-good">
                      {message()}
                    </p>
                  )}
                </Show>
                <Show when={exportError()}>
                  {(message) => (
                    <p role="alert" class="mt-2 text-sm text-error-text">
                      {message()}
                    </p>
                  )}
                </Show>
                <Show when={copyFallback()}>
                  {(csv) => (
                    <div class="mt-3 flex flex-col gap-2">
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
              </div>
            </div>

            <Show when={session()}>
              {(matchSession) => (
                <MatchesSection
                  draft={draft()!}
                  session={matchSession()}
                  onSession={setSession}
                />
              )}
            </Show>
            <Show when={sessionError()}>
              {(message) => (
                <div
                  role="alert"
                  class="no-print flex flex-wrap items-center gap-3 rounded-lg border border-error-border bg-error-bg p-3 text-sm text-error-text"
                >
                  <p>{message()}</p>
                  <button
                    type="button"
                    class="rounded border border-error-border px-3 py-1.5"
                    onClick={() => void loadSession(params.draftId)}
                  >
                    Retry loading matches
                  </button>
                </div>
              )}
            </Show>

            <Show when={selectedPlayer()}>
              {(player) => (
                <RatingSnapshotModal
                  snapshot={player()}
                  title={current().title}
                  savedAt={current().createdAt}
                  onClose={() => setSelectedPlayer(null)}
                />
              )}
            </Show>
          </>
        )}
      </Show>
    </section>
  );
}
