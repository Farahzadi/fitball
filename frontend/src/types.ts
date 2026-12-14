export interface Attributes {
  strength: number;
  speed: number;
  stamina: number;
  dribble: number;
  shooting: number;
  passing: number;
  intelligence: number;
  defence: number;
  goalkeeper: number;
}

export interface PlayerInput {
  name: string;
  attributes: Attributes;
}

export interface Player {
  id: string;
  name: string;
  attributes: Attributes;
  overall: number;
}

export interface SnapshotPlayer {
  playerId: string;
  name: string;
  attributes: Attributes;
  overall: number;
}

export interface HistoryPlayer {
  playerId: string;
  name: string;
  overall: number;
}

export interface Team<TPlayer = SnapshotPlayer> {
  id: string;
  number: number;
  totalStrength: number;
  players: TPlayer[];
}

export interface DraftResult {
  id: string;
  createdAt: string;
  teamCount: number;
  teams: Team<SnapshotPlayer>[];
}

export interface DraftHistoryEntry {
  id: string;
  createdAt: string;
  teamCount: number;
  teams: Team<HistoryPlayer>[];
}

export interface GenerateDraftRequest {
  teamCount?: number;
}

export interface TeamCountResponse {
  teamCount: number;
}

export interface UpdateTeamCountRequest {
  teamCount: number;
}

export interface PlayerListResponse {
  players: Player[];
}

export interface DraftHistoryResponse {
  drafts: DraftHistoryEntry[];
}

export interface ApiFieldError {
  field: string;
  message: string;
}

export interface ApiErrorBody {
  code: string;
  message: string;
  fields?: ApiFieldError[];
}

export interface ApiErrorEnvelope {
  error: ApiErrorBody;
}
