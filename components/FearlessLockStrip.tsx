"use client";

import { useId, useState } from "react";
import { EvidenceBadge } from "@/components/EvidenceBadge";
import type { ChampionInfo } from "@/lib/types";

export interface FearlessLockStripProps {
  champions: ChampionInfo[];
  lockedChampionIds: string[];
  bannedChampionIds: string[];
  simulatedLockIds: string[];
  editableLocks: boolean;
  onAddLock: (championId: string) => void;
  onRemoveLock: (championId: string) => void;
  onAddBan: (championId: string) => void;
  onRemoveBan: (championId: string) => void;
  onRemoveSimulated: (championId: string) => void;
  onClearSimulated: () => void;
}

export function FearlessLockStrip({
  champions,
  lockedChampionIds,
  bannedChampionIds,
  simulatedLockIds,
  editableLocks,
  onAddLock,
  onRemoveLock,
  onAddBan,
  onRemoveBan,
  onRemoveSimulated,
  onClearSimulated,
}: FearlessLockStripProps) {
  const [draftInput, setDraftInput] = useState("");
  const datalistId = useId();

  const nameById = new Map<string, string>();
  const idByLookup = new Map<string, string>();
  for (const c of champions) {
    nameById.set(c.id, c.name);
    idByLookup.set(c.id.toLowerCase(), c.id);
    idByLookup.set(c.name.toLowerCase(), c.id);
  }

  const resolveChampionId = (raw: string): string => {
    const trimmed = raw.trim();
    if (!trimmed) {
      return "";
    }
    return idByLookup.get(trimmed.toLowerCase()) ?? trimmed;
  };

  const handleAdd = (kind: "lock" | "ban") => {
    const resolved = resolveChampionId(draftInput);
    if (!resolved) {
      return;
    }
    if (kind === "lock") {
      onAddLock(resolved);
    } else {
      onAddBan(resolved);
    }
    setDraftInput("");
  };

  return (
    <section className="card lock-strip no-print" aria-label="Hard Fearless locks and bans">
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
          <strong style={{ fontSize: "0.9rem" }}>Fearless Lock &amp; Ban State</strong>
          <EvidenceBadge
            label={`${lockedChampionIds.length} Fearless Locked`}
            tone={lockedChampionIds.length > 0 ? "err" : "neutral"}
          />
          <EvidenceBadge
            label={`${bannedChampionIds.length} Game Bans`}
            tone={bannedChampionIds.length > 0 ? "warn" : "neutral"}
          />
          {!editableLocks ? (
            <EvidenceBadge label="Synced from Series Games" tone="ok" />
          ) : null}
        </div>

        <div style={{ display: "flex", alignItems: "center", gap: "6px", flexWrap: "wrap" }}>
          <input
            type="text"
            list={datalistId}
            className="input"
            style={{ width: "190px" }}
            placeholder="Champion name or ID…"
            aria-label="Add champion to Fearless locks or bans"
            value={draftInput}
            onChange={(e) => setDraftInput(e.target.value)}
            onKeyDown={(e) => {
              if (e.key === "Enter") {
                e.preventDefault();
                handleAdd(editableLocks ? "lock" : "ban");
              }
            }}
          />
          <datalist id={datalistId}>
            {champions.map((c) => (
              <option key={c.id} value={c.name} />
            ))}
          </datalist>
          {editableLocks ? (
            <button
              type="button"
              className="btn btn-sm btn-danger"
              onClick={() => handleAdd("lock")}
            >
              + Lock
            </button>
          ) : null}
          <button type="button" className="btn btn-sm" onClick={() => handleAdd("ban")}>
            + Game Ban
          </button>
        </div>
      </div>

      <div className="lock-row">
        <span className="field-label" style={{ minInlineSize: "105px" }}>
          Fearless Locks:
        </span>
        {lockedChampionIds.length === 0 ? (
          <span className="muted" style={{ fontSize: "0.82rem" }}>
            None (Game 1 open pool)
          </span>
        ) : (
          lockedChampionIds.map((id) => (
            <span key={`lock-${id}`} className="chip chip-lock">
              {nameById.get(id) ?? id}
              {editableLocks ? (
                <button
                  type="button"
                  className="chip-remove"
                  aria-label={`Remove Fearless lock ${nameById.get(id) ?? id}`}
                  onClick={() => onRemoveLock(id)}
                >
                  ×
                </button>
              ) : null}
            </span>
          ))
        )}
      </div>

      <div className="lock-row">
        <span className="field-label" style={{ minInlineSize: "105px" }}>
          Game Bans:
        </span>
        {bannedChampionIds.length === 0 ? (
          <span className="muted" style={{ fontSize: "0.82rem" }}>
            No per-game bans entered (bans reset each game)
          </span>
        ) : (
          bannedChampionIds.map((id) => (
            <span key={`ban-${id}`} className="chip chip-ban">
              {nameById.get(id) ?? id}
              <button
                type="button"
                className="chip-remove"
                aria-label={`Remove game ban ${nameById.get(id) ?? id}`}
                onClick={() => onRemoveBan(id)}
              >
                ×
              </button>
            </span>
          ))
        )}
      </div>

      {simulatedLockIds.length > 0 ? (
        <div className="lock-row">
          <span className="field-label" style={{ minInlineSize: "105px" }}>
            Take vs Starve:
          </span>
          {simulatedLockIds.map((id) => (
            <span key={`sim-${id}`} className="chip chip-sim">
              {nameById.get(id) ?? id}
              <button
                type="button"
                className="chip-remove"
                aria-label={`Remove simulated lock ${nameById.get(id) ?? id}`}
                onClick={() => onRemoveSimulated(id)}
              >
                ×
              </button>
            </span>
          ))}
          <button type="button" className="btn btn-sm" onClick={onClearSimulated}>
            Clear Simulation
          </button>
        </div>
      ) : null}
    </section>
  );
}
