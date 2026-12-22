// Presentation derivations for teams and drafts.
//
// Canonical rules: specs/002-screenshot-ui-redesign/research.md §7–8 and
// data-model.md (TeamPresentation, DraftPresentation, derived entity Seed
// "Draft Seed — FR-016, FR-019, FR-023").

import type {
  DraftHistoryEntry,
  DraftPresentation,
  DraftPreview,
  DraftResult,
  DraftSeed,
  HistoryPlayer,
  PlayerPresentation,
  SaveDraftRequest,
  SeedBreakdown,
  SeedTier,
  SnapshotPlayer,
  Team,
  TeamPresentation,
} from "../types";
import { roundHalfUp } from "./players";

export type TeamColorToken = "team-a" | "team-b" | "team-c" | "team-d";

// research.md §7: team letters are fixed by team number. Numbers 1–26 map
// to A–Z; numbers 27–50 map to AA–AZ using the pinned table continuation
// (49 = AW, 50 = AZ; AX and AY are not used by the table).
const TEAM_LETTERS: readonly string[] = [
  "A", "B", "C", "D", "E", "F", "G", "H", "I", "J", "K", "L", "M",
  "N", "O", "P", "Q", "R", "S", "T", "U", "V", "W", "X", "Y", "Z",
  "AA", "AB", "AC", "AD", "AE", "AF", "AG", "AH", "AI", "AJ", "AK",
  "AL", "AM", "AN", "AO", "AP", "AQ", "AR", "AS", "AT", "AU", "AV",
  "AW", "AZ",
];

const COLOR_TOKENS: readonly TeamColorToken[] = [
  "team-a",
  "team-b",
  "team-c",
  "team-d",
];

export function teamLetter(number: number): string {
  return TEAM_LETTERS[number - 1];
}

// research.md §7: fixed names by team number (1 TITANS … 50 HORIZON).
export const TEAM_NAMES: readonly string[] = [
  "TITANS",
  "ROVERS",
  "ATHLETIC",
  "WANDERERS",
  "UNITED",
  "CITY",
  "RANGERS",
  "ROYALS",
  "EAGLES",
  "FALCONS",
  "LIONS",
  "WOLVES",
  "BEARS",
  "SHARKS",
  "STORM",
  "COMETS",
  "THUNDER",
  "BLAZE",
  "VORTEX",
  "PHOENIX",
  "DRAGONS",
  "KNIGHTS",
  "PIRATES",
  "GALAXY",
  "CHAMPIONS",
  "LEGENDS",
  "STRIKERS",
  "DEFENDERS",
  "DYNAMOS",
  "SPARTANS",
  "GLADIATORS",
  "JETS",
  "METEORS",
  "HAWKS",
  "PANTHERS",
  "COBRAS",
  "BISON",
  "MUSTANGS",
  "CYCLONES",
  "SENTINELS",
  "PIONEERS",
  "CRUSADERS",
  "AVENGERS",
  "GUARDIANS",
  "WARRIORS",
  "REBELS",
  "OLYMPIC",
  "INFINITY",
  "VELOCITY",
  "HORIZON",
];

export function teamName(number: number): string {
  return TEAM_NAMES[number - 1];
}

// research.md §7: chip/chart colors repeat the four-color sequence by team
// number. Team 1 is violet (team-a), team 2 blue (team-b), and so on.
export function teamColorToken(number: number): TeamColorToken {
  return COLOR_TOKENS[(number - 1) % 4];
}

export function teamHeading(number: number): string {
  return `TEAM ${teamLetter(number)} — ${teamName(number)}`;
}

type TeamPresentationLike<TPlayer> = {
  id: string;
  number: number;
  letter: string;
  name: string;
  heading: string;
  colorToken: TeamColorToken;
  playerCount: number;
  totalStrength: number;
  average: number;
  progressRatio: number;
  players: TPlayer[];
};

function buildTeamPresentationLike<TPlayer>(
  team: Team<TPlayer>,
  maxTotalStrength: number,
): TeamPresentationLike<TPlayer> {
  const playerCount = team.players.length;
  const totalStrength = team.totalStrength;
  return {
    id: team.id,
    number: team.number,
    letter: teamLetter(team.number),
    name: teamName(team.number),
    heading: teamHeading(team.number),
    colorToken: teamColorToken(team.number),
    playerCount,
    totalStrength,
    average: roundHalfUp(totalStrength / playerCount, 2),
    progressRatio: roundHalfUp(totalStrength / maxTotalStrength, 4),
    players: team.players,
  };
}

export function buildTeamPresentation(
  team: Team<SnapshotPlayer>,
  maxTotalStrength: number,
  displayIdFor: (playerId: string) => string,
): TeamPresentation {
  // Reserved for later member-row PL decoration; players are stored raw.
  void displayIdFor;
  return buildTeamPresentationLike(team, maxTotalStrength);
}

interface DraftMetricsResult {
  totalPoolStrength: number;
  minimumTeamStrength: number;
  maximumTeamStrength: number;
  variance: number;
  balanceLabel: string | null;
}

function computeMetrics(totals: number[]): DraftMetricsResult {
  const totalPoolStrength = roundHalfUp(
    totals.reduce((sum, total) => sum + total, 0),
    1,
  );
  const minimumTeamStrength = Math.min(...totals);
  const maximumTeamStrength = Math.max(...totals);
  const variance = roundHalfUp(maximumTeamStrength - minimumTeamStrength, 1);
  return {
    totalPoolStrength,
    minimumTeamStrength,
    maximumTeamStrength,
    variance,
    balanceLabel: variance <= 0.5 ? "Highly Balanced" : null,
  };
}

export function draftMetrics(teams: TeamPresentation[]): DraftMetricsResult {
  return computeMetrics(teams.map((team) => team.totalStrength));
}

export function seedTierSummaryOf(q: number, r: number): string {
  return r === 0 ? `${q} Complete` : `${q} Complete + Remainder`;
}

function squadLabel(count: number, size: number): string {
  return count === 1 ? `1 team of ${size}` : `${count} teams of ${size}`;
}

export function sizeDistributionOf(n: number, k: number): string {
  const q = Math.floor(n / k);
  const r = n % k;
  const groups: string[] = [];
  if (r > 0) groups.push(squadLabel(r, q + 1));
  if (k - r > 0) groups.push(squadLabel(k - r, q));
  return groups.join(", ");
}

function pad2(value: number): string {
  return String(value).padStart(2, "0");
}

export function formatUtcDisplay(iso: string): string {
  const date = new Date(iso);
  const year = String(date.getUTCFullYear()).padStart(4, "0");
  return (
    `${year}-${pad2(date.getUTCMonth() + 1)}-${pad2(date.getUTCDate())}` +
    ` ${pad2(date.getUTCHours())}:${pad2(date.getUTCMinutes())}:${pad2(date.getUTCSeconds())}`
  );
}

export function padTitleNumber(n: number): string {
  return String(n).padStart(3, "0");
}

export function filenameStemOf(titleNumber: number): string {
  return `pitchdraft-draft-${padTitleNumber(titleNumber)}`;
}

function averageOverall(members: PlayerPresentation[]): number {
  const sum = members.reduce((total, player) => total + player.overall, 0);
  return roundHalfUp(sum / members.length, 1);
}

export function buildSeedBreakdown(
  players: PlayerPresentation[],
  teamCount: number,
): SeedBreakdown {
  const playerCount = players.length;
  if (teamCount < 2 || teamCount > playerCount) {
    throw new RangeError(
      `teamCount must be between 2 and the player count (${playerCount}); received ${teamCount}`,
    );
  }
  const q = Math.floor(playerCount / teamCount);
  const r = playerCount % teamCount;
  const complete: SeedTier[] = [];
  for (let tier = 1; tier <= q; tier += 1) {
    const members = players.slice((tier - 1) * teamCount, tier * teamCount);
    complete.push({
      seedNumber: tier,
      members,
      average: averageOverall(members),
    });
  }
  const remainderMembers = players.slice(playerCount - r);
  const remainder: SeedTier | null =
    r === 0
      ? null
      : {
          seedNumber: 0,
          members: remainderMembers,
          average: averageOverall(remainderMembers),
        };
  return { complete, remainder, q, r };
}

export function seedLabelOf(seed: number): string {
  return seed === 0 ? "Remainder" : `Seed ${seed}`;
}

interface SeededDraftLike {
  teamCount: number;
  teams: {
    number: number;
    players: { playerId: string; overall: number; seed?: DraftSeed }[];
  }[];
}

/**
 * Resolves each member's draft-seed label (`Seed N` or `Remainder`). Drafts
 * that store seeds (feature 003) use them directly, because ties at a seed
 * boundary are broken at random. Older drafts without stored seeds derive
 * labels from the order feature 001 generated with (overall DESC, playerId
 * ASC): q = floor(n/k) complete seeds of k players, and the final r = n mod k
 * players are `Remainder`. Keyed by `playerId`; each player appears once per
 * draft.
 */
export function draftSeedLabels(
  draft: SeededDraftLike,
): ReadonlyMap<string, string> {
  const members = draft.teams.flatMap((team) => team.players);
  const labels = new Map<string, string>();
  if (members.length > 0 && members.every((player) => typeof player.seed === "number")) {
    for (const player of members) {
      labels.set(player.playerId, seedLabelOf(player.seed as number));
    }
    return labels;
  }
  const sorted = [...members].sort(
    (a, b) => b.overall - a.overall || (a.playerId < b.playerId ? -1 : a.playerId > b.playerId ? 1 : 0),
  );
  const n = sorted.length;
  const k = draft.teamCount;
  const r = n % k;
  sorted.forEach((player, index) => {
    const rank = index + 1;
    labels.set(
      player.playerId,
      rank > n - r ? "Remainder" : `Seed ${Math.floor((rank - 1) / k) + 1}`,
    );
  });
  return labels;
}

/** Numbers of the teams that received a remainder player, ascending. */
export function remainderTeamNumbers(draft: SeededDraftLike): number[] {
  const labels = draftSeedLabels(draft);
  return draft.teams
    .filter((team) => team.players.some((player) => labels.get(player.playerId) === "Remainder"))
    .map((team) => team.number)
    .sort((a, b) => a - b);
}

export const PREVIEW_ID = "preview";

/**
 * Shapes an unsaved preview like a saved result so the result presentation
 * (team cards, chips, export, print) can be reused. Team ids are synthetic.
 */
export function previewAsDraftResult(preview: DraftPreview): DraftResult {
  return {
    id: PREVIEW_ID,
    createdAt: preview.generatedAt,
    teamCount: preview.teamCount,
    teams: preview.teams.map((team) => ({
      id: `${PREVIEW_ID}-team-${team.number}`,
      number: team.number,
      totalStrength: team.totalStrength,
      players: team.players,
    })),
  };
}

/** The save request for a preview: the shown teams, unchanged. */
export function saveRequestOf(preview: DraftPreview): SaveDraftRequest {
  return {
    teamCount: preview.teamCount,
    teams: preview.teams.map((team) => ({
      number: team.number,
      players: team.players.map((player) => ({
        playerId: player.playerId,
        seed: player.seed ?? 0,
        attributes: player.attributes,
      })),
    })),
  };
}

/** Export filename stem for an unsaved preview, from its generation time. */
export function previewFilenameStemOf(generatedAt: string): string {
  const digits = formatUtcDisplay(generatedAt).replace(/[-:]/g, "");
  return `pitchdraft-preview-${digits.replace(" ", "-")}`;
}

interface DraftLike<TPlayer> {
  id: string;
  createdAt: string;
  teamCount: number;
  teams: Team<TPlayer>[];
}

interface DraftPresentationLike<TPlayer> {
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
  teams: TeamPresentationLike<TPlayer>[];
}

function buildDraftPresentationLike<TPlayer>(
  draft: DraftLike<TPlayer>,
  titleNumber: number,
  isNewest: boolean,
): DraftPresentationLike<TPlayer> {
  const maxTotalStrength = Math.max(
    ...draft.teams.map((team) => team.totalStrength),
  );
  const teams = draft.teams.map((team) =>
    buildTeamPresentationLike(team, maxTotalStrength),
  );
  const metrics = computeMetrics(draft.teams.map((team) => team.totalStrength));
  const totalPlayers = draft.teams.reduce(
    (sum, team) => sum + team.players.length,
    0,
  );
  const q = Math.floor(totalPlayers / draft.teamCount);
  const r = totalPlayers % draft.teamCount;
  return {
    id: draft.id,
    createdAt: draft.createdAt,
    createdDisplay: formatUtcDisplay(draft.createdAt),
    teamCount: draft.teamCount,
    titleNumber,
    title:
      `Draft Result #${padTitleNumber(titleNumber)}` +
      (isNewest ? " — Current Session" : ""),
    ...metrics,
    seedTierSummary: seedTierSummaryOf(q, r),
    sizeDistribution: sizeDistributionOf(totalPlayers, draft.teamCount),
    filenameStem: filenameStemOf(titleNumber),
    teams,
  };
}

export function buildDraftPresentation(
  draft: DraftResult,
  titleNumber: number,
  isNewest: boolean,
  displayIdFor: (playerId: string) => string,
): DraftPresentation {
  // Reserved for later member-row PL decoration; players are stored raw.
  void displayIdFor;
  return buildDraftPresentationLike(draft, titleNumber, isNewest);
}

export interface HistoryTeamPresentation
  extends Omit<TeamPresentation, "players"> {
  players: HistoryPlayer[];
}

export interface HistoryDraftPresentation
  extends Omit<DraftPresentation, "teams"> {
  teams: HistoryTeamPresentation[];
}

export function buildDraftPresentations(
  entries: DraftHistoryEntry[],
  displayIdFor: (playerId: string) => string,
): HistoryDraftPresentation[] {
  // Reserved for list-view member-row decoration; players are stored raw.
  void displayIdFor;
  const oldestFirst = [...entries].sort((a, b) => {
    const timeDelta = Date.parse(a.createdAt) - Date.parse(b.createdAt);
    if (timeDelta !== 0) return timeDelta;
    return a.id < b.id ? -1 : a.id > b.id ? 1 : 0;
  });
  const titleNumberByEntry = new Map<string, number>();
  oldestFirst.forEach((entry, index) => {
    if (!titleNumberByEntry.has(entry.id)) {
      titleNumberByEntry.set(entry.id, index + 1);
    }
  });
  const newest = entries.length > 0 ? entries[0] : undefined;
  return entries.map((entry) =>
    buildDraftPresentationLike(
      entry,
      titleNumberByEntry.get(entry.id) ?? 0,
      entry === newest,
    ),
  );
}
