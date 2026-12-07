import { CoachingWorkspace } from "@/components/CoachingWorkspace";
import { createApiClient } from "@/lib/api";
import { DEFAULT_BACKEND_URL } from "@/lib/proxy";

export const dynamic = "force-dynamic";

export default async function HomePage() {
  const backendUrl = process.env.IWILLDRAFT_API_URL ?? DEFAULT_BACKEND_URL;
  const client = createApiClient({ baseUrl: backendUrl });

  try {
    const [health, teamsResp, champsResp, seriesResp] = await Promise.all([
      client.getHealth(),
      client.getTeams(),
      client.getChampions(),
      client.getSeries({ limit: 30 }),
    ]);

    return (
      <CoachingWorkspace
        health={health}
        teams={teamsResp.teams}
        champions={champsResp.champions}
        seriesList={seriesResp.series}
      />
    );
  } catch (err) {
    const message = err instanceof Error ? err.message : "Go backend unavailable";
    return (
      <main className="shell">
        <header style={{ marginBlockEnd: "20px" }}>
          <h1 style={{ fontSize: "1.6rem", letterSpacing: "-0.02em", marginBlockEnd: "6px" }}>
            IWillDraft
          </h1>
          <p className="muted">
            Hard Fearless Bo3/Bo5 series prep, 5-minute huddle diffs, and Riot-legal stage sheets.
          </p>
        </header>

        <section className="card" aria-label="Backend offline">
          <div style={{ marginBlockEnd: "10px" }}>
            <span className="badge badge-err">Go Analytics Backend Offline</span>
          </div>
          <p style={{ marginBlockEnd: "10px", fontSize: "0.92rem" }}>
            Unable to reach the Go GRID analytics server ({message}).
          </p>
          <pre
            className="mono"
            style={{
              background: "var(--bg)",
              border: "1px solid var(--border)",
              borderRadius: "8px",
              padding: "12px",
              fontSize: "0.82rem",
              overflowX: "auto",
            }}
          >
            {`export STL_DATA_DIR=/path/to/stl-hackathon-2026-grid-starter\ncd backend && GOWORK=off go run ./cmd/iwilldraft-api`}
          </pre>
        </section>
      </main>
    );
  }
}
