import Link from "next/link";
import { CoachingWorkspace } from "@/components/CoachingWorkspace";
import { ApiError, createApiClient } from "@/lib/api";
import { DEFAULT_BACKEND_URL } from "@/lib/proxy";

export const dynamic = "force-dynamic";

interface SeriesPageProps {
  params: Promise<{ seriesId: string }>;
}

export default async function SeriesHuddlePage({ params }: SeriesPageProps) {
  const { seriesId } = await params;
  const backendUrl = process.env.IWILLDRAFT_API_URL ?? DEFAULT_BACKEND_URL;
  const client = createApiClient({ baseUrl: backendUrl });

  try {
    const [health, teamsResp, champsResp, seriesResp, huddle] = await Promise.all([
      client.getHealth(),
      client.getTeams(),
      client.getChampions(),
      client.getSeries({ limit: 30 }),
      client.getSeriesHuddle(seriesId),
    ]);

    return (
      <CoachingWorkspace
        health={health}
        teams={teamsResp.teams}
        champions={champsResp.champions}
        seriesList={seriesResp.series}
        initialSeriesId={seriesId}
        initialHuddle={huddle}
      />
    );
  } catch (err) {
    const isNotFound = err instanceof ApiError && err.status === 404;
    const message = err instanceof Error ? err.message : "Failed to load series";

    return (
      <main className="shell">
        <section className="card" aria-label="Series error">
          <div style={{ marginBlockEnd: "10px" }}>
            <span className={`badge ${isNotFound ? "badge-warn" : "badge-err"}`}>
              {isNotFound ? "Series Not Found" : "Series Huddle Unavailable"}
            </span>
          </div>
          <p style={{ marginBlockEnd: "12px", fontSize: "0.92rem" }}>{message}</p>
          <Link href="/" className="btn btn-primary">
            ← Back to Series Prep Workspace
          </Link>
        </section>
      </main>
    );
  }
}
