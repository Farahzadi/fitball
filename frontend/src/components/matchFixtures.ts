// Shared fixtures for the match component tests.
import type {
  Attributes,
  DraftResult,
  Match,
  MatchScorer,
  MatchSession,
  SnapshotPlayer,
  StandingRow,
} from "../types";

const attributes: Attributes = {
  strength: 5, speed: 5, stamina: 5, dribble: 5, shooting: 5,
  passing: 5, intelligence: 5, defence: 5, goalkeeper: 5,
};

function player(playerId: string, name: string): SnapshotPlayer {
  return { playerId, name, attributes, overall: 5 };
}

export const DRAFT_ID = "54d9c44b-b3a9-4386-9ae6-01db6b7a1db9";

export function makeDraft(teamCount = 3): DraftResult {
  const names = ["Alex", "Blake", "Casey", "Drew", "Eli", "Fran", "Gus", "Hana"];
  return {
    id: DRAFT_ID,
    createdAt: "2026-12-20T10:00:00Z",
    teamCount,
    teams: Array.from({ length: teamCount }, (_, index) => ({
      id: `t${index + 1}`,
      number: index + 1,
      totalStrength: 10,
      players: [
        player(`p${index + 1}1`, names[index * 2] ?? `Player ${index + 1}1`),
        player(`p${index + 1}2`, names[index * 2 + 1] ?? `Player ${index + 1}2`),
      ],
    })),
  };
}

export function matchOf(
  number: number,
  a: { team: number; score: number; scorers?: MatchScorer[]; unknown?: number },
  b: { team: number; score: number; scorers?: MatchScorer[]; unknown?: number },
): Match {
  const side = (value: typeof a) => ({
    teamId: `t${value.team}`,
    teamNumber: value.team,
    score: value.score,
    unknownGoals:
      value.unknown ??
      value.score - (value.scorers ?? []).reduce((sum, scorer) => sum + scorer.goals, 0),
    scorers: value.scorers ?? [],
  });
  return {
    id: `m${number}`,
    number,
    loggedAt: "2026-12-20T19:41:07.120Z",
    outcome: a.score > b.score ? "a" : b.score > a.score ? "b" : "draw",
    sides: [side(a), side(b)],
  };
}

export function sessionOf(
  matches: Match[] = [],
  extra: Partial<MatchSession> = {},
  teamCount = 3,
): MatchSession {
  const standings: StandingRow[] = Array.from({ length: teamCount }, (_, index) => ({
    teamId: `t${index + 1}`,
    teamNumber: index + 1,
    position: index + 1,
    played: 0, won: 0, drawn: 0, lost: 0,
    goalsFor: 0, goalsAgainst: 0, goalDifference: 0,
  }));
  return {
    draftId: DRAFT_ID,
    matches,
    standings,
    mostWins: [],
    mostLosses: [],
    topScorers: [],
    ...extra,
  };
}
