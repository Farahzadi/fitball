// @vitest-environment happy-dom

import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { render } from "@solidjs/web";
import { flush } from "solid-js";
import RatingSnapshotModal from "./RatingSnapshotModal";
import { listPlayers } from "../api/client";
import { ATTRIBUTE_META } from "../presentation/players";
import type { Attributes, Player, SnapshotPlayer } from "../types";

vi.mock("../api/client", async (importOriginal) => {
  const actual = await importOriginal<typeof import("../api/client")>();
  return {
    ...actual,
    listPlayers: vi.fn(),
  };
});

const snapshotAttributes: Attributes = {
  strength: 7,
  speed: 8,
  stamina: 6,
  dribble: 7,
  shooting: 9,
  passing: 8,
  intelligence: 8,
  defence: 6,
  goalkeeper: 4,
};

const snapshot: SnapshotPlayer = {
  playerId: "44444444-4444-4444-4444-444444444444",
  name: "Marco",
  attributes: snapshotAttributes,
  overall: 7.1,
};

const currentPlayer: Player = {
  id: snapshot.playerId,
  name: "Marco",
  attributes: { ...snapshotAttributes, speed: 10 },
  overall: 8.4,
};

const formulaText =
  "7×1 + 8×3 + 6×2 + 7×3 + 9×3 + 8×3 + 8×3 + 6×4 + 4×2 = 171 ÷ 24 = 7.1";

let dispose: (() => void) | undefined;
let container: HTMLDivElement | undefined;

function renderModal(
  props: Partial<Parameters<typeof RatingSnapshotModal>[0]> = {},
): HTMLDivElement {
  container = document.createElement("div");
  document.body.append(container);
  dispose = render(
    () => (
      <RatingSnapshotModal
        snapshot={props.snapshot ?? snapshot}
        title={props.title ?? "Draft Result #001 — Current Session"}
        savedAt={props.savedAt ?? "2026-12-15T10:30:00.000Z"}
        onClose={props.onClose ?? (() => undefined)}
      />
    ),
    container,
  );
  flush();
  return container;
}

function text(): string {
  return container?.textContent ?? "";
}

function button(label: string): HTMLButtonElement {
  const element = Array.from(
    container?.querySelectorAll<HTMLButtonElement>("button") ?? [],
  ).find((candidate) => candidate.textContent?.trim() === label);
  if (!element) {
    throw new Error(`Missing button "${label}"`);
  }
  return element;
}

function click(label: string): void {
  button(label).click();
  flush();
}

function dialogPanel(): HTMLDivElement {
  const panel = container?.querySelector<HTMLDivElement>('[role="dialog"]');
  if (!panel) {
    throw new Error("Missing dialog panel");
  }
  return panel;
}

beforeEach(() => {
  vi.mocked(listPlayers).mockReset();
});

afterEach(() => {
  dispose?.();
  dispose = undefined;
  container?.remove();
  container = undefined;
  document.body.style.overflow = "";
  vi.restoreAllMocks();
  vi.unstubAllGlobals();
});

describe("frozen snapshot content", () => {
  it("renders frozen overall, weighted attribute tiles, formula, and the Snapshot Preserved callout", async () => {
    vi.mocked(listPlayers).mockResolvedValue([currentPlayer]);
    renderModal();

    await vi.waitFor(() =>
      expect(text()).toContain("Current Pool Rating: 8.4"),
    );

    expect(text()).toContain("Draft Result #001 — Current Session");
    expect(text()).toContain("Player: Marco");
    expect(text()).toContain("Frozen Overall: 7.1");
    expect(text()).toContain("Snapshot Preserved");
    expect(text()).toContain(
      "This historical draft stays locked. Future drafts use the player's current rating.",
    );
    for (const meta of ATTRIBUTE_META) {
      expect(text()).toContain(meta.label);
      expect(text()).toContain(`Weight: ${meta.weight}`);
      expect(text()).toContain(`${snapshot.attributes[meta.key]}×${meta.weight}`);
    }
    expect(text()).toContain(formulaText);
    expect(
      container?.querySelectorAll('[aria-label="Frozen snapshot"] .pill'),
    ).toHaveLength(9);
  });

  it("shows a loading state while the current pool lookup is pending", async () => {
    let resolveLookup!: (players: Player[]) => void;
    vi.mocked(listPlayers).mockReturnValue(
      new Promise<Player[]>((resolve) => {
        resolveLookup = resolve;
      }),
    );
    renderModal();

    expect(text()).toContain("Loading current pool rating…");
    expect(text()).not.toContain("Current Pool Rating:");

    resolveLookup([currentPlayer]);
    await vi.waitFor(() =>
      expect(text()).toContain("Current Pool Rating: 8.4"),
    );
  });
});

describe("current pool rating lookup failure", () => {
  it("keeps frozen content intact and offers a working retry", async () => {
    vi.mocked(listPlayers).mockRejectedValue(new Error("network down"));
    renderModal();

    await vi.waitFor(() =>
      expect(text()).toContain("Current pool rating unavailable"),
    );
    expect(text()).toContain("Frozen Overall: 7.1");
    expect(text()).toContain("Snapshot Preserved");
    expect(text()).toContain(formulaText);
    expect(text()).not.toContain("Current Pool Rating:");
    expect(button("Retry")).toBeTruthy();
    expect(listPlayers).toHaveBeenCalledOnce();

    vi.mocked(listPlayers).mockResolvedValue([currentPlayer]);
    click("Retry");

    await vi.waitFor(() =>
      expect(text()).toContain("Current Pool Rating: 8.4"),
    );
    expect(listPlayers).toHaveBeenCalledTimes(2);
    expect(text()).toContain("Frozen Overall: 7.1");
  });

  it("treats a missing current player as unavailable instead of fabricating a rating", async () => {
    vi.mocked(listPlayers).mockResolvedValue([
      { ...currentPlayer, id: "another-player-id" },
    ]);
    renderModal();

    await vi.waitFor(() =>
      expect(text()).toContain("Current pool rating unavailable"),
    );
    expect(text()).not.toContain("Current Pool Rating:");
    expect(text()).toContain("Frozen Overall: 7.1");
  });
});

describe("dismissal, focus, and printing", () => {
  it("gives the Close button initial focus and closes on click", () => {
    const onClose = vi.fn();
    vi.mocked(listPlayers).mockResolvedValue([currentPlayer]);
    renderModal({ onClose });

    expect(document.activeElement?.textContent?.trim()).toBe("Close");
    expect(dialogPanel().getAttribute("aria-modal")).toBe("true");

    click("Close");
    expect(onClose).toHaveBeenCalledOnce();
  });

  it("closes on Escape", () => {
    const onClose = vi.fn();
    vi.mocked(listPlayers).mockResolvedValue([currentPlayer]);
    renderModal({ onClose });

    document.dispatchEvent(
      new KeyboardEvent("keydown", { key: "Escape", bubbles: true }),
    );
    expect(onClose).toHaveBeenCalledOnce();
  });

  it("restores focus to the previously focused element on close", () => {
    const invoker = document.createElement("button");
    invoker.textContent = "Invoking player row";
    document.body.append(invoker);
    invoker.focus();

    vi.mocked(listPlayers).mockResolvedValue([currentPlayer]);
    renderModal();
    expect(document.activeElement?.textContent?.trim()).toBe("Close");

    dispose?.();
    dispose = undefined;
    expect(document.activeElement).toBe(invoker);

    invoker.remove();
  });

  it("traps Tab and Shift+Tab within the dialog", () => {
    vi.mocked(listPlayers).mockResolvedValue([currentPlayer]);
    renderModal();
    const panel = dialogPanel();
    const closeButton = button("Close");
    const printButton = button("Print Historical Card");

    closeButton.focus();
    panel.dispatchEvent(
      new KeyboardEvent("keydown", { key: "Tab", shiftKey: true, bubbles: true }),
    );
    expect(document.activeElement).toBe(printButton);

    printButton.focus();
    panel.dispatchEvent(
      new KeyboardEvent("keydown", { key: "Tab", bubbles: true }),
    );
    expect(document.activeElement).toBe(closeButton);
  });

  it("locks body scroll while open and restores it on close", () => {
    vi.mocked(listPlayers).mockResolvedValue([currentPlayer]);
    renderModal();
    expect(document.body.style.overflow).toBe("hidden");

    dispose?.();
    dispose = undefined;
    expect(document.body.style.overflow).toBe("");
  });

  it("prints the historical card via window.print", () => {
    // happy-dom has no window.print; stub it and let unstubAllGlobals restore.
    const printSpy = vi.fn(() => undefined);
    vi.stubGlobal("print", printSpy);
    vi.mocked(listPlayers).mockResolvedValue([currentPlayer]);
    renderModal();

    click("Print Historical Card");
    expect(printSpy).toHaveBeenCalledOnce();
  });
});
