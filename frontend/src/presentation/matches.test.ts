import { describe, expect, it } from "vitest";
import {
  MESSAGES,
  outcomeLabel,
  scorerOptions,
  teamLabel,
  validateMatchInput,
} from "./matches";
import type {
  Attributes,
  DraftResult,
  Match,
  MatchInput,
  SnapshotPlayer,
} from "../types";

const attributes: Attributes = {
  strength: 5, speed: 5, stamina: 5, dribble: 5, shooting: 5,
  passing: 5, intelligence: 5, defence: 5, goalkeeper: 5,
};

function player(playerId: string, name: string): SnapshotPlayer {
  return { playerId, name, attributes, overall: 5 };
}

const draft: DraftResult = {
  id: "d1",
  createdAt: "2026-12-20T10:00:00Z",
  teamCount: 3,
  teams: [
    { id: "t1", number: 1, totalStrength: 10, players: [player("p12", "Zed"), player("p11", "Alex")] },
    { id: "t2", number: 2, totalStrength: 10, players: [player("p21", "Blake")] },
    { id: "t3", number: 3, totalStrength: 10, players: [player("p31", "Casey"), player("p32", "Abe")] },
  ],
};

function input(
  a: { teamId: string; score: number; scorers?: { playerId: string; goals: number }[] },
  b: { teamId: string; score: number; scorers?: { playerId: string; goals: number }[] },
): MatchInput {
  return {
    sides: [
      { scorers: [], ...a },
      { scorers: [], ...b },
    ],
  };
}

describe("labels", () => {
  const side = (teamNumber: number) => ({
    teamId: `t${teamNumber}`, teamNumber, score: 0, unknownGoals: 0, scorers: [],
  });
  const match = (outcome: Match["outcome"]): Pick<Match, "outcome" | "sides"> => ({
    outcome,
    sides: [side(1), side(2)],
  });

  it("names the winner or a draw", () => {
    expect(outcomeLabel(match("a"))).toBe("Team 1 won");
    expect(outcomeLabel(match("b"))).toBe("Team 2 won");
    expect(outcomeLabel(match("draw"))).toBe("Draw");
    expect(teamLabel(3)).toBe("Team 3");
  });
});

describe("validateMatchInput", () => {
  it("accepts a valid match", () => {
    expect(validateMatchInput(input({ teamId: "t1", score: 3 }, { teamId: "t2", score: 1 }), draft)).toEqual({});
  });

  it("blocks the same team on both sides", () => {
    expect(validateMatchInput(input({ teamId: "t1", score: 1 }, { teamId: "t1", score: 1 }), draft)).toEqual({
      "sides[1].teamId": "A match needs two different teams.",
    });
  });

  it("flags unselected or foreign teams", () => {
    const errors = validateMatchInput(input({ teamId: "", score: 1 }, { teamId: "zz", score: 1 }), draft);
    expect(errors["sides[0].teamId"]).toBe(MESSAGES.teamUnknown);
    expect(errors["sides[1].teamId"]).toBe(MESSAGES.teamUnknown);
  });

  it.each([-1, 100, 1.5, Number.NaN])("rejects the score %s", (score) => {
    const errors = validateMatchInput(input({ teamId: "t1", score }, { teamId: "t2", score: 0 }), draft);
    expect(errors["sides[0].score"]).toBe("Score must be a whole number from 0 to 99.");
  });

  it("accepts the score boundaries 0 and 99", () => {
    expect(validateMatchInput(input({ teamId: "t1", score: 0 }, { teamId: "t2", score: 99 }), draft)).toEqual({});
  });

  it("reports every failure at once", () => {
    const errors = validateMatchInput(input({ teamId: "t1", score: -1 }, { teamId: "t1", score: 100 }), draft);
    expect(Object.keys(errors).sort()).toEqual(["sides[0].score", "sides[1].score", "sides[1].teamId"]);
  });
});

describe("validateMatchInput scorers", () => {
  it("blocks assigned goals above the score", () => {
    const errors = validateMatchInput(
      input(
        { teamId: "t1", score: 3, scorers: [{ playerId: "p11", goals: 2 }, { playerId: "p12", goals: 2 }] },
        { teamId: "t2", score: 0 },
      ),
      draft,
    );
    expect(errors).toEqual({ "sides[0].scorers": "Assigned goals cannot exceed the team's score." });
  });

  it("allows another team's player but not a duplicate on one side", () => {
    expect(
      validateMatchInput(
        input({ teamId: "t1", score: 2, scorers: [{ playerId: "p31", goals: 2 }] }, { teamId: "t2", score: 0 }),
        draft,
      ),
    ).toEqual({});
    const errors = validateMatchInput(
      input(
        { teamId: "t1", score: 5, scorers: [{ playerId: "p11", goals: 1 }, { playerId: "p11", goals: 1 }] },
        { teamId: "t2", score: 0 },
      ),
      draft,
    );
    expect(errors["sides[0].scorers[1].playerId"]).toBe("Player is already listed for this team.");
  });

  it("blocks the same player on both sides", () => {
    const errors = validateMatchInput(
      input(
        { teamId: "t1", score: 1, scorers: [{ playerId: "p11", goals: 1 }] },
        { teamId: "t2", score: 1, scorers: [{ playerId: "p11", goals: 1 }] },
      ),
      draft,
    );
    expect(errors).toEqual({ "sides[1].scorers[0].playerId": "A player can only score for one side in a match." });
  });

  it("validates unknown players and goal counts", () => {
    const errors = validateMatchInput(
      input(
        { teamId: "t1", score: 99, scorers: [{ playerId: "nobody", goals: 1 }, { playerId: "p11", goals: 0 }] },
        { teamId: "t2", score: 0 },
      ),
      draft,
    );
    expect(errors["sides[0].scorers[0].playerId"]).toBe("Player is not part of this draft.");
    expect(errors["sides[0].scorers[1].goals"]).toBe("Goals must be a whole number from 1 to 99.");
  });
});

describe("scorerOptions", () => {
  it("lists the team's own players first, each group sorted by name", () => {
    const options = scorerOptions(draft, "t1");
    expect(options.own.map((p) => p.name)).toEqual(["Alex", "Zed"]);
    expect(options.other.map((p) => p.name)).toEqual(["Abe", "Blake", "Casey"]);
  });

  it("puts everyone in 'other' for an unselected team", () => {
    const options = scorerOptions(draft, "");
    expect(options.own).toEqual([]);
    expect(options.other).toHaveLength(5);
  });
});
