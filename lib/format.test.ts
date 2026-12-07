import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  formatGoldDelta,
  formatMatchClock,
  formatRatio,
  formatShortDate,
  formatSideLabel,
} from "./format.ts";

describe("format utilities", () => {
  it("formats signed gold differentials", () => {
    assert.equal(formatGoldDelta(1250), "+1,250g");
    assert.equal(formatGoldDelta(-3188), "-3,188g");
    assert.equal(formatGoldDelta(0), "0g");
  });

  it("formats ratios safely including zero denominator", () => {
    assert.equal(formatRatio(8, 12), "8/12 (66.7%)");
    assert.equal(formatRatio(0, 0), "0/0 (—)");
  });

  it("formats match clocks and clamps negatives", () => {
    assert.equal(formatMatchClock(498), "8:18");
    assert.equal(formatMatchClock(65), "1:05");
    assert.equal(formatMatchClock(-12), "0:00");
  });

  it("formats UTC dates deterministically", () => {
    assert.equal(formatShortDate("2026-05-23T23:55:00Z"), "2026-05-23");
    assert.equal(formatShortDate("not-a-date"), "not-a-date");
  });

  it("formats side labels", () => {
    assert.equal(formatSideLabel("blue"), "Blue Side");
    assert.equal(formatSideLabel("RED"), "Red Side");
    assert.equal(formatSideLabel("any"), "any");
  });
});
