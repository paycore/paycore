import { ApiError, toApiError } from "./errors";

/**
 * Browser-side access to the Go API.
 *
 * Everything goes out through the same-origin `/api/v1` proxy, which attaches
 * the credential from its httpOnly cookie. Two reasons that route exists
 * rather than a direct call:
 *
 *   1. The API serves no CORS headers, on purpose — it is a back-office
 *      service and is not meant to be called from a browser. Going through
 *      our own origin means the browser only ever talks to us.
 *   2. The API key never has to be handed to JavaScript, so an injected
 *      script cannot walk off with it.
 *
 * Server components use `./server.ts`, which speaks the same shapes.
 */

export { ApiError };

export async function apiFetch<T>(
  path: string,
  init: RequestInit = {},
): Promise<T> {
  const headers = new Headers(init.headers);
  if (init.body && !headers.has("Content-Type")) headers.set("Content-Type", "application/json");

  const response = await fetch(`/api/v1${path}`, { ...init, headers });
  if (!response.ok) throw await toApiError(response);

  const text = await response.text();
  if (!text) return undefined as T;
  return JSON.parse(text) as T;
}

export function apiGet<T>(path: string, init?: RequestInit): Promise<T> {
  return apiFetch<T>(path, init);
}

export function apiPost<T>(path: string, body?: unknown, idempotencyKey?: string): Promise<T> {
  return apiFetch<T>(path, {
    method: "POST",
    body: body === undefined ? undefined : JSON.stringify(body),
    headers: idempotencyKey ? { "Idempotency-Key": idempotencyKey } : undefined,
  });
}

export function apiPatch<T>(path: string, body: unknown): Promise<T> {
  return apiFetch<T>(path, { method: "PATCH", body: JSON.stringify(body) });
}

/**
 * A key that makes a retry safe.
 *
 * The backend deduplicates on it, so the value only has to be stable for one
 * logical operation — reuse it when retrying, mint a new one when the
 * operation itself changes.
 */
export function newIdempotencyKey(prefix = "console"): string {
  const random =
    typeof crypto !== "undefined" && "randomUUID" in crypto
      ? crypto.randomUUID()
      : Math.random().toString(36).slice(2, 12);
  return `${prefix}-${random}`;
}
