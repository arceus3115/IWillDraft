export type BadgeTone = "ok" | "warn" | "err" | "neutral" | "sim";

export interface EvidenceBadgeProps {
  label: string;
  tone?: BadgeTone;
  title?: string;
}

const TONE_CLASS: Record<BadgeTone, string> = {
  ok: "badge badge-ok",
  warn: "badge badge-warn",
  err: "badge badge-err",
  sim: "badge badge-sim",
  neutral: "badge badge-neutral",
};

export function EvidenceBadge({
  label,
  tone = "neutral",
  title,
}: EvidenceBadgeProps) {
  return (
    <span className={TONE_CLASS[tone]} title={title}>
      {label}
    </span>
  );
}
