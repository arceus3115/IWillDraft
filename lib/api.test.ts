import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { ApiError, createApiClient } from "./api.ts";

describe("createApiClient", () => {
  it("encodes query parameters and parses successful JSON responses", async () => {
    const calls: Array<{ url: string; method: string; body?: string }> = [];
    const client = createApiClient({
      baseUrl: "http://127.0.0.1:8080/",
      fetchImpl: async (input, init) => {
        calls.push({
          url: String(input),
          method: init?.method ?? "GET",
          body: typeof init?.body === "string" ? init.body : undefined,
        });
        if (String(input).includes("/api/series/2953533/huddle")) {
          return new Response(JSON.stringify({ series: { id: "2953533" }, games: [] }), {
            status: 200,
            headers: { "Content-Type": "application/json" },
          });
        }
        return new Response(JSON.stringify({ teams: [] }), {
          status: 200,
          headers: { "Content-Type": "application/json" },
        });
      },
    });

    await client.getTeams({ q: "Cloud9 Kia", event: "LCS" });
    await client.getSeriesHuddle("2953533", { upToGame: 4, verifyLive: true });

    assert.equal(calls[0]?.url, "http://127.0.0.1:8080/api/teams?event=LCS&q=Cloud9+Kia");
    assert.equal(
      calls[1]?.url,
      "http://127.0.0.1:8080/api/series/2953533/huddle?upToGame=4&verifyLive=true",
    );
  });

  it("sends POST JSON payloads for scouting and playbook endpoints", async () => {
    let capturedBody = "";
    const client = createApiClient({
      fetchImpl: async (_input, init) => {
        capturedBody = String(init?.body ?? "");
        return new Response(JSON.stringify({ results: [] }), { status: 200 });
      },
    });

    await client.validatePlaybook({
      gameNumber: 4,
      lockedChampionIds: ["Azir"],
      bannedChampionIds: ["Vi"],
      branches: [],
    });

    const parsed = JSON.parse(capturedBody) as { gameNumber: number; lockedChampionIds: string[] };
    assert.equal(parsed.gameNumber, 4);
    assert.deepEqual(parsed.lockedChampionIds, ["Azir"]);
  });

  it("throws typed ApiError on structured error envelopes and non-JSON errors", async () => {
    const structuredClient = createApiClient({
      fetchImpl: async () =>
        new Response(
          JSON.stringify({
            error: { code: "NOT_FOUND", message: "series 999 not found" },
          }),
          { status: 404 },
        ),
    });

    await assert.rejects(
      () => structuredClient.getSeriesHuddle("999"),
      (err: unknown) =>
        err instanceof ApiError &&
        err.status === 404 &&
        err.code === "NOT_FOUND" &&
        err.message === "series 999 not found",
    );

    const textErrorClient = createApiClient({
      fetchImpl: async () => new Response("Bad Gateway", { status: 502 }),
    });

    await assert.rejects(
      () => textErrorClient.getHealth(),
      (err: unknown) =>
        err instanceof ApiError &&
        err.status === 502 &&
        err.code === "HTTP_ERROR" &&
        err.message === "Bad Gateway",
    );
  });
});
