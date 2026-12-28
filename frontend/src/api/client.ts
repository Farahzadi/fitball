import type {
  ApiErrorEnvelope,
  ApiFieldError,
  AttendanceState,
  AuthState,
  DraftHistoryEntry,
  DraftHistoryResponse,
  DraftResult,
  DraftPreview,
  MatchInput,
  MatchSession,
  PreviewDraftRequest,
  SaveDraftRequest,
  Player,
  PlayerInput,
  PlayerListResponse,
  TeamCountResponse,
  UpdateTeamCountRequest,
} from "../types";

const API_BASE = "/api/v1";

function telegramInitData(): string {
  if (typeof window === "undefined") {
    return "";
  }
  const tg = (
    window as { Telegram?: { WebApp?: { initData?: unknown } } }
  ).Telegram;
  return typeof tg?.WebApp?.initData === "string" ? tg.WebApp.initData : "";
}

export interface ApiRequestOptions extends Omit<RequestInit, "body"> {
  body?: unknown;
}

export class ApiClientError extends Error {
  readonly status: number;
  readonly code: string;
  readonly fields: ApiFieldError[];
  readonly fieldErrors: Readonly<Record<string, string>>;
  readonly globalMessage: string | null;

  constructor(
    message: string,
    code: string,
    status: number,
    fields: ApiFieldError[] = [],
  ) {
    super(message);
    this.name = "ApiClientError";
    this.status = status;
    this.code = code;
    this.fields = fields;
    this.fieldErrors = Object.fromEntries(
      fields.map((field) => [field.field, field.message]),
    );
    this.globalMessage = fields.length === 0 ? message : null;
  }
}

function invalidResponse(status: number): ApiClientError {
  return new ApiClientError(
    "The server returned an invalid response.",
    "INVALID_RESPONSE",
    status,
  );
}

function isAbortError(error: unknown): boolean {
  return (
    typeof error === "object" &&
    error !== null &&
    "name" in error &&
    error.name === "AbortError"
  );
}

function networkError(error: unknown): ApiClientError {
  if (isAbortError(error)) {
    throw error;
  }
  return new ApiClientError(
    "Unable to reach the server. Check your connection and try again.",
    "NETWORK_ERROR",
    0,
  );
}

function parseErrorEnvelope(value: unknown): ApiErrorEnvelope | null {
  if (typeof value !== "object" || value === null || !("error" in value)) {
    return null;
  }
  const error = value.error;
  if (
    typeof error !== "object" ||
    error === null ||
    !("code" in error) ||
    !("message" in error) ||
    typeof error.code !== "string" ||
    typeof error.message !== "string"
  ) {
    return null;
  }

  let fields: ApiFieldError[] = [];
  if ("fields" in error && error.fields !== undefined) {
    if (!Array.isArray(error.fields)) {
      return null;
    }
    fields = error.fields.map((field) => {
      if (
        typeof field !== "object" ||
        field === null ||
        !("field" in field) ||
        !("message" in field) ||
        typeof field.field !== "string" ||
        typeof field.message !== "string"
      ) {
        throw invalidResponse(0);
      }
      return { field: field.field, message: field.message };
    });
  }

  return {
    error: {
      code: error.code,
      message: error.message,
      ...(fields.length > 0 ? { fields } : {}),
    },
  };
}

export async function apiFetch<T>(
  path: string,
  options: ApiRequestOptions = {},
): Promise<T> {
  const { body, headers: suppliedHeaders, ...init } = options;
  const headers = new Headers(suppliedHeaders);
  headers.set("Accept", "application/json");
  const initData = telegramInitData();
  if (initData !== "" && !headers.has("X-Telegram-Init-Data")) {
    headers.set("X-Telegram-Init-Data", initData);
  }

  let requestBody: BodyInit | undefined;
  if (body !== undefined) {
    headers.set("Content-Type", "application/json");
    requestBody = JSON.stringify(body);
  }

  const normalizedPath = path.startsWith("/") ? path : `/${path}`;
  let response: Response;
  try {
    response = await fetch(`${API_BASE}${normalizedPath}`, {
      ...init,
      headers,
      body: requestBody,
      credentials: "same-origin",
    });
  } catch (error) {
    throw networkError(error);
  }

  let responseText: string;
  try {
    responseText = await response.text();
  } catch (error) {
    throw networkError(error);
  }

  if (responseText.trim() === "") {
    if (response.ok) {
      return undefined as T;
    }
    throw invalidResponse(response.status);
  }

  let payload: unknown;
  try {
    payload = JSON.parse(responseText);
  } catch {
    throw invalidResponse(response.status);
  }

  if (!response.ok) {
    let envelope: ApiErrorEnvelope | null;
    try {
      envelope = parseErrorEnvelope(payload);
    } catch {
      throw invalidResponse(response.status);
    }
    if (!envelope) {
      throw invalidResponse(response.status);
    }
    throw new ApiClientError(
      envelope.error.message,
      envelope.error.code,
      response.status,
      envelope.error.fields ?? [],
    );
  }

  return payload as T;
}

export type PlayerRequestOptions = Omit<ApiRequestOptions, "body" | "method">;

export function createPlayer(
  input: PlayerInput,
  options: PlayerRequestOptions = {},
): Promise<Player> {
  return apiFetch<Player>("/players", {
    ...options,
    method: "POST",
    body: input,
  });
}

export async function listPlayers(
  options: PlayerRequestOptions = {},
): Promise<Player[]> {
  const response = await apiFetch<PlayerListResponse>("/players", options);
  return response.players;
}

export function updatePlayer(
  playerId: string,
  input: PlayerInput,
  options: PlayerRequestOptions = {},
): Promise<Player> {
  return apiFetch<Player>(`/players/${encodeURIComponent(playerId)}`, {
    ...options,
    method: "PUT",
    body: input,
  });
}

/** Generates a randomized, unsaved draft from the selected players. */
export function previewDraft(
  input: PreviewDraftRequest,
  options: PlayerRequestOptions = {},
): Promise<DraftPreview> {
  return apiFetch<DraftPreview>("/drafts/preview", {
    ...options,
    method: "POST",
    body: input,
  });
}

/** Saves a previewed assignment exactly as shown. */
export function saveDraft(
  input: SaveDraftRequest,
  options: PlayerRequestOptions = {},
): Promise<DraftResult> {
  return apiFetch<DraftResult>("/drafts", {
    ...options,
    method: "POST",
    body: input,
  });
}

export async function listDraftHistory(
  options: PlayerRequestOptions = {},
): Promise<DraftHistoryEntry[]> {
  const response = await apiFetch<DraftHistoryResponse>("/drafts", options);
  return response.drafts;
}

export function getDraftResult(
  draftId: string,
  options: PlayerRequestOptions = {},
): Promise<DraftResult> {
  return apiFetch<DraftResult>(`/drafts/${encodeURIComponent(draftId)}`, options);
}

export async function getTeamCount(
  options: PlayerRequestOptions = {},
): Promise<number> {
  const response = await apiFetch<TeamCountResponse>("/settings/team-count", options);
  return response.teamCount;
}

export async function updateTeamCount(
  teamCount: number,
  options: PlayerRequestOptions = {},
): Promise<number> {
  const body: UpdateTeamCountRequest = { teamCount };
  const response = await apiFetch<TeamCountResponse>("/settings/team-count", {
    ...options,
    method: "PUT",
    body,
  });
  return response.teamCount;
}

function matchesPath(draftId: string, matchId?: string): string {
  const base = `/drafts/${encodeURIComponent(draftId)}/matches`;
  return matchId === undefined ? base : `${base}/${encodeURIComponent(matchId)}`;
}

/** Matches, standings and top scorers of a saved draft. */
export function getMatchSession(
  draftId: string,
  options: PlayerRequestOptions = {},
): Promise<MatchSession> {
  return apiFetch<MatchSession>(matchesPath(draftId), options);
}

export function createMatch(
  draftId: string,
  input: MatchInput,
  options: PlayerRequestOptions = {},
): Promise<MatchSession> {
  return apiFetch<MatchSession>(matchesPath(draftId), {
    ...options,
    method: "POST",
    body: input,
  });
}

export function updateMatch(
  draftId: string,
  matchId: string,
  input: MatchInput,
  options: PlayerRequestOptions = {},
): Promise<MatchSession> {
  return apiFetch<MatchSession>(matchesPath(draftId, matchId), {
    ...options,
    method: "PUT",
    body: input,
  });
}

export function deleteMatch(
  draftId: string,
  matchId: string,
  options: PlayerRequestOptions = {},
): Promise<MatchSession> {
  return apiFetch<MatchSession>(matchesPath(draftId, matchId), {
    ...options,
    method: "DELETE",
  });
}

export function getAuthMe(
  options: PlayerRequestOptions = {},
): Promise<AuthState> {
  return apiFetch<AuthState>("/auth/me", options);
}

export function getAttendance(
  options: PlayerRequestOptions = {},
): Promise<AttendanceState> {
  return apiFetch<AttendanceState>("/attendance", options);
}

export function setPlayerAttendance(
  playerId: string,
  present: boolean,
  options: PlayerRequestOptions = {},
): Promise<AttendanceState> {
  return apiFetch<AttendanceState>(
    `/attendance/${encodeURIComponent(playerId)}`,
    {
      ...options,
      method: "PUT",
      body: { present },
    },
  );
}

export function clearAttendance(
  options: PlayerRequestOptions = {},
): Promise<AttendanceState> {
  return apiFetch<AttendanceState>("/attendance", {
    ...options,
    method: "DELETE",
  });
}
