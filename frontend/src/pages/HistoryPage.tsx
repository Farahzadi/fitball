import { createEffect, createSignal, For, Show } from "solid-js";
import { ApiClientError, listDraftHistory } from "../api/client";
import TeamList from "../components/TeamList";
import type { DraftHistoryEntry } from "../types";

export default function HistoryPage() {
  const [drafts, setDrafts] = createSignal<DraftHistoryEntry[]>([]);
  const [loading, setLoading] = createSignal(true);
  const [error, setError] = createSignal<string | null>(null);

  createEffect(
    () => true,
    () => {
      void (async () => {
        try {
          setDrafts(await listDraftHistory());
        } catch (caught) {
          setError(
            caught instanceof ApiClientError
              ? (caught.globalMessage ?? caught.message)
              : "Unable to load draft history. Please try again.",
          );
        } finally {
          setLoading(false);
        }
      })();
    },
  );

  return (
    <section>
      <h1>Draft History</h1>
      <Show when={loading()}><p>Loading history…</p></Show>
      <Show when={error()}>{(message) => <p role="alert">{message()}</p>}</Show>
      <Show when={!loading() && drafts().length === 0}><p>No drafts have been saved.</p></Show>
      <For each={drafts()}>
        {(draft) => (
          <article data-draft-id={draft.id}>
            <h2>Draft {draft.id}</h2>
            <p>Created: {draft.createdAt}</p>
            <p>Team count: {draft.teamCount}</p>
            <a href={`/drafts/${draft.id}`}>Open saved draft</a>
            <TeamList teams={draft.teams} />
          </article>
        )}
      </For>
    </section>
  );
}
