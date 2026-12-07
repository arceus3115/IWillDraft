"use client";

import { useEffect, useId, useState } from "react";
import { EvidenceBadge } from "@/components/EvidenceBadge";
import { api } from "@/lib/api";
import {
  createEmptyBranch,
  parsePlaybook,
  removeBranch,
  serializePlaybook,
  upsertBranch,
} from "@/lib/playbook";
import type {
  BranchValidation,
  ChampionInfo,
  PinnedStageNote,
  PlaybookBranch,
} from "@/lib/types";

export interface PlaybookBuilderProps {
  branches: PlaybookBranch[];
  activeBranchId: string | null;
  champions: ChampionInfo[];
  gameNumber: number;
  lockedChampionIds: string[];
  bannedChampionIds: string[];
  pinnedNotes: PinnedStageNote[];
  onChangeBranches: (branches: PlaybookBranch[]) => void;
  onSelectActiveBranch: (branchId: string | null) => void;
  onValidationsChange?: (validations: Record<string, BranchValidation>) => void;
  onRemovePinnedNote: (noteId: string) => void;
}

interface CommaListInputProps {
  id: string;
  value: string[];
  placeholder?: string;
  listId?: string;
  onCommit: (items: string[]) => void;
}

function CommaListInput({ id, value, placeholder, listId, onCommit }: CommaListInputProps) {
  const [text, setText] = useState(value.join(", "));
  const [focused, setFocused] = useState(false);

  useEffect(() => {
    if (!focused) {
      setText(value.join(", "));
    }
  }, [value, focused]);

  return (
    <input
      id={id}
      type="text"
      list={listId}
      className="input"
      placeholder={placeholder}
      value={text}
      onFocus={() => setFocused(true)}
      onBlur={() => {
        setFocused(false);
        const parsed = text
          .split(",")
          .map((item) => item.trim())
          .filter(Boolean);
        setText(parsed.join(", "));
        onCommit(parsed);
      }}
      onChange={(e) => {
        const next = e.target.value;
        setText(next);
        onCommit(
          next
            .split(",")
            .map((item) => item.trim())
            .filter(Boolean),
        );
      }}
    />
  );
}

export function PlaybookBuilder({
  branches,
  activeBranchId,
  champions,
  gameNumber,
  lockedChampionIds,
  bannedChampionIds,
  pinnedNotes,
  onChangeBranches,
  onSelectActiveBranch,
  onValidationsChange,
  onRemovePinnedNote,
}: PlaybookBuilderProps) {
  const [validations, setValidations] = useState<Record<string, BranchValidation>>({});
  const [validationError, setValidationError] = useState<string | null>(null);
  const [importError, setImportError] = useState<string | null>(null);
  const datalistId = useId();
  const importInputId = useId();

  useEffect(() => {
    let cancelled = false;
    setValidationError(null);

    if (branches.length === 0) {
      setValidations({});
      onValidationsChange?.({});
      return;
    }

    api
      .validatePlaybook({
        gameNumber,
        lockedChampionIds,
        bannedChampionIds,
        branches,
      })
      .then((resp) => {
        if (cancelled) {
          return;
        }
        const byId: Record<string, BranchValidation> = {};
        for (const res of resp.results) {
          byId[res.branchId] = res;
        }
        setValidations(byId);
        onValidationsChange?.(byId);
      })
      .catch((err: unknown) => {
        if (cancelled) {
          return;
        }
        setValidationError(
          err instanceof Error ? err.message : "Failed to validate playbook branches",
        );
      });

    return () => {
      cancelled = true;
    };
  }, [branches, gameNumber, lockedChampionIds, bannedChampionIds, onValidationsChange]);

  const selectedBranch =
    branches.find((b) => b.id === activeBranchId) ?? branches[0] ?? null;

  const handleAddBranch = () => {
    const id = `branch-${Date.now().toString(36)}`;
    const created = createEmptyBranch(id, `Game ${gameNumber} Branch ${branches.length + 1}`);
    const next = upsertBranch(branches, created);
    onChangeBranches(next);
    onSelectActiveBranch(created.id);
  };

  const handleUpdateSelected = (patch: Partial<PlaybookBranch>) => {
    if (!selectedBranch) {
      return;
    }
    onChangeBranches(upsertBranch(branches, { ...selectedBranch, ...patch }));
  };

  const handleDeleteSelected = () => {
    if (!selectedBranch) {
      return;
    }
    const next = removeBranch(branches, selectedBranch.id);
    onChangeBranches(next);
    onSelectActiveBranch(next[0]?.id ?? null);
  };

  const handleExport = () => {
    const blob = new Blob([serializePlaybook(branches)], { type: "application/json" });
    const url = URL.createObjectURL(blob);
    const link = document.createElement("a");
    link.href = url;
    link.download = "iwilldraft-playbook.json";
    link.click();
    URL.revokeObjectURL(url);
  };

  const handleImportFile = async (file: File | undefined) => {
    if (!file) {
      return;
    }
    setImportError(null);
    try {
      const raw = await file.text();
      const parsed = parsePlaybook(raw);
      onChangeBranches(parsed);
      onSelectActiveBranch(parsed[0]?.id ?? null);
    } catch (err) {
      setImportError(err instanceof Error ? err.message : "Invalid playbook JSON file");
    }
  };

  return (
    <div style={{ display: "flex", flexDirection: "column", gap: "16px" }}>
      <datalist id={datalistId}>
        {champions.map((c) => (
          <option key={c.id} value={c.id}>
            {c.name}
          </option>
        ))}
      </datalist>

      {validationError ? (
        <div className="card">
          <EvidenceBadge label="Playbook Validation Error" tone="err" />
          <p style={{ marginBlockStart: "8px", fontSize: "0.86rem" }}>{validationError}</p>
        </div>
      ) : null}

      <div className="split-layout">
        <section className="card" style={{ display: "flex", flexDirection: "column", gap: "10px" }}>
          <div style={{ display: "flex", alignItems: "center", justifyContent: "space-between", gap: "8px", flexWrap: "wrap" }}>
            <h2 style={{ fontSize: "1rem" }}>Contingent Branches ({branches.length})</h2>
            <button type="button" className="btn btn-sm btn-primary" onClick={handleAddBranch}>
              + New Branch
            </button>
          </div>

          <div style={{ display: "flex", gap: "6px", flexWrap: "wrap" }}>
            <button type="button" className="btn btn-sm" onClick={handleExport} disabled={branches.length === 0}>
              Export JSON
            </button>
            <label htmlFor={importInputId} className="btn btn-sm">
              Import JSON
              <input
                id={importInputId}
                type="file"
                accept="application/json,.json"
                style={{ display: "none" }}
                onChange={(e) => {
                  void handleImportFile(e.target.files?.[0]);
                  e.target.value = "";
                }}
              />
            </label>
          </div>

          {importError ? (
            <p className="mono" style={{ fontSize: "0.78rem", color: "#fda4af" }}>
              {importError}
            </p>
          ) : null}

          <div style={{ display: "flex", flexDirection: "column", gap: "8px" }}>
            {branches.length === 0 ? (
              <p className="muted" style={{ fontSize: "0.84rem" }}>
                Author 2–3 contingent If/Then draft plans for Game {gameNumber}. Branches are validated live against Fearless locks and current bans.
              </p>
            ) : (
              branches.map((branch) => {
                const v = validations[branch.id];
                const tone =
                  v?.status === "blocked"
                    ? "err"
                    : v?.status === "warning"
                      ? "warn"
                      : "ok";
                const label =
                  v?.status === "blocked"
                    ? `Blocked (${v.conflicts.length})`
                    : v?.status === "warning"
                      ? `Warning (${v.conflicts.length})`
                      : `Legal G${gameNumber}`;

                return (
                  <button
                    key={branch.id}
                    type="button"
                    className="branch-card"
                    aria-pressed={selectedBranch?.id === branch.id}
                    onClick={() => onSelectActiveBranch(branch.id)}
                  >
                    <div style={{ display: "flex", alignItems: "center", justifyContent: "space-between", gap: "8px", width: "100%" }}>
                      <strong style={{ fontSize: "0.88rem" }}>{branch.title}</strong>
                      <EvidenceBadge label={label} tone={tone} />
                    </div>
                    <span className="mono muted" style={{ fontSize: "0.75rem" }}>
                      {branch.mapSide} · {branch.pickOrder} · Opener: {branch.targetOpener || "—"}
                    </span>
                    {v && v.conflicts.length > 0 ? (
                      <span className="mono" style={{ fontSize: "0.74rem", color: "#fda4af" }}>
                        {v.conflicts.map((c) => `${c.championId} (${c.slot}: ${c.reason})`).join(" · ")}
                      </span>
                    ) : null}
                  </button>
                );
              })
            )}
          </div>

          <div style={{ borderBlockStart: "1px solid var(--border)", paddingBlockStart: "10px" }}>
            <h3 style={{ fontSize: "0.88rem", marginBlockEnd: "6px" }}>
              Pinned Stage Sheet Notes ({pinnedNotes.length})
            </h3>
            {pinnedNotes.length === 0 ? (
              <p className="muted" style={{ fontSize: "0.8rem" }}>
                Pin pool cliffs or early-game review windows from the 5-Min Huddle tab.
              </p>
            ) : (
              <div style={{ display: "flex", flexDirection: "column", gap: "6px" }}>
                {pinnedNotes.map((note) => (
                  <div
                    key={note.id}
                    className="subcard"
                    style={{ display: "flex", justifyContent: "space-between", gap: "8px", padding: "8px 10px" }}
                  >
                    <span style={{ fontSize: "0.8rem" }}>
                      <strong>G{note.gameNumber}:</strong> {note.label}
                    </span>
                    <button
                      type="button"
                      className="btn btn-sm"
                      onClick={() => onRemovePinnedNote(note.id)}
                      aria-label="Unpin note"
                    >
                      ×
                    </button>
                  </div>
                ))}
              </div>
            )}
          </div>
        </section>

        <section className="card" style={{ display: "flex", flexDirection: "column", gap: "12px" }}>
          {selectedBranch ? (
            <>
              <div style={{ display: "flex", alignItems: "center", justifyContent: "space-between", gap: "8px", flexWrap: "wrap" }}>
                <h2 style={{ fontSize: "1rem" }}>Edit Branch · {selectedBranch.title}</h2>
                <button type="button" className="btn btn-sm btn-danger" onClick={handleDeleteSelected}>
                  Delete Branch
                </button>
              </div>

              <div className="series-controls">
                <div className="field-group">
                  <label className="field-label" htmlFor="branch-title">
                    Branch Name
                  </label>
                  <input
                    id="branch-title"
                    type="text"
                    className="input"
                    value={selectedBranch.title}
                    onChange={(e) => handleUpdateSelected({ title: e.target.value })}
                  />
                </div>

                <div className="field-group">
                  <label className="field-label" htmlFor="branch-side">
                    Map Side
                  </label>
                  <select
                    id="branch-side"
                    className="select"
                    value={selectedBranch.mapSide}
                    onChange={(e) => handleUpdateSelected({ mapSide: e.target.value })}
                  >
                    <option value="blue">Blue Side</option>
                    <option value="red">Red Side</option>
                  </select>
                </div>

                <div className="field-group">
                  <label className="field-label" htmlFor="branch-order">
                    Pick Order
                  </label>
                  <select
                    id="branch-order"
                    className="select"
                    value={selectedBranch.pickOrder}
                    onChange={(e) => handleUpdateSelected({ pickOrder: e.target.value })}
                  >
                    <option value="first">First Pick</option>
                    <option value="reply">Reply Pair</option>
                  </select>
                </div>
              </div>

              <div className="series-controls">
                <div className="field-group">
                  <label className="field-label" htmlFor="branch-p1-bans">
                    Phase 1 Bans (comma-separated)
                  </label>
                  <CommaListInput
                    id="branch-p1-bans"
                    listId={datalistId}
                    value={selectedBranch.phase1Bans}
                    placeholder="Vi, Aurora, Galio"
                    onCommit={(items) => handleUpdateSelected({ phase1Bans: items })}
                  />
                </div>

                <div className="field-group">
                  <label className="field-label" htmlFor="branch-opener">
                    Target 1st Pick Opener
                  </label>
                  <input
                    id="branch-opener"
                    type="text"
                    list={datalistId}
                    className="input"
                    placeholder="Skarner"
                    value={selectedBranch.targetOpener}
                    onChange={(e) => handleUpdateSelected({ targetOpener: e.target.value })}
                  />
                </div>
              </div>

              <div className="series-controls">
                <div className="field-group">
                  <label className="field-label" htmlFor="branch-expected">
                    Expected Opponent Reply Pair
                  </label>
                  <CommaListInput
                    id="branch-expected"
                    listId={datalistId}
                    value={selectedBranch.expectedReplies}
                    placeholder="Sejuani, Jinx"
                    onCommit={(items) => handleUpdateSelected({ expectedReplies: items })}
                  />
                </div>

                <div className="field-group">
                  <label className="field-label" htmlFor="branch-response">
                    Our B2/B3 or R1/R2 Response
                  </label>
                  <CommaListInput
                    id="branch-response"
                    listId={datalistId}
                    value={selectedBranch.ourResponse}
                    placeholder="Azir, Rell"
                    onCommit={(items) => handleUpdateSelected({ ourResponse: items })}
                  />
                </div>
              </div>

              <div className="field-group">
                <label className="field-label" htmlFor="branch-p2-bans">
                  Phase 2 Pinch Bans (comma-separated)
                </label>
                <CommaListInput
                  id="branch-p2-bans"
                  listId={datalistId}
                  value={selectedBranch.phase2PinchBans}
                  placeholder="Hwei, Syndra"
                  onCommit={(items) => handleUpdateSelected({ phase2PinchBans: items })}
                />
              </div>

              <div className="field-group">
                <label className="field-label" htmlFor="branch-note">
                  Macro &amp; Tempo Note (Printed on Stage Sheet)
                </label>
                <textarea
                  id="branch-note"
                  className="textarea"
                  placeholder="e.g. Protect 10:00–15:00 mid wave reset after 1st dragon."
                  value={selectedBranch.macroNote}
                  onChange={(e) => handleUpdateSelected({ macroNote: e.target.value })}
                />
              </div>
            </>
          ) : (
            <p className="muted" style={{ fontSize: "0.88rem" }}>
              Select or create a branch on the left to begin authoring your match-day playbook.
            </p>
          )}
        </section>
      </div>
    </div>
  );
}
