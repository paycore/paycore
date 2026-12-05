import type { NextRequest } from "next/server";

import { API_BASE, getCredential } from "@/lib/api/server";
import { authorisationHeaders } from "@/lib/api/session";
import { ApiError, toApiError } from "@/lib/api/errors";

/**
 * The only way the browser talks to paycore.
 *
 * It exists because the API deliberately serves no CORS headers — it is a
 * back-office service, not a public browser API — and because an API key is
 * a full-capability credential that must never reach `window`. Requests come
 * here, the httpOnly session cookie is swapped for the real credential, and
 * the backend sees an ordinary server-to-server call.
 */

const FORWARDED = ["Idempotency-Key", "X-Correlation-Id", "Accept", "Content-Type"];
const BODYLESS = new Set(["GET", "HEAD", "OPTIONS"]);
/** Hop-by-hop and connection-specific headers are not meaningful on a reply. */
const DROPPED_RESPONSE_HEADERS = ["set-cookie", "transfer-encoding", "connection", "keep-alive"];

async function handle(request: NextRequest, path: string[]): Promise<Response> {
  const credential = await getCredential();

  if (!credential) {
    return Response.json(
      {
        error: {
          type: "unauthorized",
          code: "no_credential",
          message: "No credential is installed. Sign in before calling the API.",
        },
      },
      { status: 401 },
    );
  }

  const headers = new Headers();
  for (const name of FORWARDED) {
    const value = request.headers.get(name);
    if (value) headers.set(name, value);
  }
  for (const [name, value] of Object.entries(authorisationHeaders(credential))) {
    headers.set(name, value);
  }

  // Bodies here are small JSON documents; buffering them keeps the proxy a
  // plain pass-through instead of a streaming hop with its own backpressure.
  const body = BODYLESS.has(request.method) ? undefined : await request.text();
  const target = `${API_BASE}/api/v1/${path.join("/")}${request.nextUrl.search}`;

  let upstream: Response;
  try {
    upstream = await fetch(target, {
      method: request.method,
      headers,
      body,
      redirect: "manual",
    });
  } catch {
    return Response.json(
      {
        error: {
          type: "unavailable",
          code: "api_unreachable",
          message:
            "The paycore API did not answer. Check that it is running and that PAYCORE_API_URL points at it.",
        },
      },
      { status: 502 },
    );
  }

  const responseHeaders = new Headers();
  upstream.headers.forEach((value, name) => {
    if (!DROPPED_RESPONSE_HEADERS.includes(name.toLowerCase())) {
      responseHeaders.set(name, value);
    }
  });

  return new Response(upstream.body, {
    status: upstream.status,
    statusText: upstream.statusText,
    headers: responseHeaders,
  });
}

type Ctx = { params: Promise<{ path: string[] }> };

export async function GET(request: NextRequest, { params }: Ctx) {
  return handle(request, (await params).path);
}
export async function POST(request: NextRequest, { params }: Ctx) {
  return handle(request, (await params).path);
}
export async function PUT(request: NextRequest, { params }: Ctx) {
  return handle(request, (await params).path);
}
export async function PATCH(request: NextRequest, { params }: Ctx) {
  return handle(request, (await params).path);
}
export async function DELETE(request: NextRequest, { params }: Ctx) {
  return handle(request, (await params).path);
}
export async function HEAD(request: NextRequest, { params }: Ctx) {
  return handle(request, (await params).path);
}

/** Kept together so the error mapping cannot drift from the transport. */
export { ApiError, toApiError };
