// @vitest-environment happy-dom

import { afterEach, describe, expect, it } from "vitest";
import { render } from "@solidjs/web";
import { flush } from "solid-js";
import TopScorers from "./TopScorers";
import type { TopScorer } from "../types";

let dispose: (() => void) | undefined;
let container: HTMLDivElement | undefined;

afterEach(() => {
  dispose?.();
  container?.remove();
  dispose = undefined;
  container = undefined;
});

function renderScorers(topScorers: TopScorer[]): HTMLDivElement {
  container = document.createElement("div");
  document.body.append(container);
  dispose = render(() => <TopScorers topScorers={topScorers} />, container);
  flush();
  return container;
}

describe("TopScorers", () => {
  it("lists scorers highest first with shared positions", () => {
    const root = renderScorers([
      { playerId: "a", name: "Alex", goals: 3, position: 1 },
      { playerId: "b", name: "Blake", goals: 1, position: 2 },
      { playerId: "c", name: "Casey", goals: 1, position: 2 },
    ]);
    const items = Array.from(root.querySelectorAll("li")).map((li) =>
      Array.from(li.children).map((child) => child.textContent).join(" "),
    );
    expect(items).toEqual(["1 Alex 3 goals", "2 Blake 1 goal", "2 Casey 1 goal"]);
  });

  it("renders nothing when no goals were recorded", () => {
    const root = renderScorers([]);
    expect(root.textContent).toBe("");
    expect(root.children).toHaveLength(0);
  });
});
