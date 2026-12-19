import { describe, expect, it } from "vitest";
import {
  ATTRIBUTE_META,
  TOTAL_WEIGHT,
  buildPlayerPresentations,
  computePoolStatistics,
  overallFromAttributes,
  plDisplayId,
  ratingBandOf,
  rosterSeedOf,
  rosterSeedOptions,
  roundHalfUp,
  weightedSum,
} from "./players";
import type { Attributes, Player } from "../types";

function attrs(values: Partial<Attributes> = {}): Attributes {
  return {
    strength: 5,
    speed: 5,
    stamina: 5,
    dribble: 5,
    shooting: 5,
    passing: 5,
    intelligence: 5,
    defence: 5,
    goalkeeper: 5,
    ...values,
  };
}

function player(
  id: string,
  overall: number,
  values: Partial<Attributes> = {},
  name = `Player ${id}`,
): Player {
  return { id, name, attributes: attrs(values), overall };
}

describe("ATTRIBUTE_META", () => {
  it("lists the nine attributes in canonical order with fixed labels, abbrs and weights", () => {
    expect(ATTRIBUTE_META).toEqual([
      { key: "strength", label: "Strength", abbr: "STR", weight: 1 },
      { key: "speed", label: "Speed", abbr: "SPD", weight: 3 },
      { key: "stamina", label: "Stamina", abbr: "STA", weight: 2 },
      { key: "dribble", label: "Dribble", abbr: "DRI", weight: 3 },
      { key: "shooting", label: "Shooting", abbr: "SHO", weight: 3 },
      { key: "passing", label: "Passing", abbr: "PAS", weight: 3 },
      { key: "intelligence", label: "Intelligence", abbr: "INT", weight: 3 },
      { key: "defence", label: "Defence", abbr: "DEF", weight: 4 },
      { key: "goalkeeper", label: "Goalkeeper", abbr: "GK", weight: 2 },
    ]);
  });

  it("sums weights to TOTAL_WEIGHT = 24", () => {
    expect(TOTAL_WEIGHT).toBe(24);
    expect(ATTRIBUTE_META.reduce((sum, meta) => sum + meta.weight, 0)).toBe(
      TOTAL_WEIGHT,
    );
  });
});

describe("weightedSum", () => {
  it("returns 24 for all-1 attributes", () => {
    expect(
      weightedSum(
        attrs({ strength: 1, speed: 1, stamina: 1, dribble: 1, shooting: 1, passing: 1, intelligence: 1, defence: 1, goalkeeper: 1 }),
      ),
    ).toBe(24);
  });

  it("returns 240 for all-10 attributes", () => {
    expect(weightedSum(attrs({ strength: 10, speed: 10, stamina: 10, dribble: 10, shooting: 10, passing: 10, intelligence: 10, defence: 10, goalkeeper: 10 }))).toBe(240);
  });

  it("applies per-attribute weights to a mixed profile", () => {
    const mixed: Attributes = {
      strength: 7,
      speed: 6,
      stamina: 8,
      dribble: 7,
      shooting: 9,
      passing: 8,
      intelligence: 7,
      defence: 9,
      goalkeeper: 6,
    };
    // 7*1 + 6*3 + 8*2 + 7*3 + 9*3 + 8*3 + 7*3 + 9*4 + 6*2 = 182
    expect(weightedSum(mixed)).toBe(182);
  });
});

describe("roundHalfUp", () => {
  it("rounds exact halves up (never banker's rounding)", () => {
    expect(roundHalfUp(2.5, 1)).toBe(2.5);
    expect(roundHalfUp(1.05, 1)).toBe(1.1);
    expect(roundHalfUp(1.35, 1)).toBe(1.4);
    expect(roundHalfUp(6.45, 1)).toBe(6.5);
    expect(roundHalfUp(8.05, 1)).toBe(8.1);
    expect(roundHalfUp(2.675, 2)).toBe(2.68);
    expect(roundHalfUp(1.255, 2)).toBe(1.26);
  });

  it("handles 1.005-style floating point representation error", () => {
    expect(roundHalfUp(1.005, 2)).toBe(1.01);
    expect(roundHalfUp(1.005, 1)).toBe(1.0);
  });

  it("keeps values below the half boundary unchanged", () => {
    expect(roundHalfUp(1.04, 1)).toBe(1.0);
    expect(roundHalfUp(1.004, 2)).toBe(1.0);
    expect(roundHalfUp(9.99, 1)).toBe(10.0);
  });

  it("handles zero, integers, and decimals=0", () => {
    expect(roundHalfUp(0, 2)).toBe(0);
    expect(roundHalfUp(1, 1)).toBe(1);
    expect(roundHalfUp(7.6, 0)).toBe(8);
    expect(roundHalfUp(7.4, 0)).toBe(7);
  });
});

describe("overallFromAttributes", () => {
  it("returns 10.0 for all-10 attributes", () => {
    expect(
      overallFromAttributes(
        attrs({ strength: 10, speed: 10, stamina: 10, dribble: 10, shooting: 10, passing: 10, intelligence: 10, defence: 10, goalkeeper: 10 }),
      ),
    ).toBe(10);
  });

  it("returns 5.0 for all-5 attributes (weightedSum 120 / 24)", () => {
    expect(overallFromAttributes(attrs())).toBe(5);
  });

  it("rounds half-up to one decimal", () => {
    // weightedSum 204 -> exactly 8.5
    const exactHalf = attrs({
      strength: 8,
      speed: 8,
      stamina: 9,
      dribble: 9,
      shooting: 8,
      passing: 9,
      intelligence: 8,
      defence: 9,
      goalkeeper: 8,
    });
    expect(weightedSum(exactHalf)).toBe(204);
    expect(overallFromAttributes(exactHalf)).toBe(8.5);

    // weightedSum 206 -> 8.5833... rounds up to 8.6
    expect(overallFromAttributes({ ...exactHalf, strength: 10 })).toBe(8.6);

    // weightedSum 182 -> 7.5833... rounds up to 7.6
    const mixed: Attributes = {
      strength: 7,
      speed: 6,
      stamina: 8,
      dribble: 7,
      shooting: 9,
      passing: 8,
      intelligence: 7,
      defence: 9,
      goalkeeper: 6,
    };
    expect(overallFromAttributes(mixed)).toBe(7.6);
  });
});

describe("ratingBandOf", () => {
  it("uses inclusive thresholds 5.9 / 6.0 / 6.9 / 7.0", () => {
    expect(ratingBandOf(7.0)).toBe("good");
    expect(ratingBandOf(6.9)).toBe("warning");
    expect(ratingBandOf(6.0)).toBe("warning");
    expect(ratingBandOf(5.9)).toBe("danger");
  });

  it("handles extremes", () => {
    expect(ratingBandOf(10.0)).toBe("good");
    expect(ratingBandOf(1.0)).toBe("danger");
  });
});

describe("plDisplayId", () => {
  it("zero-pads to at least three digits", () => {
    expect(plDisplayId(1)).toBe("PL-001");
    expect(plDisplayId(9)).toBe("PL-009");
    expect(plDisplayId(10)).toBe("PL-010");
    expect(plDisplayId(42)).toBe("PL-042");
    expect(plDisplayId(100)).toBe("PL-100");
  });

  it("keeps ranks beyond three digits unpadded", () => {
    expect(plDisplayId(999)).toBe("PL-999");
    expect(plDisplayId(1000)).toBe("PL-1000");
  });
});

describe("rosterSeedOf", () => {
  it("groups ranks into tiers of three", () => {
    expect([1, 2, 3].map(rosterSeedOf)).toEqual([1, 1, 1]);
    expect([4, 5, 6].map(rosterSeedOf)).toEqual([2, 2, 2]);
    expect(rosterSeedOf(7)).toBe(3);
    expect(rosterSeedOf(999)).toBe(333);
    expect(rosterSeedOf(1000)).toBe(334);
  });
});

describe("buildPlayerPresentations", () => {
  it("returns an empty list for an empty pool", () => {
    expect(buildPlayerPresentations([])).toEqual([]);
  });

  it("sorts by overall DESC and assigns PL-### ranks in default roster order", () => {
    const players = [
      player("00000000-0000-0000-0000-000000000001", 7.0),
      player("00000000-0000-0000-0000-000000000002", 9.0),
      player("00000000-0000-0000-0000-000000000003", 8.0),
    ];

    const presentations = buildPlayerPresentations(players);

    expect(presentations.map((p) => p.overall)).toEqual([9.0, 8.0, 7.0]);
    expect(presentations.map((p) => p.rosterRank)).toEqual([1, 2, 3]);
    expect(presentations.map((p) => p.displayId)).toEqual([
      "PL-001",
      "PL-002",
      "PL-003",
    ]);
    expect(presentations.map((p) => p.rosterSeed)).toEqual([1, 1, 1]);
  });

  it("breaks overall ties by internal UUID ascending", () => {
    const players = [
      player("00000000-0000-0000-0000-00000000000b", 8.0),
      player("00000000-0000-0000-0000-00000000000a", 8.0),
      player("00000000-0000-0000-0000-00000000000c", 7.5),
    ];

    const presentations = buildPlayerPresentations(players);

    expect(presentations.map((p) => p.id)).toEqual([
      "00000000-0000-0000-0000-00000000000a",
      "00000000-0000-0000-0000-00000000000b",
      "00000000-0000-0000-0000-00000000000c",
    ]);
    expect(presentations.map((p) => p.displayId)).toEqual([
      "PL-001",
      "PL-002",
      "PL-003",
    ]);
  });

  it("sorts a tie-heavy pool by score desc then id asc", () => {
    const players = [
      player("00000000-0000-0000-0000-0000000000ab", 9.0),
      player("00000000-0000-0000-0000-0000000000aa", 9.0),
      player("00000000-0000-0000-0000-0000000000bz", 7.0),
      player("00000000-0000-0000-0000-0000000000bm", 7.0),
      player("00000000-0000-0000-0000-0000000000ck", 5.5),
    ];

    const presentations = buildPlayerPresentations(players);

    expect(presentations.map((p) => p.id)).toEqual([
      "00000000-0000-0000-0000-0000000000aa",
      "00000000-0000-0000-0000-0000000000ab",
      "00000000-0000-0000-0000-0000000000bm",
      "00000000-0000-0000-0000-0000000000bz",
      "00000000-0000-0000-0000-0000000000ck",
    ]);
    expect(presentations.map((p) => p.rosterRank)).toEqual([1, 2, 3, 4, 5]);
    expect(presentations.map((p) => p.rosterSeed)).toEqual([1, 1, 1, 2, 2]);
  });

  it("fills roster seeds in tiers of three with a partial last tier", () => {
    const players = Array.from({ length: 8 }, (_, index) =>
      player(
        `00000000-0000-0000-0000-${String(index).padStart(12, "0")}`,
        9.0 - index * 0.1,
      ),
    );

    const presentations = buildPlayerPresentations(players);

    expect(presentations.map((p) => p.rosterSeed)).toEqual([
      1, 1, 1, 2, 2, 2, 3, 3,
    ]);
    expect(rosterSeedOptions(presentations)).toEqual([1, 2, 3]);
  });

  it("puts every player in seed 1 with fewer than three players", () => {
    const two = buildPlayerPresentations([
      player("00000000-0000-0000-0000-000000000002", 8.0),
      player("00000000-0000-0000-0000-000000000001", 9.0),
    ]);
    expect(two.map((p) => p.rosterSeed)).toEqual([1, 1]);

    const one = buildPlayerPresentations([
      player("00000000-0000-0000-0000-000000000001", 9.0),
    ]);
    expect(one.map((p) => p.rosterSeed)).toEqual([1]);
  });

  it("derives weightedSum, ratingBand and folded searchText per player", () => {
    const presentations = buildPlayerPresentations([
      player("00000000-0000-0000-0000-000000000001", 8.3, {}, "  Alice SMITH  "),
      player("00000000-0000-0000-0000-000000000002", 5.9, {}, "  bob  "),
    ]);

    expect(presentations).toHaveLength(2);
    const [first, second] = presentations;
    expect(first!.weightedSum).toBe(weightedSum(first!.attributes));
    expect(first!.weightedSum).toBe(120);
    expect(first!.ratingBand).toBe("good");
    expect(first!.searchText).toBe("alice smith");
    expect(second!.ratingBand).toBe("danger");
    expect(second!.searchText).toBe("bob");
  });

  it("does not mutate the input array", () => {
    const players = [
      player("00000000-0000-0000-0000-000000000001", 7.0),
      player("00000000-0000-0000-0000-000000000002", 9.0),
    ];
    const before = JSON.stringify(players);

    buildPlayerPresentations(players);

    expect(JSON.stringify(players)).toBe(before);
    expect(players[0]!.overall).toBe(7.0);
  });
});

describe("computePoolStatistics", () => {
  it("returns zeroed statistics with the fixed weighting label for an empty pool", () => {
    expect(computePoolStatistics([])).toEqual({
      totalPlayers: 0,
      averageRating: 0,
      topSeedBase: 0,
      attributeWeighting: "9 Attributes • Total Weight: 24",
    });
  });

  it("computes totals, half-up mean and top-seed count for a full pool", () => {
    const stats = computePoolStatistics([
      player("00000000-0000-0000-0000-000000000001", 8.0),
      player("00000000-0000-0000-0000-000000000002", 7.5),
      player("00000000-0000-0000-0000-000000000003", 8.3),
      player("00000000-0000-0000-0000-000000000004", 6.2),
    ]);

    expect(stats.totalPlayers).toBe(4);
    expect(stats.averageRating).toBe(7.5);
    expect(stats.topSeedBase).toBe(1);
    expect(stats.attributeWeighting).toBe("9 Attributes • Total Weight: 24");
  });

  it("rounds the average half-up to one decimal", () => {
    const stats = computePoolStatistics([
      player("00000000-0000-0000-0000-000000000001", 8.0),
      player("00000000-0000-0000-0000-000000000002", 8.1),
    ]);
    expect(stats.averageRating).toBe(8.1);
  });

  it("counts overall >= 8.2 inclusively for topSeedBase", () => {
    const stats = computePoolStatistics([
      player("00000000-0000-0000-0000-000000000001", 8.1),
      player("00000000-0000-0000-0000-000000000002", 8.2),
      player("00000000-0000-0000-0000-000000000003", 8.3),
      player("00000000-0000-0000-0000-000000000004", 5.9),
    ]);
    expect(stats.topSeedBase).toBe(2);
  });
});

describe("rosterSeedOptions", () => {
  it("returns an empty list for an empty pool", () => {
    expect(rosterSeedOptions([])).toEqual([]);
  });

  it("returns distinct seeds sorted ascending", () => {
    const players = Array.from({ length: 8 }, (_, index) =>
      player(
        `00000000-0000-0000-0000-${String(index).padStart(12, "0")}`,
        9.0 - index * 0.1,
      ),
    );
    const presentations = buildPlayerPresentations(players);
    expect(rosterSeedOptions(presentations)).toEqual([1, 2, 3]);
  });

  it("deduplicates and sorts regardless of input order", () => {
    const presentations = buildPlayerPresentations([
      player("00000000-0000-0000-0000-000000000005", 7.5),
      player("00000000-0000-0000-0000-000000000004", 7.6),
      player("00000000-0000-0000-0000-000000000003", 7.7),
      player("00000000-0000-0000-0000-000000000002", 7.8),
      player("00000000-0000-0000-0000-000000000001", 7.9),
    ]);
    expect(rosterSeedOptions(presentations)).toEqual([1, 2]);
  });
});
