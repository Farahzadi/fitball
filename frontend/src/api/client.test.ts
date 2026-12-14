import { afterEach, describe, expect, it, vi } from "vitest";
import {
  apiFetch,
  ApiClientError,
  createPlayer,
  generateDraft,
  getDraftResult,
  getTeamCount,
  listDraftHistory,
  listPlayers,
  updatePlayer,
  updateTeamCount,
} from "./client";
import type {
  DraftHistoryEntry,
  DraftResult,
  Player,
  PlayerInput,
} from "../types";

function jsonResponse(status: number, body: unknown): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { "Content-Type": "application/json" },
  });
}

afterEach(() => {
  vi.unstubAllGlobals();
});

describe("apiFetch", () => {
  it("sends same-origin JSON requests and decodes success responses", async () => {
    const fetchMock = vi.fn<typeof fetch>().mockResolvedValue(
      jsonResponse(200, { players: [] }),
    );
    vi.stubGlobal("fetch", fetchMock);
    const controller = new AbortController();

    await expect(
      apiFetch<{ players: unknown[] }>("/players", {
        method: "POST",
        body: { name: "Alex" },
        signal: controller.signal,
      }),
    ).resolves.toEqual({ players: [] });

    expect(fetchMock).toHaveBeenCalledOnce();
    const [url, init] = fetchMock.mock.calls[0]!;
    expect(url).toBe("/api/v1/players");
    expect(init?.method).toBe("POST");
    expect(init?.body).toBe('{"name":"Alex"}');
    expect(init?.credentials).toBe("same-origin");
    expect(init?.signal).toBe(controller.signal);
    expect(new Headers(init?.headers).get("Accept")).toBe("application/json");
    expect(new Headers(init?.headers).get("Content-Type")).toBe(
      "application/json",
    );
  });

  it("supports empty successful responses", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn<typeof fetch>().mockResolvedValue(new Response(null, { status: 204 })),
    );

    await expect(apiFetch<void>("/empty")).resolves.toBeUndefined();
  });

  it("maps field errors and suppresses a separate global message", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn<typeof fetch>().mockResolvedValue(
        jsonResponse(400, {
          error: {
            code: "VALIDATION_ERROR",
            message: "One or more fields are invalid.",
            fields: [
              {
                field: "attributes.speed",
                message: "speed must be an integer between 1 and 100.",
              },
            ],
          },
        }),
      ),
    );

    const error = await apiFetch("/players").catch((caught) => caught);
    expect(error).toBeInstanceOf(ApiClientError);
    expect(error).toMatchObject({
      status: 400,
      code: "VALIDATION_ERROR",
      message: "One or more fields are invalid.",
      fieldErrors: {
        "attributes.speed": "speed must be an integer between 1 and 100.",
      },
      globalMessage: null,
    });
  });

  it("maps global errors without inventing field errors", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn<typeof fetch>().mockResolvedValue(
        jsonResponse(500, {
          error: {
            code: "INTERNAL_ERROR",
            message: "An unexpected error occurred.",
          },
        }),
      ),
    );

    const error = await apiFetch("/players").catch((caught) => caught);
    expect(error).toMatchObject({
      status: 500,
      code: "INTERNAL_ERROR",
      globalMessage: "An unexpected error occurred.",
      fieldErrors: {},
    });
  });

  it("rejects malformed success JSON", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn<typeof fetch>().mockResolvedValue(
        new Response("not-json", { status: 200 }),
      ),
    );

    await expect(apiFetch("/players")).rejects.toMatchObject({
      code: "INVALID_RESPONSE",
      status: 200,
      message: "The server returned an invalid response.",
    });
  });

  it("rejects non-envelope failures without exposing response details", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn<typeof fetch>().mockResolvedValue(
        new Response("secret database details", { status: 500 }),
      ),
    );

    const error = (await apiFetch("/players").catch(
      (caught) => caught,
    )) as ApiClientError;
    expect(error).toMatchObject({
      code: "INVALID_RESPONSE",
      status: 500,
      message: "The server returned an invalid response.",
    });
    expect(error.message).not.toContain("secret database details");
  });

  it("maps network failures to a safe global error", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn<typeof fetch>().mockRejectedValue(new TypeError("socket private")),
    );

    const error = (await apiFetch("/players").catch(
      (caught) => caught,
    )) as ApiClientError;
    expect(error).toMatchObject({
      code: "NETWORK_ERROR",
      status: 0,
      globalMessage:
        "Unable to reach the server. Check your connection and try again.",
    });
    expect(error.message).not.toContain("socket private");
  });

  it("preserves abort errors and forwards cancellation", async () => {
    const abort = new DOMException("Cancelled", "AbortError");
    const fetchMock = vi.fn<typeof fetch>().mockRejectedValue(abort);
    vi.stubGlobal("fetch", fetchMock);
    const controller = new AbortController();

    await expect(
      apiFetch("/players", { signal: controller.signal }),
    ).rejects.toBe(abort);
    expect(fetchMock.mock.calls[0]?.[1]?.signal).toBe(controller.signal);
  });
});

describe("player client methods", () => {
  const input: PlayerInput = {
    name: "Alex",
    attributes: {
      strength: 50,
      speed: 60,
      stamina: 55,
      dribble: 65,
      shooting: 70,
      passing: 60,
      intelligence: 75,
      defence: 80,
      goalkeeper: 20,
    },
  };
  const player: Player = {
    id: "6a67b9b2-489f-4e43-a391-9c84ea7d8b0f",
    ...input,
    overall: 1510,
  };

  it("creates and lists typed players", async () => {
    const fetchMock = vi.fn<typeof fetch>()
      .mockResolvedValueOnce(jsonResponse(201, player))
      .mockResolvedValueOnce(jsonResponse(200, { players: [player] }));
    vi.stubGlobal("fetch", fetchMock);

    await expect(createPlayer(input)).resolves.toEqual(player);
    await expect(listPlayers()).resolves.toEqual([player]);
    expect(fetchMock.mock.calls[0]?.[0]).toBe("/api/v1/players");
    expect(fetchMock.mock.calls[0]?.[1]?.method).toBe("POST");
    expect(fetchMock.mock.calls[0]?.[1]?.body).toBe(JSON.stringify(input));
    expect(fetchMock.mock.calls[1]?.[0]).toBe("/api/v1/players");
    expect(fetchMock.mock.calls[1]?.[1]?.body).toBeUndefined();
  });

  it("sends a complete update to the canonical player ID and decodes the response", async () => {
    const fetchMock = vi.fn<typeof fetch>().mockResolvedValue(
      jsonResponse(200, { ...player, name: "Updated", overall: 1590 }),
    );
    vi.stubGlobal("fetch", fetchMock);
    const controller = new AbortController();

    await expect(
      updatePlayer(player.id, input, { signal: controller.signal }),
    ).resolves.toMatchObject({ id: player.id, name: "Updated", overall: 1590 });
    const [url, init] = fetchMock.mock.calls[0]!;
    expect(url).toBe(`/api/v1/players/${player.id}`);
    expect(init?.method).toBe("PUT");
    expect(init?.body).toBe(JSON.stringify(input));
    expect(init?.body).not.toContain("overall");
    expect(init?.body).not.toContain(player.id);
    expect(init?.signal).toBe(controller.signal);
  });

  it("maps update validation fields", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn<typeof fetch>().mockResolvedValue(
        jsonResponse(400, {
          error: {
            code: "VALIDATION_ERROR",
            message: "One or more fields are invalid.",
            fields: [{
              field: "attributes.defence",
              message: "defence must be an integer between 1 and 100.",
            }],
          },
        }),
      ),
    );

    const error = await updatePlayer(player.id, input).catch((caught) => caught);
    expect(error).toBeInstanceOf(ApiClientError);
    expect(error).toMatchObject({
      status: 400,
      code: "VALIDATION_ERROR",
      fieldErrors: {
        "attributes.defence": "defence must be an integer between 1 and 100.",
      },
      globalMessage: null,
    });
  });

  it("maps update not-found errors without losing status or code", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn<typeof fetch>().mockResolvedValue(
        jsonResponse(404, {
          error: { code: "NOT_FOUND", message: "Player not found." },
        }),
      ),
    );

    const error = await updatePlayer(player.id, input).catch((caught) => caught);
    expect(error).toBeInstanceOf(ApiClientError);
    expect(error).toMatchObject({
      status: 404,
      code: "NOT_FOUND",
      globalMessage: "Player not found.",
      fieldErrors: {},
    });
  });
});

describe("draft client methods", () => {
  const snapshot: DraftResult["teams"][number]["players"][number] = {
    playerId: "6a67b9b2-489f-4e43-a391-9c84ea7d8b0f",
    name: "Alex",
    attributes: {
      strength: 50, speed: 60, stamina: 55, dribble: 65, shooting: 70,
      passing: 60, intelligence: 75, defence: 80, goalkeeper: 20,
    },
    overall: 1510,
  };
  const draft: DraftResult = {
    id: "54d9c44b-b3a9-4386-9ae6-01db6b7a1db9",
    createdAt: "2026-12-14T12:34:56.123Z",
    teamCount: 3,
    teams: [{
      id: "b53a28de-b4a8-45a7-8984-f0d5a44178ce",
      number: 1,
      totalStrength: 1510,
      players: [snapshot],
    }],
  };

  it("sends empty default and explicit generation-only override bodies", async () => {
    const fetchMock = vi.fn<typeof fetch>()
      .mockResolvedValueOnce(jsonResponse(201, draft))
      .mockResolvedValueOnce(jsonResponse(201, { ...draft, teamCount: 4 }));
    vi.stubGlobal("fetch", fetchMock);
    await expect(generateDraft()).resolves.toEqual(draft);
    await expect(generateDraft({ teamCount: 4 })).resolves.toMatchObject({ teamCount: 4 });
    expect(fetchMock.mock.calls[0]?.[1]?.body).toBe("{}");
    expect(fetchMock.mock.calls[1]?.[1]?.body).toBe('{"teamCount":4}');
  });

  it("decodes history and full snapshot detail without current-player data", async () => {
    const history: DraftHistoryEntry = {
      id: draft.id,
      createdAt: draft.createdAt,
      teamCount: 3,
      teams: [{
        id: draft.teams[0]!.id,
        number: 1,
        totalStrength: 1510,
        players: [{ playerId: snapshot.playerId, name: "Historical Alex", overall: 1400 }],
      }],
    };
    const oldSnapshot = { ...snapshot, name: "Historical Alex", overall: 1400 };
    const fetchMock = vi.fn<typeof fetch>()
      .mockResolvedValueOnce(jsonResponse(200, { drafts: [history] }))
      .mockResolvedValueOnce(jsonResponse(200, { ...draft, teams: [{ ...draft.teams[0]!, players: [oldSnapshot] }] }));
    vi.stubGlobal("fetch", fetchMock);
    await expect(listDraftHistory()).resolves.toEqual([history]);
    await expect(getDraftResult(draft.id)).resolves.toMatchObject({
      teams: [{ players: [{ name: "Historical Alex", overall: 1400 }] }],
    });
    expect(fetchMock.mock.calls[1]?.[0]).toBe(`/api/v1/drafts/${draft.id}`);
  });

  it.each([
    {
      body: {
        code: "INVALID_TEAM_COUNT",
        message: "teamCount must be an integer between 2 and 9; received 10.",
        fields: [{ field: "teamCount", message: "teamCount must be an integer between 2 and 9." }],
      },
      code: "INVALID_TEAM_COUNT",
      message: "teamCount must be an integer between 2 and 9; received 10.",
    },
    {
      body: { code: "INSUFFICIENT_PLAYERS", message: "At least 2 players are required to generate teams." },
      code: "INSUFFICIENT_PLAYERS",
      message: "At least 2 players are required to generate teams.",
    },
  ])("maps $code generation errors", async ({ body, code, message }) => {
    vi.stubGlobal("fetch", vi.fn<typeof fetch>().mockResolvedValue(jsonResponse(400, { error: body })));
    const error = await generateDraft({ teamCount: 10 }).catch((caught) => caught);
    expect(error).toMatchObject({ status: 400, code, message });
  });
});

describe("settings client methods", () => {
  it("gets and updates team-count payloads", async () => {
    const fetchMock = vi.fn<typeof fetch>()
      .mockResolvedValueOnce(jsonResponse(200, { teamCount: 3 }))
      .mockResolvedValueOnce(jsonResponse(200, { teamCount: 4 }));
    vi.stubGlobal("fetch", fetchMock);
    await expect(getTeamCount()).resolves.toBe(3);
    await expect(updateTeamCount(4)).resolves.toBe(4);
    expect(fetchMock.mock.calls[0]?.[0]).toBe("/api/v1/settings/team-count");
    expect(fetchMock.mock.calls[1]?.[1]?.method).toBe("PUT");
    expect(fetchMock.mock.calls[1]?.[1]?.body).toBe('{"teamCount":4}');
  });

  it("maps dynamic range and insufficient-player envelopes", async () => {
    const fetchMock = vi.fn<typeof fetch>()
      .mockResolvedValueOnce(jsonResponse(400, { error: {
        code: "INVALID_TEAM_COUNT",
        message: "teamCount must be an integer between 2 and 9; received 10.",
        fields: [{ field: "teamCount", message: "teamCount must be an integer between 2 and 9." }],
      } }))
      .mockResolvedValueOnce(jsonResponse(400, { error: {
        code: "INSUFFICIENT_PLAYERS", message: "At least 2 players are required to configure team count.",
      } }));
    vi.stubGlobal("fetch", fetchMock);
    await expect(updateTeamCount(10)).rejects.toMatchObject({
      code: "INVALID_TEAM_COUNT",
      fieldErrors: { teamCount: "teamCount must be an integer between 2 and 9." },
    });
    await expect(updateTeamCount(2)).rejects.toMatchObject({ code: "INSUFFICIENT_PLAYERS" });
  });

  it("keeps settings updates separate from draft overrides", async () => {
    const result = { id: "draft", createdAt: "2026-12-14T12:34:56.123Z", teamCount: 4, teams: [] };
    const fetchMock = vi.fn<typeof fetch>()
      .mockResolvedValueOnce(jsonResponse(200, { teamCount: 3 }))
      .mockResolvedValueOnce(jsonResponse(201, result));
    vi.stubGlobal("fetch", fetchMock);
    await updateTeamCount(3);
    await generateDraft({ teamCount: 4 });
    expect(fetchMock.mock.calls[0]?.[0]).toBe("/api/v1/settings/team-count");
    expect(fetchMock.mock.calls[1]?.[0]).toBe("/api/v1/drafts");
    expect(fetchMock.mock.calls[1]?.[1]?.body).toBe('{"teamCount":4}');
  });
});
