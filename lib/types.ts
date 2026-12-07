export interface ApiErrorDetail {
  code: string;
  message: string;
}

export interface ApiErrorEnvelope {
  error: ApiErrorDetail;
}

export interface Entity {
  id: string;
  name: string;
}

export interface HealthDefaultCohort {
  eventPrefix: string;
  year: number;
  ready: boolean;
  verifiedSeries: number;
  verifiedGames: number;
}

export interface HealthArchive {
  configured: boolean;
  verifiedSeriesCount: number;
  teamsCount: number;
  championsCount: number;
  defaultCohort: HealthDefaultCohort;
}

export interface HealthResponse {
  status: string;
  archive: HealthArchive;
  liveApiConfigured: boolean;
}

export interface TeamRosterMember {
  playerId: string;
  playerName: string;
  recentGames: number;
}

export interface TeamDTO {
  id: string;
  name: string;
  otherNames?: string[];
  seriesCount: number;
  events?: string[];
  latestPatch?: string;
  latestRoster: TeamRosterMember[];
}

export interface TeamsResponse {
  teams: TeamDTO[];
}

export interface ChampionInfo {
  id: string;
  name: string;
  gamesPlayed: number;
}

export interface ChampionsResponse {
  champions: ChampionInfo[];
}

export interface SeriesTeamDTO {
  id: string;
  name: string;
  score: number;
}

export interface SeriesDTO {
  id: string;
  event: string;
  stage: string;
  startedAt: string;
  patch: string;
  gamesCount: number;
  teams: SeriesTeamDTO[];
}

export interface SeriesListResponse {
  series: SeriesDTO[];
}

export interface PoolRequest {
  ourTeamId?: string;
  opponentTeamId?: string;
  ourPlayerIds?: string[];
  opponentPlayerIds?: string[];
  gameNumber: number;
  patch?: string;
  asOf?: string;
  lockedChampionIds?: string[];
  bannedChampionIds?: string[];
  simulatedLockIds?: string[];
}

export interface EvidenceGameRef {
  seriesId: string;
  gameId: string;
  gameNumber: number;
  event: string;
  patch: string;
  startedAt: string;
  opponentName: string;
  won: boolean;
}

export type ChampionPoolStatus =
  | "open"
  | "fearless_locked"
  | "current_ban"
  | "simulated_lock";

export interface ChampionPoolEntry {
  championId: string;
  championName: string;
  status: ChampionPoolStatus;
  repsLast20: number;
  winsLast20: number;
  recencyScore: number;
  samePatchReps: number;
  lastPlayedAt: string;
  lastPatch: string;
  evidenceGames: EvidenceGameRef[];
}

export interface SimulationResult {
  practicedOpenCount: number;
  cliffTriggered: boolean;
  newlyLostChampions: string[];
}

export interface PlayerPoolReport {
  playerId: string;
  playerName: string;
  teamId: string;
  recentGamesCount: number;
  evidenceStatus: "sufficient" | "thin";
  practicedOpenCount: number;
  cliffTriggered: boolean;
  cliffSummary: string;
  afterSimulation?: SimulationResult;
  champions: ChampionPoolEntry[];
}

export interface CoverageNote {
  gameNumber: number;
  last20PoolCoveragePct: number;
  thinEvidenceWarning: boolean;
}

export interface PoolReport {
  asOf: string;
  gameNumber: number;
  lockedCount: number;
  historicalCoverageNote: CoverageNote;
  ourRoster: PlayerPoolReport[];
  opponentRoster: PlayerPoolReport[];
}

export interface OpeningRequest {
  respondingTeamId?: string;
  eventPrefix?: string;
  year?: number;
  asOf?: string;
  mapSide?: "any" | "blue" | "red";
  firstPickSide?: "any" | "blue" | "red";
  openerChampionId?: string;
  lockedChampionIds?: string[];
  bannedChampionIds?: string[];
}

export interface CohortSummary {
  eventPrefix: string;
  year: number;
  verifiedSeries: number;
  verifiedGames: number;
  redMapSideFirstPickGames: number;
  blueMapSideFirstPickGames: number;
}

export interface TeamSelectionProfile {
  teamId: string;
  teamName: string;
  totalVerifiedGames: number;
  firstPickGames: number;
  respondingGames: number;
  redSideFirstPickGames: number;
  blueSideFirstPickGames: number;
}

export interface OpenerOption {
  champion: Entity;
  leagueCount: number;
  vsTeamCount: number;
  redFirstPickCount: number;
  legalNow: boolean;
}

export interface ShortlistEntry {
  champion: Entity;
  combinedScore: number;
  teamReplyCount: number;
  leagueOpenerReplyCount: number;
  leagueBaseCount: number;
}

export interface ObservedPair {
  pair: [Entity, Entity];
  count: number;
  teamCount: number;
  legalNow: boolean;
  blockedBy?: string[];
  evidenceGames: EvidenceGameRef[];
}

export interface SelectedOpenerReport {
  champion: Entity;
  leagueOpenerCount: number;
  teamHistoryGames: number;
  evidenceStatus: "sufficient" | "limited" | "insufficient";
  shortlist: ShortlistEntry[];
  observedPairs: ObservedPair[];
}

export interface OpeningReport {
  cohort: CohortSummary;
  teamSelectionProfile: TeamSelectionProfile;
  openers: OpenerOption[];
  selectedOpener?: SelectedOpenerReport;
}

export interface DraftAction {
  sequenceNumber: number;
  type: string;
  drafter: Entity;
  draftable: Entity;
}

export interface OpenerJunction {
  firstPick: Entity;
  firstPickMapSide: string;
  replyPair: [Entity, Entity];
}

export interface PoolCliffTransition {
  playerId: string;
  playerName: string;
  teamId: string;
  practicedBefore: number;
  practicedAfter: number;
  lostChampions: string[];
  remainingPracticed: string[];
}

export interface GoldAt15Report {
  available: boolean;
  clockSec?: number;
  clockLabel?: string;
  blueMinusRed?: number;
}

export interface FirstDragonReport {
  verified: boolean;
  clockSec?: number;
  clockLabel?: string;
  teamId?: string;
  teamName?: string;
}

export interface PostDragonSwingReport {
  available: boolean;
  beforeClockSec?: number;
  beforeClockLabel?: string;
  afterClockSec?: number;
  afterClockLabel?: string;
  blueBefore?: number;
  blueAfter?: number;
  blueSwing?: number;
}

export interface ReviewWindowReport {
  flagged: boolean;
  startClockSec?: number;
  startClockLabel?: string;
  endClockSec?: number;
  endClockLabel?: string;
  focusTeamId?: string;
  goldStart?: number;
  goldEnd?: number;
  goldSwing?: number;
  headline?: string;
}

export interface EarlyGameplayReport {
  gdAt15: GoldAt15Report;
  firstDragon: FirstDragonReport;
  postDragonSwing: PostDragonSwingReport;
  reviewWindow: ReviewWindowReport;
}

export interface HuddleGameReport {
  gameNumber: number;
  gameId: string;
  winnerTeamId: string;
  blueTeamId: string;
  redTeamId: string;
  firstPickTeamId: string;
  firstPickMapSide: string;
  enteringLockedCount: number;
  draftActions: DraftAction[];
  openerJunction?: OpenerJunction;
  newlyLockedChampions: Entity[];
  poolCliffTransitions: PoolCliffTransition[];
  earlyGameplay: EarlyGameplayReport;
}

export interface WinRatio {
  wins: number;
  total: number;
}

export interface TeamEarlyContext {
  teamId: string;
  teamName: string;
  withFirstDragonLead1k: WinRatio;
  withoutFirstDragonLead1k: WinRatio;
}

export interface LiveParityResult {
  checked: boolean;
  matched: boolean;
  orderedActionsMatched: number;
  teamGameDragonsMatched: number;
  error?: string;
}

export interface SeriesMeta {
  id: string;
  event: string;
  stage: string;
  startedAt: string;
  patch: string;
  teams: Entity[];
  totalGames: number;
}

export interface SeriesHuddleReport {
  series: SeriesMeta;
  liveParity?: LiveParityResult;
  cumulativeLockedAfterUpToGame: Entity[];
  games: HuddleGameReport[];
  teamEarlyContext: TeamEarlyContext[];
}

export interface PlaybookBranch {
  id: string;
  title: string;
  mapSide: string;
  pickOrder: string;
  phase1Bans: string[];
  targetOpener: string;
  expectedReplies: string[];
  ourResponse: string[];
  phase2PinchBans: string[];
  macroNote: string;
}

export interface ValidateRequest {
  gameNumber: number;
  lockedChampionIds: string[];
  bannedChampionIds: string[];
  branches: PlaybookBranch[];
}

export interface BranchConflict {
  championId: string;
  slot: string;
  reason: "fearless_locked" | "already_banned";
}

export interface BranchValidation {
  branchId: string;
  status: "legal" | "warning" | "blocked";
  conflicts: BranchConflict[];
}

export interface ValidateResponse {
  results: BranchValidation[];
}

export interface PinnedStageNote {
  id: string;
  gameNumber: number;
  label: string;
}

export interface StageSheetData {
  seriesTitle: string;
  patch: string;
  gameNumber: number;
  mapSide: string;
  pickOrder: string;
  lockedCount: number;
  lockedChampions: string[];
  currentBans: string[];
  activeBranch: PlaybookBranch | null;
  branchValidation: BranchValidation | null;
  opponentCliffs: Array<{
    playerName: string;
    practicedOpenCount: number;
    cliffSummary: string;
  }>;
  pinnedNotes: PinnedStageNote[];
}
