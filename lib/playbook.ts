import type {
  BranchValidation,
  PinnedStageNote,
  PlaybookBranch,
  PlayerPoolReport,
  StageSheetData,
} from "./types.ts";

export const PLAYBOOK_STORAGE_KEY = "iwilldraft.playbook.v1";

/**
 * Creates a blank coach-authored contingent draft branch.
 */
export function createEmptyBranch(id: string, title = "New Draft Branch"): PlaybookBranch {
  return {
    id,
    title,
    mapSide: "blue",
    pickOrder: "first",
    phase1Bans: [],
    targetOpener: "",
    expectedReplies: [],
    ourResponse: [],
    phase2PinchBans: [],
    macroNote: "",
  };
}

/**
 * Returns a new branch array with the given branch inserted or replaced by ID.
 */
export function upsertBranch(
  branches: readonly PlaybookBranch[],
  branch: PlaybookBranch,
): PlaybookBranch[] {
  const index = branches.findIndex((b) => b.id === branch.id);
  if (index === -1) {
    return [...branches, branch];
  }
  return branches.map((b, i) => (i === index ? branch : b));
}

/**
 * Returns a new branch array with the matching branchId removed.
 */
export function removeBranch(
  branches: readonly PlaybookBranch[],
  branchId: string,
): PlaybookBranch[] {
  return branches.filter((b) => b.id !== branchId);
}

/**
 * Serializes playbook branches to formatted JSON for export or storage.
 */
export function serializePlaybook(branches: readonly PlaybookBranch[]): string {
  return JSON.stringify(branches, null, 2);
}

function isStringArray(value: unknown): value is string[] {
  return Array.isArray(value) && value.every((item) => typeof item === "string");
}

function isPlaybookBranch(value: unknown): value is PlaybookBranch {
  if (typeof value !== "object" || value === null) {
    return false;
  }
  const b = value as Record<string, unknown>;
  return (
    typeof b.id === "string" &&
    typeof b.title === "string" &&
    typeof b.mapSide === "string" &&
    typeof b.pickOrder === "string" &&
    isStringArray(b.phase1Bans) &&
    typeof b.targetOpener === "string" &&
    isStringArray(b.expectedReplies) &&
    isStringArray(b.ourResponse) &&
    isStringArray(b.phase2PinchBans) &&
    typeof b.macroNote === "string"
  );
}

/**
 * Parses and validates serialized playbook JSON, throwing on invalid structure.
 */
export function parsePlaybook(raw: string): PlaybookBranch[] {
  const parsed: unknown = JSON.parse(raw);
  if (!Array.isArray(parsed) || !parsed.every(isPlaybookBranch)) {
    throw new Error("Playbook payload must be an array of valid PlaybookBranch objects");
  }
  return parsed;
}

/**
 * Loads saved playbook branches from Storage; returns [] if absent or malformed.
 */
export function loadPlaybookFromStorage(
  storage?: Pick<Storage, "getItem">,
  key = PLAYBOOK_STORAGE_KEY,
): PlaybookBranch[] {
  if (!storage) {
    return [];
  }
  const raw = storage.getItem(key);
  if (!raw) {
    return [];
  }
  try {
    return parsePlaybook(raw);
  } catch {
    return [];
  }
}

/**
 * Persists playbook branches to Storage as JSON.
 */
export function savePlaybookToStorage(
  branches: readonly PlaybookBranch[],
  storage?: Pick<Storage, "setItem">,
  key = PLAYBOOK_STORAGE_KEY,
): void {
  if (!storage) {
    return;
  }
  storage.setItem(key, serializePlaybook(branches));
}

export interface StageSheetInput {
  seriesTitle: string;
  patch: string;
  gameNumber: number;
  mapSide: string;
  pickOrder: string;
  lockedChampions: readonly string[];
  currentBans?: readonly string[];
  activeBranch: PlaybookBranch | null;
  branchValidation: BranchValidation | null;
  opponentRoster: readonly PlayerPoolReport[];
  pinnedNotes: readonly PinnedStageNote[];
}

/**
 * Assembles the Riot-compliant single-page printable Stage Sheet data model.
 */
export function buildStageSheet(input: StageSheetInput): StageSheetData {
  const uniqueSortedLocks = Array.from(
    new Set(input.lockedChampions.map((c) => c.trim()).filter(Boolean)),
  ).sort((a, b) => a.localeCompare(b));

  const lockSet = new Set(uniqueSortedLocks);
  const uniqueSortedBans = Array.from(
    new Set((input.currentBans ?? []).map((c) => c.trim()).filter(Boolean)),
  )
    .filter((c) => !lockSet.has(c))
    .sort((a, b) => a.localeCompare(b));

  const opponentCliffs = input.opponentRoster
    .filter((player) => player.cliffTriggered)
    .map((player) => ({
      playerName: player.playerName,
      practicedOpenCount: player.practicedOpenCount,
      cliffSummary: player.cliffSummary,
    }));

  return {
    seriesTitle: input.seriesTitle,
    patch: input.patch,
    gameNumber: input.gameNumber,
    mapSide: input.mapSide,
    pickOrder: input.pickOrder,
    lockedCount: uniqueSortedLocks.length,
    lockedChampions: uniqueSortedLocks,
    currentBans: uniqueSortedBans,
    activeBranch: input.activeBranch,
    branchValidation: input.branchValidation,
    opponentCliffs,
    pinnedNotes: [...input.pinnedNotes],
  };
}
