import { createSignal } from "solid-js";
import type { AttendanceState, StoreStatus } from "../types";
import {
  clearAttendance,
  getAttendance,
  setPlayerAttendance,
} from "./client";

const [attendance, setAttendance] = createSignal<AttendanceState | null>(null);
const [attendanceStatus, setAttendanceStatus] =
  createSignal<StoreStatus>("loading");
const [attendanceWarning, setAttendanceWarning] = createSignal(false);

export { attendance, attendanceStatus, attendanceWarning };

export async function refreshAttendance(): Promise<void> {
  try {
    const next = await getAttendance();
    setAttendance(next);
    setAttendanceStatus("ready");
    setAttendanceWarning(false);
  } catch {
    if (attendance() === null) {
      setAttendanceStatus("error");
    } else {
      setAttendanceWarning(true);
    }
  }
}

export async function updatePlayerAttendance(
  playerId: string,
  present: boolean,
): Promise<AttendanceState> {
  const next = await setPlayerAttendance(playerId, present);
  setAttendance(next);
  setAttendanceStatus("ready");
  setAttendanceWarning(false);
  return next;
}

export async function resetWeeklyAttendance(): Promise<AttendanceState> {
  const next = await clearAttendance();
  setAttendance(next);
  setAttendanceStatus("ready");
  setAttendanceWarning(false);
  return next;
}

export function presentPlayerIds(): readonly string[] {
  return attendance()?.presentPlayerIds ?? [];
}

export function attendanceBadgeLabel(): string {
  const state = attendance();
  if (state === null) {
    return "—";
  }
  const count = state.presentPlayerIds.length;
  return `${count} Present`;
}

/** Test helper. */
export function setAttendanceForTest(next: AttendanceState | null): void {
  setAttendance(next);
  setAttendanceStatus(next === null ? "loading" : "ready");
  setAttendanceWarning(false);
}
