// @vitest-environment happy-dom

import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { render } from "@solidjs/web";
import { createSignal, flush } from "solid-js";
import BottomSheet from "./BottomSheet";

let dispose: (() => void) | undefined;
let container: HTMLDivElement | undefined;
let setOpen: (open: boolean) => void = () => undefined;
let onClose = vi.fn();
let opener: HTMLButtonElement | undefined;

function mount(options: { closeOnRequest: boolean } = { closeOnRequest: true }) {
  container = document.createElement("div");
  document.body.append(container);
  opener = document.createElement("button");
  opener.textContent = "open";
  document.body.append(opener);
  opener.focus();
  onClose = vi.fn();
  dispose = render(() => {
    const [open, set] = createSignal(false);
    setOpen = set;
    return (
      <BottomSheet
        open={open()}
        label="Quick view"
        onClose={() => {
          onClose();
          if (options.closeOnRequest) {
            set(false);
          }
        }}
      >
        <button type="button">inner</button>
      </BottomSheet>
    );
  }, container);
  flush();
}

function openSheet() {
  setOpen(true);
  flush();
}

function dialog(): HTMLElement | null {
  return document.querySelector<HTMLElement>('[role="dialog"]');
}

beforeEach(() => {
  document.documentElement.style.overflow = "";
});

afterEach(() => {
  dispose?.();
  dispose = undefined;
  container?.remove();
  opener?.remove();
  vi.restoreAllMocks();
});

describe("BottomSheet", () => {
  it("renders an accessible modal dialog with a close button", () => {
    mount();
    expect(dialog()).toBeNull();
    openSheet();
    const el = dialog();
    expect(el?.getAttribute("aria-modal")).toBe("true");
    expect(el?.getAttribute("aria-label")).toBe("Quick view");
    expect(el?.querySelector('button[aria-label="Close"]')).not.toBeNull();
  });

  it("closes once from the close button, backdrop and Escape", () => {
    for (const trigger of [
      () =>
        document
          .querySelector<HTMLButtonElement>('button[aria-label="Close"]')
          ?.click(),
      () =>
        document
          .querySelector<HTMLElement>('[data-testid="sheet-backdrop"]')
          ?.click(),
      () =>
        document.dispatchEvent(
          new KeyboardEvent("keydown", { key: "Escape", bubbles: true }),
        ),
    ]) {
      mount();
      openSheet();
      trigger();
      flush();
      expect(onClose).toHaveBeenCalledTimes(1);
      expect(dialog()).toBeNull();
      dispose?.();
      container?.remove();
      opener?.remove();
    }
  });

  it("moves focus in, traps Tab and restores focus on close", () => {
    mount();
    openSheet();
    const close = document.querySelector<HTMLButtonElement>(
      'button[aria-label="Close"]',
    );
    expect(document.activeElement).toBe(close);
    const inner = Array.from(
      dialog()?.querySelectorAll<HTMLButtonElement>("button") ?? [],
    ).find((button) => button.textContent === "inner");
    inner?.focus();
    inner?.dispatchEvent(
      new KeyboardEvent("keydown", { key: "Tab", bubbles: true }),
    );
    expect(document.activeElement).toBe(close);
    close?.dispatchEvent(
      new KeyboardEvent("keydown", {
        key: "Tab",
        shiftKey: true,
        bubbles: true,
      }),
    );
    expect(document.activeElement).toBe(inner);

    close?.click();
    flush();
    expect(document.activeElement).toBe(opener);
  });

  it("locks page scroll while open and restores it", () => {
    document.documentElement.style.overflow = "auto";
    mount();
    openSheet();
    expect(document.documentElement.style.overflow).toBe("hidden");
    setOpen(false);
    flush();
    expect(document.documentElement.style.overflow).toBe("auto");
  });

  it("pushes one history entry and closes on popstate without another back()", () => {
    const push = vi.spyOn(history, "pushState");
    const back = vi.spyOn(history, "back");
    mount();
    openSheet();
    expect(push).toHaveBeenCalledTimes(1);
    window.dispatchEvent(new PopStateEvent("popstate"));
    flush();
    expect(onClose).toHaveBeenCalledTimes(1);
    expect(dialog()).toBeNull();
    expect(back).not.toHaveBeenCalled();
  });

  it("consumes its history entry with exactly one back() on button close", () => {
    const back = vi.spyOn(history, "back");
    mount();
    openSheet();
    document
      .querySelector<HTMLButtonElement>('button[aria-label="Close"]')
      ?.click();
    flush();
    expect(back).toHaveBeenCalledTimes(1);
  });

  it("consumes its entry when the parent closes it", () => {
    const back = vi.spyOn(history, "back");
    mount();
    openSheet();
    setOpen(false);
    flush();
    expect(back).toHaveBeenCalledTimes(1);
    expect(onClose).not.toHaveBeenCalled();
  });
});
