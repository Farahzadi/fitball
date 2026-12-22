import { afterEach, describe, expect, it, vi } from "vitest";
import {
  apiFetch,
  ApiClientError,
  createPlayer,
  previewDraft,
  saveDraft,
  getDraftResult,
  getTeamCount,
  listDraftHistory,
  listPlayers,
  getMatchSession,
  createMatch,
  updateMatch,
  deleteMatch,
  updatePlayer,
  updateTeamCount,
} from "./client";
import type {
  DraftHistoryEntry,
  DraftPreview,
  DraftResult,
  MatchInput,
  MatchSession,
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
                message: "speed must be an integer between 1 and 10.",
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
        "attributes.speed": "speed must be an integer between 1 and 10.",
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
      strength: 5,
      speed: 6,
      stamina: 5,
      dribble: 6,
      shooting: 7,
      passing: 6,
      intelligence: 7,
      defence: 8,
      goalkeeper: 2,
    },
  };
  const player: Player = {
    id: "6a67b9b2-489f-4e43-a391-9c84ea7d8b0f",
    ...input,
    overall: 6.5,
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
      jsonResponse(200, { ...player, name: "Updated", overall: 6.7 }),
    );
    vi.stubGlobal("fetch", fetchMock);
    const controller = new AbortController();

    await expect(
      updatePlayer(player.id, input, { signal: controller.signal }),
    ).resolves.toMatchObject({ id: player.id, name: "Updated", overall: 6.7 });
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
              message: "defence must be an integer between 1 and 10.",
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
        "attributes.defence": "defence must be an integer between 1 and 10.",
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
      strength: 5, speed: 6, stamina: 5, dribble: 6, shooting: 7,
      passing: 6, intelligence: 7, defence: 8, goalkeeper: 2,
    },
    overall: 6.5,
  };
  const draft: DraftResult = {
    id: "54d9c44b-b3a9-4386-9ae6-01db6b7a1db9",
    createdAt: "2026-12-14T12:34:56.123Z",
    teamCount: 3,
    teams: [{
      id: "b53a28de-b4a8-45a7-8984-f0d5a44178ce",
      number: 1,
      totalStrength: 6.5,
      players: [snapshot],
    }],
  };

  it("previews selected players without saving and saves the previewed teams", async () => {
    const preview: DraftPreview = {
      teamCount: 3,
      generatedAt: "2026-12-19T18:02:11.402Z",
      balanceGap: 0.6,
      balanceWithinLimit: true,
      teams: [{ number: 1, totalStrength: 6.5, players: [{ ...snapshot, seed: 1 }] }],
    };
    const fetchMock = vi.fn<typeof fetch>()
      .mockResolvedValueOnce(jsonResponse(200, preview))
      .mockResolvedValueOnce(jsonResponse(201, draft));
    vi.stubGlobal("fetch", fetchMock);
    await expect(previewDraft({ playerIds: ["a", "b"], teamCount: 3 })).resolves.toEqual(preview);
    expect(fetchMock.mock.calls[0]?.[0]).toBe("/api/v1/drafts/preview");
    expect(fetchMock.mock.calls[0]?.[1]?.method).toBe("POST");
    expect(fetchMock.mock.calls[0]?.[1]?.body).toBe('{"playerIds":["a","b"],"teamCount":3}');
    const request = {
      teamCount: 3,
      teams: [{ number: 1, players: [{ playerId: snapshot.playerId, seed: 1, attributes: snapshot.attributes }] }],
    };
    await expect(saveDraft(request)).resolves.toEqual(draft);
    expect(fetchMock.mock.calls[1]?.[0]).toBe("/api/v1/drafts");
    expect(fetchMock.mock.calls[1]?.[1]?.body).toBe(JSON.stringify(request));
  });

  it("maps a stale preview conflict on save", async () => {
    vi.stubGlobal("fetch", vi.fn<typeof fetch>().mockResolvedValue(jsonResponse(409, { error: {
      code: "STALE_PREVIEW",
      message: "Player ratings changed since this preview was generated. Generate again to get an up-to-date draft.",
    } })));
    await expect(saveDraft({ teamCount: 2, teams: [] })).rejects.toMatchObject({
      status: 409,
      code: "STALE_PREVIEW",
    });
  });

  it("decodes history and full snapshot detail without current-player data", async () => {
    const history: DraftHistoryEntry = {
      id: draft.id,
      createdAt: draft.createdAt,
      teamCount: 3,
      teams: [{
        id: draft.teams[0]!.id,
        number: 1,
        totalStrength: 5.5,
        players: [{ playerId: snapshot.playerId, name: "Historical Alex", overall: 5.5 }],
      }],
    };
    const oldSnapshot = { ...snapshot, name: "Historical Alex", overall: 5.5 };
    const fetchMock = vi.fn<typeof fetch>()
      .mockResolvedValueOnce(jsonResponse(200, { drafts: [history] }))
      .mockResolvedValueOnce(jsonResponse(200, { ...draft, teams: [{ ...draft.teams[0]!, players: [oldSnapshot] }] }));
    vi.stubGlobal("fetch", fetchMock);
    await expect(listDraftHistory()).resolves.toEqual([history]);
    await expect(getDraftResult(draft.id)).resolves.toMatchObject({
      teams: [{ players: [{ name: "Historical Alex", overall: 5.5 }] }],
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
      body: { code: "INSUFFICIENT_PLAYERS", message: "At least 2 players must be selected to generate teams." },
      code: "INSUFFICIENT_PLAYERS",
      message: "At least 2 players must be selected to generate teams.",
    },
  ])("maps $code generation errors", async ({ body, code, message }) => {
    vi.stubGlobal("fetch", vi.fn<typeof fetch>().mockResolvedValue(jsonResponse(400, { error: body })));
    const error: unknown = await previewDraft({ playerIds: [], teamCount: 10 }).catch((caught: unknown) => caught);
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
    const result = { teamCount: 4, generatedAt: "2026-12-14T12:34:56.123Z", balanceGap: 0, balanceWithinLimit: true, teams: [] };
    const fetchMock = vi.fn<typeof fetch>()
      .mockResolvedValueOnce(jsonResponse(200, { teamCount: 3 }))
      .mockResolvedValueOnce(jsonResponse(200, result));
    vi.stubGlobal("fetch", fetchMock);
    await updateTeamCount(3);
    await previewDraft({ playerIds: ["a", "b"], teamCount: 4 });
    expect(fetchMock.mock.calls[0]?.[0]).toBe("/api/v1/settings/team-count");
    expect(fetchMock.mock.calls[1]?.[0]).toBe("/api/v1/drafts/preview");
    expect(fetchMock.mock.calls[1]?.[1]?.body).toBe('{"playerIds":["a","b"],"teamCount":4}');
  });
});

describe("match client functions", () => {
  const draftId = "54d9c44b-b3a9-4386-9ae6-01db6b7a1db9";
  const matchId = "99999999-9999-4999-8999-999999999999";
  const session: MatchSession = {
    draftId,
    matches: [],
    standings: [],
    mostWins: [],
    mostLosses: [],
    topScorers: [],
  };
  const input: MatchInput = {
    sides: [
      { teamId: "t1", score: 3, scorers: [{ playerId: "p1", goals: 2 }] },
      { teamId: "t2", score: 1, scorers: [] },
    ],
  };

  function stubFetch(status = 200, body: unknown = session) {
    const fetchMock = vi
      .fn<typeof fetch>()
      .mockResolvedValue(jsonResponse(status, body));
    vi.stubGlobal("fetch", fetchMock);
    return fetchMock;
  }

  function lastCall(fetchMock: ReturnType<typeof stubFetch>) {
    const [url, init] = fetchMock.mock.calls[0]!;
    return { url, init: init as RequestInit };
  }

  it("gets a draft's match session", async () => {
    const fetchMock = stubFetch();
    await expect(getMatchSession(draftId)).resolves.toEqual(session);
    const { url, init } = lastCall(fetchMock);
    expect(url).toBe(`/api/v1/drafts/${draftId}/matches`);
    expect(init.method).toBeUndefined();
  });

  it("creates a match with a JSON body", async () => {
    const fetchMock = stubFetch(201);
    await expect(createMatch(draftId, input)).resolves.toEqual(session);
    const { url, init } = lastCall(fetchMock);
    expect(url).toBe(`/api/v1/drafts/${draftId}/matches`);
    expect(init.method).toBe("POST");
    expect(JSON.parse(init.body as string)).toEqual(input);
  });

  it("replaces a match with PUT", async () => {
    const fetchMock = stubFetch();
    await updateMatch(draftId, matchId, input);
    const { url, init } = lastCall(fetchMock);
    expect(url).toBe(`/api/v1/drafts/${draftId}/matches/${matchId}`);
    expect(init.method).toBe("PUT");
    expect(JSON.parse(init.body as string)).toEqual(input);
  });

  it("deletes a match without a body and returns the session", async () => {
    const fetchMock = stubFetch();
    await expect(deleteMatch(draftId, matchId)).resolves.toEqual(session);
    const { url, init } = lastCall(fetchMock);
    expect(url).toBe(`/api/v1/drafts/${draftId}/matches/${matchId}`);
    expect(init.method).toBe("DELETE");
    expect(init.body).toBeUndefined();
  });

  it("exposes server field paths as fieldErrors", async () => {
    stubFetch(400, {
      error: {
        code: "VALIDATION_ERROR",
        message: "One or more fields are invalid.",
        fields: [
          { field: "sides[1].teamId", message: "A match needs two different teams." },
          { field: "sides[0].scorers", message: "Assigned goals cannot exceed the team's score." },
        ],
      },
    });
    const error = await createMatch(draftId, input).catch((caught: unknown) => caught);
    expect(error).toBeInstanceOf(ApiClientError);
    expect((error as ApiClientError).fieldErrors).toEqual({
      "sides[1].teamId": "A match needs two different teams.",
      "sides[0].scorers": "Assigned goals cannot exceed the team's score.",
    });
  });

  it("maps a missing match to MATCH_NOT_FOUND", async () => {
    stubFetch(404, { error: { code: "MATCH_NOT_FOUND", message: "Match not found." } });
    const error = await deleteMatch(draftId, matchId).catch((caught: unknown) => caught);
    expect((error as ApiClientError).code).toBe("MATCH_NOT_FOUND");
    expect((error as ApiClientError).status).toBe(404);
  });
});
