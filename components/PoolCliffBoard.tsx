"use client";

import { useEffect, useState } from "react";
import { EvidenceBadge } from "@/components/EvidenceBadge";
import { api } from "@/lib/api";
import type {
  ChampionPoolEntry,
  EvidenceGameRef,
  PlayerPoolReport,
  PoolReport,
} from "@/lib/types";

export interface PoolCliffBoardProps {
  ourTeamId: string;
  opponentTeamId: string;
  ourTeamName: string;
  opponentTeamName: string;
  gameNumber: number;
  patch?: string;
  asOf?: string;
  lockedChampionIds: string[];
  bannedChampionIds: string[];
  simulatedLockIds: string[];
  onToggleSimulatedLock: (championId: string) => void;
  onOpenEvidence: (title: string, subtitle: string, games: EvidenceGameRef[]) => void;
  onReportChange?: (report: PoolReport | null) => void;
}

export function PoolCliffBoard({
  ourTeamId,
  opponentTeamId,
  ourTeamName,
  opponentTeamName,
  gameNumber,
  patch,
  asOf,
  lockedChampionIds,
  bannedChampionIds,
  simulatedLockIds,
  onToggleSimulatedLock,
  onOpenEvidence,
  onReportChange,
}: PoolCliffBoardProps) {
  const [report, setReport] = useState<PoolReport | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    setLoading(true);
    setError(null);

    api
      .evaluatePools({
        ourTeamId,
        opponentTeamId,
        gameNumber,
        patch,
        asOf,
        lockedChampionIds,
        bannedChampionIds,
        simulatedLockIds,
      })
      .then((data) => {
        if (cancelled) {
          return;
        }
        setReport(data);
        onReportChange?.(data);
      })
      .catch((err: unknown) => {
        if (cancelled) {
          return;
        }
        const message = err instanceof Error ? err.message : "Failed to load Fearless pools";
        setError(message);
        setReport(null);
        onReportChange?.(null);
      })
      .finally(() => {
        if (!cancelled) {
          setLoading(false);
        }
      });

    return () => {
      cancelled = true;
    };
  }, [
    ourTeamId,
    opponentTeamId,
    gameNumber,
    patch,
    asOf,
    lockedChampionIds,
    bannedChampionIds,
    simulatedLockIds,
    onReportChange,
  ]);

  if (error) {
    return (
      <div className="card">
        <EvidenceBadge label="Pool Evaluation Error" tone="err" />
        <p style={{ marginBlockStart: "8px", fontSize: "0.9rem" }}>{error}</p>
      </div>
    );
  }

  if (!report && loading) {
    return (
      <div className="card">
        <p className="muted">Evaluating Hard Fearless player pools…</p>
      </div>
    );
  }

  if (!report) {
    return null;
  }

  const renderRoster = (title: string, players: PlayerPoolReport[]) => (
    <section aria-label={title} style={{ display: "flex", flexDirection: "column", gap: "10px" }}>
      <div style={{ display: "flex", alignItems: "center", justifyContent: "space-between", gap: "8px", flexWrap: "wrap" }}>
        <h2 style={{ fontSize: "1.05rem" }}>{title}</h2>
        <span className="muted mono" style={{ fontSize: "0.78rem" }}>
          Click any open pick to simulate Take-vs-Starve lock
        </span>
      </div>

      {players.length === 0 ? (
        <div className="card">
          <p className="muted" style={{ fontSize: "0.86rem" }}>
            No completed 5-player stage roster found for this team before the active cutoff.
          </p>
        </div>
      ) : (
        <div className="roster-grid">
          {players.map((player) => (
            <article
              key={player.playerId}
              className={`player-card ${player.cliffTriggered ? "player-card-cliff" : ""}`}
            >
              <div style={{ display: "flex", alignItems: "center", justifyContent: "space-between", gap: "6px" }}>
                <strong>{player.playerName}</strong>
                <EvidenceBadge
                  label={`${player.recentGamesCount}/20`}
                  tone={player.evidenceStatus === "thin" ? "warn" : "neutral"}
                  title="Stage games in leak-free last-20 window"
                />
              </div>

              <div>
                <EvidenceBadge
                  label={player.cliffSummary}
                  tone={
                    player.cliffTriggered
                      ? "err"
                      : player.evidenceStatus === "thin"
                        ? "warn"
                        : "ok"
                  }
                />
              </div>

              {player.afterSimulation ? (
                <div className="subcard" style={{ padding: "8px 10px" }}>
                  <div style={{ display: "flex", alignItems: "center", justifyContent: "space-between", gap: "6px" }}>
                    <span className="mono" style={{ fontSize: "0.76rem", color: "#7dd3fc" }}>
                      After Sim: {player.practicedOpenCount} → {player.afterSimulation.practicedOpenCount} practiced
                    </span>
                    {player.afterSimulation.cliffTriggered ? (
                      <EvidenceBadge label="CLIFF" tone="err" />
                    ) : null}
                  </div>
                  {player.afterSimulation.newlyLostChampions.length > 0 ? (
                    <p className="muted mono" style={{ fontSize: "0.74rem", marginBlockStart: "4px" }}>
                      Lost: {player.afterSimulation.newlyLostChampions.join(", ")}
                    </p>
                  ) : null}
                </div>
              ) : null}

              <div style={{ display: "flex", flexDirection: "column", gap: "5px" }}>
                {player.champions.length === 0 ? (
                  <span className="muted" style={{ fontSize: "0.8rem" }}>
                    No recent stage appearances recorded.
                  </span>
                ) : (
                  player.champions.map((entry: ChampionPoolEntry) => {
                    const rowClass =
                      entry.status === "fearless_locked"
                        ? "champ-row champ-row-locked"
                        : entry.status === "current_ban"
                          ? "champ-row champ-row-banned"
                          : entry.status === "simulated_lock"
                            ? "champ-row champ-row-sim"
                            : "champ-row";

                    const canSimulate =
                      entry.status === "open" || entry.status === "simulated_lock";

                    return (
                      <div key={entry.championId} className={rowClass}>
                        <button
                          type="button"
                          className="champ-toggle-btn"
                          disabled={!canSimulate}
                          onClick={() => onToggleSimulatedLock(entry.championId)}
                          title={
                            canSimulate
                              ? "Toggle Take-vs-Starve simulated lock"
                              : `Unavailable (${entry.status})`
                          }
                        >
                          <span style={{ fontWeight: entry.repsLast20 >= 2 ? 600 : 400 }}>
                            {entry.championName}
                          </span>
                          <span className="mono muted" style={{ fontSize: "0.75rem" }}>
                            {entry.repsLast20}g ({entry.winsLast20}W)
                            {entry.samePatchReps > 0 ? ` · ${entry.samePatchReps}p` : ""}
                          </span>
                        </button>
                        <button
                          type="button"
                          className="btn btn-sm"
                          onClick={() =>
                            onOpenEvidence(
                              `${player.playerName} · ${entry.championName}`,
                              `${entry.repsLast20} appearances in last 20 · Recency ${entry.recencyScore.toFixed(2)}`,
                              entry.evidenceGames,
                            )
                          }
                          aria-label={`Inspect ${entry.repsLast20} evidence games for ${player.playerName} on ${entry.championName}`}
                        >
                          n={entry.repsLast20}
                        </button>
                      </div>
                    );
                  })
                )}
              </div>
            </article>
          ))}
        </div>
      )}
    </section>
  );

  return (
    <div style={{ display: "flex", flexDirection: "column", gap: "16px" }}>
      <div
        className="card"
        style={{
          display: "flex",
          flexWrap: "wrap",
          alignItems: "center",
          justifyContent: "space-between",
          gap: "10px",
        }}
      >
        <div style={{ display: "flex", alignItems: "center", gap: "8px", flexWrap: "wrap" }}>
          <EvidenceBadge
            label={`Game ${report.gameNumber} · ${report.lockedCount} Fearless Locked`}
            tone={report.lockedCount > 0 ? "err" : "neutral"}
          />
          <EvidenceBadge
            label={`Last-20 Pool Coverage: ${report.historicalCoverageNote.last20PoolCoveragePct.toFixed(1)}%`}
            tone={report.historicalCoverageNote.thinEvidenceWarning ? "warn" : "ok"}
          />
        </div>
        {report.historicalCoverageNote.thinEvidenceWarning ? (
          <span style={{ fontSize: "0.82rem", color: "#fde68a" }}>
            Late-series warning: historical last-20 pools cover under half of Game 4–5 picks—expect pocket picks and scrim contingencies.
          </span>
        ) : null}
        {loading ? <span className="muted mono" style={{ fontSize: "0.78rem" }}>Updating…</span> : null}
      </div>

      {renderRoster(`Opponent Pool Cliffs · ${opponentTeamName}`, report.opponentRoster)}
      {renderRoster(`Our Roster · ${ourTeamName}`, report.ourRoster)}
    </div>
  );
}
