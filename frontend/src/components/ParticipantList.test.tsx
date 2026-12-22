// @vitest-environment happy-dom

import { afterEach, describe, expect, it, vi } from "vitest";
import { render } from "@solidjs/web";
import { createSignal, flush } from "solid-js";
import ParticipantList from "./ParticipantList";
import type { PlayerPresentation } from "../types";

function makePlayer(rank: number, name: string): PlayerPresentation {
  return {
    id: `player-${rank}`,
    name,
    attributes: {
      strength: 5, speed: 5, stamina: 5, dribble: 5, shooting: 5,
      passing: 5, intelligence: 5, defence: 5, goalkeeper: 5,
    },
    overall: 9 - rank * 0.5,
    rosterRank: rank,
    displayId: `PL-${String(rank).padStart(3, "0")}`,
    rosterSeed: 1,
    weightedSum: 120,
    ratingBand: "good",
    searchText: name.toLowerCase(),
  };
}

const PLAYERS = [makePlayer(1, "Diego Ramos"), makePlayer(2, "Lucas Silva"), makePlayer(3, "Marcus Vance")];

let dispose: (() => void) | undefined;
let container: HTMLDivElement | undefined;

afterEach(() => {
  dispose?.();
  container?.remove();
});

function mount(players: PlayerPresentation[], initial: string[] = []) {
  const [selected, setSelected] = createSignal<ReadonlySet<string>>(new Set(initial));
  const onToggle = vi.fn((id: string) => {
    setSelected((current) => {
      const next = new Set(current);
      if (next.has(id)) next.delete(id);
      else next.add(id);
      return next;
    });
  });
  const onSelectAll = vi.fn(() => setSelected(new Set(players.map((p) => p.id))));
  const onClear = vi.fn(() => setSelected(new Set<string>()));
  container = document.createElement("div");
  document.body.append(container);
  dispose = render(
    () => (
      <ParticipantList
        players={players}
        selected={selected()}
        onToggle={onToggle}
        onSelectAll={onSelectAll}
        onClear={onClear}
      />
    ),
    container,
  );
  flush();
  return { onToggle, selected };
}

function text() {
  return container?.textContent ?? "";
}

function checkbox(id: string): HTMLInputElement {
  const box = container?.querySelector<HTMLInputElement>(`input[data-player-id="${id}"]`);
  if (!box) throw new Error(`missing checkbox ${id}`);
  return box;
}

function click(label: string) {
  const button = Array.from(container?.querySelectorAll("button") ?? []).find(
    (candidate) => candidate.textContent?.trim() === label,
  );
  if (!button) throw new Error(`missing button ${label}`);
  button.dispatchEvent(new Event("click", { bubbles: true }));
  flush();
}

describe("ParticipantList", () => {
  it("lists every pool player unselected with a count", () => {
    mount(PLAYERS);
    expect(text()).toContain("0 of 3 selected");
    expect(text()).toContain("Diego Ramos");
    expect(text()).toContain("8.5");
    expect(PLAYERS.every((p) => !checkbox(p.id).checked)).toBe(true);
  });

  it("toggles one player and updates the count", () => {
    const { onToggle } = mount(PLAYERS);
    checkbox("player-2").dispatchEvent(new Event("change", { bubbles: true }));
    flush();
    expect(onToggle).toHaveBeenCalledWith("player-2");
    expect(text()).toContain("1 of 3 selected");
    expect(checkbox("player-2").checked).toBe(true);
  });

  it("selects all and clears", () => {
    mount(PLAYERS);
    click("Select all");
    expect(text()).toContain("3 of 3 selected");
    click("Clear selection");
    expect(text()).toContain("0 of 3 selected");
  });

  it("filters by name without changing the selection", () => {
    const { selected } = mount(PLAYERS, ["player-1", "player-3"]);
    const search = container?.querySelector<HTMLInputElement>('input[type="search"]');
    search!.value = "lucas";
    search!.dispatchEvent(new Event("input", { bubbles: true }));
    flush();
    expect(text()).toContain("Lucas Silva");
    expect(text()).not.toContain("Diego Ramos");
    expect(text()).toContain("2 of 3 selected");
    expect([...selected()]).toEqual(["player-1", "player-3"]);
    search!.value = "zzz";
    search!.dispatchEvent(new Event("input", { bubbles: true }));
    flush();
    expect(text()).toContain("No players match your search.");
  });

  it("shows an empty state for an empty pool", () => {
    mount([]);
    expect(text()).toContain("0 of 0 selected");
    expect(text()).toContain("No players in the pool yet.");
  });
});
