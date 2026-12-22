import {
  For,
  Show,
  createEffect,
  createMemo,
  createSignal,
  untrack,
} from "solid-js";
import type { Accessor, Setter } from "solid-js";
import type { JSX } from "@solidjs/web";
import { ApiClientError, createMatch, updateMatch } from "../api/client";
import { useMediaQuery } from "../lib/media";
import {
  MAX_SCORE,
  scorerOptions,
  teamLabel,
  validateMatchInput,
} from "../presentation/matches";
import type {
  DraftResult,
  Match,
  MatchInput,
  MatchSession,
  MatchSideInput,
} from "../types";
import BottomSheet from "./BottomSheet";

export interface MatchFormProps {
  draft: DraftResult;
  /** The match being edited; omit to log a new one. */
  match?: Match | null;
  onSaved: (session: MatchSession) => void;
  onClose: () => void;
}

interface ScorerRow {
  key: number;
  playerId: string;
  goals: string;
}

interface SideState {
  teamId: Accessor<string>;
  setTeamId: Setter<string>;
  score: Accessor<string>;
  setScore: Setter<string>;
  rows: Accessor<ScorerRow[]>;
  setRows: Setter<ScorerRow[]>;
  open: Accessor<boolean>;
  setOpen: Setter<boolean>;
}

const FOCUSABLE =
  'button:not([disabled]), input:not([disabled]), select:not([disabled]), textarea, [tabindex]:not([tabindex="-1"])';

/** A whole number from digits only; anything else (including "") is NaN. */
function parseWhole(raw: string): number {
  const trimmed = raw.trim();
  return /^\d+$/.test(trimmed) ? Number(trimmed) : Number.NaN;
}

function clampStep(raw: string, delta: number, min: number): string {
  const current = parseWhole(raw);
  const base = Number.isNaN(current) ? (delta > 0 ? min - 1 : min) : current;
  return String(Math.min(MAX_SCORE, Math.max(min, base + delta)));
}

let nextRowKey = 1;

function createSide(
  teamId: string,
  score: string,
  rows: ScorerRow[],
): SideState {
  const [teamIdSignal, setTeamId] = createSignal(teamId);
  const [scoreSignal, setScore] = createSignal(score);
  const [rowsSignal, setRows] = createSignal(rows);
  const [open, setOpen] = createSignal(rows.length > 0);
  return {
    teamId: teamIdSignal,
    setTeamId,
    score: scoreSignal,
    setScore,
    rows: rowsSignal,
    setRows,
    open,
    setOpen,
  };
}

function rowsFromMatch(match: Match | null | undefined, index: 0 | 1): ScorerRow[] {
  return (match?.sides[index].scorers ?? []).map((scorer) => ({
    key: nextRowKey++,
    playerId: scorer.playerId,
    goals: String(scorer.goals),
  }));
}

function FormBody(props: MatchFormProps) {
  const match = untrack(() => props.match ?? null);
  const draft = untrack(() => props.draft);
  const twoTeams = draft.teams.length === 2;

  const sides: [SideState, SideState] = [
    createSide(
      match?.sides[0].teamId ?? (twoTeams ? draft.teams[0]!.id : ""),
      String(match?.sides[0].score ?? 0),
      rowsFromMatch(match, 0),
    ),
    createSide(
      match?.sides[1].teamId ?? (twoTeams ? draft.teams[1]!.id : ""),
      String(match?.sides[1].score ?? 0),
      rowsFromMatch(match, 1),
    ),
  ];

  const [attempted, setAttempted] = createSignal(false);
  const [serverErrors, setServerErrors] = createSignal<Record<string, string>>({});
  const [globalError, setGlobalError] = createSignal<string | null>(null);
  const [saving, setSaving] = createSignal(false);

  const buildInput = (): MatchInput => {
    const side = (state: SideState): MatchSideInput => ({
      teamId: state.teamId(),
      score: parseWhole(state.score()),
      scorers: state.rows().map((row) => ({
        playerId: row.playerId,
        goals: parseWhole(row.goals),
      })),
    });
    return { sides: [side(sides[0]), side(sides[1])] };
  };

  const clientErrors = createMemo(() => validateMatchInput(buildInput(), draft));

  /** Server messages only apply until the user changes something. */
  const touch = (): void => {
    setServerErrors({});
    setGlobalError(null);
  };

  /**
   * The message for a field path. Empty team and player pickers stay quiet
   * until the first save attempt.
   */
  const errorFor = (path: string, raw?: string): string | null => {
    const server = serverErrors()[path];
    if (server !== undefined) {
      return server;
    }
    const message = clientErrors()[path];
    if (message === undefined) {
      return null;
    }
    if (raw === "" && (path.endsWith(".teamId") || path.endsWith(".playerId"))) {
      if (!attempted()) {
        return null;
      }
      return path.endsWith(".playerId") ? "Choose a player." : message;
    }
    return message;
  };

  const teamName = (index: 0 | 1): string => {
    const team = draft.teams.find((candidate) => candidate.id === sides[index].teamId());
    return team === undefined
      ? index === 0
        ? "first team"
        : "second team"
      : teamLabel(team.number);
  };

  const blockingErrors = (): string[] => {
    const known = new Set<string>();
    sides.forEach((state, index) => {
      known.add(`sides[${index}].teamId`);
      known.add(`sides[${index}].score`);
      known.add(`sides[${index}].scorers`);
      state.rows().forEach((_, rowIndex) => {
        known.add(`sides[${index}].scorers[${rowIndex}].playerId`);
        known.add(`sides[${index}].scorers[${rowIndex}].goals`);
      });
    });
    return Object.entries({ ...clientErrors(), ...serverErrors() })
      .filter(([path]) => !known.has(path))
      .map(([, message]) => message);
  };

  const submit = async (event: Event): Promise<void> => {
    event.preventDefault();
    if (saving()) {
      return;
    }
    setAttempted(true);
    if (Object.keys(clientErrors()).length > 0) {
      return;
    }
    setGlobalError(null);
    setServerErrors({});
    setSaving(true);
    try {
      const input = buildInput();
      const session =
        match === null
          ? await createMatch(draft.id, input)
          : await updateMatch(draft.id, match.id, input);
      props.onSaved(session);
      props.onClose();
    } catch (error) {
      if (error instanceof ApiClientError) {
        if (Object.keys(error.fieldErrors).length > 0) {
          setServerErrors({ ...error.fieldErrors });
        } else {
          setGlobalError(error.globalMessage ?? error.message);
        }
      } else {
        setGlobalError("Unable to save the match. Please try again.");
      }
    } finally {
      setSaving(false);
    }
  };

  const fieldClass = (invalid: boolean): string =>
    `rounded border bg-surface-inset px-2 py-1 text-text-primary ${
      invalid ? "border-rating-danger" : "border-border-subtle"
    }`;

  const Stepper = (stepperProps: {
    label: string;
    value: Accessor<string>;
    min: number;
    inputId: string;
    invalid: boolean;
    describedBy?: string;
    onValue: (value: string) => void;
  }): JSX.Element => (
    <div class="flex items-center gap-1">
      <button
        type="button"
        class="tap-icon rounded border border-border-subtle px-2 text-text-primary"
        aria-label={`Decrease ${stepperProps.label}`}
        onClick={() =>
          stepperProps.onValue(clampStep(stepperProps.value(), -1, stepperProps.min))
        }
      >
        −
      </button>
      <input
        id={stepperProps.inputId}
        type="text"
        inputmode="numeric"
        aria-label={stepperProps.label[0]!.toUpperCase() + stepperProps.label.slice(1)}
        aria-invalid={stepperProps.invalid ? "true" : "false"}
        aria-describedby={stepperProps.describedBy}
        value={stepperProps.value()}
        onInput={(event) => stepperProps.onValue(event.currentTarget.value)}
        class={`w-14 text-center ${fieldClass(stepperProps.invalid)}`}
      />
      <button
        type="button"
        class="tap-icon rounded border border-border-subtle px-2 text-text-primary"
        aria-label={`Increase ${stepperProps.label}`}
        onClick={() =>
          stepperProps.onValue(clampStep(stepperProps.value(), 1, stepperProps.min))
        }
      >
        +
      </button>
    </div>
  );

  const renderSide = (index: 0 | 1): JSX.Element => {
    const state = sides[index];
    const path = `sides[${index}]`;
    const teamError = () => errorFor(`${path}.teamId`, state.teamId());
    const scoreError = () => errorFor(`${path}.score`, state.score());
    const sumError = () => errorFor(`${path}.scorers`);
    const options = createMemo(() => scorerOptions(draft, state.teamId()));
    const ownLabel = () =>
      draft.teams.some((team) => team.id === state.teamId())
        ? `${teamName(index)} players`
        : "Players";

    return (
      <fieldset class="flex flex-col gap-3 rounded-lg border border-border-subtle p-3">
        <legend class="px-1 text-sm font-semibold text-text-primary">
          {index === 0 ? "First team" : "Second team"}
        </legend>

        <div class="flex flex-col gap-1">
          <label for={`match-team-${index}`} class="text-sm text-text-secondary">
            {index === 0 ? "First team" : "Second team"} picker
          </label>
          <select
            id={`match-team-${index}`}
            value={state.teamId()}
            aria-invalid={teamError() === null ? "false" : "true"}
            aria-describedby={teamError() === null ? undefined : `match-team-${index}-error`}
            onChange={(event) => {
              touch();
              state.setTeamId(event.currentTarget.value);
            }}
            class={fieldClass(teamError() !== null)}
          >
            <option value="">Select team</option>
            <For each={draft.teams}>
              {(team) => <option value={team.id}>{teamLabel(team.number)}</option>}
            </For>
          </select>
          <Show when={teamError()}>
            {(message) => (
              <p id={`match-team-${index}-error`} class="text-sm text-rating-danger">
                {message()}
              </p>
            )}
          </Show>
        </div>

        <div class="flex flex-col gap-1">
          <label for={`match-score-${index}`} class="text-sm text-text-secondary">
            Score
          </label>
          <Stepper
            label={`${teamName(index)} score`}
            inputId={`match-score-${index}`}
            value={state.score}
            min={0}
            invalid={scoreError() !== null}
            describedBy={scoreError() === null ? undefined : `match-score-${index}-error`}
            onValue={(value) => {
              touch();
              state.setScore(value);
            }}
          />
          <Show when={scoreError()}>
            {(message) => (
              <p id={`match-score-${index}-error`} class="text-sm text-rating-danger">
                {message()}
              </p>
            )}
          </Show>
        </div>

        <div class="flex flex-col gap-2">
          <button
            type="button"
            aria-expanded={state.open() ? "true" : "false"}
            aria-controls={`match-scorers-${index}`}
            class="w-fit rounded-lg border border-border-strong px-3 py-1.5 text-sm text-text-secondary hover:text-text-primary"
            onClick={() => state.setOpen(!state.open())}
          >
            {state.open() ? "Hide scorers" : "Add scorers"}
          </button>

          <Show when={state.open()}>
            <div id={`match-scorers-${index}`} class="flex flex-col gap-2">
              <For each={state.rows()} keyed={(row) => row.key}>
                {(row, rowIndex) => {
                  // The key never changes for a row, so capture it once.
                  const rowKey = untrack(() => row().key);
                  const rowPath = () => `${path}.scorers[${rowIndex()}]`;
                  const playerError = () =>
                    errorFor(`${rowPath()}.playerId`, row().playerId);
                  const goalsError = () => errorFor(`${rowPath()}.goals`, row().goals);
                  const update = (patch: Partial<ScorerRow>) => {
                    touch();
                    state.setRows((rows) =>
                      rows.map((candidate) =>
                        candidate.key === rowKey ? { ...candidate, ...patch } : candidate,
                      ),
                    );
                  };
                  return (
                    <div class="flex flex-col gap-1 rounded border border-border-subtle p-2">
                      <div class="flex flex-wrap items-center gap-2">
                        <select
                          aria-label={`Scorer ${rowIndex() + 1} for ${teamName(index)}`}
                          value={row().playerId}
                          aria-invalid={playerError() === null ? "false" : "true"}
                          onChange={(event) =>
                            update({ playerId: event.currentTarget.value })
                          }
                          class={`min-w-0 flex-1 ${fieldClass(playerError() !== null)}`}
                        >
                          <option value="">Select player</option>
                          <Show when={options().own.length > 0}>
                            <optgroup label={ownLabel()}>
                              <For each={options().own}>
                                {(player) => (
                                  <option value={player.playerId}>{player.name}</option>
                                )}
                              </For>
                            </optgroup>
                          </Show>
                          <optgroup label="Other teams">
                            <For each={options().other}>
                              {(player) => (
                                <option value={player.playerId}>{player.name}</option>
                              )}
                            </For>
                          </optgroup>
                        </select>
                        <Stepper
                          label={`goals for scorer ${rowIndex() + 1} of ${teamName(index)}`}
                          inputId={`match-goals-${index}-${row().key}`}
                          value={() => row().goals}
                          min={1}
                          invalid={goalsError() !== null}
                          onValue={(value) => update({ goals: value })}
                        />
                        <button
                          type="button"
                          aria-label={`Remove scorer ${rowIndex() + 1} for ${teamName(index)}`}
                          class="tap-icon rounded border border-border-subtle px-2 text-text-secondary hover:text-text-primary"
                          onClick={() => {
                            touch();
                            state.setRows((rows) =>
                              rows.filter((candidate) => candidate.key !== rowKey),
                            );
                          }}
                        >
                          ×
                        </button>
                      </div>
                      <Show when={playerError()}>
                        {(message) => <p class="text-sm text-rating-danger">{message()}</p>}
                      </Show>
                      <Show when={goalsError()}>
                        {(message) => <p class="text-sm text-rating-danger">{message()}</p>}
                      </Show>
                    </div>
                  );
                }}
              </For>
              <button
                type="button"
                class="w-fit rounded-lg border border-border-strong px-3 py-1.5 text-sm text-text-secondary hover:text-text-primary"
                onClick={() => {
                  touch();
                  state.setRows((rows) => [
                    ...rows,
                    { key: nextRowKey++, playerId: "", goals: "1" },
                  ]);
                }}
              >
                Add scorer
              </button>
              <Show when={sumError()}>
                {(message) => (
                  <p role="alert" class="text-sm text-rating-danger">
                    {message()}
                  </p>
                )}
              </Show>
            </div>
          </Show>
        </div>
      </fieldset>
    );
  };

  return (
    <form class="flex flex-col gap-4" onSubmit={submit} novalidate>
      {renderSide(0)}
      {renderSide(1)}

      <Show when={attempted() && blockingErrors().length > 0}>
        <div
          role="alert"
          class="rounded-lg border border-error-border bg-error-bg p-3 text-sm text-error-text"
        >
          <For each={blockingErrors()}>{(message) => <p>{message}</p>}</For>
        </div>
      </Show>
      <Show when={globalError()}>
        {(message) => (
          <div
            role="alert"
            class="rounded-lg border border-error-border bg-error-bg p-3 text-sm text-error-text"
          >
            <p>{message()}</p>
          </div>
        )}
      </Show>

      <div class="flex items-center gap-2">
        <button
          type="submit"
          disabled={saving()}
          class="rounded bg-accent-mint px-4 py-2 text-accent-on-mint disabled:opacity-50"
        >
          {saving() ? "Saving…" : match === null ? "Save match" : "Save changes"}
        </button>
        <button
          type="button"
          class="rounded border border-border-subtle px-4 py-2 text-text-secondary"
          onClick={() => props.onClose()}
        >
          Cancel
        </button>
      </div>
    </form>
  );
}

function DesktopDialog(props: {
  label: string;
  onClose: () => void;
  children?: JSX.Element;
}) {
  let panelRef: HTMLDivElement | undefined;
  let closeRef: HTMLButtonElement | undefined;

  const handleKeyDown = (event: KeyboardEvent): void => {
    if (event.key === "Escape") {
      event.preventDefault();
      props.onClose();
      return;
    }
    if (event.key !== "Tab" || panelRef === undefined) {
      return;
    }
    const focusables = Array.from(panelRef.querySelectorAll<HTMLElement>(FOCUSABLE));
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

  createEffect(
    () => true,
    () => {
      const previousFocus =
        document.activeElement instanceof HTMLElement ? document.activeElement : null;
      const previousOverflow = document.body.style.overflow;
      document.body.style.overflow = "hidden";
      closeRef?.focus();
      return () => {
        document.body.style.overflow = previousOverflow;
        if (previousFocus !== null && previousFocus.isConnected) {
          previousFocus.focus();
        }
      };
    },
  );

  return (
    <div class="no-print fixed inset-0 z-50 flex items-center justify-center p-4" onKeyDown={handleKeyDown}>
      <div class="absolute inset-0 bg-black/60" aria-hidden="true" onClick={() => props.onClose()} />
      <div
        ref={panelRef}
        role="dialog"
        aria-modal="true"
        aria-label={props.label}
        class="relative max-h-[90dvh] w-full max-w-xl overflow-y-auto rounded-xl border border-border-subtle bg-surface-base shadow-xl"
      >
        <div class="sticky top-0 z-10 flex items-center justify-between gap-3 border-b border-border-subtle bg-surface-base px-4 py-2">
          <h2 class="text-base font-semibold text-text-primary">{props.label}</h2>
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
        <div class="p-4">{props.children}</div>
      </div>
    </div>
  );
}

/**
 * Add/edit match form: a bottom sheet on phones, a centered dialog on
 * desktop. It keeps every entered value when a save fails.
 */
export default function MatchForm(props: MatchFormProps) {
  const isDesktop = useMediaQuery("(min-width: 1024px)");
  const label = untrack(() =>
    props.match ? `Edit Match ${props.match.number}` : "Add match",
  );
  return (
    <Show
      when={isDesktop()}
      fallback={
        <BottomSheet open label={label} onClose={() => props.onClose()}>
          <FormBody {...props} />
        </BottomSheet>
      }
    >
      <DesktopDialog label={label} onClose={() => props.onClose()}>
        <FormBody {...props} />
      </DesktopDialog>
    </Show>
  );
}
