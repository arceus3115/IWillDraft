import type {
  ApiErrorEnvelope,
  ChampionsResponse,
  HealthResponse,
  OpeningReport,
  OpeningRequest,
  PoolReport,
  PoolRequest,
  SeriesHuddleReport,
  SeriesListResponse,
  TeamsResponse,
  ValidateRequest,
  ValidateResponse,
} from "./types.ts";

/**
 * Typed error thrown when the Go API or Next.js proxy returns a non-2xx response.
 */
export class ApiError extends Error {
  readonly status: number;
  readonly code: string;

  constructor(status: number, code: string, message: string) {
    super(message);
    this.name = "ApiError";
    this.status = status;
    this.code = code;
  }
}

export interface ApiClientOptions {
  baseUrl?: string;
  fetchImpl?: typeof fetch;
}

export interface ApiClient {
  getHealth(): Promise<HealthResponse>;
  getTeams(params?: { event?: string; q?: string }): Promise<TeamsResponse>;
  getChampions(): Promise<ChampionsResponse>;
  getSeries(params?: {
    teamId?: string;
    opponentId?: string;
    event?: string;
    year?: number;
    limit?: number;
  }): Promise<SeriesListResponse>;
  evaluatePools(req: PoolRequest): Promise<PoolReport>;
  analyzeOpenings(req: OpeningRequest): Promise<OpeningReport>;
  getSeriesHuddle(
    seriesId: string,
    params?: { upToGame?: number; verifyLive?: boolean },
  ): Promise<SeriesHuddleReport>;
  validatePlaybook(req: ValidateRequest): Promise<ValidateResponse>;
}

function buildQuery(entries: Record<string, string | number | boolean | undefined>): string {
  const search = new URLSearchParams();
  for (const [key, value] of Object.entries(entries)) {
    if (value === undefined || value === "") {
      continue;
    }
    search.set(key, String(value));
  }
  const encoded = search.toString();
  return encoded ? `?${encoded}` : "";
}

function isApiErrorEnvelope(value: unknown): value is ApiErrorEnvelope {
  if (typeof value !== "object" || value === null || !("error" in value)) {
    return false;
  }
  const err = (value as { error: unknown }).error;
  return (
    typeof err === "object" &&
    err !== null &&
    typeof (err as { code?: unknown }).code === "string" &&
    typeof (err as { message?: unknown }).message === "string"
  );
}

/**
 * Creates a typed HTTP client targeting either same-origin /api or a custom backend baseUrl.
 */
export function createApiClient(options: ApiClientOptions = {}): ApiClient {
  const baseUrl = (options.baseUrl ?? "").replace(/\/+$/, "");
  const fetcher = options.fetchImpl ?? fetch;

  async function request<T>(path: string, init?: RequestInit): Promise<T> {
    const url = `${baseUrl}${path}`;
    const response = await fetcher(url, {
      ...init,
      headers: {
        Accept: "application/json",
        ...(init?.body ? { "Content-Type": "application/json" } : {}),
        ...(init?.headers ?? {}),
      },
    });

    const rawText = await response.text();
    let parsed: unknown = null;
    if (rawText) {
      try {
        parsed = JSON.parse(rawText);
      } catch {
        parsed = null;
      }
    }

    if (!response.ok) {
      if (isApiErrorEnvelope(parsed)) {
        throw new ApiError(response.status, parsed.error.code, parsed.error.message);
      }
      const fallbackMessage = rawText.trim() || `Request failed with HTTP ${response.status}`;
      throw new ApiError(response.status, "HTTP_ERROR", fallbackMessage);
    }

    if (parsed === null) {
      throw new ApiError(response.status, "INVALID_RESPONSE", "Expected JSON response from API");
    }

    return parsed as T;
  }

  return {
    getHealth() {
      return request<HealthResponse>("/api/health", { cache: "no-store" });
    },

    getTeams(params = {}) {
      const qs = buildQuery({ event: params.event, q: params.q });
      return request<TeamsResponse>(`/api/teams${qs}`);
    },

    getChampions() {
      return request<ChampionsResponse>("/api/champions");
    },

    getSeries(params = {}) {
      const qs = buildQuery({
        teamId: params.teamId,
        opponentId: params.opponentId,
        event: params.event,
        year: params.year,
        limit: params.limit,
      });
      return request<SeriesListResponse>(`/api/series${qs}`);
    },

    evaluatePools(req) {
      return request<PoolReport>("/api/scouting/pools", {
        method: "POST",
        body: JSON.stringify(req),
      });
    },

    analyzeOpenings(req) {
      return request<OpeningReport>("/api/scouting/openings", {
        method: "POST",
        body: JSON.stringify(req),
      });
    },

    getSeriesHuddle(seriesId, params = {}) {
      const qs = buildQuery({
        upToGame: params.upToGame,
        verifyLive: params.verifyLive,
      });
      return request<SeriesHuddleReport>(
        `/api/series/${encodeURIComponent(seriesId)}/huddle${qs}`,
        { cache: "no-store" },
      );
    },

    validatePlaybook(req) {
      return request<ValidateResponse>("/api/playbook/validate", {
        method: "POST",
        body: JSON.stringify(req),
      });
    },
  };
}

export const api: ApiClient = createApiClient();
