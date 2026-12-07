"use client";

import { useEffect, useId, useState } from "react";
import { EvidenceBadge } from "@/components/EvidenceBadge";
import { api } from "@/lib/api";
import type { EvidenceGameRef, OpeningReport } from "@/lib/types";

export interface OpeningTreeExplorerProps {
  opponentTeamId: string;
  opponentTeamName: string;
  asOf?: string;
  lockedChampionIds: string[];
  bannedChampionIds: string[];
  onOpenEvidence: (title: string, subtitle: string, games: EvidenceGameRef[]) => void;
}

export function OpeningTreeExplorer({
  opponentTeamId,
  opponentTeamName,
  asOf,
  lockedChampionIds,
  bannedChampionIds,
  onOpenEvidence,
}: OpeningTreeExplorerProps) {
  const [mapSide, setMapSide] = useState<"any" | "blue" | "red">("any");
  const [firstPickSide, setFirstPickSide] = useState<"any" | "blue" | "red">("any");
  const [selectedOpenerId, setSelectedOpenerId] = useState<string>("");
  const [report, setReport] = useState<OpeningReport | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const pairsCaptionId = useId();

  useEffect(() => {
    let cancelled = false;
    setLoading(true);
    setError(null);

    api
      .analyzeOpenings({
        respondingTeamId: opponentTeamId,
        asOf,
        mapSide,
        firstPickSide,
        openerChampionId: selectedOpenerId || undefined,
        lockedChampionIds,
        bannedChampionIds,
      })
      .then((data) => {
        if (cancelled) {
          return;
        }
        setReport(data);
        if (!selectedOpenerId && data.openers.length > 0) {
          setSelectedOpenerId(data.openers[0].champion.id);
        }
      })
      .catch((err: unknown) => {
        if (cancelled) {
          return;
        }
        setError(err instanceof Error ? err.message : "Failed to analyze openings");
        setReport(null);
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
    opponentTeamId,
    asOf,
    mapSide,
    firstPickSide,
    selectedOpenerId,
    lockedChampionIds,
    bannedChampionIds,
  ]);

  if (error) {
    return (
      <div className="card">
        <EvidenceBadge label="Opening Tree Error" tone="err" />
        <p style={{ marginBlockStart: "8px", fontSize: "0.9rem" }}>{error}</p>
      </div>
    );
  }

  if (!report && loading) {
    return (
      <div className="card">
        <p className="muted">Streaming verified GRID ordered-draft cohort…</p>
      </div>
    );
  }

  if (!report) {
    return null;
  }

  const totalCohortGames = report.cohort.verifiedGames;
  const redPct =
    totalCohortGames > 0
      ? ((report.cohort.redMapSideFirstPickGames / totalCohortGames) * 100).toFixed(1)
      : "0.0";

  return (
    <div style={{ display: "flex", flexDirection: "column", gap: "16px" }}>
      <div className="card" style={{ display: "flex", flexDirection: "column", gap: "12px" }}>
        <div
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
              label={`${report.cohort.eventPrefix} ${report.cohort.year}: ${report.cohort.verifiedSeries} series / ${report.cohort.verifiedGames} games`}
              tone="ok"
            />
            <EvidenceBadge
              label={`Red Map Side Opened First: ${report.cohort.redMapSideFirstPickGames}/${totalCohortGames} (${redPct}%)`}
              tone="sim"
            />
          </div>

          <div className="mono muted" style={{ fontSize: "0.8rem" }}>
            {opponentTeamName}: {report.teamSelectionProfile.firstPickGames} First Pick (
            {report.teamSelectionProfile.redSideFirstPickGames} Red /{" "}
            {report.teamSelectionProfile.blueSideFirstPickGames} Blue) ·{" "}
            {report.teamSelectionProfile.respondingGames} Responding
          </div>
        </div>

        <div style={{ display: "flex", flexWrap: "wrap", gap: "16px", alignItems: "center" }}>
          <div className="field-group">
            <span className="field-label">Responder Map Side</span>
            <div className="segmented" role="group" aria-label="Responder map side filter">
              {(["any", "blue", "red"] as const).map((side) => (
                <button
                  key={`map-${side}`}
                  type="button"
                  className="seg-btn"
                  aria-pressed={mapSide === side}
                  onClick={() => setMapSide(side)}
                >
                  {side === "any" ? "Any" : side === "blue" ? "Blue" : "Red"}
                </button>
              ))}
            </div>
          </div>

          <div className="field-group">
            <span className="field-label">First-Pick Drafter Map Side</span>
            <div className="segmented" role="group" aria-label="First pick side filter">
              {(["any", "blue", "red"] as const).map((side) => (
                <button
                  key={`fp-${side}`}
                  type="button"
                  className="seg-btn"
                  aria-pressed={firstPickSide === side}
                  onClick={() => setFirstPickSide(side)}
                >
                  {side === "any" ? "Any" : side === "blue" ? "Blue" : "Red"}
                </button>
              ))}
            </div>
          </div>
        </div>
      </div>

      <div className="split-layout">
        <section className="card" aria-label="Observed Phase-1 Openers">
          <h2 style={{ fontSize: "1rem", marginBlockEnd: "10px" }}>
            Phase-1 First Picks ({report.openers.length})
          </h2>
          <div className="opener-list">
            {report.openers.length === 0 ? (
              <p className="muted" style={{ fontSize: "0.85rem" }}>
                No verified openers match this side filter.
              </p>
            ) : (
              report.openers.map((op) => (
                <button
                  key={op.champion.id}
                  type="button"
                  className="opener-btn"
                  aria-pressed={selectedOpenerId === op.champion.id}
                  onClick={() => setSelectedOpenerId(op.champion.id)}
                >
                  <div>
                    <strong>{op.champion.name}</strong>
                    {!op.legalNow ? (
                      <span className="muted mono" style={{ marginInlineStart: "6px", fontSize: "0.74rem" }}>
                        (locked/banned)
                      </span>
                    ) : null}
                  </div>
                  <span className="mono muted" style={{ fontSize: "0.78rem" }}>
                    {op.leagueCount}g · {op.vsTeamCount} vs {opponentTeamName}
                  </span>
                </button>
              ))
            )}
          </div>
        </section>

        <section
          className="card"
          aria-label="Conditional Reply Pairs and Shortlist"
          style={{ display: "flex", flexDirection: "column", gap: "14px" }}
        >
          {report.selectedOpener ? (
            <>
              <div
                style={{
                  display: "flex",
                  flexWrap: "wrap",
                  alignItems: "center",
                  justifyContent: "space-between",
                  gap: "8px",
                }}
              >
                <h2 style={{ fontSize: "1.05rem" }}>
                  If First Pick = {report.selectedOpener.champion.name}
                </h2>
                <div style={{ display: "flex", gap: "8px", flexWrap: "wrap" }}>
                  <EvidenceBadge
                    label={`Opener n=${report.selectedOpener.leagueOpenerCount}`}
                    tone={report.selectedOpener.leagueOpenerCount >= 5 ? "ok" : "warn"}
                  />
                  <EvidenceBadge
                    label={`Team replies n=${report.selectedOpener.teamHistoryGames}`}
                    tone={report.selectedOpener.evidenceStatus === "sufficient" ? "ok" : "warn"}
                  />
                </div>
              </div>

              <div
                tabIndex={0}
                role="region"
                aria-labelledby={pairsCaptionId}
                className="table-wrapper"
              >
                <table className="data-table table-pairs">
                  <caption id={pairsCaptionId}>
                    Observed Reply Pairs vs {report.selectedOpener.champion.name}
                  </caption>
                  <thead>
                    <tr>
                      <th scope="col">Reply Pair</th>
                      <th scope="col">{opponentTeamName} n</th>
                      <th scope="col">League n</th>
                      <th scope="col">Status</th>
                      <th scope="col">Evidence</th>
                    </tr>
                  </thead>
                  <tbody>
                    {report.selectedOpener.observedPairs.length === 0 ? (
                      <tr>
                        <td colSpan={5} className="muted">
                          No reply pairs recorded for this opener in the filtered cohort.
                        </td>
                      </tr>
                    ) : (
                      report.selectedOpener.observedPairs.map((pair) => {
                        const label = `${pair.pair[0].name} + ${pair.pair[1].name}`;
                        return (
                          <tr key={`${pair.pair[0].id}-${pair.pair[1].id}`}>
                            <th scope="row">{label}</th>
                            <td className="mono">{pair.teamCount}</td>
                            <td className="mono">{pair.count}</td>
                            <td>
                              {pair.legalNow ? (
                                <EvidenceBadge label="Legal" tone="ok" />
                              ) : (
                                <EvidenceBadge
                                  label={`Blocked (${pair.blockedBy?.join(", ") ?? "locked"})`}
                                  tone="err"
                                />
                              )}
                            </td>
                            <td>
                              <button
                                type="button"
                                className="btn btn-sm"
                                onClick={() =>
                                  onOpenEvidence(
                                    `${report.selectedOpener?.champion.name} → ${label}`,
                                    `${pair.count} observed league games (${pair.teamCount} by ${opponentTeamName})`,
                                    pair.evidenceGames,
                                  )
                                }
                              >
                                Inspect ({pair.evidenceGames.length})
                              </button>
                            </td>
                          </tr>
                        );
                      })
                    )}
                  </tbody>
                </table>
              </div>

              <div>
                <h3 style={{ fontSize: "0.92rem", marginBlockEnd: "6px" }}>
                  Empirical Opener-Conditioned Shortlist (Top 8 Legal Candidates)
                </h3>
                <p className="muted" style={{ fontSize: "0.78rem", marginBlockEnd: "8px" }}>
                  Ranked by observed reply frequency shrunk toward league &amp; team priors (not a win-probability autopilot).
                </p>
                <div style={{ display: "grid", gridTemplateColumns: "repeat(auto-fit, minmax(190px, 1fr))", gap: "8px" }}>
                  {report.selectedOpener.shortlist.slice(0, 8).map((item) => (
                    <div key={item.champion.id} className="subcard" style={{ padding: "8px 10px" }}>
                      <div style={{ display: "flex", justifyContent: "space-between", gap: "6px" }}>
                        <strong style={{ fontSize: "0.85rem" }}>{item.champion.name}</strong>
                        <span className="mono" style={{ fontSize: "0.78rem", color: "var(--accent)" }}>
                          {(item.combinedScore * 100).toFixed(1)}%
                        </span>
                      </div>
                      <p className="mono muted" style={{ fontSize: "0.73rem", marginBlockStart: "3px" }}>
                        Team {item.teamReplyCount} · Opener {item.leagueOpenerReplyCount} · Base {item.leagueBaseCount}
                      </p>
                    </div>
                  ))}
                </div>
              </div>
            </>
          ) : (
            <p className="muted" style={{ fontSize: "0.88rem" }}>
              Select an opener on the left to inspect observed reply pairs and legal candidate frequencies.
            </p>
          )}
        </section>
      </div>
    </div>
  );
}
