"use client";

import { useId, useState } from "react";
import { EvidenceBadge } from "@/components/EvidenceBadge";
import { formatSideLabel } from "@/lib/format";
import type { PlaybookBranch, StageSheetData } from "@/lib/types";

export interface StageSheetPrintViewProps {
  sheet: StageSheetData;
  branches: PlaybookBranch[];
  activeBranchId: string | null;
  onSelectActiveBranch: (branchId: string) => void;
  onPrint: () => void;
}

export function StageSheetPrintView({
  sheet,
  branches,
  activeBranchId,
  onSelectActiveBranch,
  onPrint,
}: StageSheetPrintViewProps) {
  const [showScratchBox, setShowScratchBox] = useState(true);
  const branchSelectId = useId();
  const isBlocked = sheet.branchValidation?.status === "blocked";

  return (
    <div style={{ display: "flex", flexDirection: "column", gap: "14px" }}>
      <div
        className="card no-print"
        style={{
          display: "flex",
          flexWrap: "wrap",
          alignItems: "center",
          justifyContent: "space-between",
          gap: "12px",
        }}
      >
        <div style={{ display: "flex", alignItems: "center", gap: "12px", flexWrap: "wrap" }}>
          <div className="field-group" style={{ minInlineSize: "220px" }}>
            <label className="field-label" htmlFor={branchSelectId}>
              Active Contingent Branch
            </label>
            <select
              id={branchSelectId}
              className="select"
              value={activeBranchId ?? ""}
              disabled={branches.length === 0}
              onChange={(e) => onSelectActiveBranch(e.target.value)}
            >
              {branches.length === 0 ? (
                <option value="">No playbook branches authored</option>
              ) : (
                branches.map((b) => (
                  <option key={b.id} value={b.id}>
                    {b.title}
                  </option>
                ))
              )}
            </select>
          </div>

          <label
            style={{
              display: "inline-flex",
              alignItems: "center",
              gap: "6px",
              fontSize: "0.84rem",
              cursor: "pointer",
              marginBlockStart: "16px",
            }}
          >
            <input
              type="checkbox"
              checked={showScratchBox}
              onChange={(e) => setShowScratchBox(e.target.checked)}
            />
            Include Stage Scratch Box
          </label>
        </div>

        <div style={{ display: "flex", alignItems: "center", gap: "10px", flexWrap: "wrap" }}>
          {sheet.branchValidation ? (
            <EvidenceBadge
              label={`Branch: ${sheet.branchValidation.status.toUpperCase()}`}
              tone={
                isBlocked
                  ? "err"
                  : sheet.branchValidation.status === "warning"
                    ? "warn"
                    : "ok"
              }
            />
          ) : null}
          <button type="button" className="btn btn-primary" onClick={onPrint}>
            Print Stage Sheet (1-Page Letter)
          </button>
        </div>
      </div>

      {isBlocked && sheet.branchValidation ? (
        <div
          className="card no-print"
          role="alert"
          style={{ borderColor: "rgba(244, 63, 94, 0.65)" }}
        >
          <EvidenceBadge label="Blocked Branch Warning" tone="err" />
          <p style={{ marginBlockStart: "6px", fontSize: "0.88rem" }}>
            Selected branch has Fearless-locked or banned pick conflicts:{" "}
            <span className="mono">
              {sheet.branchValidation.conflicts
                .map((c) => `${c.championId} (${c.slot}: ${c.reason})`)
                .join(", ")}
            </span>
            . Update the branch in Playbook or select another branch before heading on stage.
          </p>
        </div>
      ) : null}

      <article className="stage-sheet-paper" aria-label="Printable Riot-compliant stage sheet">
        <header className="paper-header">
          <div>
            <p className="paper-kicker">IWILLDRAFT · RIOT-COMPLIANT STAGE SHEET</p>
            <h2 className="paper-title">
              {sheet.seriesTitle} · GAME {sheet.gameNumber}
            </h2>
          </div>
          <div className="paper-meta">
            <span>PATCH {sheet.patch}</span>
            <span>{formatSideLabel(sheet.mapSide).toUpperCase()}</span>
            <span>{sheet.pickOrder === "first" ? "FIRST PICK" : "REPLY PAIR"}</span>
            <span>{sheet.lockedCount} FEARLESS LOCKED</span>
          </div>
        </header>

        <section className="paper-section">
          <h3 className="paper-heading">
            1. Cumulative Hard Fearless Locks ({sheet.lockedCount} Unavailable)
          </h3>
          {sheet.lockedChampions.length === 0 ? (
            <p className="paper-empty">Open champion pool — 0 Fearless locks entering Game 1.</p>
          ) : (
            <ul className="paper-locks-grid">
              {sheet.lockedChampions.map((champ) => (
                <li key={champ}>{champ}</li>
              ))}
            </ul>
          )}
          {sheet.currentBans.length > 0 ? (
            <p className="paper-bans-line">
              <strong>Current-Game Planned Bans:</strong> {sheet.currentBans.join(" · ")}
            </p>
          ) : null}
        </section>

        <section className="paper-section">
          <div className="paper-heading-row">
            <h3 className="paper-heading">2. Selected Contingent Draft Line</h3>
            {sheet.branchValidation ? (
              <span className="paper-status-tag">
                {sheet.branchValidation.status.toUpperCase()}
              </span>
            ) : null}
          </div>

          {sheet.activeBranch ? (
            <div className="paper-branch-body">
              <p>
                <strong>{sheet.activeBranch.title}</strong> (
                {formatSideLabel(sheet.activeBranch.mapSide)} ·{" "}
                {sheet.activeBranch.pickOrder === "first" ? "First Pick" : "Reply Pair"})
              </p>
              <div className="paper-two-col">
                <p>
                  <strong>P1 Bans:</strong>{" "}
                  {sheet.activeBranch.phase1Bans.join(", ") || "—"}
                </p>
                <p>
                  <strong>P2 Pinch Bans:</strong>{" "}
                  {sheet.activeBranch.phase2PinchBans.join(", ") || "—"}
                </p>
                <p>
                  <strong>If 1st Pick = {sheet.activeBranch.targetOpener || "—"}:</strong>{" "}
                  Expect {sheet.activeBranch.expectedReplies.join(" + ") || "—"}
                </p>
                <p>
                  <strong>Our Answer:</strong>{" "}
                  {sheet.activeBranch.ourResponse.join(" + ") || "—"}
                </p>
              </div>
              {sheet.activeBranch.macroNote ? (
                <p>
                  <strong>Macro &amp; Tempo Note:</strong> {sheet.activeBranch.macroNote}
                </p>
              ) : null}
              {sheet.branchValidation && sheet.branchValidation.conflicts.length > 0 ? (
                <p className="paper-conflict-line">
                  <strong>Conflicts:</strong>{" "}
                  {sheet.branchValidation.conflicts
                    .map((c) => `${c.championId} [${c.slot}: ${c.reason}]`)
                    .join(" · ")}
                </p>
              ) : null}
            </div>
          ) : (
            <p className="paper-empty">
              No contingent branch selected — author or choose a branch in the Playbook tab.
            </p>
          )}
        </section>

        <div className="paper-two-col-sections">
          <section className="paper-section">
            <h3 className="paper-heading">
              3. Opponent Pool Cliffs ({sheet.opponentCliffs.length})
            </h3>
            {sheet.opponentCliffs.length === 0 ? (
              <p className="paper-empty">No opponent players currently at ≤1 practiced pick.</p>
            ) : (
              <ul className="paper-bullets">
                {sheet.opponentCliffs.map((cliff) => (
                  <li key={cliff.playerName}>
                    <strong>{cliff.playerName}:</strong> {cliff.cliffSummary}
                  </li>
                ))}
              </ul>
            )}
          </section>

          <section className="paper-section">
            <h3 className="paper-heading">
              4. Pinned Huddle &amp; Execution Notes ({sheet.pinnedNotes.length})
            </h3>
            {sheet.pinnedNotes.length === 0 ? (
              <p className="paper-empty">
                No huddle flags pinned — pin VOD windows or cliffs from 5-Min Huddle.
              </p>
            ) : (
              <ul className="paper-bullets">
                {sheet.pinnedNotes.map((note) => (
                  <li key={note.id}>
                    <strong>G{note.gameNumber}:</strong> {note.label}
                  </li>
                ))}
              </ul>
            )}
          </section>
        </div>

        {showScratchBox ? (
          <section className="paper-section paper-scratch">
            <h3 className="paper-heading">5. Live Stage Scratch Box (Paper Notes)</h3>
            <div className="paper-scratch-grid">
              <div>
                <strong>Opp Bans:</strong> ____________ · ____________ · ____________ · ____________ · ____________
              </div>
              <div>
                <strong>Opp Picks:</strong> ____________ · ____________ · ____________ · ____________ · ____________
              </div>
              <div>
                <strong>P2 Pivot / Reminders:</strong> _________________________________________________________________
              </div>
            </div>
          </section>
        ) : null}
      </article>
    </div>
  );
}
