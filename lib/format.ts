/**
 * Formats a signed gold differential (e.g., +1,250g, -3,188g, 0g).
 */
export function formatGoldDelta(gold: number): string {
  const rounded = Math.round(gold);
  if (rounded === 0) {
    return "0g";
  }
  const absFormatted = Math.abs(rounded).toLocaleString("en-US");
  return `${rounded > 0 ? "+" : "-"}${absFormatted}g`;
}

/**
 * Formats a win/total ratio with percentage (e.g., "8/12 (66.7%)" or "0/0 (—)").
 */
export function formatRatio(wins: number, total: number): string {
  if (total <= 0) {
    return `${wins}/${total} (—)`;
  }
  const pct = ((wins / total) * 100).toFixed(1);
  return `${wins}/${total} (${pct}%)`;
}

/**
 * Formats game clock seconds as M:SS, clamping negative values to 0:00.
 */
export function formatMatchClock(seconds: number): string {
  const clamped = Math.max(0, Math.floor(seconds));
  const mins = Math.floor(clamped / 60);
  const secs = clamped % 60;
  return `${mins}:${secs.toString().padStart(2, "0")}`;
}

/**
 * Formats an ISO timestamp as UTC YYYY-MM-DD to avoid locale/timezone hydration drift.
 */
export function formatShortDate(iso: string): string {
  const parsed = new Date(iso);
  if (Number.isNaN(parsed.getTime())) {
    return iso;
  }
  return parsed.toISOString().slice(0, 10);
}

/**
 * Formats map side identifiers consistently for UI and printable sheets.
 */
export function formatSideLabel(side: string): string {
  const normalized = side.trim().toLowerCase();
  if (normalized === "blue") {
    return "Blue Side";
  }
  if (normalized === "red") {
    return "Red Side";
  }
  return side;
}
