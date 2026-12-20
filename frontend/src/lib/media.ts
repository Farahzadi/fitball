import { createSignal, onCleanup } from "solid-js";
import type { Accessor } from "solid-js";

/**
 * Reactive `window.matchMedia(query).matches`. Falls back to `true` (the
 * desktop layout) where matchMedia is unavailable.
 */
export function useMediaQuery(query: string): Accessor<boolean> {
  if (typeof window === "undefined" || typeof window.matchMedia !== "function") {
    return () => true;
  }
  const list = window.matchMedia(query);
  const [matches, setMatches] = createSignal(list.matches);
  const onChange = (event: MediaQueryListEvent): void => {
    setMatches(event.matches);
  };
  list.addEventListener("change", onChange);
  onCleanup(() => list.removeEventListener("change", onChange));
  return matches;
}
