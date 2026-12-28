import { For, Show, createEffect, createSignal } from "solid-js";
import { canManage } from "../api/auth";
import { ApiClientError, deleteMatch } from "../api/client";
import { outcomeLabel, teamLabel } from "../presentation/matches";
import type { DraftResult, Match, MatchSession, MatchSide } from "../types";
import MatchForm from "./MatchForm";
import StandingsTable from "./StandingsTable";
import TopScorers from "./TopScorers";

/** How many matches show before the "Show all" toggle. */
export const RECENT_MATCH_COUNT = 10;

export interface MatchesSectionProps {
  draft: DraftResult;
  session: MatchSession;
  /** Called with the Session every match endpoint returns. */
  onSession: (session: MatchSession) => void;
}

type FormState = { match: Match | null };

function ScorerLines(props: { side: MatchSide; showUnknown: boolean }) {
  return (
    <Show when={props.side.scorers.length > 0 || (props.showUnknown && props.side.unknownGoals > 0)}>
      <ul class="mt-1 flex flex-col gap-0.5 text-xs text-text-secondary">
        <For each={props.side.scorers}>
          {(scorer) => (
            <li>
              {scorer.name} ×{scorer.goals}
              <Show when={scorer.draftedTeamNumber !== props.side.teamNumber}>
                {" "}
                <span class="text-text-muted">
                  (drafted into {teamLabel(scorer.draftedTeamNumber)})
                </span>
              </Show>
            </li>
          )}
        </For>
        <Show when={props.showUnknown && props.side.unknownGoals > 0}>
          <li>Unknown scorer ×{props.side.unknownGoals}</li>
        </Show>
      </ul>
    </Show>
  );
}

function MatchRow(props: {
  match: Match;
  onEdit: () => void;
  onDelete: () => void;
}) {
  const hasScorers = () =>
    props.match.sides.some((side) => side.scorers.length > 0);
  const winner = (index: 0 | 1) =>
    props.match.outcome === (index === 0 ? "a" : "b");
  return (
    <li class="stat-card flex flex-col gap-2 p-3">
      <div class="flex items-center justify-between gap-2">
        <h4 class="text-sm font-semibold text-text-primary">
          Match {props.match.number}
        </h4>
        <span class="pill">{outcomeLabel(props.match)}</span>
      </div>
      <div class="grid grid-cols-[1fr_auto_1fr] items-start gap-3">
        <div>
          <p
            class={`text-sm ${winner(0) ? "font-semibold text-text-primary" : "text-text-secondary"}`}
          >
            {teamLabel(props.match.sides[0].teamNumber)}
            {winner(0) ? " ★" : ""}
          </p>
          <ScorerLines side={props.match.sides[0]} showUnknown={hasScorers()} />
        </div>
        <p
          class="text-lg font-semibold tabular-nums text-text-primary"
          aria-label={`Score ${props.match.sides[0].score} to ${props.match.sides[1].score}`}
        >
          {String(props.match.sides[0].score)} – {String(props.match.sides[1].score)}
        </p>
        <div class="text-right">
          <p
            class={`text-sm ${winner(1) ? "font-semibold text-text-primary" : "text-text-secondary"}`}
          >
            {winner(1) ? "★ " : ""}
            {teamLabel(props.match.sides[1].teamNumber)}
          </p>
          <ScorerLines side={props.match.sides[1]} showUnknown={hasScorers()} />
        </div>
      </div>
      <Show when={canManage()}>
        <div class="no-print flex gap-2">
          <button
            type="button"
            aria-label={`Edit Match ${props.match.number}`}
            class="rounded-lg border border-border-strong px-3 py-1.5 text-sm text-text-secondary hover:text-text-primary"
            onClick={() => props.onEdit()}
          >
            Edit
          </button>
          <button
            type="button"
            aria-label={`Delete Match ${props.match.number}`}
            class="rounded-lg border border-border-strong px-3 py-1.5 text-sm text-text-secondary hover:text-text-primary"
            onClick={() => props.onDelete()}
          >
            Delete
          </button>
        </div>
      </Show>
    </li>
  );
}

function DeleteConfirm(props: {
  match: Match;
  busy: boolean;
  onConfirm: () => void;
  onCancel: () => void;
}) {
  let cancelRef: HTMLButtonElement | undefined;
  createEffect(
    () => true,
    () => {
      cancelRef?.focus();
    },
  );
  return (
    <div
      role="alertdialog"
      aria-labelledby="delete-match-title"
      class="no-print flex flex-col gap-2 rounded-lg border border-error-border bg-error-bg p-3 text-error-text"
      onKeyDown={(event) => {
        if (event.key === "Escape") {
          event.preventDefault();
          props.onCancel();
        }
      }}
    >
      <p id="delete-match-title" class="font-semibold">
        Delete Match {props.match.number}?
      </p>
      <p class="text-sm">
        The remaining matches are renumbered and the standings are recalculated.
      </p>
      <div class="flex gap-2">
        <button
          type="button"
          disabled={props.busy}
          class="rounded bg-rating-danger px-3 py-1.5 text-sm text-white disabled:opacity-50"
          onClick={() => props.onConfirm()}
        >
          {props.busy ? "Deleting…" : "Delete match"}
        </button>
        <button
          ref={cancelRef}
          type="button"
          class="rounded border border-border-strong px-3 py-1.5 text-sm text-text-primary"
          onClick={() => props.onCancel()}
        >
          Cancel
        </button>
      </div>
    </div>
  );
}

/** Matches, standings and top scorers of one saved draft. */
export default function MatchesSection(props: MatchesSectionProps) {
  const [form, setForm] = createSignal<FormState | null>(null);
  const [pendingDelete, setPendingDelete] = createSignal<Match | null>(null);
  const [deleting, setDeleting] = createSignal(false);
  const [deleteError, setDeleteError] = createSignal<string | null>(null);
  const [showAll, setShowAll] = createSignal(false);

  const visibleMatches = () =>
    showAll()
      ? props.session.matches
      : props.session.matches.slice(-RECENT_MATCH_COUNT);
  const hasHidden = () => props.session.matches.length > RECENT_MATCH_COUNT;

  const confirmDelete = async (): Promise<void> => {
    const match = pendingDelete();
    if (match === null || deleting()) {
      return;
    }
    setDeleting(true);
    setDeleteError(null);
    try {
      props.onSession(await deleteMatch(props.draft.id, match.id));
      setPendingDelete(null);
    } catch (error) {
      setDeleteError(
        error instanceof ApiClientError
          ? (error.globalMessage ?? error.message)
          : "Unable to delete the match. Please try again.",
      );
    } finally {
      setDeleting(false);
    }
  };

  return (
    <section aria-label="Matches" class="no-print-break flex flex-col gap-4">
      <div class="flex items-center justify-between gap-3">
        <h2 class="text-lg font-semibold text-text-primary">Matches</h2>
        <Show when={canManage()}>
          <button
            type="button"
            class="no-print rounded bg-accent-mint px-4 py-2 text-accent-on-mint"
            onClick={() => setForm({ match: null })}
          >
            Add match
          </button>
        </Show>
      </div>

      <StandingsTable session={props.session} />
      <TopScorers topScorers={props.session.topScorers} />

      <Show
        when={props.session.matches.length > 0}
        fallback={
          <p class="rounded-lg border border-border-subtle p-4 text-sm text-text-secondary">
            No matches logged yet. Add the first match to start the standings.
          </p>
        }
      >
        <ol aria-label="Match list" class="flex flex-col gap-2">
          <For each={visibleMatches()}>
            {(match) => (
              <MatchRow
                match={match}
                onEdit={() => setForm({ match })}
                onDelete={() => {
                  setDeleteError(null);
                  setPendingDelete(match);
                }}
              />
            )}
          </For>
        </ol>
        <Show when={hasHidden()}>
          <button
            type="button"
            class="no-print w-fit rounded-lg border border-border-strong px-3 py-1.5 text-sm text-text-secondary hover:text-text-primary"
            onClick={() => setShowAll(!showAll())}
          >
            {showAll()
              ? `Show last ${RECENT_MATCH_COUNT} matches`
              : `Show all ${props.session.matches.length} matches`}
          </button>
        </Show>
      </Show>

      <Show when={pendingDelete()} keyed>
        {(match) => (
          <DeleteConfirm
            match={match}
            busy={deleting()}
            onConfirm={() => void confirmDelete()}
            onCancel={() => setPendingDelete(null)}
          />
        )}
      </Show>
      <Show when={deleteError()}>
        {(message) => (
          <p role="alert" class="text-sm text-error-text">
            {message()}
          </p>
        )}
      </Show>

      <Show when={form()} keyed>
        {(state) => (
          <MatchForm
            draft={props.draft}
            match={state.match}
            onSaved={props.onSession}
            onClose={() => setForm(null)}
          />
        )}
      </Show>
    </section>
  );
}
