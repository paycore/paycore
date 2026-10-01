"use client";

import { useState } from "react";
import { Eye, EyeOff, KeyRound, ShieldCheck } from "lucide-react";
import type { UseFormRegisterReturn } from "react-hook-form";
import { z } from "zod";

import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Tabs, TabsList, TabsTrigger } from "@/components/ui/tabs";

import type { CredentialKind } from "@/lib/api/session";

/**
 * The credential input, shared by sign-in and the first step of onboarding.
 *
 * paycore accepts exactly two things — an `X-Api-Key` value or a bearer
 * token — and which one you hold is not something we can guess, so it is a
 * choice rather than a guess. Validation of the value itself belongs to the
 * API: a key is a SHA-256 digest in config, and only the service can say
 * whether what you pasted matches.
 */

export const credentialSchema = z.object({
  credential: z
    .string()
    .trim()
    .min(1, "Paste your API key or bearer token.")
    .max(4096, "That is longer than any credential should be."),
});

export type CredentialForm = z.infer<typeof credentialSchema>;

export function CredentialField({
  kind,
  onKindChange,
  registration,
  error,
  autoFocus = false,
}: {
  kind: CredentialKind;
  onKindChange: (kind: CredentialKind) => void;
  /** From `register("credential")`, so the field is wired to its form. */
  registration: UseFormRegisterReturn;
  error?: string;
  autoFocus?: boolean;
}) {
  const [revealed, setRevealed] = useState(false);

  return (
    <div className="flex flex-col gap-3">
      <div className="flex flex-col gap-2">
        <Label htmlFor="credential" className="text-sm font-medium">
          Credential
        </Label>
        <Tabs value={kind} onValueChange={(value) => onKindChange(value as CredentialKind)}>
          <TabsList className="w-full">
            <TabsTrigger value="api_key" className="gap-1.5">
              <KeyRound className="size-3.5" aria-hidden />
              API key
            </TabsTrigger>
            <TabsTrigger value="jwt" className="gap-1.5">
              <ShieldCheck className="size-3.5" aria-hidden />
              Bearer token
            </TabsTrigger>
          </TabsList>
        </Tabs>
      </div>

      <div className="relative">
        <Input
          id="credential"
          type={revealed ? "text" : "password"}
          autoComplete="off"
          spellCheck={false}
          autoFocus={autoFocus}
          aria-invalid={error ? true : undefined}
          aria-describedby={error ? "credential-error" : "credential-help"}
          className="pr-10 font-mono text-[13px]"
          placeholder={kind === "jwt" ? "eyJhbGciOiJSUzI1NiIsInR5cCI6…" : "paycore-dev-key"}
          {...registration}
        />
        <button
          type="button"
          onClick={() => setRevealed((value) => !value)}
          aria-pressed={revealed}
          className="absolute top-1/2 right-1.5 grid size-7 -translate-y-1/2 place-items-center rounded-md text-muted-foreground transition-colors hover:text-foreground focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none"
        >
          {revealed ? <EyeOff className="size-4" aria-hidden /> : <Eye className="size-4" aria-hidden />}
          <span className="sr-only">{revealed ? "Hide" : "Show"} credential</span>
        </button>
      </div>

      {error ? (
        <p id="credential-error" role="alert" className="text-sm text-destructive">
          {error}
        </p>
      ) : (
        <p id="credential-help" className="text-sm text-muted-foreground">
          It is stored in an httpOnly cookie on this origin and attached to every request the
          console makes. It never reaches the browser&rsquo;s JavaScript.
        </p>
      )}
    </div>
  );
}
