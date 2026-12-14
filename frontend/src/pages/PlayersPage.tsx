import { createEffect, createSignal, For, Show } from "solid-js";
import { ApiClientError, listPlayers } from "../api/client";
import PlayerForm from "../components/PlayerForm";
import type { Player } from "../types";

export default function PlayersPage() {
  const [players, setPlayers] = createSignal<Player[]>([]);
  const [loading, setLoading] = createSignal(true);
  const [loadError, setLoadError] = createSignal<string | null>(null);
  const [selectedPlayer, setSelectedPlayer] = createSignal<Player | null>(null);

  const reload = async () => {
    setLoading(true);
    setLoadError(null);
    try {
      setPlayers(await listPlayers());
    } catch (error) {
      setLoadError(
        error instanceof ApiClientError
          ? (error.globalMessage ?? error.message)
          : "Unable to load players. Please try again.",
      );
    } finally {
      setLoading(false);
    }
  };

  createEffect(
    () => true,
    () => {
      void reload();
    },
  );

  const saved = async (player: Player) => {
    if (selectedPlayer()?.id === player.id) {
      setSelectedPlayer(player);
    }
    await reload();
  };

  return (
    <section>
      <h1>Players</h1>
      <Show when={loadError()}>
        {(message) => <p role="alert">{message()}</p>}
      </Show>

      <Show
        when={selectedPlayer()}
        keyed
        fallback={<PlayerForm onSaved={saved} />}
      >
        {(player) => (
          <PlayerForm
            player={player}
            onSaved={saved}
            onCancel={() => setSelectedPlayer(null)}
          />
        )}
      </Show>

      <h2>Player pool</h2>
      <Show when={loading()}>
        <p>Loading players…</p>
      </Show>
      <Show when={!loading() && players().length === 0}>
        <p>No players have been added.</p>
      </Show>
      <Show when={players().length > 0}>
        <table>
          <thead>
            <tr>
              <th>ID</th>
              <th>Name</th>
              <th>Strength</th>
              <th>Speed</th>
              <th>Stamina</th>
              <th>Dribble</th>
              <th>Shooting</th>
              <th>Passing</th>
              <th>Intelligence</th>
              <th>Defence</th>
              <th>Goalkeeper</th>
              <th>Overall</th>
              <th>Actions</th>
            </tr>
          </thead>
          <tbody>
            <For each={players()}>
              {(player) => (
                <tr>
                  <td>{player.id}</td>
                  <td>{player.name}</td>
                  <td>{player.attributes.strength}</td>
                  <td>{player.attributes.speed}</td>
                  <td>{player.attributes.stamina}</td>
                  <td>{player.attributes.dribble}</td>
                  <td>{player.attributes.shooting}</td>
                  <td>{player.attributes.passing}</td>
                  <td>{player.attributes.intelligence}</td>
                  <td>{player.attributes.defence}</td>
                  <td>{player.attributes.goalkeeper}</td>
                  <td>{player.overall}</td>
                  <td>
                    <button
                      type="button"
                      aria-label={`Edit ${player.name} ${player.id}`}
                      onClick={() => setSelectedPlayer(player)}
                    >
                      Edit
                    </button>
                  </td>
                </tr>
              )}
            </For>
          </tbody>
        </table>
      </Show>
    </section>
  );
}
