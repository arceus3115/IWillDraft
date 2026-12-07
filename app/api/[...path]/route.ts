import { buildUpstreamUrl, DEFAULT_BACKEND_URL } from "@/lib/proxy";

export const dynamic = "force-dynamic";

type RouteContext = {
  params: Promise<{ path: string[] }>;
};

async function forwardRequest(request: Request, context: RouteContext): Promise<Response> {
  const { path } = await context.params;
  const backendBase = process.env.IWILLDRAFT_API_URL ?? DEFAULT_BACKEND_URL;
  const incomingUrl = new URL(request.url);

  let upstreamUrl: string;
  try {
    upstreamUrl = buildUpstreamUrl(backendBase, path, incomingUrl.search);
  } catch (err) {
    const message = err instanceof Error ? err.message : "Invalid API path";
    return Response.json(
      { error: { code: "INVALID_ARGUMENT", message } },
      { status: 400 },
    );
  }

  const headers = new Headers();
  const contentType = request.headers.get("content-type");
  if (contentType) {
    headers.set("Content-Type", contentType);
  }
  headers.set("Accept", "application/json");

  const init: RequestInit = {
    method: request.method,
    headers,
    cache: "no-store",
  };
  if (request.method !== "GET" && request.method !== "HEAD") {
    init.body = await request.text();
  }

  try {
    const upstream = await fetch(upstreamUrl, init);
    const body = await upstream.text();
    const respHeaders = new Headers();
    const upstreamContentType = upstream.headers.get("content-type");
    respHeaders.set("Content-Type", upstreamContentType ?? "application/json; charset=utf-8");
    return new Response(body, {
      status: upstream.status,
      headers: respHeaders,
    });
  } catch (err) {
    const message =
      err instanceof Error ? err.message : "Unable to reach Go analytics backend";
    return Response.json(
      {
        error: {
          code: "UPSTREAM_UNAVAILABLE",
          message: `Go backend unavailable (${backendBase}): ${message}`,
        },
      },
      { status: 503 },
    );
  }
}

export async function GET(request: Request, context: RouteContext): Promise<Response> {
  return forwardRequest(request, context);
}

export async function POST(request: Request, context: RouteContext): Promise<Response> {
  return forwardRequest(request, context);
}
