import {
  createEffect,
  createMemo,
  createSignal,
  Show,
} from "solid-js";
import { presentPlayerIds } from "../api/attendance";
import { canManage } from "../api/auth";
import {
  ApiClientError,
  getTeamCount,
  previewDraft,
  saveDraft,
  updateTeamCount,
} from "../api/client";
import {
  clearSelection,
  preview,
  savedDraft,
  selectAll,
  selectedIds,
  setPreview,
  setSavedDraft,
  togglePlayer,
} from "../api/draftSession";
import {
  drafts,
  players,
  refreshDraftsAndPlayers,
  refreshPlayers,
} from "../api/store";
import ParticipantList from "../components/ParticipantList";
import SeedBreakdown from "../components/SeedBreakdown";
import TeamList from "../components/TeamList";
import {
  buildDraftPresentation,
  buildDraftPresentations,
  buildSeedBreakdown,
  draftSeedLabels,
  padTitleNumber,
  previewAsDraftResult,
  previewFilenameStemOf,
  remainderTeamNumbers,
  saveRequestOf,
  teamLetter,
} from "../presentation/drafts";
import { downloadDraftCsv } from "../presentation/export";
import type { PlayerRowResolver } from "../presentation/export";
import { buildPlayerPresentations } from "../presentation/players";
import type { DraftPresentation } from "../types";

const INSUFFICIENT_SELECTION =
  "At least 2 players must be selected to generate teams.";

function apiErrorText(
  caught: unknown,
  field: string,
  fallback: string,
): string {
  if (caught instanceof ApiClientError) {
    return (
      caught.fieldErrors[field] ?? caught.globalMessage ?? caught.message
    );
  }
  return fallback;
}

export default function GeneratePage() {
  const [error, setError] = createSignal<string | null>(null);
  const [notice, setNotice] = createSignal<string | null>(null);
  const [generating, setGenerating] = createSignal(false);
  const [saving, setSaving] = createSignal(false);
  const [savingDefault, setSavingDefault] = createSignal(false);
  const [defaultCount, setDefaultCount] = createSignal<number | null>(null);
  // null until the organizer edits the count; until then the effective
  // count follows the saved default, falling back to 2 when the default is
  // outside 2..selected (the saved default itself is never changed).
  const [countOverride, setCountOverride] = createSignal<string | null>(null);
  const [bannerVisible, setBannerVisible] = createSignal(true);
  const [seedChartVisible, setSeedChartVisible] = createSignal(true);

  createEffect(
    () => true,
    () => {
      if (players() === null) {
        void refreshPlayers();
      }
      void (async () => {
        try {
          setDefaultCount(await getTeamCount());
        } catch (caught) {
          setError(
            apiErrorText(
              caught,
              "teamCount",
              "Unable to load generation settings. Please try again.",
            ),
          );
        }
      })();
    },
  );

  const pool = createMemo(() => players() ?? []);
  // Display IDs and roster order come from the whole pool.
  const poolPresentations = createMemo(() => buildPlayerPresentations(pool()));
  const presentInPool = createMemo(() => {
    const known = new Set(pool().map((p) => p.id));
    return presentPlayerIds().filter((id) => known.has(id));
  });
  // Only selected players that are still in the pool count (FR-007/FR-010).
  const presentations = createMemo(() => {
    const selected = selectedIds();
    return poolPresentations().filter((player) => selected.has(player.id));
  });
  const playerCount = createMemo(() => presentations().length);

  const countInput = createMemo(() => {
    const override = countOverride();
    if (override !== null) {
      return override;
    }
    const saved = defaultCount();
    return String(saved !== null && saved >= 2 && saved <= playerCount() ? saved : 2);
  });
  const setCountInput = (value: string) => setCountOverride(value);

  const parsedCount = createMemo(() => {
    const raw = countInput().trim();
    if (raw === "") {
      return null;
    }
    const value = Number(raw);
    return Number.isInteger(value) ? value : null;
  });

  const validCount = createMemo(() => {
    const count = parsedCount();
    if (count === null || playerCount() < 2 || count < 2 || count > playerCount()) {
      return null;
    }
    return count;
  });

  const savedDefaultInRange = createMemo(() => {
    const saved = defaultCount();
    return saved !== null && saved >= 2 && saved <= playerCount();
  });

  const breakdown = createMemo(() => {
    const count = validCount();
    if (count === null) {
      return null;
    }
    try {
      return buildSeedBreakdown(presentations(), count);
    } catch {
      return null;
    }
  });

  const displayIdFor = (playerId: string): string =>
    poolPresentations().find((presentation) => presentation.id === playerId)
      ?.displayId ?? "";

  const atTeamMax = createMemo(() => {
    const count = validCount();
    return count !== null && count >= playerCount();
  });

  const atTeamMin = createMemo(() => {
    const count = validCount();
    return count !== null && count <= 2;
  });

  // The draft on screen: the saved result once saved, else the preview.
  const shownDraft = createMemo(() => {
    const saved = savedDraft();
    if (saved !== null) {
      return saved;
    }
    const current = preview();
    return current === null ? null : previewAsDraftResult(current);
  });

  const seedLabels = createMemo(() => {
    const current = shownDraft();
    return current === null
      ? new Map<string, string>()
      : draftSeedLabels(current);
  });

  const resultPresentation = createMemo((): DraftPresentation | null => {
    const current = preview();
    if (current === null) {
      return null;
    }
    const saved = savedDraft();
    if (saved === null) {
      const presentation = buildDraftPresentation(
        previewAsDraftResult(current),
        0,
        false,
        displayIdFor,
      );
      return {
        ...presentation,
        title: "Draft Preview — Not Saved",
        filenameStem: previewFilenameStemOf(current.generatedAt),
      };
    }
    const history = drafts();
    let titleNumber = 1;
    let isNewest = true;
    if (history !== null) {
      const found = buildDraftPresentations(history, displayIdFor).find(
        (entry) => entry.id === saved.id,
      );
      if (found) {
        titleNumber = found.titleNumber;
        isNewest = found.title.includes("Current Session");
      } else {
        // Saved after the last successful history load (refresh failed):
        // it is the newest entry, numbered after all known history.
        titleNumber = history.length + 1;
        isNewest = true;
      }
    }
    return buildDraftPresentation(saved, titleNumber, isNewest, displayIdFor);
  });

  const exportRowFor: PlayerRowResolver = (_teamNumber, player) => ({
    displayId: displayIdFor(player.playerId),
    draftSeed: seedLabels().get(player.playerId) ?? "",
  });

  const resultPlayerTotal = createMemo(() => {
    const presentation = resultPresentation();
    return presentation === null
      ? 0
      : presentation.teams.reduce((sum, team) => sum + team.playerCount, 0);
  });

  const largestSquad = createMemo(() => {
    const presentation = resultPresentation();
    return presentation === null
      ? 0
      : Math.max(0, ...presentation.teams.map((team) => team.playerCount));
  });

  const hasRemainder = createMemo(() => {
    const presentation = resultPresentation();
    if (presentation === null || presentation.teamCount === 0) {
      return false;
    }
    return resultPlayerTotal() % presentation.teamCount !== 0;
  });

  const remainderTeamText = createMemo(() => {
    const current = shownDraft();
    if (current === null) {
      return "";
    }
    return remainderTeamNumbers(current)
      .map((number) => `Team ${teamLetter(number)}`)
      .join(", ");
  });

  const validateCount = (insufficientMessage: string): number | null => {
    if (playerCount() < 2) {
      setError(insufficientMessage);
      return null;
    }
    const count = validCount();
    if (count === null) {
      setError(
        `teamCount must be an integer between 2 and ${playerCount()}.`,
      );
      return null;
    }
    return count;
  };

  const generate = async () => {
    if (generating()) {
      return;
    }
    setError(null);
    setNotice(null);
    const count = validateCount(INSUFFICIENT_SELECTION);
    if (count === null) {
      return;
    }
    setGenerating(true);
    try {
      const generated = await previewDraft({
        playerIds: presentations().map((player) => player.id),
        teamCount: count,
      });
      // Replaces (and so discards) any earlier preview; nothing is saved.
      setPreview(generated);
      setBannerVisible(true);
      setSeedChartVisible(true);
    } catch (caught) {
      setError(
        apiErrorText(
          caught,
          "teamCount",
          "Unable to generate teams. Please try again.",
        ),
      );
    } finally {
      setGenerating(false);
    }
  };

  const save = async () => {
    const current = preview();
    if (current === null || saving() || savedDraft() !== null) {
      return;
    }
    setError(null);
    setNotice(null);
    setSaving(true);
    try {
      const saved = await saveDraft(saveRequestOf(current));
      // Only mark saved if the same preview is still showing.
      if (preview() === current) {
        setSavedDraft(saved);
        setBannerVisible(true);
      }
      try {
        await refreshDraftsAndPlayers();
      } catch {
        // The saved result stays visible even if the history refresh fails.
      }
    } catch (caught) {
      setError(
        caught instanceof ApiClientError
          ? (caught.globalMessage ?? caught.message)
          : "Unable to save the draft. Please try again.",
      );
    } finally {
      setSaving(false);
    }
  };

  const saveDefault = async () => {
    if (savingDefault()) {
      return;
    }
    setError(null);
    setNotice(null);
    const poolSize = pool().length;
    const count = parsedCount();
    if (poolSize < 2) {
      setError("At least 2 players are required to configure team count.");
      return;
    }
    if (count === null || count < 2 || count > poolSize) {
      setError(`teamCount must be an integer between 2 and ${poolSize}.`);
      return;
    }
    if (count === null) {
      return;
    }
    setSavingDefault(true);
    try {
      const updated = await updateTeamCount(count);
      setDefaultCount(updated);
      setNotice(`Default team count saved: ${updated}`);
    } catch (caught) {
      setError(
        apiErrorText(
          caught,
          "teamCount",
          "Unable to save the default team count. Please try again.",
        ),
      );
    } finally {
      setSavingDefault(false);
    }
  };

  const stepCount = (delta: number) => {
    const current = validCount() ?? parsedCount();
    if (current === null || playerCount() < 2) {
      return;
    }
    const next = Math.min(
      playerCount(),
      Math.max(2, current + delta),
    );
    setCountInput(String(next));
  };

  const exportDraft = () => {
    const presentation = resultPresentation();
    if (presentation === null) {
      return;
    }
    try {
      downloadDraftCsv(presentation, { playerRowFor: exportRowFor });
    } catch {
      setError("Unable to export draft. Please try again.");
    }
  };

  const printTeams = () => {
    if (resultPresentation() === null) {
      return;
    }
    window.print();
  };

  const ctaLabel = () => {
    if (generating()) {
      return "Generating…";
    }
    return preview() !== null ? "Generate again" : "Generate Teams";
  };

  const saveLabel = () => {
    if (savedDraft() !== null) {
      return "Saved ✓";
    }
    return saving() ? "Saving…" : "Save draft";
  };

  return (
    <section class="flex flex-col gap-6">
      <h1 class="text-2xl font-semibold text-text-primary">Draft Builder</h1>

      <Show when={!canManage()}>
        <p
          role="status"
          class="rounded-lg border border-border-subtle bg-surface-card px-4 py-2 text-sm text-text-secondary"
        >
          Read-only mode: only authorized admins can generate teams, save
          drafts, or change the default team count.
        </p>
      </Show>

      <Show when={error()}>
        {(message) => <p role="alert" class="text-sm text-error-text">{message()}</p>}
      </Show>
      <Show when={notice()}>
        {(message) => <p role="status" class="text-sm text-rating-good">{message()}</p>}
      </Show>

      <div class="grid gap-6 lg:grid-cols-[24rem_1fr]">
        <div class="stat-card no-print h-fit min-w-0 p-4 md:p-5">
          <h2 class="text-lg font-semibold text-text-primary">
            Draft Configuration
          </h2>
          <div class="mt-4 flex items-center justify-between">
            <label
              for="generation-team-count"
              class="text-sm text-text-secondary"
            >
              {preview() !== null ? "Configure Teams" : "Number of Teams"}
            </label>
            <Show
              when={
                savedDefaultInRange() &&
                validCount() !== null &&
                validCount() === defaultCount()
              }
            >
              <span class="pill">Default</span>
            </Show>
          </div>
          <div class="mt-2 flex">
            <input
              id="generation-team-count"
              type="number"
              min="2"
              max={playerCount()}
              step="1"
              disabled={!canManage() || playerCount() < 2}
              value={countInput()}
              onInput={(event) => setCountInput(event.currentTarget.value)}
              class="w-full rounded-l-lg border border-border-subtle bg-surface-inset px-3 py-2 text-text-primary disabled:opacity-50"
            />
            <div class="flex flex-col">
              <button
                type="button"
                aria-label="Increase team count"
                disabled={!canManage() || playerCount() < 2 || atTeamMax()}
                onClick={() => stepCount(1)}
                class="rounded-tr-lg border border-l-0 border-border-subtle bg-surface-card px-2 text-text-secondary disabled:opacity-50"
              >
                +
              </button>
              <button
                type="button"
                aria-label="Decrease team count"
                disabled={!canManage() || playerCount() < 2 || atTeamMin()}
                onClick={() => stepCount(-1)}
                class="rounded-br-lg border border-l-0 border-t-0 border-border-subtle bg-surface-card px-2 text-text-secondary disabled:opacity-50"
              >
                −
              </button>
            </div>
          </div>

          <Show
            when={defaultCount() !== null && !savedDefaultInRange()}
          >
            <p class="mt-2 text-xs text-warning-text">
              Default: {defaultCount()} (Unavailable)
            </p>
            <p class="mt-1 text-xs text-text-muted">
              The saved default is outside the range for the selected
              players, so a safe team count is used locally.
            </p>
          </Show>
          <Show when={savedDefaultInRange()}>
            <p class="mt-2 text-xs text-text-muted">
              Default is {defaultCount()} teams. Range: 2 to {playerCount()}{" "}
              (selected players).
            </p>
          </Show>
          <Show when={playerCount() >= 2 && defaultCount() === null}>
            <p class="mt-2 text-xs text-text-muted">
              Range: 2 to {playerCount()} (selected players).
            </p>
          </Show>

          <ParticipantList
            players={poolPresentations()}
            selected={selectedIds()}
            onToggle={togglePlayer}
            onSelectAll={() => selectAll(pool().map((player) => player.id))}
            onClear={clearSelection}
            presentCount={presentInPool().length}
            onSelectPresent={() => selectAll(presentInPool())}
            disabled={!canManage()}
          />

          <h3 class="mt-5 text-sm font-semibold text-text-primary">
            Randomized Seeding
          </h3>
          <p class="mt-1 text-sm text-text-secondary">
            Players are ranked by weighted overall into seeds. Within each
            seed, players are assigned to teams at random, and each
            generation gives a new result. Teams are kept within 1.0 point
            of each other when possible.
          </p>

          <button
            type="button"
            disabled={!canManage() || generating() || playerCount() < 2}
            onClick={() => void generate()}
            class="mt-6 w-full rounded-lg bg-accent-mint px-4 py-3 font-semibold text-accent-on-mint disabled:cursor-not-allowed disabled:opacity-50"
          >
            {ctaLabel()}
          </button>
          <Show when={validCount()}>
            {(count) => (
              <p class="mt-2 text-center text-xs text-text-muted">
                Distributes {playerCount()} players into {count()} balanced
                teams
              </p>
            )}
          </Show>
          <button
            type="button"
            disabled={!canManage() || savingDefault() || playerCount() < 2}
            onClick={() => void saveDefault()}
            class="mt-3 rounded-lg border border-border-strong px-4 py-2 text-sm text-text-secondary hover:text-text-primary disabled:opacity-50"
          >
            {savingDefault() ? "Saving…" : "Save default"}
          </button>
        </div>

        <Show when={preview() === null && breakdown()}>
          {(current) => (
            <SeedBreakdown breakdown={current()} teamCount={validCount()!} />
          )}
        </Show>
      </div>

      <Show when={playerCount() < 2}>
        <p role="status" class="text-sm text-warning-text">
          {INSUFFICIENT_SELECTION}
        </p>
      </Show>

      <Show when={resultPresentation()}>
        {(presentation) => (
          <div class="flex min-w-0 flex-col gap-4">
            <Show when={bannerVisible()}>
              <div
                role="status"
                class="no-print flex items-center justify-between gap-3 rounded-lg bg-success-bg px-4 py-3 text-sm text-text-primary"
              >
                <Show
                  when={savedDraft() !== null}
                  fallback={
                    <p>
                      Randomized Teams Generated • Preview — not saved •{" "}
                      {resultPlayerTotal()} players divided into{" "}
                      {presentation().teamCount} teams (
                      {presentation().sizeDistribution}). Save the draft to
                      add it to history.
                    </p>
                  }
                >
                  <p>
                    Draft Saved • Saved to History (
                    {presentation().createdDisplay}) • Draft #
                    {padTitleNumber(presentation().titleNumber)} •{" "}
                    {resultPlayerTotal()} players divided into{" "}
                    {presentation().teamCount} teams (
                    {presentation().sizeDistribution}).
                  </p>
                </Show>
                <button
                  type="button"
                  aria-label="Dismiss"
                  onClick={() => setBannerVisible(false)}
                  class="text-text-secondary hover:text-text-primary"
                >
                  ×
                </button>
              </div>
            </Show>

            <div class="stat-card flex flex-wrap items-center gap-2 px-4 py-3">
              <span class="pill">
                Team Count: {presentation().teamCount}
              </span>
              <span class="pill">
                Pool: {resultPlayerTotal()} Players
              </span>
              <span class="pill">
                Seed Tiers: {presentation().seedTierSummary}
              </span>
              <Show when={preview()}>
                {(current) => (
                  <span class="pill">
                    Balance Gap: {current().balanceGap.toFixed(1)}
                    {current().balanceWithinLimit
                      ? " (within 1.0)"
                      : " (1.0 target not reachable for this selection)"}
                  </span>
                )}
              </Show>
              <span class="pill">
                Max Strength Variance:{" "}
                {presentation().variance.toFixed(1)} (min{" "}
                {presentation().minimumTeamStrength.toFixed(1)}, max{" "}
                {presentation().maximumTeamStrength.toFixed(1)})
                {presentation().balanceLabel
                  ? ` (${presentation().balanceLabel})`
                  : ""}
              </span>
              <div class="no-print ml-auto flex flex-wrap gap-2">
                <Show when={canManage()}>
                  <button
                    type="button"
                    disabled={saving() || savedDraft() !== null}
                    onClick={() => void save()}
                    class="rounded-lg bg-accent-mint px-3 py-1.5 text-sm font-semibold text-accent-on-mint disabled:cursor-not-allowed disabled:opacity-60"
                  >
                    {saveLabel()}
                  </button>
                </Show>
                <button
                  type="button"
                  onClick={exportDraft}
                  class="rounded-lg border border-border-strong px-3 py-1.5 text-sm text-text-secondary hover:text-text-primary"
                >
                  Export Draft
                </button>
                <button
                  type="button"
                  onClick={printTeams}
                  class="rounded-lg border border-border-strong px-3 py-1.5 text-sm text-text-secondary hover:text-text-primary"
                >
                  Print Teams
                </button>
              </div>
            </div>

            <TeamList
              teams={presentation().teams}
              largestSquad={largestSquad()}
              showPlaceholder={hasRemainder()}
              displayIdFor={displayIdFor}
              draftSeedFor={(playerId) => seedLabels().get(playerId) ?? "Remainder"}
            />

            <Show when={!seedChartVisible()}>
              <button
                type="button"
                onClick={() => setSeedChartVisible(true)}
                class="no-print w-fit rounded-lg border border-border-strong px-3 py-1.5 text-sm text-text-secondary hover:text-text-primary"
              >
                Show Seed Distribution
              </button>
            </Show>
            <Show when={seedChartVisible()}>
              <div class="stat-card no-print p-4">
                <div class="flex items-center justify-between">
                  <h3 class="font-semibold text-text-primary">
                    Seed Distribution Chart
                  </h3>
                  <button
                    type="button"
                    aria-label="Dismiss seed distribution chart"
                    onClick={() => setSeedChartVisible(false)}
                    class="text-text-secondary hover:text-text-primary"
                  >
                    ×
                  </button>
                </div>
                <p class="mt-2 text-sm text-text-secondary">
                  Showing 1 player per seed per team. Complete seeds evenly
                  distributed.
                  {hasRemainder()
                    ? ` Remainder distributed to ${remainderTeamText()}.`
                    : ""}{" "}
                  Team sizes differ by at most 1. Players are assigned to
                  teams at random within each seed; tied scores are ordered
                  at random.
                </p>
              </div>
            </Show>
          </div>
        )}
      </Show>

      <Show when={preview() === null}>
        <div class="no-print flex gap-2">
          <button
            type="button"
            disabled
            class="rounded-lg border border-border-strong px-3 py-1.5 text-sm text-text-secondary opacity-50"
          >
            Export Draft
          </button>
          <button
            type="button"
            disabled
            class="rounded-lg border border-border-strong px-3 py-1.5 text-sm text-text-secondary opacity-50"
          >
            Print Teams
          </button>
        </div>
      </Show>
    </section>
  );
}
