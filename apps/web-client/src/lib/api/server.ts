import { cookies } from "next/headers";
import { redirect } from "next/navigation";

import {
  authorisationHeaders,
  describeCredential,
  parseCredential,
  serialiseCredential,
  CREDENTIAL_COOKIE,
  type Credential,
  type Session,
} from "./session";
import { ApiError, toApiError } from "./errors";

/**
 * Server-side access to the Go API.
 *
 * Server components call the backend directly rather than through the
 * same-origin proxy: there is no reason to pay for a second HTTP hop when
 * the process already holds the credential, and it keeps a page's data
 * fetching on the server where it belongs.
 *
 * `src/lib/api/client.ts` is the browser-side counterpart; between them they
 * present one call shape, so a page does not care which side it runs on.
 */

const BASE = process.env.PAYCORE_API_URL ?? "http://localhost:8090";

/** Where the Go API answers, without `/api/v1`. */
export const API_BASE = BASE;

export { ApiError };

export async function getCredential(): Promise<Credential | null> {
  const jar = await cookies();
  return parseCredential(jar.get(CREDENTIAL_COOKIE)?.value);
}

export async function getSession(): Promise<Session> {
  const credential = await getCredential();
  if (!credential) return { authenticated: false };
  return { authenticated: true, kind: credential.kind, label: describeCredential(credential) };
}

/**
 * The console's gate.
 *
 * The cookie is only ever written after the credential has been proven
 * against the API, so presence is a good enough check to render with — but a
 * key can be revoked or expire, so one cheap call confirms it and only a
 * rejection signs the user out. An unreachable API does not: bouncing
 * someone to sign-in because the backend restarted would be worse than
 * letting the page say what actually happened.
 */
export async function requireSession(): Promise<Session> {
  const session = await getSession();
  if (!session.authenticated) redirect("/sign-in");

  try {
    await apiGet("/api/v1/customers?limit=1");
  } catch (error) {
    if (error instanceof ApiError && error.isUnauthorised) {
      await clearCredential();
      redirect("/sign-in");
    }
  }

  return session;
}

/**
 * A request the server makes on the user's behalf. Returns the parsed body
 * and throws an ApiError carrying the backend's own message otherwise — the
 * API is specific about what went wrong, and swallowing that is how useful
 * errors become "Something went wrong."
 */
export async function apiFetch<T>(
  path: string,
  init: RequestInit & { credential?: Credential | null } = {},
): Promise<T> {
  const credential = init.credential === undefined ? await getCredential() : init.credential;
  const headers = new Headers(init.headers);

  if (credential) {
    for (const [name, value] of Object.entries(authorisationHeaders(credential))) {
      headers.set(name, value);
    }
  }
  if (init.body && !headers.has("Content-Type")) headers.set("Content-Type", "application/json");

  const response = await fetch(`${BASE}${path}`, {
    ...init,
    headers,
    cache: "no-store",
  });

  if (!response.ok) throw await toApiError(response);

  const text = await response.text();
  if (!text) return undefined as T;
  return JSON.parse(text) as T;
}

export async function apiGet<T>(path: string): Promise<T> {
  return apiFetch<T>(path);
}

export async function apiPost<T>(path: string, body?: unknown, idempotencyKey?: string): Promise<T> {
  return apiFetch<T>(path, {
    method: "POST",
    body: body === undefined ? undefined : JSON.stringify(body),
    headers: idempotencyKey ? { "Idempotency-Key": idempotencyKey } : undefined,
  });
}

/** Server-side session write, used by the sign-in route handler. */
export async function storeCredential(credential: Credential): Promise<void> {
  const jar = await cookies();
  jar.set({
    name: CREDENTIAL_COOKIE,
    value: serialiseCredential(credential),
    httpOnly: true,
    sameSite: "lax",
    secure: process.env.NODE_ENV === "production",
    path: "/",
    maxAge: 60 * 60 * 24 * 7,
  });
}

export async function clearCredential(): Promise<void> {
  const jar = await cookies();
  jar.delete(CREDENTIAL_COOKIE);
}
