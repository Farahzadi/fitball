// @vitest-environment happy-dom

import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { render } from "@solidjs/web";
import { flush } from "solid-js";
import PlayerDrawer from "./PlayerDrawer";
import { ApiClientError, createPlayer, updatePlayer } from "../api/client";
import { refreshPlayers } from "../api/store";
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

vi.mock("../api/store", async (importOriginal) => {
  const actual = await importOriginal<typeof import("../api/store")>();
  return {
    ...actual,
    refreshPlayers: vi.fn(),
  };
});

const EDIT_WARNING_TEXT =
  "Modifying this player will not affect past saved drafts in History.";
const VALIDITY_LINE = "✓ Valid rating range (all attributes 1–10)";
const SUSPENDED_SCORE_TEXT = "Calculation suspended due to invalid attribute";
const FIELD_ERROR_TEXT = "Value must be an integer between 1 and 10";

const savedAttributes: Attributes = {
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

const existingPlayer: Player = {
  id: "6a67b9b2-489f-4e43-a391-9c84ea7d8b0f",
  name: "Alex",
  attributes: { ...savedAttributes },
  overall: 6.1,
};

let dispose: (() => void) | undefined;
let container: HTMLDivElement | undefined;

function renderDrawer(
  props: Parameters<typeof PlayerDrawer>[0],
): HTMLDivElement {
  container = document.createElement("div");
  document.body.append(container);
  dispose = render(() => <PlayerDrawer {...props} />, container);
  flush();
  return container;
}

function text(): string {
  return container?.textContent ?? "";
}

function nameInput(): HTMLInputElement {
  const element = container?.querySelector<HTMLInputElement>(
    "#player-drawer-name",
  );
  if (!element) {
    throw new Error("Missing name input");
  }
  return element;
}

function slider(key: string): HTMLInputElement {
  const element = container?.querySelector<HTMLInputElement>(
    `#player-drawer-${key}`,
  );
  if (!element) {
    throw new Error(`Missing slider ${key}`);
  }
  return element;
}

function valueInput(key: string): HTMLInputElement {
  const element = container?.querySelector<HTMLInputElement>(
    `#player-drawer-${key}-value`,
  );
  if (!element) {
    throw new Error(`Missing value input ${key}`);
  }
  return element;
}

function submitButton(): HTMLButtonElement {
  const element = container?.querySelector<HTMLButtonElement>(
    'button[type="submit"]',
  );
  if (!element) {
    throw new Error("Missing submit button");
  }
  return element;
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

function closeButton(): HTMLButtonElement {
  const element = container?.querySelector<HTMLButtonElement>(
    'button[aria-label="Close"]',
  );
  if (!element) {
    throw new Error("Missing close button");
  }
  return element;
}

function dialog(): HTMLElement {
  const element = container?.querySelector<HTMLElement>('[role="dialog"]');
  if (!element) {
    throw new Error("Missing dialog");
  }
  return element;
}

function overallText(): string | null | undefined {
  const label = Array.from(
    container?.querySelectorAll("span") ?? [],
  ).find(
    (candidate) => candidate.textContent === "Live Weighted Overall Score",
  );
  return label?.nextElementSibling?.textContent;
}

function fillName(value: string): void {
  const element = nameInput();
  element.value = value;
  element.dispatchEvent(new Event("input", { bubbles: true }));
  flush();
}

function setValue(
  key: string,
  value: string,
  target: "slider" | "value" = "value",
): void {
  const element = target === "slider" ? slider(key) : valueInput(key);
  element.value = value;
  element.dispatchEvent(new Event("input", { bubbles: true }));
  flush();
}

function submitForm(): void {
  const form = container?.querySelector("form");
  if (!form) {
    throw new Error("Missing form");
  }
  form.dispatchEvent(new Event("submit", { bubbles: true, cancelable: true }));
  flush();
}

beforeEach(() => {
  vi.mocked(createPlayer).mockReset();
  vi.mocked(updatePlayer).mockReset();
  vi.mocked(refreshPlayers).mockReset();
});

afterEach(() => {
  dispose?.();
  dispose = undefined;
  container?.remove();
  container = undefined;
  document.body.style.overflow = "";
  vi.restoreAllMocks();
});

describe("PlayerDrawer create mode", () => {
  it("renders nine default attribute rows, the live score, validity line, Save Player, and no edit banner", () => {
    renderDrawer({ mode: "create", onClose: vi.fn() });

    expect(dialog().getAttribute("aria-modal")).toBe("true");
    expect(dialog().getAttribute("aria-labelledby")).toBe(
      "player-drawer-title",
    );
    expect(nameInput().value).toBe("");

    for (const meta of ATTRIBUTE_META) {
      expect(
        container?.querySelector(`label[for="player-drawer-${meta.key}"]`)
          ?.textContent,
      ).toBe(meta.label);
      expect(slider(meta.key).min).toBe("1");
      expect(slider(meta.key).max).toBe("10");
      expect(slider(meta.key).value).toBe("5");
      expect(valueInput(meta.key).value).toBe("5");
      const pill = container
        ?.querySelector(`label[for="player-drawer-${meta.key}"]`)
        ?.parentElement?.querySelector(".pill");
      expect(pill?.textContent).toBe(`Weight: ${meta.weight}`);
    }

    expect(text()).toContain("Live Weighted Overall Score");
    expect(overallText()).toBe("5.0");
    expect(text()).toContain("5×1 + 5×3");
    expect(text()).toContain("÷ 24");
    expect(text()).toContain(VALIDITY_LINE);
    expect(button("Save Player")).toBeTruthy();
    expect(text()).not.toContain(EDIT_WARNING_TEXT);
  });

  it("updates the live score and formula when a slider changes", () => {
    renderDrawer({ mode: "create", onClose: vi.fn() });
    expect(overallText()).toBe("5.0");

    setValue("speed", "10", "slider");

    expect(overallText()).toBe("5.6");
    expect(text()).toContain("10×3");
    expect(valueInput("speed").value).toBe("10");
  });

  it.each(["0", "11", "1.5", "abc", ""])(
    "flags an invalid speed value %p with field error, suspended score, alert naming the attribute, and disabled save",
    (value) => {
      renderDrawer({ mode: "create", onClose: vi.fn() });
      fillName("Alex");
      setValue("speed", value);

      expect(
        container?.querySelector("#player-drawer-speed-error")?.textContent,
      ).toBe(FIELD_ERROR_TEXT);
      expect(valueInput("speed").getAttribute("aria-invalid")).toBe("true");
      expect(valueInput("speed").className).toContain("border-rating-danger");
      expect(text()).toContain(SUSPENDED_SCORE_TEXT);
      expect(text()).not.toContain("Live Weighted Overall Score");

      const alert = container?.querySelector('[role="alert"]');
      expect(alert?.textContent).toContain("Cannot Save Player");
      expect(alert?.textContent).toContain(
        "Speed must be an integer between 1 and 10",
      );
      expect(submitButton().disabled).toBe(true);
    },
  );

  it("accepts the boundary values 1 and 10 as valid", () => {
    renderDrawer({ mode: "create", onClose: vi.fn() });
    fillName("Alex");

    setValue("speed", "1");
    expect(container?.querySelector("#player-drawer-speed-error")).toBeNull();
    expect(overallText()).toBe("4.5");

    setValue("speed", "10");
    expect(container?.querySelector("#player-drawer-speed-error")).toBeNull();
    expect(overallText()).toBe("5.6");
    expect(submitButton().disabled).toBe(false);
  });

  it("rejects a blank name without suspending a valid attribute score", () => {
    renderDrawer({ mode: "create", onClose: vi.fn() });
    fillName("   ");

    expect(nameInput().getAttribute("aria-invalid")).toBe("true");
    expect(
      container?.querySelector("#player-drawer-name-error")?.textContent,
    ).toBe("Player name is required.");
    expect(submitButton().disabled).toBe(true);
    expect(overallText()).toBe("5.0");
    expect(text()).toContain(VALIDITY_LINE);
  });

  it("submits the trimmed name and integer attributes, refreshes players, and closes", async () => {
    const saved: Player = {
      id: "aa22bb33-489f-4e43-a391-9c84ea7d8b0f",
      name: "Alex",
      attributes: { ...savedAttributes },
      overall: 5.1,
    };
    vi.mocked(createPlayer).mockResolvedValue(saved);
    const onClose = vi.fn();
    renderDrawer({ mode: "create", onClose });

    fillName("  Alex  ");
    setValue("speed", "6");
    submitForm();

    await vi.waitFor(() => expect(createPlayer).toHaveBeenCalledOnce());
    expect(createPlayer).toHaveBeenCalledWith({
      name: "Alex",
      attributes: {
        strength: 5,
        speed: 6,
        stamina: 5,
        dribble: 5,
        shooting: 5,
        passing: 5,
        intelligence: 5,
        defence: 5,
        goalkeeper: 5,
      },
    });
    await vi.waitFor(() => expect(onClose).toHaveBeenCalledOnce());
    expect(refreshPlayers).toHaveBeenCalledOnce();
    expect(
      vi.mocked(refreshPlayers).mock.invocationCallOrder[0],
    ).toBeGreaterThan(vi.mocked(createPlayer).mock.invocationCallOrder[0]);
    expect(onClose.mock.invocationCallOrder[0]).toBeGreaterThan(
      vi.mocked(refreshPlayers).mock.invocationCallOrder[0],
    );
  });

  it("maps a server field error to design copy and keeps the drawer open with values", async () => {
    vi.mocked(createPlayer).mockRejectedValue(
      new ApiClientError(
        "One or more fields are invalid.",
        "VALIDATION_ERROR",
        400,
        [
          {
            field: "attributes.goalkeeper",
            message: "goalkeeper must be an integer between 1 and 10.",
          },
        ],
      ),
    );
    const onClose = vi.fn();
    renderDrawer({ mode: "create", onClose });

    fillName("Alex");
    setValue("goalkeeper", "2");
    submitForm();

    await vi.waitFor(() => expect(createPlayer).toHaveBeenCalledOnce());
    await vi.waitFor(() =>
      expect(
        container?.querySelector("#player-drawer-goalkeeper-error")
          ?.textContent,
      ).toBe(FIELD_ERROR_TEXT),
    );
    expect(text()).not.toContain("goalkeeper must be an integer");
    expect(nameInput().value).toBe("Alex");
    expect(valueInput("goalkeeper").value).toBe("2");
    expect(submitButton().disabled).toBe(true);
    expect(onClose).not.toHaveBeenCalled();
    expect(refreshPlayers).not.toHaveBeenCalled();
  });

  it("closes via Cancel without calling the API", () => {
    const onClose = vi.fn();
    renderDrawer({ mode: "create", onClose });

    button("Cancel").click();
    flush();

    expect(onClose).toHaveBeenCalledOnce();
    expect(createPlayer).not.toHaveBeenCalled();
    expect(updatePlayer).not.toHaveBeenCalled();
    expect(refreshPlayers).not.toHaveBeenCalled();
  });

  it("closes on Escape", () => {
    const onClose = vi.fn();
    renderDrawer({ mode: "create", onClose });

    dialog().dispatchEvent(
      new KeyboardEvent("keydown", { key: "Escape", bubbles: true }),
    );
    flush();

    expect(onClose).toHaveBeenCalledOnce();
  });
});

describe("PlayerDrawer edit mode", () => {
  it("prefills saved values, shows the amber banner, and offers Save Changes", () => {
    renderDrawer({ mode: "edit", player: existingPlayer, onClose: vi.fn() });

    expect(nameInput().value).toBe("Alex");
    for (const meta of ATTRIBUTE_META) {
      expect(valueInput(meta.key).value).toBe(
        String(existingPlayer.attributes[meta.key]),
      );
    }
    expect(overallText()).toBe("6.1");
    expect(text()).toContain(EDIT_WARNING_TEXT);
    expect(submitButton().textContent).toBe("Save Changes");
    expect(text()).not.toContain("Save Player");
  });

  it("submits updatePlayer for the saved id, refreshes players, and closes", async () => {
    const updated: Player = {
      ...existingPlayer,
      name: "Updated",
      attributes: { ...savedAttributes, speed: 10 },
      overall: 6.6,
    };
    vi.mocked(updatePlayer).mockResolvedValue(updated);
    const onClose = vi.fn();
    renderDrawer({ mode: "edit", player: existingPlayer, onClose });

    fillName(" Updated ");
    setValue("speed", "10");
    submitForm();

    await vi.waitFor(() => expect(updatePlayer).toHaveBeenCalledOnce());
    expect(updatePlayer).toHaveBeenCalledWith(existingPlayer.id, {
      name: "Updated",
      attributes: { ...savedAttributes, speed: 10 },
    });
    expect(createPlayer).not.toHaveBeenCalled();
    await vi.waitFor(() => expect(onClose).toHaveBeenCalledOnce());
    expect(refreshPlayers).toHaveBeenCalledOnce();
  });
});

describe("PlayerDrawer accessibility", () => {
  it("focuses the name input and locks body scroll, restoring both on dispose", () => {
    renderDrawer({ mode: "create", onClose: vi.fn() });

    expect(document.activeElement).toBe(nameInput());
    expect(document.body.style.overflow).toBe("hidden");

    dispose?.();
    dispose = undefined;
    expect(document.body.style.overflow).toBe("");
  });

  it("restores focus to the previously focused element on dispose", () => {
    const invoker = document.createElement("button");
    invoker.textContent = "Invoking player row";
    document.body.append(invoker);
    invoker.focus();

    renderDrawer({ mode: "create", onClose: vi.fn() });
    expect(document.activeElement).toBe(nameInput());

    dispose?.();
    dispose = undefined;
    expect(document.activeElement).toBe(invoker);

    invoker.remove();
  });

  it("traps Tab and Shift+Tab within the drawer", () => {
    renderDrawer({ mode: "create", onClose: vi.fn() });

    closeButton().focus();
    dialog().dispatchEvent(
      new KeyboardEvent("keydown", { key: "Tab", shiftKey: true, bubbles: true }),
    );
    expect(document.activeElement).toBe(button("Cancel"));

    button("Cancel").focus();
    dialog().dispatchEvent(
      new KeyboardEvent("keydown", { key: "Tab", bubbles: true }),
    );
    expect(document.activeElement).toBe(closeButton());
  });
});
