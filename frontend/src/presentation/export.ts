import type { DraftPresentation, SnapshotPlayer } from "../types";
import { teamLetter, teamName } from "./drafts";
import { roundHalfUp, weightedSum } from "./players";

/**
 * Normative CSV column order for every generated-draft and historical CSV
 * download and for clipboard text (data-model.md "Draft History, snapshot
 * comparison, and output" validation rules, items 1–23). The final
 * `Current Overall` column is optional and appears only for historical
 * comparison exports.
 */
export const CSV_COLUMNS: readonly string[] = [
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
];

/** The 22 frozen columns; every row ends here unless Current Overall is added. */
const BASE_COLUMNS: readonly string[] = CSV_COLUMNS.slice(
  0,
  CSV_COLUMNS.length - 1,
);

/** Spreadsheet formula-injection triggers after trimming: = + - @ tab CR. */
const FORMULA_TRIGGER = /^[=+\-@\t\r]/;

export interface PlayerRowCells {
  /** PL-### roster identity resolved against the current player pool. */
  displayId: string;
  /** `Seed N` or `Remainder` label for the member's draft position. */
  draftSeed: string;
}

/**
 * Resolves the display ID and draft seed for one snapshot member.
 * GeneratePage/DraftResultPage pass real resolvers; the serializer's
 * default resolver returns empty strings for both fields.
 */
export type PlayerRowResolver = (
  teamNumber: number,
  player: SnapshotPlayer,
) => PlayerRowCells;

export interface DraftCsvOptions {
  /**
   * Historical comparison only: resolves the player's current-pool overall
   * for the optional `Current Overall` column. Omit to export the frozen
   * columns alone.
   */
  currentOverallFor?: (playerId: string) => number | null;
  /** Supplies per-member display IDs and draft seeds; defaults to empty strings. */
  playerRowFor?: PlayerRowResolver;
}

const DEFAULT_PLAYER_ROW: PlayerRowResolver = () => ({
  displayId: "",
  draftSeed: "",
});

/**
 * RFC 4180 cell: always quoted, embedded quotes doubled, CRLF inside the
 * cell preserved as-is, numbers and booleans stringified, nullish values
 * empty. Text whose trimmed content starts with `=`, `+`, `-`, `@`, tab,
 * or CR receives a leading apostrophe before quoting to neutralize
 * spreadsheet formula injection.
 */
export function csvCell(value: unknown): string {
  if (value === null || value === undefined) {
    return '""';
  }
  const raw = String(value);
  const trimmed = raw.trim();
  const content = FORMULA_TRIGGER.test(trimmed) ? `'${trimmed}` : raw;
  return `"${content.replaceAll('"', '""')}"`;
}

/** Joins {@link csvCell} results with commas; no trailing comma or line ending. */
export function csvRow(cells: readonly unknown[]): string {
  return cells.map(csvCell).join(",");
}

/**
 * Builds one 22-column row per actual team member in team-number order,
 * preserving member order as given. Zero placeholder rows are ever
 * emitted; `playerRowFor` resolves the display ID and draft seed that
 * exist only in the page layer.
 */
export function buildDraftCsvRows(
  draft: DraftPresentation,
  playerRowFor: PlayerRowResolver,
): unknown[][] {
  return buildRows(draft, playerRowFor);
}

function buildRows(
  draft: DraftPresentation,
  playerRowFor: PlayerRowResolver,
  currentOverallFor?: (playerId: string) => number | null,
): unknown[][] {
  const rows: unknown[][] = [];
  const teams = [...draft.teams].sort((a, b) => a.number - b.number);
  for (const team of teams) {
    for (const player of team.players) {
      const { displayId, draftSeed } = playerRowFor(team.number, player);
      const cells: unknown[] = [
        draft.title,
        draft.id,
        draft.createdAt,
        team.number,
        teamLetter(team.number),
        teamName(team.number),
        team.totalStrength,
        displayId,
        player.playerId,
        player.name,
        player.attributes.strength,
        player.attributes.speed,
        player.attributes.stamina,
        player.attributes.dribble,
        player.attributes.shooting,
        player.attributes.passing,
        player.attributes.intelligence,
        player.attributes.defence,
        player.attributes.goalkeeper,
        weightedSum(player.attributes),
        formatOneDecimal(player.overall),
        draftSeed,
      ];
      if (currentOverallFor) {
        cells.push(formatCurrentOverall(currentOverallFor(player.playerId)));
      }
      rows.push(cells);
    }
  }
  return rows;
}

function formatOneDecimal(value: number): string {
  return roundHalfUp(value, 1).toFixed(1);
}

function formatCurrentOverall(value: number | null): string {
  return value === null ? "" : formatOneDecimal(value);
}

/**
 * Full CSV text with CRLF row endings and the normative header row. The
 * `Current Overall` column (header included) appears only when
 * `currentOverallFor` is supplied; `playerRowFor` defaults to empty
 * display IDs and draft seeds. Throws when the draft has no teams/players.
 *
 * The second argument accepts either the options object or a bare
 * current-overall resolver function.
 */
export function draftCsvText(
  draft: DraftPresentation,
  optionsOrCurrentOverallFor?:
    | DraftCsvOptions
    | DraftCsvOptions["currentOverallFor"],
): string {
  const options: DraftCsvOptions =
    typeof optionsOrCurrentOverallFor === "function"
      ? { currentOverallFor: optionsOrCurrentOverallFor }
      : (optionsOrCurrentOverallFor ?? {});

  const rows = buildRows(
    draft,
    options.playerRowFor ?? DEFAULT_PLAYER_ROW,
    options.currentOverallFor,
  );
  if (rows.length === 0) {
    throw new Error("Cannot export a draft with no players.");
  }

  const columns = options.currentOverallFor ? CSV_COLUMNS : BASE_COLUMNS;
  return [csvRow(columns), ...rows.map((row) => csvRow(row))].join("\r\n");
}

/**
 * Downloads the CSV with a UTF-8 BOM through a temporary object URL named
 * after the draft's filename stem (`pitchdraft-draft-NNN.csv` for saved
 * drafts, `pitchdraft-preview-….csv` for unsaved previews); the URL is
 * revoked after the programmatic click. Throws when the draft has no
 * teams/players.
 */
export function downloadDraftCsv(
  draft: DraftPresentation,
  options?: DraftCsvOptions,
): void {
  const text = "\uFEFF" + draftCsvText(draft, options);
  const blob = new Blob([text], { type: "text/csv;charset=utf-8" });
  const url = URL.createObjectURL(blob);
  const anchor = document.createElement("a");
  anchor.href = url;
  anchor.download = `${draft.filenameStem}.csv`;
  anchor.click();
  URL.revokeObjectURL(url);
}

/**
 * The same serialized records as the CSV download, minus the BOM, for
 * `navigator.clipboard.writeText`.
 */
export function clipboardCsvText(
  draft: DraftPresentation,
  options?: DraftCsvOptions,
): string {
  return draftCsvText(draft, options);
}
