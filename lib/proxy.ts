export const DEFAULT_BACKEND_URL = "http://127.0.0.1:8080";

/**
 * Constructs the upstream Go backend URL for a proxied /api/[...path] request.
 * Rejects empty or path-traversal segments so callers cannot escape /api/.
 */
export function buildUpstreamUrl(
  baseUrl: string,
  segments: readonly string[],
  search: string,
): string {
  const trimmedBase = baseUrl.trim().replace(/\/+$/, "");
  if (!trimmedBase) {
    throw new Error("Backend base URL must be non-empty");
  }
  if (segments.length === 0) {
    throw new Error("API path must contain at least one segment");
  }

  const encoded = segments.map((segment) => {
    if (!segment || segment === "." || segment === ".." || segment.includes("/") || segment.includes("\\")) {
      throw new Error(`Invalid API path segment: ${segment}`);
    }
    return encodeURIComponent(segment);
  });

  const normalizedSearch = search
    ? search.startsWith("?")
      ? search
      : `?${search}`
    : "";

  return `${trimmedBase}/api/${encoded.join("/")}${normalizedSearch}`;
}
