import { createEffect, createSignal, Show } from "solid-js";
import {
  ApiClientError,
  generateDraft,
  getTeamCount,
  listPlayers,
  updateTeamCount,
} from "../api/client";
import TeamList from "../components/TeamList";
import type { DraftResult, Player } from "../types";

function errorMessage(caught: unknown, fallback: string): string {
  if (caught instanceof ApiClientError) {
    return caught.fieldErrors.teamCount ?? caught.globalMessage ?? caught.message;
  }
  return fallback;
}

export default function GeneratePage() {
  const [result, setResult] = createSignal<DraftResult | null>(null);
  const [error, setError] = createSignal<string | null>(null);
  const [notice, setNotice] = createSignal<string | null>(null);
  const [generating, setGenerating] = createSignal(false);
  const [saving, setSaving] = createSignal(false);
  const [defaultCount, setDefaultCount] = createSignal<number | null>(null);
  const [countInput, setCountInput] = createSignal("3");
  const [players, setPlayers] = createSignal<Player[]>([]);

  createEffect(
    () => true,
    () => {
      void (async () => {
        try {
          const [count, pool] = await Promise.all([getTeamCount(), listPlayers()]);
          setDefaultCount(count);
          setCountInput(String(count));
          setPlayers(pool);
        } catch (caught) {
          setError(errorMessage(caught, "Unable to load generation settings. Please try again."));
        }
      })();
    },
  );

  const validatedCount = (insufficientMessage: string): number | null => {
    const count = Number(countInput());
    if (players().length < 2) {
      setError(insufficientMessage);
      return null;
    }
    if (!Number.isInteger(count) || count < 2 || count > players().length) {
      setError(`teamCount must be an integer between 2 and ${players().length}.`);
      return null;
    }
    return count;
  };

  const generate = async () => {
    setError(null);
    setNotice(null);
    const count = validatedCount("At least 2 players are required to generate teams.");
    if (count === null || generating()) return;
    setGenerating(true);
    try {
      // Omitting teamCount when it matches the persisted default exercises the
      // server fallback. A different count is generation-only and not saved.
      setResult(await generateDraft(count === defaultCount() ? {} : { teamCount: count }));
    } catch (caught) {
      setError(errorMessage(caught, "Unable to generate teams. Please try again."));
    } finally {
      setGenerating(false);
    }
  };

  const saveDefault = async () => {
    setError(null);
    setNotice(null);
    const count = validatedCount("At least 2 players are required to configure team count.");
    if (count === null || saving()) return;
    setSaving(true);
    try {
      const updated = await updateTeamCount(count);
      setDefaultCount(updated);
      setCountInput(String(updated));
      setNotice(`Default team count saved: ${updated}`);
    } catch (caught) {
      setError(errorMessage(caught, "Unable to save the default team count. Please try again."));
    } finally {
      setSaving(false);
    }
  };

  return (
    <section>
      <h1>Generate Teams</h1>
      <p>Default team count: {defaultCount() ?? "Loading…"}</p>
      <p>Players in pool: {players().length}</p>
      <label for="generation-team-count">Team count</label>
      <input
        id="generation-team-count"
        type="number"
        min="2"
        max={players().length}
        step="1"
        required
        value={countInput()}
        onInput={(event) => setCountInput(event.currentTarget.value)}
      />
      <small>Integer from 2 to {players().length}</small>
      <button type="button" disabled={generating()} onClick={generate}>
        {generating() ? "Generating…" : "Generate teams"}
      </button>
      <button type="button" disabled={saving()} onClick={saveDefault}>
        {saving() ? "Saving…" : "Save default"}
      </button>
      <Show when={error()}>{(message) => <p role="alert">{message()}</p>}</Show>
      <Show when={notice()}>{(message) => <p role="status">{message()}</p>}</Show>
      <Show when={result()}>
        {(draft) => (
          <article>
            <h2>Saved draft</h2>
            <p>Created: {draft().createdAt}</p>
            <TeamList teams={draft().teams} />
          </article>
        )}
      </Show>
    </section>
  );
}
