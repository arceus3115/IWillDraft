import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  buildStageSheet,
  createEmptyBranch,
  loadPlaybookFromStorage,
  parsePlaybook,
  PLAYBOOK_STORAGE_KEY,
  removeBranch,
  savePlaybookToStorage,
  serializePlaybook,
  upsertBranch,
} from "./playbook.ts";
import type { PlayerPoolReport } from "./types.ts";

describe("playbook helpers", () => {
  it("upserts and removes branches immutably", () => {
    const b1 = createEmptyBranch("b1", "Blue Skarner");
    const b2 = createEmptyBranch("b2", "Red R1/R2");

    const list1 = upsertBranch([], b1);
    const list2 = upsertBranch(list1, b2);
    assert.equal(list2.length, 2);

    const updated = { ...b1, targetOpener: "Skarner" };
    const list3 = upsertBranch(list2, updated);
    assert.equal(list3.length, 2);
    assert.equal(list3[0]?.targetOpener, "Skarner");
    assert.equal(list2[0]?.targetOpener, "");

    const list4 = removeBranch(list3, "b1");
    assert.deepEqual(
      list4.map((b) => b.id),
      ["b2"],
    );
  });

  it("serializes, parses, and syncs via storage cleanly", () => {
    const branch = {
      ...createEmptyBranch("b1", "Game 5 Contingency"),
      phase1Bans: ["Vi", "Aurora"],
      targetOpener: "Skarner",
      expectedReplies: ["Sejuani", "Jinx"],
      ourResponse: ["Orianna", "Rell"],
      phase2PinchBans: ["Hwei", "Syndra"],
      macroNote: "Protect mid push at 10:00",
    };
    const json = serializePlaybook([branch]);
    assert.deepEqual(parsePlaybook(json), [branch]);
    assert.throws(() => parsePlaybook('{"not":"an-array"}'));
    assert.throws(() => parsePlaybook('[{"id":"x"}]'));

    const memory = new Map<string, string>();
    const storage = {
      getItem: (k: string) => memory.get(k) ?? null,
      setItem: (k: string, v: string) => {
        memory.set(k, v);
      },
    };
    savePlaybookToStorage([branch], storage);
    assert.ok(memory.has(PLAYBOOK_STORAGE_KEY));
    assert.deepEqual(loadPlaybookFromStorage(storage), [branch]);

    memory.set(PLAYBOOK_STORAGE_KEY, "{corrupt");
    assert.deepEqual(loadPlaybookFromStorage(storage), []);
  });

  it("assembles StageSheetData with sorted locks and filtered opponent cliffs", () => {
    const roster: PlayerPoolReport[] = [
      {
        playerId: "p1",
        playerName: "APA",
        teamId: "t2",
        recentGamesCount: 20,
        evidenceStatus: "sufficient",
        practicedOpenCount: 1,
        cliffTriggered: true,
        cliffSummary: "1 stage-practiced option (≥2 reps) open: Orianna",
        champions: [],
      },
      {
        playerId: "p2",
        playerName: "Inspired",
        teamId: "t2",
        recentGamesCount: 20,
        evidenceStatus: "sufficient",
        practicedOpenCount: 4,
        cliffTriggered: false,
        cliffSummary: "4 stage-practiced options (≥2 reps) open",
        champions: [],
      },
    ];

    const branch = createEmptyBranch("b1", "Blue Skarner");
    const sheet = buildStageSheet({
      seriesTitle: "Cloud9 Kia vs FlyQuest",
      patch: "16.9",
      gameNumber: 4,
      mapSide: "blue",
      pickOrder: "first",
      lockedChampions: ["Vi", "Azir", "Vi", "  Orianna  "],
      currentBans: ["Poppy", "Azir", "Aurora", "Poppy"],
      activeBranch: branch,
      branchValidation: { branchId: "b1", status: "legal", conflicts: [] },
      opponentRoster: roster,
      pinnedNotes: [{ id: "n1", gameNumber: 4, label: "Review 10:16–14:58 post-drake collapse" }],
    });

    assert.equal(sheet.lockedCount, 3);
    assert.deepEqual(sheet.lockedChampions, ["Azir", "Orianna", "Vi"]);
    assert.deepEqual(sheet.currentBans, ["Aurora", "Poppy"]);
    assert.equal(sheet.opponentCliffs.length, 1);
    assert.equal(sheet.opponentCliffs[0]?.playerName, "APA");
    assert.equal(sheet.pinnedNotes.length, 1);
  });

  it("handles Game 5 40-champion Fearless locks and blocked branch conflicts", () => {
    const fortyLocks = Array.from({ length: 40 }, (_, i) =>
      `Champ-${String(40 - i).padStart(2, "0")}`,
    );
    const branch = {
      ...createEmptyBranch("b-g5", "Game 5 Last Resort"),
      ourResponse: ["Champ-01", "Rell"],
    };

    const sheet = buildStageSheet({
      seriesTitle: "Cloud9 Kia vs FlyQuest",
      patch: "16.9",
      gameNumber: 5,
      mapSide: "red",
      pickOrder: "reply",
      lockedChampions: fortyLocks,
      currentBans: ["Kalista", "Champ-10"],
      activeBranch: branch,
      branchValidation: {
        branchId: "b-g5",
        status: "blocked",
        conflicts: [{ championId: "Champ-01", slot: "ourResponse", reason: "fearless_locked" }],
      },
      opponentRoster: [],
      pinnedNotes: [],
    });

    assert.equal(sheet.lockedCount, 40);
    assert.equal(sheet.lockedChampions[0], "Champ-01");
    assert.equal(sheet.lockedChampions[39], "Champ-40");
    assert.deepEqual(sheet.currentBans, ["Kalista"]);
    assert.equal(sheet.branchValidation?.status, "blocked");
    assert.equal(sheet.branchValidation?.conflicts[0]?.championId, "Champ-01");
  });
});
