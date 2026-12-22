// @vitest-environment happy-dom

import { afterEach, describe, expect, it, vi } from "vitest";
import { createRoot, flush } from "solid-js";
import { useMediaQuery } from "./media";
import { setViewport } from "./testViewport";

const QUERY = "(min-width: 1024px)";

afterEach(() => {
  setViewport(1024, 768);
  vi.restoreAllMocks();
});

describe("useMediaQuery", () => {
  it("starts with the current match state", () => {
    setViewport(500, 800);
    createRoot((dispose) => {
      expect(useMediaQuery(QUERY)()).toBe(false);
      dispose();
    });
    setViewport(1200, 800);
    createRoot((dispose) => {
      expect(useMediaQuery(QUERY)()).toBe(true);
      dispose();
    });
  });

  it("updates when the media query changes", () => {
    setViewport(500, 800);
    let dispose = (): void => undefined;
    const matches = createRoot((d) => {
      dispose = d;
      return useMediaQuery(QUERY);
    });
    expect(matches()).toBe(false);
    setViewport(1200, 800);
    flush();
    expect(matches()).toBe(true);
    dispose();
  });

  it("removes its listener when the owner is disposed", () => {
    const original = window.matchMedia.bind(window);
    const remove = vi.fn();
    window.matchMedia = ((query: string) => {
      const list = original(query);
      const base = list.removeEventListener.bind(list);
      list.removeEventListener = ((...args: Parameters<typeof base>) => {
        remove(...args);
        return base(...args);
      }) as typeof list.removeEventListener;
      return list;
    }) as typeof window.matchMedia;
    try {
      let dispose = (): void => undefined;
      createRoot((d) => {
        dispose = d;
        useMediaQuery(QUERY);
      });
      expect(remove).not.toHaveBeenCalled();
      dispose();
      expect(remove).toHaveBeenCalledWith("change", expect.any(Function));
    } finally {
      window.matchMedia = original;
    }
  });

  it("returns true when matchMedia is missing", () => {
    const original = window.matchMedia;
    // @ts-expect-error simulate an environment without matchMedia
    window.matchMedia = undefined;
    try {
      createRoot((dispose) => {
        expect(useMediaQuery(QUERY)()).toBe(true);
        dispose();
      });
    } finally {
      window.matchMedia = original;
    }
  });
});
