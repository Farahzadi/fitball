import type {
  DraftResult,
  Match,
  MatchInput,
  SnapshotPlayer,
} from "../types";

export const MAX_SCORE = 99;

export const MESSAGES = {
  sides: "A match needs exactly two teams.",
  teamUnknown: "Team is not part of this draft.",
  teamSame: "A match needs two different teams.",
  score: "Score must be a whole number from 0 to 99.",
  playerUnknown: "Player is not part of this draft.",
  goals: "Goals must be a whole number from 1 to 99.",
  playerDuplicate: "Player is already listed for this team.",
  playerBothSides: "A player can only score for one side in a match.",
  goalSum: "Assigned goals cannot exceed the team's score.",
} as const;

/** Field path -> message, mirroring the backend's validation paths. */
export type MatchFieldErrors = Record<string, string>;

export function teamLabel(teamNumber: number): string {
  return `Team ${teamNumber}`;
}

/** "Team 1 won", "Team 2 won" or "Draw". */
export function outcomeLabel(match: Pick<Match, "outcome" | "sides">): string {
  switch (match.outcome) {
    case "a":
      return `${teamLabel(match.sides[0].teamNumber)} won`;
    case "b":
      return `${teamLabel(match.sides[1].teamNumber)} won`;
    default:
      return "Draw";
  }
}

const isWholeNumber = (value: number, min: number, max: number): boolean =>
  Number.isInteger(value) && value >= min && value <= max;

/**
 * Client-side pre-validation that mirrors `domain.ValidateMatch`, so the form
 * can block a save before the request. Reports every failure.
 */
export function validateMatchInput(
  input: MatchInput,
  draft: DraftResult,
): MatchFieldErrors {
  const errors: MatchFieldErrors = {};
  if (input.sides.length !== 2) {
    errors["sides"] = MESSAGES.sides;
    return errors;
  }
  const teamIds = new Set(draft.teams.map((team) => team.id));
  const playerIds = new Set(
    draft.teams.flatMap((team) => team.players.map((player) => player.playerId)),
  );

  const validTeam = [false, false];
  const validScore = [false, false];
  input.sides.forEach((side, index) => {
    validTeam[index] = teamIds.has(side.teamId);
    if (!validTeam[index]) {
      errors[`sides[${index}].teamId`] = MESSAGES.teamUnknown;
    }
    validScore[index] = isWholeNumber(side.score, 0, MAX_SCORE);
    if (!validScore[index]) {
      errors[`sides[${index}].score`] = MESSAGES.score;
    }
  });
  if (
    validTeam[0] &&
    validTeam[1] &&
    input.sides[0].teamId === input.sides[1].teamId
  ) {
    errors["sides[1].teamId"] = MESSAGES.teamSame;
  }

  const firstSide = new Set<string>();
  input.sides.forEach((side, index) => {
    const seen = new Set<string>();
    let total = 0;
    side.scorers.forEach((scorer, scorerIndex) => {
      const path = `sides[${index}].scorers[${scorerIndex}]`;
      if (!playerIds.has(scorer.playerId)) {
        errors[`${path}.playerId`] = MESSAGES.playerUnknown;
      } else if (seen.has(scorer.playerId)) {
        errors[`${path}.playerId`] = MESSAGES.playerDuplicate;
      } else if (index === 1 && firstSide.has(scorer.playerId)) {
        errors[`${path}.playerId`] = MESSAGES.playerBothSides;
      }
      seen.add(scorer.playerId);
      if (index === 0) {
        firstSide.add(scorer.playerId);
      }
      if (isWholeNumber(scorer.goals, 1, MAX_SCORE)) {
        total += scorer.goals;
      } else {
        errors[`${path}.goals`] = MESSAGES.goals;
      }
    });
    if (validScore[index] && total > side.score) {
      errors[`sides[${index}].scorers`] = MESSAGES.goalSum;
    }
  });
  return errors;
}

export interface ScorerOptions {
  /** Players drafted into the side's own team, sorted by name. */
  own: SnapshotPlayer[];
  /** Everyone else in the draft, sorted by name. */
  other: SnapshotPlayer[];
}

const byName = (a: SnapshotPlayer, b: SnapshotPlayer): number =>
  a.name.localeCompare(b.name) || a.playerId.localeCompare(b.playerId);

/** Scorer picker contents for a side: its own drafted players, then the rest. */
export function scorerOptions(draft: DraftResult, teamId: string): ScorerOptions {
  const own: SnapshotPlayer[] = [];
  const other: SnapshotPlayer[] = [];
  for (const team of draft.teams) {
    (team.id === teamId ? own : other).push(...team.players);
  }
  return { own: own.sort(byName), other: other.sort(byName) };
}
