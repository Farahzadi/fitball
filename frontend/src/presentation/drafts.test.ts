import { describe, expect, it } from "vitest";
import type {
  Attributes,
  DraftHistoryEntry,
  DraftResult,
  HistoryPlayer,
  PlayerPresentation,
  SnapshotPlayer,
  Team,
  TeamPresentation,
} from "../types";
import {
  buildDraftPresentation,
  buildDraftPresentations,
  buildSeedBreakdown,
  buildTeamPresentation,
  draftMetrics,
  filenameStemOf,
  formatUtcDisplay,
  padTitleNumber,
  seedTierSummaryOf,
  sizeDistributionOf,
  TEAM_NAMES,
  teamColorToken,
  teamHeading,
  teamLetter,
  teamName,
} from "./drafts";

function attributes(base: number): Attributes {
  return {
    strength: base,
    speed: base,
    stamina: base,
    dribble: base,
    shooting: base,
    passing: base,
    intelligence: base,
    defence: base,
    goalkeeper: base,
  };
}

function snapshotPlayer(
  playerId: string,
  name: string,
  overall: number,
): SnapshotPlayer {
  return {
    playerId,
    name,
    attributes: attributes(Math.max(1, Math.round(overall))),
    overall,
  };
}

function historyPlayer(
  playerId: string,
  name: string,
  overall: number,
): HistoryPlayer {
  return { playerId, name, overall };
}

function team<TPlayer>(
  number: number,
  totalStrength: number,
  players: TPlayer[],
): Team<TPlayer> {
  return { id: `team-${number}`, number, totalStrength, players };
}

function playerPresentation(id: string, overall: number): PlayerPresentation {
  return {
    id,
    name: `Player ${id}`,
    attributes: attributes(7),
    overall,
    rosterRank: 0,
    displayId: "PL-000",
    rosterSeed: 1,
    weightedSum: 0,
    ratingBand: overall >= 7 ? "good" : overall >= 6 ? "warning" : "danger",
    searchText: `player ${id}`,
  };
}

function teamPresentation(totalStrength: number): TeamPresentation {
  return {
    id: "t",
    number: 1,
    letter: "A",
    name: "TITANS",
    heading: "TEAM A — TITANS",
    colorToken: "team-a",
    playerCount: 1,
    totalStrength,
    average: totalStrength,
    progressRatio: 1,
    players: [],
  };
}

describe("team identity", () => {
  it("maps letters across the A–Z and AA–AZ boundaries", () => {
    expect(teamLetter(1)).toBe("A");
    expect(teamLetter(4)).toBe("D");
    expect(teamLetter(26)).toBe("Z");
    expect(teamLetter(27)).toBe("AA");
    expect(teamLetter(49)).toBe("AW");
    expect(teamLetter(50)).toBe("AZ");
  });

  it("ships the 50 fixed names from research §7", () => {
    expect(TEAM_NAMES).toHaveLength(50);
    expect(teamName(1)).toBe("TITANS");
    expect(teamName(4)).toBe("WANDERERS");
    expect(teamName(26)).toBe("LEGENDS");
    expect(teamName(27)).toBe("STRIKERS");
    expect(teamName(50)).toBe("HORIZON");
  });

  it("cycles the four color tokens by team number", () => {
    expect(teamColorToken(1)).toBe("team-a");
    expect(teamColorToken(2)).toBe("team-b");
    expect(teamColorToken(3)).toBe("team-c");
    expect(teamColorToken(4)).toBe("team-d");
    expect(teamColorToken(5)).toBe("team-a");
    expect(teamColorToken(27)).toBe("team-c");
    expect(teamColorToken(50)).toBe("team-b");
  });

  it("builds the em-dash heading", () => {
    expect(teamHeading(1)).toBe("TEAM A — TITANS");
    expect(teamHeading(27)).toBe("TEAM AA — STRIKERS");
    expect(teamHeading(50)).toBe("TEAM AZ — HORIZON");
  });
});

describe("buildTeamPresentation", () => {
  it("derives identity, average and progress from team data", () => {
    const players = [
      snapshotPlayer("p1", "Ada", 8.4),
      snapshotPlayer("p2", "Bo", 8.6),
      snapshotPlayer("p3", "Cy", 8.4),
    ];
    const presentation = buildTeamPresentation(
      team(2, 25.4, players),
      30.0,
      () => "PL-000",
    );

    expect(presentation.id).toBe("team-2");
    expect(presentation.number).toBe(2);
    expect(presentation.letter).toBe("B");
    expect(presentation.name).toBe("ROVERS");
    expect(presentation.heading).toBe("TEAM B — ROVERS");
    expect(presentation.colorToken).toBe("team-b");
    expect(presentation.playerCount).toBe(3);
    expect(presentation.totalStrength).toBe(25.4);
    expect(presentation.average).toBe(8.47);
    expect(presentation.progressRatio).toBe(0.8467);
    expect(presentation.players).toEqual(players);
  });
});

describe("draftMetrics", () => {
  it("computes totals, extrema and variance to one decimal", () => {
    const metrics = draftMetrics([
      teamPresentation(30.0),
      teamPresentation(29.5),
      teamPresentation(20.25),
    ]);

    expect(metrics.totalPoolStrength).toBe(79.8);
    expect(metrics.minimumTeamStrength).toBe(20.25);
    expect(metrics.maximumTeamStrength).toBe(30.0);
    expect(metrics.variance).toBe(9.8);
    expect(metrics.balanceLabel).toBeNull();
  });

  it("labels variance at exactly 0.5 as Highly Balanced", () => {
    const metrics = draftMetrics([
      teamPresentation(30.0),
      teamPresentation(29.5),
    ]);

    expect(metrics.variance).toBe(0.5);
    expect(metrics.balanceLabel).toBe("Highly Balanced");
  });

  it("drops the label above the 0.5 threshold", () => {
    const metrics = draftMetrics([
      teamPresentation(30.0),
      teamPresentation(29.4),
    ]);

    expect(metrics.variance).toBe(0.6);
    expect(metrics.balanceLabel).toBeNull();
  });
});

describe("summary strings", () => {
  it("renders seed tier summaries", () => {
    expect(seedTierSummaryOf(4, 2)).toBe("4 Complete + Remainder");
    expect(seedTierSummaryOf(2, 0)).toBe("2 Complete");
  });

  it("renders size distributions with larger squads first", () => {
    expect(sizeDistributionOf(14, 3)).toBe("2 teams of 5, 1 team of 4");
    expect(sizeDistributionOf(14, 4)).toBe("2 teams of 4, 2 teams of 3");
    expect(sizeDistributionOf(14, 7)).toBe("7 teams of 2");
    expect(sizeDistributionOf(14, 14)).toBe("14 teams of 1");
  });
});

describe("buildSeedBreakdown", () => {
  const fourteen = [
    playerPresentation("p01", 10.0),
    playerPresentation("p02", 9.8),
    playerPresentation("p03", 9.6),
    playerPresentation("p04", 9.4),
    playerPresentation("p05", 9.2),
    playerPresentation("p06", 9.0),
    playerPresentation("p07", 8.8),
    playerPresentation("p08", 8.6),
    playerPresentation("p09", 8.4),
    playerPresentation("p10", 8.2),
    playerPresentation("p11", 8.0),
    playerPresentation("p12", 7.8),
    playerPresentation("p13", 7.6),
    playerPresentation("p14", 7.4),
  ];

  it("splits 14 players into 4 complete seeds of 3 plus a remainder of 2", () => {
    const breakdown = buildSeedBreakdown(fourteen, 3);

    expect(breakdown.q).toBe(4);
    expect(breakdown.r).toBe(2);
    expect(breakdown.complete).toHaveLength(4);
    expect(breakdown.complete.map((tier) => tier.seedNumber)).toEqual([
      1, 2, 3, 4,
    ]);
    expect(breakdown.complete[0].members).toEqual(fourteen.slice(0, 3));
    expect(breakdown.complete[1].members).toEqual(fourteen.slice(3, 6));
    expect(breakdown.complete[2].members).toEqual(fourteen.slice(6, 9));
    expect(breakdown.complete[3].members).toEqual(fourteen.slice(9, 12));
    expect(breakdown.complete.map((tier) => tier.average)).toEqual([
      9.8, 9.2, 8.6, 8.0,
    ]);
    expect(breakdown.remainder).not.toBeNull();
    expect(breakdown.remainder?.seedNumber).toBe(0);
    expect(breakdown.remainder?.members).toEqual(fourteen.slice(12));
    expect(breakdown.remainder?.average).toBe(7.5);
  });

  it("splits 14 players into 2 complete seeds of 7 with no remainder", () => {
    const breakdown = buildSeedBreakdown(fourteen, 7);

    expect(breakdown.q).toBe(2);
    expect(breakdown.r).toBe(0);
    expect(breakdown.complete).toHaveLength(2);
    expect(breakdown.complete[0].members).toEqual(fourteen.slice(0, 7));
    expect(breakdown.complete[1].members).toEqual(fourteen.slice(7));
    expect(breakdown.complete.map((tier) => tier.average)).toEqual([9.4, 8.0]);
    expect(breakdown.remainder).toBeNull();
  });

  it("rounds tier averages half-up to one decimal", () => {
    const breakdown = buildSeedBreakdown(
      [
        playerPresentation("a", 9.2),
        playerPresentation("b", 9.3),
        playerPresentation("c", 5.0),
      ],
      2,
    );

    expect(breakdown.q).toBe(1);
    expect(breakdown.r).toBe(1);
    expect(breakdown.complete[0].average).toBe(9.3);
    expect(breakdown.remainder?.average).toBe(5.0);
  });

  it("rejects team counts outside 2..playerCount", () => {
    const two = [playerPresentation("a", 8.0), playerPresentation("b", 7.0)];

    expect(() => buildSeedBreakdown(two, 1)).toThrow(RangeError);
    expect(() => buildSeedBreakdown(two, 3)).toThrow(RangeError);
    expect(() => buildSeedBreakdown(two, 2)).not.toThrow();
  });
});

describe("display formatting", () => {
  it("formats UTC timestamps with zero-padded fields", () => {
    expect(formatUtcDisplay("2026-01-02T03:04:05Z")).toBe(
      "2026-01-02 03:04:05",
    );
    expect(formatUtcDisplay("2026-12-15T07:08:09.000Z")).toBe(
      "2026-12-15 07:08:09",
    );
    expect(formatUtcDisplay("2026-11-30T23:59:59Z")).toBe(
      "2026-11-30 23:59:59",
    );
  });

  it("pads title numbers to at least three digits", () => {
    expect(padTitleNumber(1)).toBe("001");
    expect(padTitleNumber(14)).toBe("014");
    expect(padTitleNumber(999)).toBe("999");
    expect(padTitleNumber(1000)).toBe("1000");
  });

  it("builds filename stems from padded title numbers", () => {
    expect(filenameStemOf(1)).toBe("pitchdraft-draft-001");
    expect(filenameStemOf(42)).toBe("pitchdraft-draft-042");
  });
});

describe("buildDraftPresentation", () => {
  const draft: DraftResult = {
    id: "draft-1",
    createdAt: "2026-12-15T07:08:09Z",
    teamCount: 2,
    teams: [
      team(1, 30.0, [
        snapshotPlayer("p1", "Ada", 8.5),
        snapshotPlayer("p2", "Bo", 9.0),
      ]),
      team(2, 29.5, [
        snapshotPlayer("p3", "Cy", 7.0),
        snapshotPlayer("p4", "Dee", 6.5),
      ]),
    ],
  };

  it("derives every presentation field", () => {
    const presentation = buildDraftPresentation(
      draft,
      3,
      true,
      () => "PL-000",
    );

    expect(presentation.id).toBe("draft-1");
    expect(presentation.createdAt).toBe("2026-12-15T07:08:09Z");
    expect(presentation.createdDisplay).toBe("2026-12-15 07:08:09");
    expect(presentation.teamCount).toBe(2);
    expect(presentation.titleNumber).toBe(3);
    expect(presentation.title).toBe("Draft Result #003 — Current Session");
    expect(presentation.totalPoolStrength).toBe(59.5);
    expect(presentation.minimumTeamStrength).toBe(29.5);
    expect(presentation.maximumTeamStrength).toBe(30.0);
    expect(presentation.variance).toBe(0.5);
    expect(presentation.balanceLabel).toBe("Highly Balanced");
    expect(presentation.seedTierSummary).toBe("2 Complete");
    expect(presentation.sizeDistribution).toBe("2 teams of 2");
    expect(presentation.filenameStem).toBe("pitchdraft-draft-003");
    expect(presentation.teams).toHaveLength(2);
    expect(presentation.teams[0].players).toEqual(draft.teams[0].players);
    expect(presentation.teams[0].progressRatio).toBe(1.0);
  });

  it("omits the Current Session suffix for older drafts", () => {
    const presentation = buildDraftPresentation(
      draft,
      1,
      false,
      () => "PL-000",
    );

    expect(presentation.title).toBe("Draft Result #001");
  });
});

describe("buildDraftPresentations", () => {
  // Arrives newest-first; d1/d2 share a createdAt so the id tie-break is
  // exercised when numbering chronologically.
  const entries: DraftHistoryEntry[] = [
    {
      id: "d3",
      createdAt: "2026-12-15T10:00:00Z",
      teamCount: 2,
      teams: [team(1, 20.0, [historyPlayer("p1", "Ada", 8.5)])],
    },
    {
      id: "d1",
      createdAt: "2026-12-13T08:00:00Z",
      teamCount: 1,
      teams: [team(1, 10.0, [historyPlayer("p2", "Bo", 9.0)])],
    },
    {
      id: "d2",
      createdAt: "2026-12-13T08:00:00Z",
      teamCount: 1,
      teams: [team(1, 11.0, [historyPlayer("p3", "Cy", 7.0)])],
    },
  ];

  it("numbers chronologically, keeps input order and marks newest only", () => {
    const presentations = buildDraftPresentations(entries, () => "PL-000");

    expect(presentations.map((presentation) => presentation.id)).toEqual([
      "d3",
      "d1",
      "d2",
    ]);
    expect(
      presentations.map((presentation) => presentation.titleNumber),
    ).toEqual([3, 1, 2]);
    expect(presentations.map((presentation) => presentation.title)).toEqual([
      "Draft Result #003 — Current Session",
      "Draft Result #001",
      "Draft Result #002",
    ]);
  });

  it("keeps history players intact without fabricating attributes", () => {
    const presentations = buildDraftPresentations(entries, () => "PL-000");
    const first = presentations[0];

    expect(first.teams[0].players).toEqual(entries[0].teams[0].players);
    expect(first.teams[0].letter).toBe("A");
    expect(first.teams[0].name).toBe("TITANS");
  });

  it("handles an empty history", () => {
    expect(buildDraftPresentations([], () => "PL-000")).toEqual([]);
  });
});
