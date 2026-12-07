import type { Metadata } from "next";
import type { ReactNode } from "react";
import "./globals.css";

export const metadata: Metadata = {
  title: "IWillDraft — Hard Fearless Coaching Workbench",
  description:
    "GRID-backed Hard Fearless Bo3/Bo5 series prep, 5-minute inter-game huddle diffs, and Riot-compliant stage sheets.",
};

export default function RootLayout({ children }: { children: ReactNode }) {
  return (
    <html lang="en">
      <body>{children}</body>
    </html>
  );
}
