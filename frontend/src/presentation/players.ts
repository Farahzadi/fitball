import type {
  Attributes,
  Player,
  PlayerPresentation,
  PoolStatistics,
  RatingBand,
} from "../types";

export type AttributesKey = keyof Attributes;

export interface AttributeMeta {
  key: AttributesKey;
  label: string;
  abbr: string;
  weight: number;
}

export const ATTRIBUTE_META: readonly AttributeMeta[] = [
  { key: "strength", label: "Strength", abbr: "STR", weight: 1 },
  { key: "speed", label: "Speed", abbr: "SPD", weight: 3 },
  { key: "stamina", label: "Stamina", abbr: "STA", weight: 2 },
  { key: "dribble", label: "Dribble", abbr: "DRI", weight: 3 },
  { key: "shooting", label: "Shooting", abbr: "SHO", weight: 3 },
  { key: "passing", label: "Passing", abbr: "PAS", weight: 3 },
  { key: "intelligence", label: "Intelligence", abbr: "INT", weight: 3 },
  { key: "defence", label: "Defence", abbr: "DEF", weight: 4 },
  { key: "goalkeeper", label: "Goalkeeper", abbr: "GK", weight: 2 },
];

export const TOTAL_WEIGHT = 24;

const ATTRIBUTE_WEIGHTING_LABEL = "9 Attributes • Total Weight: 24";

/**
 * Half-up rounding (never banker's rounding). A correction proportional to
 * the scaled magnitude compensates binary floating-point representation
 * error so exact halves like 1.005 at 2dp round up instead of down.
 */
export function roundHalfUp(value: number, decimals: number): number {
  const factor = 10 ** decimals;
  const scaled = value * factor;
  const correction = Number.EPSILON * Math.max(1, Math.abs(scaled));
  return Math.round(scaled + correction) / factor;
}

export function weightedSum(attributes: Attributes): number {
  return ATTRIBUTE_META.reduce(
    (sum, meta) => sum + attributes[meta.key] * meta.weight,
    0,
  );
}

export function overallFromAttributes(attributes: Attributes): number {
  return roundHalfUp(weightedSum(attributes) / TOTAL_WEIGHT, 1);
}

export function ratingBandOf(overall: number): RatingBand {
  if (overall >= 7) {
    return "good";
  }
  if (overall >= 6) {
    return "warning";
  }
  return "danger";
}

export function plDisplayId(rosterRank: number): string {
  return `PL-${String(rosterRank).padStart(3, "0")}`;
}

export function rosterSeedOf(rosterRank: number): number {
  return Math.floor((rosterRank - 1) / 3) + 1;
}

export function buildPlayerPresentations(
  players: Player[],
): PlayerPresentation[] {
  const sorted = [...players].sort(
    (a, b) => b.overall - a.overall || a.id.localeCompare(b.id),
  );
  return sorted.map((player, index) => {
    const rosterRank = index + 1;
    return {
      id: player.id,
      name: player.name,
      attributes: player.attributes,
      overall: player.overall,
      rosterRank,
      displayId: plDisplayId(rosterRank),
      rosterSeed: rosterSeedOf(rosterRank),
      weightedSum: weightedSum(player.attributes),
      ratingBand: ratingBandOf(player.overall),
      searchText: player.name.trim().toLowerCase(),
    };
  });
}

export function computePoolStatistics(players: Player[]): PoolStatistics {
  const totalPlayers = players.length;
  if (totalPlayers === 0) {
    return {
      totalPlayers: 0,
      averageRating: 0,
      topSeedBase: 0,
      attributeWeighting: ATTRIBUTE_WEIGHTING_LABEL,
    };
  }
  const total = players.reduce((sum, player) => sum + player.overall, 0);
  return {
    totalPlayers,
    averageRating: roundHalfUp(total / totalPlayers, 1),
    topSeedBase: players.filter((player) => player.overall >= 8.2).length,
    attributeWeighting: ATTRIBUTE_WEIGHTING_LABEL,
  };
}

export function rosterSeedOptions(
  players: PlayerPresentation[],
): number[] {
  return [...new Set(players.map((player) => player.rosterSeed))].sort(
    (a, b) => a - b,
  );
}
