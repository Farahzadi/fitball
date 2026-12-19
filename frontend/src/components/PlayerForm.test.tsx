// @vitest-environment happy-dom

import { afterEach, describe, expect, it, vi } from "vitest";
import { render } from "@solidjs/web";
import { flush } from "solid-js";
import PlayerForm from "./PlayerForm";
import { ApiClientError, createPlayer, updatePlayer } from "../api/client";
import { ATTRIBUTE_META } from "../presentation/players";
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
  strength: 5,
  speed: 6,
  stamina: 5,
  dribble: 6,
  shooting: 7,
  passing: 6,
  intelligence: 7,
  defence: 8,
  goalkeeper: 2,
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

function overallText(): string | null | undefined {
  return container?.querySelector("#player-overall")?.textContent;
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
      expect(element.max).toBe("10");
      expect(element.step).toBe("1");
      expect(container?.querySelector(`label[for="player-${name}"]`)).not.toBeNull();
      expect(container?.querySelector(`#player-${name}-hint`)?.textContent).toBe("Integer from 1 to 10");
    }
    expect(container?.querySelector('input[id="player-overall"]')).toBeNull();
    expect(container?.querySelectorAll('input[type="number"]')).toHaveLength(9);
    const overall = container?.querySelector("#player-overall");
    expect(overall?.tagName.toLowerCase()).toBe("output");
    expect(overall?.textContent).toBe("Overall: 5.0");
  });

  it("renders a Weight chip for all nine attributes", () => {
    renderForm();
    for (const meta of ATTRIBUTE_META) {
      expect(
        container?.querySelector(`label[for="player-${meta.key}"]`)?.textContent,
      ).toContain(`Weight: ${meta.weight}`);
    }
  });

  it("updates the live score and formula as valid attributes change", () => {
    renderForm();
    expect(overallText()).toBe("Overall: 5.0");
    expect(container?.querySelector("#player-formula")?.textContent).toBe(
      "120 ÷ 24",
    );
    fill("speed", "10");
    expect(overallText()).toBe("Overall: 5.6");
    expect(container?.querySelector("#player-formula")?.textContent).toBe(
      "135 ÷ 24",
    );
  });

  it("suspends the live score and hides the formula for an invalid attribute", () => {
    renderForm();
    fill("speed", "11");
    expect(overallText()).toBe("Calculation suspended due to invalid attribute");
    expect(container?.querySelector("#player-formula")).toBeNull();
  });

  it("rejects a blank name without suspending a valid attribute score", async () => {
    renderForm();
    fill("name", "   ");
    submit();
    await Promise.resolve();

    expect(createPlayer).not.toHaveBeenCalled();
    expect(container?.querySelector("#player-name-error")?.textContent).toBe(
      "name must not be blank.",
    );
    expect(overallText()).toBe("Overall: 5.0");
  });

  it("submits complete trimmed PlayerInput and displays the API overall", async () => {
    const saved: Player = {
      id: "6a67b9b2-489f-4e43-a391-9c84ea7d8b0f",
      name: "Alex",
      attributes: validAttributes,
      overall: 6.5,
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
      expect(container?.querySelector("output")?.textContent).toBe("Overall: 6.5");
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
          message: "speed must be an integer between 1 and 10.",
        }],
      ),
    );
    renderForm();
    fill("name", "Alex");
    submit();

    await vi.waitFor(() =>
      expect(container?.querySelector("#player-speed-error")?.textContent).toBe(
        "speed must be an integer between 1 and 10.",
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

  it("calls onCancel without calling the API when Cancel is clicked", () => {
    const onCancel = vi.fn();
    renderForm({ onCancel });
    container
      ?.querySelector<HTMLButtonElement>('button[type="button"]')
      ?.click();
    flush();

    expect(onCancel).toHaveBeenCalledOnce();
    expect(createPlayer).not.toHaveBeenCalled();
  });

  it.each(["", "0", "11", "1.5"]) (
    "prevents invalid speed submission %p without calling the API",
    async (value) => {
      renderForm();
      fill("name", "Alex");
      fill("speed", value);
      submit();
      await Promise.resolve();

      expect(createPlayer).not.toHaveBeenCalled();
      expect(container?.querySelector("#player-speed-error")?.textContent).toBe(
        "speed must be an integer between 1 and 10.",
      );
    },
  );
});

describe("PlayerForm edit mode", () => {
  const existingPlayer = (): Player => ({
    id: "6a67b9b2-489f-4e43-a391-9c84ea7d8b0f",
    name: "Alex",
    attributes: { ...validAttributes },
    overall: 6.5,
  });

  it("prefills every saved value and shows the live score for its attributes", () => {
    const player = existingPlayer();
    renderForm({ player });
    expect(input("name").value).toBe("Alex");
    for (const name of attributeNames) {
      expect(input(name).value).toBe(String(player.attributes[name]));
    }
    expect(overallText()).toBe("Overall: 6.1");
    expect(container?.querySelector("#player-formula")?.textContent).toBe(
      "147 ÷ 24",
    );
    expect(container?.querySelector('button[type="submit"]')?.textContent).toBe("Save changes");
  });

  it("submits complete full replacement by UUID and displays recalculated overall", async () => {
    const player = existingPlayer();
    const changedAttributes = { ...validAttributes, speed: 10, defence: 9 };
    const updated: Player = {
      ...player,
      name: "Updated",
      attributes: changedAttributes,
      overall: 6.7,
    };
    vi.mocked(updatePlayer).mockResolvedValue(updated);
    const onSaved = vi.fn();
    renderForm({ player, onSaved });
    fill("name", " Updated ");
    fill("speed", "10");
    fill("defence", "9");
    submit();

    await vi.waitFor(() => expect(updatePlayer).toHaveBeenCalledOnce());
    expect(updatePlayer).toHaveBeenCalledWith(player.id, {
      name: "Updated",
      attributes: changedAttributes,
    });
    expect(createPlayer).not.toHaveBeenCalled();
    await vi.waitFor(() => {
      flush();
      expect(container?.querySelector("output")?.textContent).toBe("Overall: 6.7");
    });
    expect(onSaved).toHaveBeenCalledWith(updated);
  });

  it("preserves entered values and keeps the live score after an API validation rejection", async () => {
    const player = existingPlayer();
    vi.mocked(updatePlayer).mockRejectedValue(
      new ApiClientError(
        "One or more fields are invalid.",
        "VALIDATION_ERROR",
        400,
        [{ field: "attributes.speed", message: "speed must be an integer between 1 and 10." }],
      ),
    );
    const onSaved = vi.fn();
    renderForm({ player, onSaved });
    fill("name", "Changed locally");
    fill("speed", "7");
    submit();

    await vi.waitFor(() => expect(updatePlayer).toHaveBeenCalledOnce());
    expect(input("name").value).toBe("Changed locally");
    expect(input("speed").value).toBe("7");
    expect(overallText()).toBe("Overall: 6.3");
    await vi.waitFor(() => {
      flush();
      expect(container?.querySelector("#player-speed-error")?.textContent).toBe(
        "speed must be an integer between 1 and 10.",
      );
    });
    expect(onSaved).not.toHaveBeenCalled();
    expect(player).toEqual(existingPlayer());
  });

  it("prevents an invalid update and suspends the live score", async () => {
    const player = existingPlayer();
    renderForm({ player });
    fill("speed", "11");
    submit();
    await Promise.resolve();

    expect(updatePlayer).not.toHaveBeenCalled();
    expect(overallText()).toBe("Calculation suspended due to invalid attribute");
    expect(container?.querySelector("#player-formula")).toBeNull();
    expect(container?.querySelector("#player-speed-error")?.textContent).toBe(
      "speed must be an integer between 1 and 10.",
    );
  });
});
