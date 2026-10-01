/**
 * The credential the console is signed in with.
 *
 * paycore has no session table and no passwords — DOCUMENTATION section 5.1
 * is explicit that this service verifies credentials rather than issuing
 * them. So "signing in" here means exactly what an integration does: you
 * supply a credential, and every call carries it.
 *
 * It lives in one httpOnly cookie so it never reaches `window`, never shows
 * up in a bundle, and cannot be read by a script injected into the page. The
 * same-origin proxy at /api/v1 attaches it on the way out.
 *
 * The value is prefixed so the shape survives a round trip through a cookie
 * jar without ambiguity:
 *
 *   key:<raw>     an X-Api-Key value
 *   jwt:<token>   a bearer token, subject to JWT_ISSUER/JWT_AUDIENCE/PUBLIC_KEY
 */

export const CREDENTIAL_COOKIE = "paycore_credential";

export type CredentialKind = "api_key" | "jwt";

export interface Credential {
  kind: CredentialKind;
  /** The raw secret. Never leaves the server. */
  value: string;
}

export interface Session {
  authenticated: boolean;
  kind?: CredentialKind;
  /** A safe-to-display short form, e.g. `key ···· 4499`. */
  label?: string;
}

export function serialiseCredential(credential: Credential): string {
  return `${credential.kind === "jwt" ? "jwt" : "key"}:${credential.value}`;
}

export function parseCredential(raw: string | undefined): Credential | null {
  if (!raw) return null;

  const separator = raw.indexOf(":");
  if (separator === -1) {
    return raw ? { kind: "api_key", value: raw } : null;
  }

  const prefix = raw.slice(0, separator);
  const value = raw.slice(separator + 1);
  if (!value) return null;

  if (prefix === "jwt") return { kind: "jwt", value };
  if (prefix === "key") return { kind: "api_key", value };
  // A cookie written by something else: treat it as an API key rather than
  // refusing to work over a prefix we did not choose.
  return { kind: "api_key", value: raw };
}

/**
 * How much of a secret is safe to show back to the person holding it.
 *
 * Enough to tell two credentials apart, not enough to be useful to anyone
 * who only saw the screen.
 */
export function describeCredential(credential: Credential): string {
  if (credential.kind === "jwt") {
    const claim = decodeJwtClaim(credential.value, "sub") ?? decodeJwtClaim(credential.value, "iss");
    if (claim) return `jwt ···· ${claim}`.slice(0, 48);
    return "jwt ···· bearer";
  }

  const value = credential.value;
  if (value.length <= 8) return `key ···· ${value.slice(-2)}`;
  // Enough of each end to tell two keys apart, and no more than that.
  return `key ${value.slice(0, 4)}…${value.slice(-4)}`;
}

export function authorisationHeaders(credential: Credential): Record<string, string> {
  return credential.kind === "jwt"
    ? { Authorization: `Bearer ${credential.value}` }
    : { "X-Api-Key": credential.value };
}

/** Reads the `sub`/`iss` claim without pulling in a JWT library. */
function decodeJwtClaim(token: string, claim: string): string | null {
  const parts = token.split(".");
  if (parts.length < 2) return null;

  try {
    const payload = JSON.parse(
      Buffer.from(parts[1].replace(/-/g, "+").replace(/_/g, "/"), "base64").toString("utf8"),
    ) as Record<string, unknown>;
    const value = payload[claim];
    return typeof value === "string" ? value : null;
  } catch {
    return null;
  }
}
