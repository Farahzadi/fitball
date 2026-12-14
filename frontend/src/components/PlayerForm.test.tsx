// @vitest-environment happy-dom

import { afterEach, describe, expect, it, vi } from "vitest";
import { render } from "@solidjs/web";
import { flush } from "solid-js";
import PlayerForm from "./PlayerForm";
import { ApiClientError, createPlayer, updatePlayer } from "../api/client";
import type { Attributes, Player } from "../types";

vi.mock("../api/client", async (importOriginal) => {
  const actual = await importOriginal<typeof import("../api/client")>();
  return {
    ...actual,
    createPlayer: vi.fn(),
    updatePlayer: vi.fn(),
  };
});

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

const validAttributes: Attributes = {
  strength: 50,
  speed: 60,
  stamina: 55,
  dribble: 65,
  shooting: 70,
  passing: 60,
  intelligence: 75,
  defence: 80,
  goalkeeper: 20,
};

let dispose: (() => void) | undefined;
let container: HTMLDivElement | undefined;

afterEach(() => {
  dispose?.();
  dispose = undefined;
  container?.remove();
  container = undefined;
  vi.clearAllMocks();
});

function renderForm(props: Parameters<typeof PlayerForm>[0] = {}) {
  container = document.createElement("div");
  document.body.append(container);
  dispose = render(() => <PlayerForm {...props} />, container);
  return container;
}

function input(name: string): HTMLInputElement {
  const element = container?.querySelector<HTMLInputElement>(`#player-${name}`);
  if (!element) throw new Error(`Missing input ${name}`);
  return element;
}

function fill(name: string, value: string) {
  const element = input(name);
  element.value = value;
  element.dispatchEvent(new Event("input", { bubbles: true }));
  flush();
}

function submit() {
  const form = container?.querySelector("form");
  if (!form) throw new Error("Missing form");
  form.dispatchEvent(new Event("submit", { bubbles: true, cancelable: true }));
  flush();
}

describe("PlayerForm create mode", () => {
  it("renders name and all nine constrained attributes without an overall input", () => {
    renderForm();
    expect(input("name").required).toBe(true);
    for (const name of attributeNames) {
      const element = input(name);
      expect(element.type).toBe("number");
      expect(element.required).toBe(true);
      expect(element.min).toBe("1");
      expect(element.max).toBe("100");
      expect(element.step).toBe("1");
      expect(container?.querySelector(`label[for="player-${name}"]`)).not.toBeNull();
    }
    expect(container?.querySelector("#player-overall")).toBeNull();
    expect(container?.querySelectorAll('input[type="number"]')).toHaveLength(9);
  });

  it("submits complete trimmed PlayerInput and displays the API overall", async () => {
    const saved: Player = {
      id: "6a67b9b2-489f-4e43-a391-9c84ea7d8b0f",
      name: "Alex",
      attributes: validAttributes,
      overall: 1510,
    };
    vi.mocked(createPlayer).mockResolvedValue(saved);
    const onSaved = vi.fn();
    renderForm({ onSaved });
    fill("name", "  Alex  ");
    for (const name of attributeNames) {
      fill(name, String(validAttributes[name]));
    }
    submit();

    await vi.waitFor(() => expect(createPlayer).toHaveBeenCalledOnce());
    expect(createPlayer).toHaveBeenCalledWith({
      name: "Alex",
      attributes: validAttributes,
    });
    await vi.waitFor(() => {
      flush();
      expect(container?.querySelector("output")?.textContent).toBe("Overall: 1510");
    });
    expect(onSaved).toHaveBeenCalledWith(saved);
  });

  it("maps exact API field validation messages to their inputs", async () => {
    vi.mocked(createPlayer).mockRejectedValue(
      new ApiClientError(
        "One or more fields are invalid.",
        "VALIDATION_ERROR",
        400,
        [{
          field: "attributes.speed",
          message: "speed must be an integer between 1 and 100.",
        }],
      ),
    );
    renderForm();
    fill("name", "Alex");
    submit();

    await vi.waitFor(() =>
      expect(container?.querySelector("#player-speed-error")?.textContent).toBe(
        "speed must be an integer between 1 and 100.",
      ),
    );
    expect(input("speed").getAttribute("aria-invalid")).toBe("true");
  });

  it("shows the exact global API error message", async () => {
    vi.mocked(createPlayer).mockRejectedValue(
      new ApiClientError(
        "An unexpected error occurred.",
        "INTERNAL_ERROR",
        500,
      ),
    );
    renderForm();
    fill("name", "Alex");
    submit();

    await vi.waitFor(() =>
      expect(container?.querySelector('[role="alert"]')?.textContent).toBe(
        "An unexpected error occurred.",
      ),
    );
  });

  it.each(["", "0", "101", "1.5"]) (
    "prevents invalid speed submission %p without calling the API",
    async (value) => {
      renderForm();
      fill("name", "Alex");
      fill("speed", value);
      submit();
      await Promise.resolve();

      expect(createPlayer).not.toHaveBeenCalled();
      expect(container?.querySelector("#player-speed-error")?.textContent).toBe(
        "speed must be an integer between 1 and 100.",
      );
    },
  );
});

describe("PlayerForm edit mode", () => {
  const existingPlayer = (): Player => ({
    id: "6a67b9b2-489f-4e43-a391-9c84ea7d8b0f",
    name: "Alex",
    attributes: { ...validAttributes },
    overall: 1510,
  });

  it("prefills every saved value and the current overall", () => {
    const player = existingPlayer();
    renderForm({ player });
    expect(input("name").value).toBe("Alex");
    for (const name of attributeNames) {
      expect(input(name).value).toBe(String(player.attributes[name]));
    }
    expect(container?.querySelector("output")?.textContent).toBe("Overall: 1510");
    expect(container?.querySelector('button[type="submit"]')?.textContent).toBe("Save changes");
  });

  it("submits complete full replacement by UUID and displays recalculated overall", async () => {
    const player = existingPlayer();
    const changedAttributes = { ...validAttributes, speed: 100, defence: 90 };
    const updated: Player = {
      ...player,
      name: "Updated",
      attributes: changedAttributes,
      overall: 1670,
    };
    vi.mocked(updatePlayer).mockResolvedValue(updated);
    const onSaved = vi.fn();
    renderForm({ player, onSaved });
    fill("name", " Updated ");
    fill("speed", "100");
    fill("defence", "90");
    submit();

    await vi.waitFor(() => expect(updatePlayer).toHaveBeenCalledOnce());
    expect(updatePlayer).toHaveBeenCalledWith(player.id, {
      name: "Updated",
      attributes: changedAttributes,
    });
    expect(createPlayer).not.toHaveBeenCalled();
    await vi.waitFor(() => {
      flush();
      expect(container?.querySelector("output")?.textContent).toBe("Overall: 1670");
    });
    expect(onSaved).toHaveBeenCalledWith(updated);
  });

  it("preserves entered values and prior overall after an API validation rejection", async () => {
    const player = existingPlayer();
    vi.mocked(updatePlayer).mockRejectedValue(
      new ApiClientError(
        "One or more fields are invalid.",
        "VALIDATION_ERROR",
        400,
        [{ field: "attributes.speed", message: "speed must be an integer between 1 and 100." }],
      ),
    );
    const onSaved = vi.fn();
    renderForm({ player, onSaved });
    fill("name", "Changed locally");
    fill("speed", "75");
    submit();

    await vi.waitFor(() => expect(updatePlayer).toHaveBeenCalledOnce());
    expect(input("name").value).toBe("Changed locally");
    expect(input("speed").value).toBe("75");
    expect(container?.querySelector("output")?.textContent).toBe("Overall: 1510");
    await vi.waitFor(() => {
      flush();
      expect(container?.querySelector("#player-speed-error")?.textContent).toBe(
        "speed must be an integer between 1 and 100.",
      );
    });
    expect(onSaved).not.toHaveBeenCalled();
    expect(player).toEqual(existingPlayer());
  });

  it("prevents an invalid update and preserves the existing overall", async () => {
    const player = existingPlayer();
    renderForm({ player });
    fill("speed", "101");
    submit();
    await Promise.resolve();

    expect(updatePlayer).not.toHaveBeenCalled();
    expect(container?.querySelector("output")?.textContent).toBe("Overall: 1510");
    expect(container?.querySelector("#player-speed-error")?.textContent).toBe(
      "speed must be an integer between 1 and 100.",
    );
  });
});
