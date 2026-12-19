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

/**
 * Seed a drafted player came from: 1..q for complete seeds, 0 for the
 * remainder, null (or absent) for drafts saved before seeds were stored.
 */
export type DraftSeed = number | null;

export interface SnapshotPlayer {
  playerId: string;
  name: string;
  attributes: Attributes;
  overall: number;
  seed?: DraftSeed;
}

export interface HistoryPlayer {
  playerId: string;
  name: string;
  overall: number;
  seed?: DraftSeed;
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

export interface PreviewTeam {
  number: number;
  totalStrength: number;
  players: SnapshotPlayer[];
}

/** An unsaved, randomized draft (POST /drafts/preview). */
export interface DraftPreview {
  teamCount: number;
  generatedAt: string;
  balanceGap: number;
  balanceWithinLimit: boolean;
  teams: PreviewTeam[];
}

export interface PreviewDraftRequest {
  playerIds: string[];
  teamCount?: number;
}

export interface SaveDraftPlayer {
  playerId: string;
  seed: number;
  attributes: Attributes;
}

/** A previewed assignment submitted for saving (POST /drafts). */
export interface SaveDraftRequest {
  teamCount: number;
  teams: { number: number; players: SaveDraftPlayer[] }[];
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

export type RatingBand = "good" | "warning" | "danger";

export interface PlayerPresentation {
  id: string;
  name: string;
  attributes: Attributes;
  overall: number;
  rosterRank: number;
  displayId: string;
  rosterSeed: number;
  weightedSum: number;
  ratingBand: RatingBand;
  searchText: string;
}

export interface PoolStatistics {
  totalPlayers: number;
  averageRating: number;
  topSeedBase: number;
  attributeWeighting: string;
}

export interface TeamPresentation {
  id: string;
  number: number;
  letter: string;
  name: string;
  heading: string;
  colorToken: "team-a" | "team-b" | "team-c" | "team-d";
  playerCount: number;
  totalStrength: number;
  average: number;
  progressRatio: number;
  players: SnapshotPlayer[];
}

export interface DraftPresentation {
  id: string;
  createdAt: string;
  createdDisplay: string;
  teamCount: number;
  titleNumber: number;
  title: string;
  totalPoolStrength: number;
  minimumTeamStrength: number;
  maximumTeamStrength: number;
  variance: number;
  balanceLabel: string | null;
  seedTierSummary: string;
  sizeDistribution: string;
  filenameStem: string;
  teams: TeamPresentation[];
}

export interface SeedTier {
  seedNumber: number;
  members: PlayerPresentation[];
  average: number;
}

export interface SeedBreakdown {
  complete: SeedTier[];
  remainder: SeedTier | null;
  q: number;
  r: number;
}

export type CurrentRatingState =
  | { status: "loading" }
  | { status: "loaded"; current: Player }
  | { status: "unavailable" };

export interface RatingSnapshotComparison {
  snapshot: SnapshotPlayer;
  currentState: CurrentRatingState;
}

export type DrawerMode = "create" | "edit";

export type StoreStatus = "loading" | "ready" | "error";
