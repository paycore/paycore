import type { NextRequest } from "next/server";

import {
  apiFetch,
  clearCredential,
  getSession,
  storeCredential,
} from "@/lib/api/server";
import { describeCredential, type Credential } from "@/lib/api/session";

/**
 * Sign in, sign out, and answer "who am I".
 *
 * There is no account to create: a credential is validated by using it. The
 * backend either accepts it or returns 401, which is the same check every
 * integration performs. Nothing is stored server-side beyond the cookie.
 */

export async function GET() {
  return Response.json(await getSession());
}

export async function POST(request: NextRequest) {
  let payload: { credential?: unknown; kind?: unknown };

  try {
    payload = (await request.json()) as typeof payload;
  } catch {
    return invalid("Expected a JSON body.");
  }

  const raw = typeof payload.credential === "string" ? payload.credential.trim() : "";
  if (!raw) return invalid("Enter an API key or a bearer token.");

  const kind = payload.kind === "jwt" ? "jwt" : "api_key";
  const credential: Credential = { kind, value: raw };

  // Prove it works before installing it, so a typo surfaces here rather than
  // as a 401 on the first page that happens to call the API.
  try {
    await apiFetch("/api/v1/customers?limit=1", { credential });
  } catch (error) {
    const message = error instanceof Error ? error.message : "The API rejected this credential.";
    return Response.json({ error: { message } }, { status: 401 });
  }

  await storeCredential(credential);
  return Response.json({ authenticated: true, kind, label: describeCredential(credential) });
}

export async function DELETE() {
  await clearCredential();
  return Response.json({ authenticated: false });
}

function invalid(message: string) {
  return Response.json({ error: { message } }, { status: 400 });
}
