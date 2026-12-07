"use client";

import { useEffect, useId, useState } from "react";
import { EvidenceBadge } from "@/components/EvidenceBadge";
import { api } from "@/lib/api";
import { formatGoldDelta, formatRatio, formatShortDate } from "@/lib/format";
import type {
  PinnedStageNote,
  SeriesHuddleReport,
} from "@/lib/types";

export interface HuddleDiffPanelProps {
  seriesId: string;
  initialHuddle?: SeriesHuddleReport | null;
  liveApiConfigured: boolean;
  pinnedNotes: PinnedStageNote[];
  onTogglePinNote: (note: PinnedStageNote) => void;
  onSyncLocks: (gameNumber: number, lockedChampionIds: string[]) => void;
  onHuddleLoaded?: (report: SeriesHuddleReport) => void;
}

export function HuddleDiffPanel({
  seriesId,
  initialHuddle = null,
  liveApiConfigured,
  pinnedNotes,
  onTogglePinNote,
  onSyncLocks,
  onHuddleLoaded,
}: HuddleDiffPanelProps) {
  const [huddle, setHuddle] = useState<SeriesHuddleReport | null>(initialHuddle);
  const [upToGame, setUpToGame] = useState<number>(
    initialHuddle ? initialHuddle.games.length : 0,
  );
  const [verifyLive, setVerifyLive] = useState(false);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const draftCaptionId = useId();

  useEffect(() => {
    if (
      initialHuddle &&
      initialHuddle.series.id === seriesId &&
      upToGame === initialHuddle.games.length &&
      !verifyLive
    ) {
      setHuddle(initialHuddle);
      onHuddleLoaded?.(initialHuddle);
      onSyncLocks(
        Math.min(5, initialHuddle.games.length + 1),
        initialHuddle.cumulativeLockedAfterUpToGame.map((c) => c.id),
      );
      return;
    }

    let cancelled = false;
    setLoading(true);
    setError(null);

    api
      .getSeriesHuddle(seriesId, {
        upToGame: upToGame > 0 ? upToGame : undefined,
        verifyLive,
      })
      .then((data) => {
        if (cancelled) {
          return;
        }
        setHuddle(data);
        if (upToGame === 0) {
          setUpToGame(data.games.length);
        }
        onHuddleLoaded?.(data);
        onSyncLocks(
          Math.min(5, data.games.length + 1),
          data.cumulativeLockedAfterUpToGame.map((c) => c.id),
        );
      })
      .catch((err: unknown) => {
        if (cancelled) {
          return;
        }
        setError(err instanceof Error ? err.message : "Failed to load series huddle");
      })
      .finally(() => {
        if (!cancelled) {
          setLoading(false);
        }
      });

    return () => {
      cancelled = true;
    };
  }, [seriesId, upToGame, verifyLive, initialHuddle, onHuddleLoaded, onSyncLocks]);

  if (error && !huddle) {
    return (
      <div className="card">
        <EvidenceBadge label="Huddle Load Error" tone="err" />
        <p style={{ marginBlockStart: "8px", fontSize: "0.9rem" }}>{error}</p>
      </div>
    );
  }

  if (!huddle) {
    return (
      <div className="card">
        <p className="muted">Streaming series telemetry &amp; draft logs…</p>
      </div>
    );
  }

  const focusedGame = huddle.games[huddle.games.length - 1];
  const pinnedIds = new Set(pinnedNotes.map((n) => n.id));
  const teamNames = new Map<string, string>(
    huddle.series.teams.map((t) => [t.id, t.name]),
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
          gap: "12px",
        }}
      >
        <div>
          <h2 style={{ fontSize: "1.1rem" }}>
            {huddle.series.teams.map((t) => t.name).join(" vs ")} · Series {huddle.series.id}
          </h2>
          <p className="mono muted" style={{ fontSize: "0.78rem" }}>
            {huddle.series.event} ({huddle.series.stage}) · Patch {huddle.series.patch} ·{" "}
            {formatShortDate(huddle.series.startedAt)}
          </p>
        </div>

        <div style={{ display: "flex", alignItems: "center", gap: "10px", flexWrap: "wrap" }}>
          <div className="segmented" role="group" aria-label="Completed games synced">
            {Array.from({ length: huddle.series.totalGames }, (_, i) => i + 1).map((g) => (
              <button
                key={`huddle-g-${g}`}
                type="button"
                className="seg-btn"
                aria-pressed={huddle.games.length === g}
                onClick={() => setUpToGame(g)}
              >
                After G{g}
              </button>
            ))}
          </div>

          <button
            type="button"
            className="btn btn-sm btn-primary"
            disabled={!liveApiConfigured || loading}
            title={
              liveApiConfigured
                ? "Compare archive draft and dragon records against GRID Series State API"
                : "Set GRID_API_KEY in backend environment to enable live API parity check"
            }
            onClick={() => setVerifyLive(true)}
          >
            {verifyLive && loading ? "Verifying GRID API…" : "Verify Live GRID Parity"}
          </button>
        </div>
      </div>

      {error ? (
        <div className="card">
          <EvidenceBadge label="Live Parity Check Error" tone="warn" />
          <p style={{ marginBlockStart: "6px", fontSize: "0.86rem" }}>{error}</p>
        </div>
      ) : null}

      {huddle.liveParity ? (
        <div className="card" style={{ display: "flex", alignItems: "center", gap: "10px", flexWrap: "wrap" }}>
          <EvidenceBadge
            label={
              huddle.liveParity.matched
                ? `GRID API Parity Verified (${huddle.liveParity.orderedActionsMatched} actions · ${huddle.liveParity.teamGameDragonsMatched} team-games)`
                : "GRID API Parity Mismatch"
            }
            tone={huddle.liveParity.matched ? "ok" : "err"}
          />
          {huddle.liveParity.error ? (
            <span className="mono muted" style={{ fontSize: "0.8rem" }}>
              {huddle.liveParity.error}
            </span>
          ) : null}
        </div>
      ) : null}

      {focusedGame ? (
        <>
          <div className="metrics-grid">
            <div className="card">
              <span className="field-label">Fearless Progression (G{focusedGame.gameNumber})</span>
              <p style={{ fontSize: "1.05rem", fontWeight: 700, marginBlockStart: "4px" }}>
                {focusedGame.enteringLockedCount} → {huddle.cumulativeLockedAfterUpToGame.length} Locked
              </p>
              <p className="mono muted" style={{ fontSize: "0.76rem", marginBlockStart: "6px" }}>
                New locks: {focusedGame.newlyLockedChampions.map((c) => c.name).join(", ")}
              </p>
            </div>

            <div className="card">
              <span className="field-label">Opening Junction (2026 First Selection)</span>
              {focusedGame.openerJunction ? (
                <>
                  <p style={{ fontSize: "1rem", fontWeight: 700, marginBlockStart: "4px" }}>
                    {focusedGame.openerJunction.firstPick.name} →{" "}
                    {focusedGame.openerJunction.replyPair[0].name} +{" "}
                    {focusedGame.openerJunction.replyPair[1].name}
                  </p>
                  <p className="mono muted" style={{ fontSize: "0.76rem", marginBlockStart: "6px" }}>
                    First Pick: {teamNames.get(focusedGame.firstPickTeamId) ?? focusedGame.firstPickTeamId} (
                    {focusedGame.firstPickMapSide} map side)
                  </p>
                </>
              ) : (
                <p className="muted" style={{ fontSize: "0.84rem", marginBlockStart: "4px" }}>
                  Opener junction unavailable for this game.
                </p>
              )}
            </div>

            <div className="card">
              <span className="field-label">Early Telemetry (G{focusedGame.gameNumber})</span>
              <p className="mono" style={{ fontSize: "0.86rem", marginBlockStart: "4px" }}>
                GD@15:{" "}
                {focusedGame.earlyGameplay.gdAt15.available
                  ? `${formatGoldDelta(focusedGame.earlyGameplay.gdAt15.blueMinusRed ?? 0)} (${focusedGame.earlyGameplay.gdAt15.clockLabel})`
                  : "Unavailable"}
              </p>
              <p className="mono muted" style={{ fontSize: "0.76rem", marginBlockStart: "4px" }}>
                1st Dragon:{" "}
                {focusedGame.earlyGameplay.firstDragon.verified
                  ? `${focusedGame.earlyGameplay.firstDragon.teamName} at ${focusedGame.earlyGameplay.firstDragon.clockLabel}`
                  : "Unverified / None"}
              </p>
              {focusedGame.earlyGameplay.postDragonSwing.available ? (
                <p className="mono muted" style={{ fontSize: "0.76rem", marginBlockStart: "2px" }}>
                  2-Min Swing ({focusedGame.earlyGameplay.postDragonSwing.beforeClockLabel}–
                  {focusedGame.earlyGameplay.postDragonSwing.afterClockLabel}):{" "}
                  {formatGoldDelta(focusedGame.earlyGameplay.postDragonSwing.blueSwing ?? 0)}
                </p>
              ) : null}
            </div>
          </div>

          {focusedGame.earlyGameplay.reviewWindow.flagged ? (
            <div className="review-callout">
              <div
                style={{
                  display: "flex",
                  flexWrap: "wrap",
                  alignItems: "center",
                  justifyContent: "space-between",
                  gap: "10px",
                }}
              >
                <div>
                  <EvidenceBadge
                    label={`5-Min Huddle VOD Window: ${focusedGame.earlyGameplay.reviewWindow.startClockLabel}–${focusedGame.earlyGameplay.reviewWindow.endClockLabel}`}
                    tone="warn"
                  />
                  <p style={{ marginBlockStart: "6px", fontWeight: 600, fontSize: "0.94rem" }}>
                    {focusedGame.earlyGameplay.reviewWindow.headline}
                  </p>
                </div>

                {(() => {
                  const noteId = `review-${focusedGame.gameNumber}`;
                  const isPinned = pinnedIds.has(noteId);
                  return (
                    <button
                      type="button"
                      className={`btn btn-sm ${isPinned ? "btn-primary" : ""}`}
                      onClick={() =>
                        onTogglePinNote({
                          id: noteId,
                          gameNumber: focusedGame.gameNumber,
                          label:
                            focusedGame.earlyGameplay.reviewWindow.headline ??
                            `Review ${focusedGame.earlyGameplay.reviewWindow.startClockLabel}–${focusedGame.earlyGameplay.reviewWindow.endClockLabel}`,
                        })
                      }
                    >
                      {isPinned ? "✓ Pinned to Stage Sheet" : "+ Pin to Stage Sheet"}
                    </button>
                  );
                })()}
              </div>
            </div>
          ) : null}

          <section className="card" aria-label="Newly triggered pool cliffs">
            <h3 style={{ fontSize: "0.98rem", marginBlockEnd: "10px" }}>
              Newly Triggered Pool Cliffs After Game {focusedGame.gameNumber} (
              {focusedGame.poolCliffTransitions.length})
            </h3>
            {focusedGame.poolCliffTransitions.length === 0 ? (
              <p className="muted" style={{ fontSize: "0.84rem" }}>
                No players dropped to ≤1 stage-practiced option (≥2 reps) in Game {focusedGame.gameNumber}.
              </p>
            ) : (
              <div style={{ display: "grid", gridTemplateColumns: "repeat(auto-fit, minmax(260px, 1fr))", gap: "10px" }}>
                {focusedGame.poolCliffTransitions.map((cliff) => {
                  const noteId = `cliff-${focusedGame.gameNumber}-${cliff.playerId}`;
                  const isPinned = pinnedIds.has(noteId);
                  const summary = `${cliff.playerName} (${teamNames.get(cliff.teamId) ?? cliff.teamId}): ${cliff.practicedBefore} → ${cliff.practicedAfter} practiced after ${cliff.lostChampions.join(", ")} locked (${cliff.remainingPracticed.length > 0 ? `${cliff.remainingPracticed.join(", ")} remains` : "0 remain"})`;
                  return (
                    <div key={cliff.playerId} className="subcard">
                      <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", gap: "8px" }}>
                        <strong>{cliff.playerName}</strong>
                        <EvidenceBadge
                          label={`${cliff.practicedBefore} → ${cliff.practicedAfter} open`}
                          tone="err"
                        />
                      </div>
                      <p className="mono muted" style={{ fontSize: "0.78rem", marginBlock: "6px 8px" }}>
                        Lost: {cliff.lostChampions.join(", ")} · Remaining:{" "}
                        {cliff.remainingPracticed.length > 0
                          ? cliff.remainingPracticed.join(", ")
                          : "None"}
                      </p>
                      <button
                        type="button"
                        className={`btn btn-sm ${isPinned ? "btn-primary" : ""}`}
                        onClick={() =>
                          onTogglePinNote({
                            id: noteId,
                            gameNumber: focusedGame.gameNumber,
                            label: summary,
                          })
                        }
                      >
                        {isPinned ? "✓ Pinned to Stage Sheet" : "+ Pin Cliff"}
                      </button>
                    </div>
                  );
                })}
              </div>
            )}
          </section>

          <section className="card" aria-label="120-day team early-game context">
            <h3 style={{ fontSize: "0.98rem", marginBlockEnd: "8px" }}>
              Prior 120-Day First-Dragon → +1k GD@15 Conversion
            </h3>
            <div className="metrics-grid">
              {huddle.teamEarlyContext.map((ctx) => (
                <div key={ctx.teamId} className="subcard">
                  <strong style={{ fontSize: "0.9rem" }}>{ctx.teamName}</strong>
                  <p className="mono muted" style={{ fontSize: "0.78rem", marginBlockStart: "4px" }}>
                    With 1st Dragon by 15:{" "}
                    {formatRatio(ctx.withFirstDragonLead1k.wins, ctx.withFirstDragonLead1k.total)}
                  </p>
                  <p className="mono muted" style={{ fontSize: "0.78rem" }}>
                    Without 1st Dragon:{" "}
                    {formatRatio(
                      ctx.withoutFirstDragonLead1k.wins,
                      ctx.withoutFirstDragonLead1k.total,
                    )}
                  </p>
                </div>
              ))}
            </div>
          </section>

          <div
            tabIndex={0}
            role="region"
            aria-labelledby={draftCaptionId}
            className="table-wrapper"
          >
            <table className="data-table table-draft">
              <caption id={draftCaptionId}>
                Ordered 20-Step Draft Log · Game {focusedGame.gameNumber}
              </caption>
              <thead>
                <tr>
                  <th scope="col">#</th>
                  <th scope="col">Action</th>
                  <th scope="col">Drafter</th>
                  <th scope="col">Champion</th>
                </tr>
              </thead>
              <tbody>
                {focusedGame.draftActions.map((act) => (
                  <tr key={act.sequenceNumber}>
                    <th scope="row" className="mono">
                      {act.sequenceNumber}
                    </th>
                    <td className="mono">{act.type.toUpperCase()}</td>
                    <td>{teamNames.get(act.drafter.id) ?? act.drafter.id}</td>
                    <td>
                      <strong>{act.draftable.name || act.draftable.id}</strong>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </>
      ) : null}
    </div>
  );
}
