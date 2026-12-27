import { createSignal } from "solid-js";
import type { AuthRole, AuthState } from "../types";
import { getAuthMe } from "./client";

const DEFAULT_OPEN_AUTH: AuthState = {
  role: "admin",
  restricted: false,
  canManage: true,
  canToggleAttendance: true,
};

const READ_ONLY_FALLBACK: AuthState = {
  role: "viewer",
  restricted: true,
  canManage: false,
  canToggleAttendance: true,
};

const [authState, setAuthState] = createSignal<AuthState>(DEFAULT_OPEN_AUTH);
const [authLoaded, setAuthLoaded] = createSignal(false);

export { authState, authLoaded };

export function authRole(): AuthRole {
  return authState().role;
}

export function authRestricted(): boolean {
  return authState().restricted;
}

export function canManage(): boolean {
  return authState().canManage;
}

export async function initAuth(): Promise<void> {
  try {
    const next = await getAuthMe();
    setAuthState(next);
  } catch {
    // If auth check fails inside Telegram WebApp, fail closed to read-only.
    const inTelegram =
      typeof window !== "undefined" &&
      Boolean(
        (window as { Telegram?: { WebApp?: unknown } }).Telegram?.WebApp,
      );
    setAuthState(inTelegram ? READ_ONLY_FALLBACK : DEFAULT_OPEN_AUTH);
  } finally {
    setAuthLoaded(true);
  }
}

/** Test helper to override auth state cleanly. */
export function setAuthStateForTest(next: AuthState): void {
  setAuthState(next);
  setAuthLoaded(true);
}

/** Test helper to restore default unrestricted state. */
export function resetAuthForTest(): void {
  setAuthState(DEFAULT_OPEN_AUTH);
  setAuthLoaded(false);
}
