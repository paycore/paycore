import Link from "next/link";
import { ArrowLeft, BookOpen, KeyRound, ShieldCheck } from "lucide-react";

import { PageHeader } from "@/components/console/page-header";
import { StatusBadge } from "@/components/console/status-badge";
import { SignOutButton } from "@/components/console/sign-out-button";
import { getSession, getCredential } from "@/lib/api/server";
import { CodeBlock, Prose } from "@/components/docs/code-block";

export const metadata = { title: "Credentials" };

/**
 * What the console is signed in with, and how credentials work generally.
 *
 * It cannot list the keys the API holds: there is no endpoint for that, and
 * the configuration is a SHA-256 digest in the service's environment, not a
 * record anyone can read back. So this page explains the model and shows
 * this session's own credential — the parts that are actually knowable.
 */
export default async function CredentialsPage() {
  const [session, credential] = await Promise.all([getSession(), getCredential()]);

  return (
    <>
      <Link
        href="/admin"
        className="mb-4 inline-flex items-center gap-1.5 text-sm text-muted-foreground transition-colors hover:text-foreground"
      >
        <ArrowLeft className="size-4" aria-hidden />
        Admin
      </Link>

      <PageHeader
        title="Credentials"
        description="What this session is holding, and how the API decides whether to accept it."
        actions={<SignOutButton />}
      />

      <div className="grid max-w-4xl gap-6">
        <section className="rounded-xl border border-border bg-card ring-1 ring-foreground/5">
          <div className="border-b border-border px-5 py-4">
            <h2 className="flex items-center gap-2 text-[15px] font-medium">
              <KeyRound className="size-4 text-brand" aria-hidden />
              This session
            </h2>
          </div>

          <div className="flex flex-col gap-4 px-5 py-4">
            <div className="flex flex-wrap items-center gap-3">
              <StatusBadge tone="brand">
                {session.kind === "jwt" ? "Bearer token" : "API key"}
              </StatusBadge>
              <span className="font-mono text-sm">{session.label}</span>
            </div>

            <p className="text-sm leading-6 text-muted-foreground">
              {credential?.kind === "jwt"
                ? "The token is verified against JWT_ISSUER, JWT_AUDIENCE and JWT_PUBLIC_KEY. Its `sub` claim becomes the principal and its `scope` claim becomes the permissions."
                : "The value is compared against the SHA-256 digests in API_KEYS. It grants every scope — the scope machinery exists for bearer tokens, but a key is not restricted to a subset yet."}
            </p>

            <dl className="grid gap-x-6 gap-y-3 text-sm sm:grid-cols-2">
              <Row term="Held in" value="httpOnly cookie on this origin" />
              <Row term="Sent as" value={session.kind === "jwt" ? "Authorization: Bearer" : "X-Api-Key"} />
              <Row term="Visible to page JavaScript" value="no" />
              <Row term="Server-side copy" value="none — the cookie is the only copy" />
            </dl>
          </div>
        </section>

        <section className="rounded-xl border border-border bg-card ring-1 ring-foreground/5">
          <div className="border-b border-border px-5 py-4">
            <h2 className="flex items-center gap-2 text-[15px] font-medium">
              <ShieldCheck className="size-4 text-brand" aria-hidden />
              The model
            </h2>
          </div>

          <div className="px-5 py-5">
            <Prose>
              <p>
                paycore verifies credentials; it does not issue them. There is no sign-up, no
                password and no session table behind this API, which is why the console asks you to
                bring a credential rather than creating an account for you.
              </p>
            </Prose>

            <div className="mt-4 grid gap-4 sm:grid-cols-2">
              <Card
                title="Minting an API key"
                steps={[
                  "Generate a random secret.",
                  "Hash it: printf 'your-key' | shasum -a 256",
                  "Put the digest in API_KEYS as name=digest.",
                  "Send the raw value as X-Api-Key.",
                ]}
              />
              <Card
                title="What a credential can do"
                steps={[
                  "API key — every scope; full access.",
                  "Bearer token — limited by its `scope` claim.",
                  "Neither can be scoped to a subset of resources yet.",
                  "Rotating a key means adding a digest and dropping the old one.",
                ]}
              />
            </div>

            <div className="mt-5 flex flex-wrap gap-3">
              <Link
                href="/docs/authentication"
                className="inline-flex items-center gap-1.5 text-sm font-medium text-brand-ink hover:underline"
              >
                <BookOpen className="size-4" aria-hidden />
                Authentication in the docs
              </Link>
              <Link
                href="/docs/idempotency"
                className="inline-flex items-center gap-1.5 text-sm font-medium text-brand-ink hover:underline"
              >
                <BookOpen className="size-4" aria-hidden />
                Idempotency
              </Link>
            </div>
          </div>
        </section>

        <section className="rounded-xl border border-border bg-card ring-1 ring-foreground/5">
          <div className="border-b border-border px-5 py-4">
            <h2 className="flex items-center gap-2 text-[15px] font-medium">
              <BookOpen className="size-4 text-brand" aria-hidden />
              Seeing it for yourself
            </h2>
          </div>
          <div className="px-5 py-5">
            <Prose>
              <p>
                The console is not special: the credential it holds is the one an integration
                would send. Point the same header at the API and you get the same answer.
              </p>
            </Prose>
            <CodeBlock
              label="terminal"
              className="mt-4"
              code={`curl -s ${process.env.NODE_ENV === "development" ? "localhost:8090" : "your-api"}/api/v1/customers \\\n  -H 'X-Api-Key: <your key>' \\\n  -H 'Content-Type: application/json'

# 401 means the credential was rejected; 403 means it was accepted
# but is not permitted to do that.`}
            />
          </div>
        </section>
      </div>
    </>
  );
}

function Row({ term, value }: { term: string; value: string }) {
  return (
    <div>
      <dt className="font-mono text-[11px] tracking-[0.12em] text-muted-foreground uppercase">
        {term}
      </dt>
      <dd className="mt-0.5 break-words text-foreground">{value}</dd>
    </div>
  );
}

function Card({ title, steps }: { title: string; steps: string[] }) {
  return (
    <div className="rounded-lg border border-border bg-paper px-4 py-3.5">
      <p className="font-mono text-[11px] tracking-[0.14em] text-muted-foreground uppercase">
        {title}
      </p>
      <ol className="mt-2 flex list-decimal flex-col gap-1.5 pl-4 text-sm text-foreground/85 marker:font-mono marker:text-muted-foreground">
        {steps.map((step) => (
          <li key={step}>{step}</li>
        ))}
      </ol>
    </div>
  );
}
