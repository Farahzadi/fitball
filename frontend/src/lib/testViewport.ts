interface HappyDomWindow {
  happyDOM: { setViewport(viewport: { width: number; height: number }): void };
}

/** Resizes happy-dom's viewport, firing matchMedia change events. */
export function setViewport(width: number, height = 768): void {
  (window as unknown as HappyDomWindow).happyDOM.setViewport({ width, height });
}
