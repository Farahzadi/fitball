import { For } from "solid-js";
import type { HistoryPlayer, SnapshotPlayer, Team } from "../types";

const attributeNames = [
  "strength",
  "speed",
  "stamina",
  "dribble",
  "shooting",
  "passing",
  "intelligence",
  "defence",
  "goalkeeper",
] as const;

export interface TeamListProps {
  teams: Array<Team<SnapshotPlayer> | Team<HistoryPlayer>>;
}

export default function TeamList(props: TeamListProps) {
  return (
    <div class="team-list">
      <For each={props.teams}>
        {(team) => (
          <section aria-label={`Team ${team.number}`}>
            <h3>Team {team.number}</h3>
            <p>Total strength: {team.totalStrength}</p>
            <ul>
              <For each={team.players}>
                {(player) => (
                  <li data-player-id={player.playerId}>
                    <strong>{player.name}</strong> — Overall: {player.overall}
                    <small>Player ID: {player.playerId}</small>
                    {"attributes" in player ? (
                      <dl>
                        <For each={attributeNames}>
                          {(name) => (
                            <>
                              <dt>{name[0]!.toUpperCase() + name.slice(1)}</dt>
                              <dd>{player.attributes[name]}</dd>
                            </>
                          )}
                        </For>
                      </dl>
                    ) : null}
                  </li>
                )}
              </For>
            </ul>
          </section>
        )}
      </For>
    </div>
  );
}
