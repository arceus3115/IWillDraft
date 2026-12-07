"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { EvidenceBadge } from "@/components/EvidenceBadge";
import { formatShortDate } from "@/lib/format";
import type { HealthResponse, SeriesDTO, TeamDTO } from "@/lib/types";

export interface SeriesHeaderProps {
  health: HealthResponse;
  teams: TeamDTO[];
  seriesList: SeriesDTO[];
  ourTeamId: string;
  opponentTeamId: string;
  gameNumber: number;
  mapSide: "blue" | "red";
  pickOrder: "first" | "reply";
  activeSeriesId?: string;
  onChangeOurTeam: (teamId: string) => void;
  onChangeOpponentTeam: (teamId: string) => void;
  onChangeGameNumber: (game: number) => void;
  onChangeMapSide: (side: "blue" | "red") => void;
  onChangePickOrder: (order: "first" | "reply") => void;
  onPrintStageSheet?: () => void;
}

export function SeriesHeader({
  health,
  teams,
  seriesList,
  ourTeamId,
  opponentTeamId,
  gameNumber,
  mapSide,
  pickOrder,
  activeSeriesId,
  onChangeOurTeam,
  onChangeOpponentTeam,
  onChangeGameNumber,
  onChangeMapSide,
  onChangePickOrder,
  onPrintStageSheet,
}: SeriesHeaderProps) {
  const router = useRouter();

  return (
    <header className="card series-header no-print">
      <div className="series-header-top">
        <div style={{ display: "flex", alignItems: "center", gap: "12px", flexWrap: "wrap" }}>
          <Link href="/" className="brand-link">
            <strong style={{ fontSize: "1.25rem", letterSpacing: "-0.02em" }}>IWillDraft</strong>
            <span className="muted" style={{ fontSize: "0.82rem" }}>
              Hard Fearless Coaching Workbench
            </span>
          </Link>
        </div>

        <div style={{ display: "flex", alignItems: "center", gap: "8px", flexWrap: "wrap" }}>
          <EvidenceBadge
            label={`${health.archive.verifiedSeriesCount} GRID Series`}
            tone="ok"
          />
          <EvidenceBadge
            label={
              health.archive.defaultCohort.ready
                ? `${health.archive.defaultCohort.eventPrefix} ${health.archive.defaultCohort.year}: ${health.archive.defaultCohort.verifiedGames} games`
                : `${health.archive.defaultCohort.eventPrefix} warming…`
            }
            tone={health.archive.defaultCohort.ready ? "ok" : "warn"}
          />
          <EvidenceBadge
            label={health.liveApiConfigured ? "GRID Live API Ready" : "Archive Only"}
            tone={health.liveApiConfigured ? "ok" : "neutral"}
          />
          {onPrintStageSheet ? (
            <button
              type="button"
              className="btn btn-sm btn-primary"
              onClick={onPrintStageSheet}
            >
              Print Stage Sheet
            </button>
          ) : null}
        </div>
      </div>

      <div className="series-controls">
        <div className="field-group">
          <label className="field-label" htmlFor="our-team-select">
            Our Team
          </label>
          <select
            id="our-team-select"
            className="select"
            value={ourTeamId}
            onChange={(e) => onChangeOurTeam(e.target.value)}
          >
            {teams.map((t) => (
              <option key={t.id} value={t.id}>
                {t.name} ({t.seriesCount})
              </option>
            ))}
          </select>
        </div>

        <div className="field-group">
          <label className="field-label" htmlFor="opp-team-select">
            Opponent
          </label>
          <select
            id="opp-team-select"
            className="select"
            value={opponentTeamId}
            onChange={(e) => onChangeOpponentTeam(e.target.value)}
          >
            {teams.map((t) => (
              <option key={t.id} value={t.id}>
                {t.name} ({t.seriesCount})
              </option>
            ))}
          </select>
        </div>

        <div className="field-group">
          <span className="field-label">Fearless Game</span>
          <div className="segmented" role="group" aria-label="Fearless Game Number">
            {[1, 2, 3, 4, 5].map((g) => (
              <button
                key={g}
                type="button"
                className="seg-btn"
                aria-pressed={gameNumber === g}
                onClick={() => onChangeGameNumber(g)}
              >
                G{g}
              </button>
            ))}
          </div>
        </div>

        <div className="field-group">
          <span className="field-label">Map Side (2026)</span>
          <div className="segmented" role="group" aria-label="Map Side">
            <button
              type="button"
              className="seg-btn"
              aria-pressed={mapSide === "blue"}
              onClick={() => onChangeMapSide("blue")}
            >
              Blue Side
            </button>
            <button
              type="button"
              className="seg-btn"
              aria-pressed={mapSide === "red"}
              onClick={() => onChangeMapSide("red")}
            >
              Red Side
            </button>
          </div>
        </div>

        <div className="field-group">
          <span className="field-label">First Selection</span>
          <div className="segmented" role="group" aria-label="Pick Order">
            <button
              type="button"
              className="seg-btn"
              aria-pressed={pickOrder === "first"}
              onClick={() => onChangePickOrder("first")}
            >
              First Pick
            </button>
            <button
              type="button"
              className="seg-btn"
              aria-pressed={pickOrder === "reply"}
              onClick={() => onChangePickOrder("reply")}
            >
              Reply Pair
            </button>
          </div>
        </div>

        <div className="field-group">
          <label className="field-label" htmlFor="jump-series-select">
            Series Huddle / Replay
          </label>
          <select
            id="jump-series-select"
            className="select"
            value={activeSeriesId ?? ""}
            onChange={(e) => {
              const id = e.target.value;
              if (id) {
                router.push(`/series/${encodeURIComponent(id)}`);
              } else {
                router.push("/");
              }
            }}
          >
            <option value="">Pre-Match Prep Sandbox</option>
            {seriesList.map((s) => (
              <option key={s.id} value={s.id}>
                {s.teams.map((t) => `${t.name} ${t.score}`).join(" vs ")} · {formatShortDate(s.startedAt)} (#{s.id})
              </option>
            ))}
          </select>
        </div>
      </div>
    </header>
  );
}
