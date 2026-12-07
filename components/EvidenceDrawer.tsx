"use client";

import Link from "next/link";
import { useEffect, useId, useRef } from "react";
import { formatShortDate } from "@/lib/format";
import type { EvidenceGameRef } from "@/lib/types";
import { EvidenceBadge } from "@/components/EvidenceBadge";

export interface EvidenceDrawerProps {
  title: string;
  subtitle?: string;
  games: EvidenceGameRef[] | null;
  onClose: () => void;
}

export function EvidenceDrawer({
  title,
  subtitle,
  games,
  onClose,
}: EvidenceDrawerProps) {
  const dialogRef = useRef<HTMLDialogElement>(null);
  const headingId = useId();
  const isOpen = games !== null;

  useEffect(() => {
    const dialog = dialogRef.current;
    if (!dialog) {
      return;
    }
    if (isOpen && !dialog.open) {
      dialog.showModal();
    } else if (!isOpen && dialog.open) {
      dialog.close();
    }
  }, [isOpen]);

  useEffect(() => {
    const dialog = dialogRef.current;
    if (!dialog) {
      return;
    }

    const handleClose = () => {
      dialog.returnValue = "";
      onClose();
    };
    dialog.addEventListener("close", handleClose);

    // Fallback for browsers without native <dialog closedby="any"> support (e.g., Safari).
    if (!("closedBy" in HTMLDialogElement.prototype)) {
      let pressedOutside = false;
      const isOutside = (event: PointerEvent) => {
        const rect = dialog.getBoundingClientRect();
        return (
          event.clientX < rect.left ||
          event.clientX > rect.right ||
          event.clientY < rect.top ||
          event.clientY > rect.bottom
        );
      };
      const onPointerDown = (event: PointerEvent) => {
        pressedOutside = isOutside(event);
      };
      const onPointerUp = (event: PointerEvent) => {
        if (pressedOutside && isOutside(event) && dialog.open) {
          dialog.close();
        }
        pressedOutside = false;
      };
      dialog.addEventListener("pointerdown", onPointerDown);
      dialog.addEventListener("pointerup", onPointerUp);

      return () => {
        dialog.removeEventListener("close", handleClose);
        dialog.removeEventListener("pointerdown", onPointerDown);
        dialog.removeEventListener("pointerup", onPointerUp);
      };
    }

    return () => {
      dialog.removeEventListener("close", handleClose);
    };
  }, [onClose]);

  return (
    <dialog
      ref={dialogRef}
      {...({ closedby: "any" } as Record<string, string>)}
      aria-labelledby={headingId}
      className="evidence-drawer"
    >
      <div className="drawer-header">
        <div>
          <h1 id={headingId} style={{ fontSize: "1.1rem", lineHeight: 1.3 }}>
            {title}
          </h1>
          {subtitle ? (
            <p className="muted mono" style={{ fontSize: "0.78rem", marginBlockStart: "4px" }}>
              {subtitle}
            </p>
          ) : null}
        </div>
        <button
          type="button"
          className="btn btn-sm"
          onClick={() => dialogRef.current?.close()}
          aria-label="Close evidence drawer"
        >
          Close
        </button>
      </div>

      <div className="drawer-body">
        {games && games.length > 0 ? (
          games.map((g, idx) => (
            <div key={`${g.seriesId}-${g.gameId}-${idx}`} className="subcard">
              <div
                style={{
                  display: "flex",
                  alignItems: "center",
                  justifyContent: "space-between",
                  gap: "8px",
                  marginBlockEnd: "6px",
                }}
              >
                <strong style={{ fontSize: "0.86rem" }}>
                  vs {g.opponentName || "Unknown"} · Game {g.gameNumber}
                </strong>
                <EvidenceBadge label={g.won ? "WIN" : "LOSS"} tone={g.won ? "ok" : "err"} />
              </div>
              <p className="mono muted" style={{ fontSize: "0.76rem", marginBlockEnd: "8px" }}>
                {g.event} · Patch {g.patch} · {formatShortDate(g.startedAt)} · Series {g.seriesId}
              </p>
              <Link
                href={`/series/${encodeURIComponent(g.seriesId)}`}
                className="btn btn-sm btn-primary"
                onClick={() => dialogRef.current?.close()}
              >
                Open Huddle →
              </Link>
            </div>
          ))
        ) : (
          <p className="muted" style={{ fontSize: "0.88rem" }}>
            No underlying GRID match records available for this entry.
          </p>
        )}
      </div>
    </dialog>
  );
}
