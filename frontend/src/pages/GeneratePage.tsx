import {
  createEffect,
  createMemo,
  createSignal,
  Show,
} from "solid-js";
import {
  ApiClientError,
  generateDraft,
  getTeamCount,
  updateTeamCount,
} from "../api/client";
import {
  drafts,
  players,
  refreshDraftsAndPlayers,
  refreshPlayers,
} from "../api/store";
import SeedBreakdown from "../components/SeedBreakdown";
import TeamList from "../components/TeamList";
import {
  buildDraftPresentation,
  buildDraftPresentations,
  buildSeedBreakdown,
  draftSeedLabels,
  teamLetter,
} from "../presentation/drafts";
import { downloadDraftCsv } from "../presentation/export";
import type { PlayerRowResolver } from "../presentation/export";
import { buildPlayerPresentations } from "../presentation/players";
import type { DraftResult } from "../types";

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
  const [result, setResult] = createSignal<DraftResult | null>(null);
  const [error, setError] = createSignal<string | null>(null);
  const [notice, setNotice] = createSignal<string | null>(null);
  const [generating, setGenerating] = createSignal(false);
  const [savingDefault, setSavingDefault] = createSignal(false);
  const [defaultCount, setDefaultCount] = createSignal<number | null>(null);
  const [countInput, setCountInput] = createSignal("3");
  const [bannerVisible, setBannerVisible] = createSignal(true);
  const [seedChartVisible, setSeedChartVisible] = createSignal(true);
  let countInitialized = false;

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

  // Initialize the local effective count once the saved default and pool are
  // known: the saved default when in range, otherwise the pool-safe 2.
  createEffect(
    () => [defaultCount(), players()?.length ?? null] as const,
    ([saved, poolSize]) => {
      if (countInitialized || saved === null || poolSize === null) {
        return;
      }
      countInitialized = true;
      setCountInput(String(saved >= 2 && saved <= poolSize && poolSize >= 2 ? saved : 2));
    },
  );

  const pool = createMemo(() => players() ?? []);
  const presentations = createMemo(() => buildPlayerPresentations(pool()));
  const playerCount = createMemo(() => pool().length);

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
    presentations().find((presentation) => presentation.id === playerId)
      ?.displayId ?? "";

  const atTeamMax = createMemo(() => {
    const count = validCount();
    return count !== null && count >= playerCount();
  });

  const atTeamMin = createMemo(() => {
    const count = validCount();
    return count !== null && count <= 2;
  });

  const seedLabels = createMemo(() => {
    const current = result();
    return current === null
      ? new Map<string, string>()
      : draftSeedLabels(current);
  });

  const resultPresentation = createMemo(() => {
    const current = result();
    if (current === null) {
      return null;
    }
    const history = drafts();
    let titleNumber = 1;
    let isNewest = true;
    if (history !== null) {
      const found = buildDraftPresentations(history, displayIdFor).find(
        (entry) => entry.id === current.id,
      );
      if (found) {
        titleNumber = found.titleNumber;
        isNewest = found.title.includes("Current Session");
      } else {
        // Generated after the last successful history load (refresh failed):
        // it is the newest entry, numbered after all known history.
        titleNumber = history.length + 1;
        isNewest = true;
      }
    }
    return buildDraftPresentation(
      current,
      titleNumber,
      isNewest,
      displayIdFor,
    );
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
    const presentation = resultPresentation();
    if (presentation === null) {
      return "";
    }
    const r = resultPlayerTotal() % presentation.teamCount;
    if (r === 0) {
      return "";
    }
    const letters = Array.from({ length: r }, (_, index) =>
      teamLetter(index + 1),
    );
    return letters.map((letter) => `Team ${letter}`).join(", ");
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
    const count = validateCount(
      "At least 2 players are required to generate teams.",
    );
    if (count === null) {
      return;
    }
    setGenerating(true);
    try {
      // Omitting teamCount when it matches the in-range saved default
      // exercises the server fallback; any other count is generation-only.
      const generated = await generateDraft(
        count === defaultCount() && savedDefaultInRange()
          ? {}
          : { teamCount: count },
      );
      setResult(generated);
      setBannerVisible(true);
      setSeedChartVisible(true);
      try {
        await refreshDraftsAndPlayers();
      } catch {
        // The saved result stays visible even if the history refresh fails.
      }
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

  const saveDefault = async () => {
    if (savingDefault()) {
      return;
    }
    setError(null);
    setNotice(null);
    const count = validateCount(
      "At least 2 players are required to configure team count.",
    );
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
    if (result() !== null) {
      const count = validCount() ?? parsedCount();
      return `Re-Generate (${count ?? countInput()} Teams)`;
    }
    return "Generate Fair Seeded Teams";
  };

  return (
    <section class="flex flex-col gap-6">
      <h1 class="text-2xl font-semibold text-text-primary">Draft Builder</h1>

      <Show when={error()}>
        {(message) => <p role="alert" class="text-sm text-error-text">{message()}</p>}
      </Show>
      <Show when={notice()}>
        {(message) => <p role="status" class="text-sm text-rating-good">{message()}</p>}
      </Show>

      <div class="grid gap-6 lg:grid-cols-[24rem_1fr]">
        <div class="stat-card no-print h-fit p-5">
          <h2 class="text-lg font-semibold text-text-primary">
            Draft Configuration
          </h2>
          <div class="mt-4 flex items-center justify-between">
            <label
              for="generation-team-count"
              class="text-sm text-text-secondary"
            >
              {result() !== null ? "Configure Teams" : "Number of Teams"}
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
              disabled={playerCount() < 2}
              value={countInput()}
              onInput={(event) => setCountInput(event.currentTarget.value)}
              class="w-full rounded-l-lg border border-border-subtle bg-surface-inset px-3 py-2 text-text-primary disabled:opacity-50"
            />
            <div class="flex flex-col">
              <button
                type="button"
                aria-label="Increase team count"
                disabled={playerCount() < 2 || atTeamMax()}
                onClick={() => stepCount(1)}
                class="rounded-tr-lg border border-l-0 border-border-subtle bg-surface-card px-2 text-text-secondary disabled:opacity-50"
              >
                +
              </button>
              <button
                type="button"
                aria-label="Decrease team count"
                disabled={playerCount() < 2 || atTeamMin()}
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
              The saved default is outside the current pool range, so a
              pool-safe team count is used locally.
            </p>
          </Show>
          <Show when={savedDefaultInRange()}>
            <p class="mt-2 text-xs text-text-muted">
              Default is {defaultCount()} teams. Range: 2 to {playerCount()}{" "}
              (current players).
            </p>
          </Show>
          <Show when={playerCount() >= 2 && defaultCount() === null}>
            <p class="mt-2 text-xs text-text-muted">
              Range: 2 to {playerCount()} (current players).
            </p>
          </Show>

          <h3 class="mt-5 text-sm font-semibold text-text-primary">
            Available Players for Draft
          </h3>
          <p class="mt-1 text-sm text-text-secondary">
            ✓ {playerCount()} / {playerCount()} Players Selected
          </p>

          <h3 class="mt-5 text-sm font-semibold text-text-primary">
            Deterministic Seeding Method
          </h3>
          <p class="mt-1 text-sm text-text-secondary">
            Sorted by weighted overall descending. Tie-break: unique internal
            ID ascending.
          </p>

          <button
            type="button"
            disabled={generating() || playerCount() < 2}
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
            disabled={savingDefault() || playerCount() < 2}
            onClick={() => void saveDefault()}
            class="mt-3 rounded-lg border border-border-strong px-4 py-2 text-sm text-text-secondary hover:text-text-primary disabled:opacity-50"
          >
            {savingDefault() ? "Saving…" : "Save default"}
          </button>
        </div>

        <Show when={result() === null && breakdown()}>
          {(current) => (
            <SeedBreakdown breakdown={current()} teamCount={validCount()!} />
          )}
        </Show>
      </div>

      <Show when={playerCount() < 2}>
        <p role="status" class="text-sm text-warning-text">
          At least 2 players are required to generate teams.
        </p>
      </Show>

      <Show when={resultPresentation()}>
        {(presentation) => (
          <div class="flex flex-col gap-4">
            <Show when={bannerVisible()}>
              <div
                role="status"
                class="no-print flex items-center justify-between gap-3 rounded-lg bg-success-bg px-4 py-3 text-sm text-text-primary"
              >
                <p>
                  Fair Seeded Teams Generated • Saved to History (
                  {presentation().createdDisplay}) • {resultPlayerTotal()}{" "}
                  players divided into {presentation().teamCount} teams (
                  {presentation().sizeDistribution}).
                </p>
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
              <span class="pill">
                Max Strength Variance:{" "}
                {presentation().variance.toFixed(1)} (min{" "}
                {presentation().minimumTeamStrength.toFixed(1)}, max{" "}
                {presentation().maximumTeamStrength.toFixed(1)})
                {presentation().balanceLabel
                  ? ` (${presentation().balanceLabel})`
                  : ""}
              </span>
              <div class="no-print ml-auto flex gap-2">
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
                  Team sizes differ by at most 1. Deterministic tie-break:
                  weighted overall descending, internal ID ascending.
                </p>
              </div>
            </Show>
          </div>
        )}
      </Show>

      <Show when={result() === null}>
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
