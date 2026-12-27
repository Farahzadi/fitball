import { createSignal } from "solid-js";
import type { DraftHistoryEntry, Player, StoreStatus } from "../types";
import { refreshAttendance } from "./attendance";
import { initAuth } from "./auth";
import { listDraftHistory, listPlayers } from "./client";

const [players, setPlayers] = createSignal<Player[] | null>(null);
const [drafts, setDrafts] = createSignal<DraftHistoryEntry[] | null>(null);
const [playersStatus, setPlayersStatus] = createSignal<StoreStatus>("loading");
const [draftsStatus, setDraftsStatus] = createSignal<StoreStatus>("loading");
const [playersWarning, setPlayersWarning] = createSignal(false);
const [draftsWarning, setDraftsWarning] = createSignal(false);

export {
  players,
  drafts,
  playersStatus,
  draftsStatus,
  playersWarning,
  draftsWarning,
};

export async function initStore(): Promise<void> {
  await Promise.allSettled([
    initAuth(),
    refreshPlayers(),
    refreshDrafts(),
    refreshAttendance(),
  ]);
}

export async function refreshPlayers(): Promise<void> {
  try {
    const next = await listPlayers();
    setPlayers(next);
    setPlayersStatus("ready");
    setPlayersWarning(false);
  } catch {
    if (players() === null) {
      setPlayersStatus("error");
    } else {
      setPlayersWarning(true);
    }
  }
}

export async function refreshDrafts(): Promise<void> {
  try {
    const next = await listDraftHistory();
    setDrafts(next);
    setDraftsStatus("ready");
    setDraftsWarning(false);
  } catch {
    if (drafts() === null) {
      setDraftsStatus("error");
    } else {
      setDraftsWarning(true);
    }
  }
}

export async function refreshDraftsAndPlayers(): Promise<void> {
  await refreshDrafts();
  await refreshPlayers();
}

export function playerBadgeLabel(): string {
  const list = players();
  if (list === null) {
    return "—";
  }
  if (list.length === 0) {
    return "0 Players";
  }
  if (list.length === 1) {
    return "1 Player";
  }
  return `${list.length} Players`;
}

export function draftBadgeLabel(): string {
  const list = drafts();
  if (list === null) {
    return "—";
  }
  if (list.length === 0) {
    return "0 Saved Drafts";
  }
  if (list.length === 1) {
    return "1 Saved Draft";
  }
  return `${list.length} Saved Drafts`;
}

export function newestDraftDate(): string | null {
  const list = drafts();
  if (list === null || list.length === 0) {
    return null;
  }
  return list[0]!.createdAt;
}
