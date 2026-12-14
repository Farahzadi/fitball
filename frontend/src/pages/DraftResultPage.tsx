import { useParams } from "@solidjs/router";
import { createEffect, createSignal, Show } from "solid-js";
import { ApiClientError, getDraftResult } from "../api/client";
import TeamList from "../components/TeamList";
import type { DraftResult } from "../types";

export default function DraftResultPage() {
  const params = useParams<{ draftId: string }>();
  const [draft, setDraft] = createSignal<DraftResult | null>(null);
  const [loading, setLoading] = createSignal(true);
  const [error, setError] = createSignal<string | null>(null);

  createEffect(
    () => params.draftId,
    (draftId) => {
      void (async () => {
        setLoading(true);
        setError(null);
        setDraft(null);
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
      })();
    },
  );

  return (
    <section>
      <h1>Saved Draft Result</h1>
      <Show when={loading()}><p>Loading saved draft…</p></Show>
      <Show when={error()}>{(message) => <p role="alert">{message()}</p>}</Show>
      <Show when={draft()}>
        {(result) => (
          <article>
            <h2>Draft {result().id}</h2>
            <p>Created: {result().createdAt}</p>
            <p>Team count: {result().teamCount}</p>
            <TeamList teams={result().teams} />
          </article>
        )}
      </Show>
    </section>
  );
}
