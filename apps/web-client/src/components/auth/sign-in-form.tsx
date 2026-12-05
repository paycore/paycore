"use client";

import { useState } from "react";
import { useRouter, useSearchParams } from "next/navigation";
import { ArrowRight, Loader2 } from "lucide-react";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";

import { Button } from "@/components/ui/button";
import {
  CredentialField,
  credentialSchema,
  type CredentialForm,
} from "@/components/auth/credential-field";
import type { CredentialKind } from "@/lib/api/session";

/**
 * Signing in proves a credential against the API rather than against an
 * account, so this form has exactly one job: get what you paste to the
 * service and let it decide.
 *
 * `next` preserves where you were headed when the guard bounced you, so a
 * deep link into the console round-trips through here and back out again.
 */
export function SignInForm() {
  const router = useRouter();
  const searchParams = useSearchParams();
  const [kind, setKind] = useState<CredentialKind>("api_key");
  const [submitting, setSubmitting] = useState(false);

  const next = searchParams.get("next");
  const destination = next && next.startsWith("/") ? next : "/dashboard";

  const {
    register,
    handleSubmit,
    setError,
    setValue,
    formState: { errors },
  } = useForm<CredentialForm>({
    resolver: zodResolver(credentialSchema),
    defaultValues: { credential: "" },
  });

  async function submit(values: CredentialForm) {
    setSubmitting(true);
    setError("root", { message: "" });

    try {
      const response = await fetch("/api/session", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ credential: values.credential, kind }),
      });

      if (!response.ok) {
        const body = (await response.json().catch(() => null)) as
          | { error?: { message?: string } }
          | null;
        setError("root", {
          message: body?.error?.message ?? "That credential was rejected.",
        });
        return;
      }

      router.push(destination);
      router.refresh();
    } catch {
      setError("root", { message: "The sign-in request did not reach the server." });
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <form onSubmit={handleSubmit(submit)} noValidate className="flex flex-col gap-6">
      <CredentialField
        kind={kind}
        onKindChange={setKind}
        registration={register("credential")}
        error={errors.credential?.message}
        autoFocus
      />

      {errors.root?.message ? (
        <p role="alert" className="rounded-lg border border-danger-border bg-danger-wash px-3 py-2.5 text-sm text-destructive">
          {errors.root.message}
        </p>
      ) : null}

      <Button type="submit" size="lg" disabled={submitting} className="h-11 w-full text-[15px]">
        {submitting ? <Loader2 className="size-4 animate-spin" aria-hidden /> : null}
        {submitting ? "Checking…" : "Sign in"}
        {!submitting ? <ArrowRight className="size-4" aria-hidden /> : null}
      </Button>

      {process.env.NODE_ENV === "development" ? (
        <div className="rounded-lg border border-border bg-paper px-3.5 py-3">
          <p className="text-sm text-muted-foreground">
            Local development ships a key in <code className="font-mono text-[13px]">.env</code>.
          </p>
          <Button
            type="button"
            variant="outline"
            size="sm"
            className="mt-2.5"
            onClick={() => {
              setKind("api_key");
              setValue("credential", "paycore-dev-key", { shouldValidate: true });
            }}
          >
            Use the development key
          </Button>
        </div>
      ) : null}
    </form>
  );
}
