// @vitest-environment happy-dom

import { afterEach, describe, expect, it, vi } from "vitest";
import {
  buildDraftCsvRows,
  clipboardCsvText,
  CSV_COLUMNS,
  csvCell,
  csvRow,
  downloadDraftCsv,
  draftCsvText,
  type PlayerRowResolver,
} from "./export";
import type {
  Attributes,
  DraftPresentation,
  SnapshotPlayer,
  TeamPresentation,
} from "../types";

const DRAFT_ID = "54d9c44b-b3a9-4386-9ae6-01db6b7a1db9";
const CREATED_AT = "2026-12-14T12:34:56.123Z";
const ALEX_ID = "11111111-1111-4111-8111-111111111111";
const BEN_ID = "22222222-2222-4222-8222-222222222222";
const CARA_ID = "33333333-3333-4333-8333-333333333333";

const baseAttributes: Attributes = {
  strength: 5,
  speed: 6,
  stamina: 5,
  dribble: 6,
  shooting: 7,
  passing: 6,
  intelligence: 7,
  defence: 8,
  goalkeeper: 2,
};

// Weighted sums use the fixed weights (1/3/2/3/3/3/3/4/2, total 24):
// alex = 147, ben (GK 10) = 163, cara (STR 1, SPD 10) = 155.
const alex: SnapshotPlayer = {
  playerId: ALEX_ID,
  name: "Alex",
  attributes: baseAttributes,
  overall: 6.5,
};

const ben: SnapshotPlayer = {
  playerId: BEN_ID,
  name: "Ben",
  attributes: { ...baseAttributes, goalkeeper: 10 },
  overall: 7,
};

const cara: SnapshotPlayer = {
  playerId: CARA_ID,
  name: "Cara",
  attributes: { ...baseAttributes, strength: 1, speed: 10 },
  overall: 6.9,
};

function makeTeam(
  number: number,
  players: SnapshotPlayer[],
): TeamPresentation {
  const letter = number === 1 ? "A" : "B";
  const name = number === 1 ? "TITANS" : "ROVERS";
  const totalStrength = players.reduce(
    (sum, player) => sum + player.overall,
    0,
  );
  return {
    id: `team-${number}`,
    number,
    letter,
    name,
    heading: `TEAM ${letter} — ${name}`,
    colorToken: "team-a",
    playerCount: players.length,
    totalStrength,
    average: players.length === 0 ? 0 : totalStrength / players.length,
    progressRatio: 1,
    players,
  };
}

function makeDraft(
  overrides: Partial<DraftPresentation> = {},
): DraftPresentation {
  return {
    id: DRAFT_ID,
    createdAt: CREATED_AT,
    createdDisplay: "2026-12-14 12:34:56",
    teamCount: 2,
    titleNumber: 1,
    title: "Draft Result #001",
    totalPoolStrength: 20.4,
    minimumTeamStrength: 6.9,
    maximumTeamStrength: 13.5,
    variance: 6.6,
    balanceLabel: null,
    seedTierSummary: "2 Complete",
    sizeDistribution: "1 team of 2 • 1 team of 1",
    filenameStem: "pitchdraft-draft-001",
    teams: [makeTeam(1, [alex, ben]), makeTeam(2, [cara])],
    ...overrides,
  };
}

const resolver: PlayerRowResolver = (teamNumber, player) => ({
  displayId:
    player.playerId === ALEX_ID
      ? "PL-001"
      : player.playerId === BEN_ID
        ? "PL-002"
        : "PL-003",
  draftSeed: teamNumber === 1 ? "Seed 1" : "Remainder",
});

afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

describe("CSV_COLUMNS", () => {
  it("declares the normative 23 columns in order", () => {
    expect(CSV_COLUMNS).toEqual([
      "Draft Title",
      "Draft ID",
      "Generated At",
      "Team Number",
      "Team Letter",
      "Team Name",
      "Team Total Strength",
      "Player Display ID",
      "Player ID",
      "Player Name",
      "Strength",
      "Speed",
      "Stamina",
      "Dribble",
      "Shooting",
      "Passing",
      "Intelligence",
      "Defence",
      "Goalkeeper",
      "Weighted Sum",
      "Weighted Overall",
      "Draft Seed",
      "Current Overall",
    ]);
    expect(CSV_COLUMNS).toHaveLength(23);
    expect(CSV_COLUMNS[22]).toBe("Current Overall");
  });
});

describe("csvCell", () => {
  it("always quotes and doubles embedded quotes", () => {
    expect(csvCell("plain")).toBe('"plain"');
    expect(csvCell("")).toBe('""');
    expect(csvCell("a,b")).toBe('"a,b"');
    expect(csvCell('say "hi"')).toBe('"say ""hi"""');
  });

  it("preserves CRLF and Unicode inside cells as-is", () => {
    expect(csvCell("line1\r\nline2")).toBe('"line1\r\nline2"');
    expect(csvCell("José 日本語 😀")).toBe('"José 日本語 😀"');
  });

  it("stringifies numbers and booleans and empties nullish values", () => {
    expect(csvCell(147)).toBe('"147"');
    expect(csvCell(6.5)).toBe('"6.5"');
    expect(csvCell(true)).toBe('"true"');
    expect(csvCell(false)).toBe('"false"');
    expect(csvCell(null)).toBe('""');
    expect(csvCell(undefined)).toBe('""');
  });

  it("neutralizes spreadsheet formulas with a leading apostrophe", () => {
    expect(csvCell('=HYPERLINK("http://evil.example")')).toBe(
      `"'=HYPERLINK(""http://evil.example"")"`,
    );
    expect(csvCell("+1")).toBe(`"'+1"`);
    expect(csvCell("-1")).toBe(`"'-1"`);
    expect(csvCell("@evil")).toBe(`"'@evil"`);
    expect(csvCell("\t+1")).toBe(`"'+1"`);
    expect(csvCell("\r=cmd")).toBe(`"'=cmd"`);
    expect(csvCell(" =cmd()")).toBe(`"'=cmd()"`);
    expect(csvCell("Pass - OK")).toBe(`"Pass - OK"`);
  });
});

describe("csvRow", () => {
  it("joins quoted cells with commas and no trailing comma", () => {
    expect(csvRow(["a", "b,c", 3, null])).toBe('"a","b,c","3",""');
  });

  it("returns an empty string for no cells", () => {
    expect(csvRow([])).toBe("");
  });
});

describe("buildDraftCsvRows", () => {
  it("returns one 22-column row per member in the normative order", () => {
    const rows = buildDraftCsvRows(makeDraft(), resolver);
    expect(rows).toHaveLength(3);
    expect(rows[0]).toHaveLength(22);
    expect(rows[0]).toEqual([
      "Draft Result #001",
      DRAFT_ID,
      CREATED_AT,
      1,
      "A",
      "TITANS",
      13.5,
      "PL-001",
      ALEX_ID,
      "Alex",
      5,
      6,
      5,
      6,
      7,
      6,
      7,
      8,
      2,
      147,
      "6.5",
      "Seed 1",
    ]);
  });

  it("derives Weighted Sum as an integer and Weighted Overall at 1dp", () => {
    const rows = buildDraftCsvRows(makeDraft(), resolver);
    expect(rows[1]?.[19]).toBe(163);
    expect(rows[1]?.[20]).toBe("7.0");
    expect(rows[2]?.[19]).toBe(155);
    expect(rows[2]?.[20]).toBe("6.9");
  });

  it("orders rows by team number and preserves member order", () => {
    const draft = makeDraft({
      teams: [makeTeam(2, [cara]), makeTeam(1, [alex, ben])],
    });
    const rows = buildDraftCsvRows(draft, resolver);
    expect(rows.map((row) => row[3])).toEqual([1, 1, 2]);
    expect(rows[0]?.[9]).toBe("Alex");
    expect(rows[1]?.[9]).toBe("Ben");
    expect(rows[2]?.[9]).toBe("Cara");
  });
});

describe("draftCsvText", () => {
  it("serializes the normative columns for every actual member", () => {
    const expected = [
      csvRow(CSV_COLUMNS.slice(0, CSV_COLUMNS.length - 1)),
      csvRow([
        "Draft Result #001",
        DRAFT_ID,
        CREATED_AT,
        1,
        "A",
        "TITANS",
        13.5,
        "PL-001",
        ALEX_ID,
        "Alex",
        5,
        6,
        5,
        6,
        7,
        6,
        7,
        8,
        2,
        147,
        "6.5",
        "Seed 1",
      ]),
      csvRow([
        "Draft Result #001",
        DRAFT_ID,
        CREATED_AT,
        1,
        "A",
        "TITANS",
        13.5,
        "PL-002",
        BEN_ID,
        "Ben",
        5,
        6,
        5,
        6,
        7,
        6,
        7,
        8,
        10,
        163,
        "7.0",
        "Seed 1",
      ]),
      csvRow([
        "Draft Result #001",
        DRAFT_ID,
        CREATED_AT,
        2,
        "B",
        "ROVERS",
        6.9,
        "PL-003",
        CARA_ID,
        "Cara",
        1,
        10,
        5,
        6,
        7,
        6,
        7,
        8,
        2,
        155,
        "6.9",
        "Remainder",
      ]),
    ].join("\r\n");

    expect(draftCsvText(makeDraft(), { playerRowFor: resolver })).toBe(
      expected,
    );
  });

  it("uses CRLF endings, a header, and no trailing line break", () => {
    const text = draftCsvText(makeDraft(), { playerRowFor: resolver });
    const lines = text.split("\r\n");
    expect(lines).toHaveLength(4);
    expect(lines[0]).toBe(
      csvRow(CSV_COLUMNS.slice(0, CSV_COLUMNS.length - 1)),
    );
    expect(text.endsWith("\r\n")).toBe(false);
    expect(text.replace(/\r\n/g, "")).not.toContain("\n");
  });

  it("includes Current Overall in the header only when supplied", () => {
    const without = draftCsvText(makeDraft());
    expect(without.split("\r\n")[0]).toBe(
      csvRow(CSV_COLUMNS.slice(0, CSV_COLUMNS.length - 1)),
    );
    expect(without).not.toContain("Current Overall");

    const withCurrent = draftCsvText(makeDraft(), {
      currentOverallFor: () => null,
    });
    expect(withCurrent.split("\r\n")[0]).toBe(csvRow(CSV_COLUMNS));
  });

  it("formats Current Overall half-up to 1dp, empty for null", () => {
    const text = draftCsvText(makeDraft(), {
      currentOverallFor: (playerId) =>
        playerId === ALEX_ID ? 6.55 : playerId === BEN_ID ? 7.05 : null,
    });
    const lines = text.split("\r\n");
    expect(lines[1]!.endsWith('"6.6"')).toBe(true);
    expect(lines[2]!.endsWith('"7.1"')).toBe(true);
    expect(lines[3]!.endsWith('""')).toBe(true);
  });

  it("emits only actual members, never placeholder rows", () => {
    const paddedTeam = { ...makeTeam(1, [alex]), playerCount: 3 };
    const draft = makeDraft({
      teams: [paddedTeam, makeTeam(2, [cara])],
    });
    expect(draftCsvText(draft).split("\r\n")).toHaveLength(3);
  });

  it("defaults display IDs and draft seeds to empty strings", () => {
    const draft = makeDraft();
    const explicitDefault = draftCsvText(draft, {
      playerRowFor: () => ({ displayId: "", draftSeed: "" }),
    });
    expect(draftCsvText(draft)).toBe(explicitDefault);
  });

  it("accepts a bare current-overall resolver as the second argument", () => {
    const fn = (playerId: string) => (playerId === ALEX_ID ? 6.55 : null);
    expect(draftCsvText(makeDraft(), fn)).toBe(
      draftCsvText(makeDraft(), { currentOverallFor: fn }),
    );
  });

  it("escapes commas, quotes, newlines and Unicode inside member names", () => {
    const tricky: SnapshotPlayer = {
      playerId: ALEX_ID,
      name: 'Lucas "Lu" Silva, Jr.\nII 😀',
      attributes: baseAttributes,
      overall: 6.5,
    };
    const text = draftCsvText(makeDraft({ teams: [makeTeam(1, [tricky])] }));
    expect(text).toContain('"Lucas ""Lu"" Silva, Jr.\nII 😀"');
  });

  it("throws when the draft has no members", () => {
    expect(() => draftCsvText(makeDraft({ teams: [] }))).toThrow();
    expect(() =>
      draftCsvText(
        makeDraft({ teams: [makeTeam(1, []), makeTeam(2, [])] }),
      ),
    ).toThrow();
  });
});

describe("downloadDraftCsv", () => {
  class MockBlob {
    readonly parts: BlobPart[];
    readonly type: string;
    readonly size = 0;

    constructor(parts: BlobPart[], options?: BlobPropertyBag) {
      this.parts = parts;
      this.type = options?.type ?? "";
    }
  }

  it("triggers a BOM-prefixed download with the numbered filename", () => {
    vi.stubGlobal("Blob", MockBlob);
    const draft = makeDraft();
    const expectedText = "\uFEFF" + draftCsvText(draft);

    const captured: { blob: MockBlob | null } = { blob: null };
    const createSpy = vi.spyOn(URL, "createObjectURL").mockImplementation(
      (obj: Blob | MediaSource) => {
        captured.blob = obj as unknown as MockBlob;
        return "blob:fitball-export";
      },
    );
    const revokeSpy = vi
      .spyOn(URL, "revokeObjectURL")
      .mockImplementation(() => {});

    const clickSpy = vi
      .spyOn(HTMLAnchorElement.prototype, "click")
      .mockImplementation(function (this: HTMLAnchorElement) {
        expect(this.download).toBe("pitchdraft-draft-001.csv");
        expect(this.href).toBe("blob:fitball-export");
      });

    downloadDraftCsv(draft);

    expect(captured.blob?.parts).toEqual([expectedText]);
    expect(captured.blob?.type).toBe("text/csv;charset=utf-8");
    expect(createSpy).toHaveBeenCalledOnce();
    expect(clickSpy).toHaveBeenCalledOnce();
    expect(revokeSpy).toHaveBeenCalledOnce();
    expect(revokeSpy).toHaveBeenCalledWith("blob:fitball-export");
  });

  it("throws when the draft has no members", () => {
    expect(() => downloadDraftCsv(makeDraft({ teams: [] }))).toThrow();
  });
});

describe("clipboardCsvText", () => {
  it("matches the download text exactly without a BOM", () => {
    const draft = makeDraft();
    const options = {
      currentOverallFor: (playerId: string) =>
        playerId === ALEX_ID ? 6.55 : null,
      playerRowFor: resolver,
    };
    const downloadText = draftCsvText(draft, options);
    const clipboardText = clipboardCsvText(draft, options);
    expect(clipboardText).toBe(downloadText);
    expect(clipboardText.startsWith("\uFEFF")).toBe(false);
    expect(clipboardText).not.toContain("\uFEFF");
  });
});
