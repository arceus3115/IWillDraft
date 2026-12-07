"use client";

import { useCallback, useEffect, useId, useMemo, useRef, useState } from "react";
import { EvidenceDrawer } from "@/components/EvidenceDrawer";
import { FearlessLockStrip } from "@/components/FearlessLockStrip";
import { HuddleDiffPanel } from "@/components/HuddleDiffPanel";
import { OpeningTreeExplorer } from "@/components/OpeningTreeExplorer";
import { PlaybookBuilder } from "@/components/PlaybookBuilder";
import { PoolCliffBoard } from "@/components/PoolCliffBoard";
import { SeriesHeader } from "@/components/SeriesHeader";
import { StageSheetPrintView } from "@/components/StageSheetPrintView";
import {
  buildStageSheet,
  loadPlaybookFromStorage,
  savePlaybookToStorage,
} from "@/lib/playbook";
import type {
  BranchValidation,
  ChampionInfo,
  EvidenceGameRef,
  HealthResponse,
  PinnedStageNote,
  PlaybookBranch,
  PoolReport,
  SeriesDTO,
  SeriesHuddleReport,
  TeamDTO,
} from "@/lib/types";

type TabId = "pools" | "openings" | "playbook" | "huddle" | "stage-sheet";

export interface CoachingWorkspaceProps {
  health: HealthResponse;
  teams: TeamDTO[];
  champions: ChampionInfo[];
  seriesList: SeriesDTO[];
  initialSeriesId?: string;
  initialHuddle?: SeriesHuddleReport | null;
}

function defaultTeamSelection(
  teams: TeamDTO[],
  huddle?: SeriesHuddleReport | null,
): { ourTeamId: string; opponentTeamId: string } {
  if (huddle && huddle.series.teams.length >= 2) {
    return {
      ourTeamId: huddle.series.teams[0].id,
      opponentTeamId: huddle.series.teams[1].id,
    };
  }
  const c9 = teams.find((t) => t.name.toLowerCase().includes("cloud9"));
  const fly = teams.find((t) => t.name.toLowerCase().includes("flyquest"));
  const first = c9?.id ?? teams[0]?.id ?? "";
  const second =
    fly && fly.id !== first
      ? fly.id
      : teams.find((t) => t.id !== first)?.id ?? first;
  return { ourTeamId: first, opponentTeamId: second };
}

export function CoachingWorkspace({
  health,
  teams,
  champions,
  seriesList,
  initialSeriesId,
  initialHuddle = null,
}: CoachingWorkspaceProps) {
  const defaults = useMemo(
    () => defaultTeamSelection(teams, initialHuddle),
    [teams, initialHuddle],
  );

  const [ourTeamId, setOurTeamId] = useState(defaults.ourTeamId);
  const [opponentTeamId, setOpponentTeamId] = useState(defaults.opponentTeamId);
  const [gameNumber, setGameNumber] = useState<number>(
    initialHuddle ? Math.min(5, initialHuddle.games.length + 1) : 1,
  );
  const [mapSide, setMapSide] = useState<"blue" | "red">("blue");
  const [pickOrder, setPickOrder] = useState<"first" | "reply">("first");

  const [lockedChampionIds, setLockedChampionIds] = useState<string[]>(
    initialHuddle
      ? initialHuddle.cumulativeLockedAfterUpToGame.map((c) => c.id)
      : [],
  );
  const [bannedChampionIds, setBannedChampionIds] = useState<string[]>([]);
  const [simulatedLockIds, setSimulatedLockIds] = useState<string[]>([]);

  const [activeTab, setActiveTab] = useState<TabId>(
    initialSeriesId ? "huddle" : "pools",
  );
  const [branches, setBranches] = useState<PlaybookBranch[]>([]);
  const [playbookHydrated, setPlaybookHydrated] = useState(false);
  const [activeBranchId, setActiveBranchId] = useState<string | null>(null);
  const [validations, setValidations] = useState<Record<string, BranchValidation>>({});
  const [pinnedNotes, setPinnedNotes] = useState<PinnedStageNote[]>([]);
  const [poolReport, setPoolReport] = useState<PoolReport | null>(null);
  const [huddleReport, setHuddleReport] = useState<SeriesHuddleReport | null>(initialHuddle);

  const [drawerState, setDrawerState] = useState<{
    title: string;
    subtitle: string;
    games: EvidenceGameRef[] | null;
  }>({ title: "", subtitle: "", games: null });

  const tabBaseId = useId();
  const tabRefs = useRef<Array<HTMLButtonElement | null>>([]);

  useEffect(() => {
    const loaded = loadPlaybookFromStorage(window.localStorage);
    setBranches(loaded);
    setActiveBranchId(loaded[0]?.id ?? null);
    setPlaybookHydrated(true);
  }, []);

  useEffect(() => {
    if (!playbookHydrated) {
      return;
    }
    savePlaybookToStorage(branches, window.localStorage);
  }, [branches, playbookHydrated]);

  const teamNameMap = useMemo(() => {
    const m = new Map<string, string>();
    for (const t of teams) {
      m.set(t.id, t.name);
    }
    return m;
  }, [teams]);

  const ourTeamName = teamNameMap.get(ourTeamId) ?? ourTeamId;
  const opponentTeamName = teamNameMap.get(opponentTeamId) ?? opponentTeamId;
  const ourTeamMeta = teams.find((t) => t.id === ourTeamId);
  const activePatch = huddleReport?.series.patch ?? ourTeamMeta?.latestPatch ?? "";
  const activeAsOf = huddleReport?.series.startedAt;

  const tabs: Array<{ id: TabId; label: string }> = useMemo(() => {
    const list: Array<{ id: TabId; label: string }> = [
      { id: "pools", label: "Pool Cliffs" },
      { id: "openings", label: "Opening Trees" },
      { id: "playbook", label: `Playbook (${branches.length})` },
    ];
    if (initialSeriesId) {
      list.push({ id: "huddle", label: "5-Min Huddle" });
    }
    list.push({ id: "stage-sheet", label: "Stage Sheet" });
    return list;
  }, [branches.length, initialSeriesId]);

  const selectTab = (tabId: TabId, focusTab = false) => {
    setActiveTab(tabId);
    const idx = tabs.findIndex((t) => t.id === tabId);
    const btn = tabRefs.current[idx];
    if (btn) {
      btn.scrollIntoView({ block: "nearest", inline: "nearest" });
      if (focusTab) {
        btn.focus();
      }
    }
  };

  const handleTabKeyDown = (event: React.KeyboardEvent, idx: number) => {
    if (event.key === "ArrowRight") {
      event.preventDefault();
      const next = tabs[(idx + 1) % tabs.length];
      if (next) selectTab(next.id, true);
    } else if (event.key === "ArrowLeft") {
      event.preventDefault();
      const prev = tabs[(idx - 1 + tabs.length) % tabs.length];
      if (prev) selectTab(prev.id, true);
    } else if (event.key === "Home") {
      event.preventDefault();
      if (tabs[0]) selectTab(tabs[0].id, true);
    } else if (event.key === "End") {
      event.preventDefault();
      const last = tabs[tabs.length - 1];
      if (last) selectTab(last.id, true);
    }
  };

  const addUnique = (setter: React.Dispatch<React.SetStateAction<string[]>>, id: string) => {
    setter((prev) => (prev.includes(id) ? prev : [...prev, id]));
  };

  const removeItem = (setter: React.Dispatch<React.SetStateAction<string[]>>, id: string) => {
    setter((prev) => prev.filter((item) => item !== id));
  };

  const toggleSimulatedLock = useCallback((championId: string) => {
    setSimulatedLockIds((prev) =>
      prev.includes(championId)
        ? prev.filter((c) => c !== championId)
        : [...prev, championId],
    );
  }, []);

  const handleOpenEvidence = useCallback(
    (title: string, subtitle: string, games: EvidenceGameRef[]) => {
      setDrawerState({ title, subtitle, games });
    },
    [],
  );

  const handleCloseDrawer = useCallback(() => {
    setDrawerState((prev) => (prev.games === null ? prev : { ...prev, games: null }));
  }, []);

  const handleTogglePinNote = useCallback((note: PinnedStageNote) => {
    setPinnedNotes((prev) =>
      prev.some((n) => n.id === note.id)
        ? prev.filter((n) => n.id !== note.id)
        : [...prev, note],
    );
  }, []);

  const handleSyncLocks = useCallback((nextGame: number, locks: string[]) => {
    setGameNumber(nextGame);
    setLockedChampionIds(locks);
  }, []);

  const handlePrintStageSheet = useCallback(() => {
    if (activeTab !== "stage-sheet") {
      setActiveTab("stage-sheet");
      requestAnimationFrame(() => {
        requestAnimationFrame(() => {
          window.print();
        });
      });
      return;
    }
    window.print();
  }, [activeTab]);

  const activeBranch =
    branches.find((b) => b.id === activeBranchId) ?? branches[0] ?? null;

  const stageSheet = buildStageSheet({
    seriesTitle: `${ourTeamName} vs ${opponentTeamName}`,
    patch: activePatch || "Current",
    gameNumber,
    mapSide,
    pickOrder,
    lockedChampions: lockedChampionIds,
    currentBans: bannedChampionIds,
    activeBranch,
    branchValidation: activeBranch ? validations[activeBranch.id] ?? null : null,
    opponentRoster: poolReport?.opponentRoster ?? [],
    pinnedNotes,
  });

  return (
    <div className="shell">
      <SeriesHeader
        health={health}
        teams={teams}
        seriesList={seriesList}
        ourTeamId={ourTeamId}
        opponentTeamId={opponentTeamId}
        gameNumber={gameNumber}
        mapSide={mapSide}
        pickOrder={pickOrder}
        activeSeriesId={initialSeriesId}
        onChangeOurTeam={setOurTeamId}
        onChangeOpponentTeam={setOpponentTeamId}
        onChangeGameNumber={setGameNumber}
        onChangeMapSide={setMapSide}
        onChangePickOrder={setPickOrder}
        onPrintStageSheet={handlePrintStageSheet}
      />

      <FearlessLockStrip
        champions={champions}
        lockedChampionIds={lockedChampionIds}
        bannedChampionIds={bannedChampionIds}
        simulatedLockIds={simulatedLockIds}
        editableLocks={!initialSeriesId}
        onAddLock={(id) => addUnique(setLockedChampionIds, id)}
        onRemoveLock={(id) => removeItem(setLockedChampionIds, id)}
        onAddBan={(id) => addUnique(setBannedChampionIds, id)}
        onRemoveBan={(id) => removeItem(setBannedChampionIds, id)}
        onRemoveSimulated={(id) => removeItem(setSimulatedLockIds, id)}
        onClearSimulated={() => setSimulatedLockIds([])}
      />

      <div
        className="tablist no-print"
        role="tablist"
        aria-label="Coaching workspace sections"
        {...({ focusgroup: "tablist nomemory" } as Record<string, string>)}
      >
        {tabs.map((tab, idx) => {
          const isSelected = activeTab === tab.id;
          return (
            <button
              key={tab.id}
              ref={(el) => {
                tabRefs.current[idx] = el;
              }}
              id={`${tabBaseId}-tab-${tab.id}`}
              type="button"
              role="tab"
              aria-selected={isSelected}
              tabIndex={isSelected ? 0 : -1}
              {...(isSelected ? ({ focusgroupstart: "" } as Record<string, string>) : {})}
              onClick={() => selectTab(tab.id)}
              onKeyDown={(e) => handleTabKeyDown(e, idx)}
            >
              {tab.label}
            </button>
          );
        })}
      </div>

      <div
        role="tabpanel"
        className="no-print"
        aria-labelledby={`${tabBaseId}-tab-pools`}
        hidden={activeTab === "pools" ? undefined : true}
      >
        <div className="panel-inner">
          <PoolCliffBoard
            ourTeamId={ourTeamId}
            opponentTeamId={opponentTeamId}
            ourTeamName={ourTeamName}
            opponentTeamName={opponentTeamName}
            gameNumber={gameNumber}
            patch={activePatch}
            asOf={activeAsOf}
            lockedChampionIds={lockedChampionIds}
            bannedChampionIds={bannedChampionIds}
            simulatedLockIds={simulatedLockIds}
            onToggleSimulatedLock={toggleSimulatedLock}
            onOpenEvidence={handleOpenEvidence}
            onReportChange={setPoolReport}
          />
        </div>
      </div>

      <div
        role="tabpanel"
        className="no-print"
        aria-labelledby={`${tabBaseId}-tab-openings`}
        hidden={activeTab === "openings" ? undefined : true}
      >
        <div className="panel-inner">
          <OpeningTreeExplorer
            opponentTeamId={opponentTeamId}
            opponentTeamName={opponentTeamName}
            asOf={activeAsOf}
            lockedChampionIds={lockedChampionIds}
            bannedChampionIds={bannedChampionIds}
            onOpenEvidence={handleOpenEvidence}
          />
        </div>
      </div>

      <div
        role="tabpanel"
        className="no-print"
        aria-labelledby={`${tabBaseId}-tab-playbook`}
        hidden={activeTab === "playbook" ? undefined : true}
      >
        <div className="panel-inner">
          <PlaybookBuilder
            branches={branches}
            activeBranchId={activeBranchId}
            champions={champions}
            gameNumber={gameNumber}
            lockedChampionIds={lockedChampionIds}
            bannedChampionIds={bannedChampionIds}
            pinnedNotes={pinnedNotes}
            onChangeBranches={setBranches}
            onSelectActiveBranch={setActiveBranchId}
            onValidationsChange={setValidations}
            onRemovePinnedNote={(id) =>
              setPinnedNotes((prev) => prev.filter((n) => n.id !== id))
            }
          />
        </div>
      </div>

      {initialSeriesId ? (
        <div
          role="tabpanel"
          className="no-print"
          aria-labelledby={`${tabBaseId}-tab-huddle`}
          hidden={activeTab === "huddle" ? undefined : true}
        >
          <div className="panel-inner">
            <HuddleDiffPanel
              seriesId={initialSeriesId}
              initialHuddle={initialHuddle}
              liveApiConfigured={health.liveApiConfigured}
              pinnedNotes={pinnedNotes}
              onTogglePinNote={handleTogglePinNote}
              onSyncLocks={handleSyncLocks}
              onHuddleLoaded={setHuddleReport}
            />
          </div>
        </div>
      ) : null}

      <div
        role="tabpanel"
        aria-labelledby={`${tabBaseId}-tab-stage-sheet`}
        hidden={activeTab === "stage-sheet" ? undefined : true}
      >
        <div className="panel-inner">
          <StageSheetPrintView
            sheet={stageSheet}
            branches={branches}
            activeBranchId={activeBranch?.id ?? null}
            onSelectActiveBranch={(id) => setActiveBranchId(id || null)}
            onPrint={handlePrintStageSheet}
          />
        </div>
      </div>

      <EvidenceDrawer
        title={drawerState.title}
        subtitle={drawerState.subtitle}
        games={drawerState.games}
        onClose={handleCloseDrawer}
      />
    </div>
  );
}
