import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { buildUpstreamUrl, DEFAULT_BACKEND_URL } from "./proxy.ts";

describe("buildUpstreamUrl", () => {
  it("normalizes trailing slashes and preserves query strings", () => {
    const url = buildUpstreamUrl(
      "http://127.0.0.1:8080///",
      ["series", "2953533", "huddle"],
      "?upToGame=4&verifyLive=true",
    );
    assert.equal(
      url,
      `${DEFAULT_BACKEND_URL}/api/series/2953533/huddle?upToGame=4&verifyLive=true`,
    );
  });

  it("prepends missing question mark on non-empty query strings", () => {
    const url = buildUpstreamUrl(DEFAULT_BACKEND_URL, ["teams"], "q=cloud9");
    assert.equal(url, "http://127.0.0.1:8080/api/teams?q=cloud9");
  });

  it("rejects empty paths and traversal segments", () => {
    assert.throws(() => buildUpstreamUrl(DEFAULT_BACKEND_URL, [], ""));
    assert.throws(() => buildUpstreamUrl(DEFAULT_BACKEND_URL, ["series", "..", "etc"], ""));
    assert.throws(() => buildUpstreamUrl(DEFAULT_BACKEND_URL, ["."], ""));
    assert.throws(() => buildUpstreamUrl(DEFAULT_BACKEND_URL, ["a/b"], ""));
  });
});
