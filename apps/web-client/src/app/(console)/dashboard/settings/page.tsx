import Link from "next/link";
import type { ReactNode } from "react";
import { BookOpen, Cookie, ExternalLink, KeyRound, ShieldCheck } from "lucide-react";

import { PageHeader } from "@/components/console/page-header";
import { StatusBadge } from "@/components/console/status-badge";
import { SignOutButton } from "@/components/console/sign-out-button";
import { getSession, getCredential } from "@/lib/api/server";
import { listCustomers, listPlans } from "@/lib/api/queries";

export const metadata = { title: "Settings" };

/**
 * What this installation is signed in as, and how that is enforced.
 *
 * There is nothing else to configure: every setting the API has comes from
 * its environment (DOCUMENTATION "Configuration"), and this console is a
 * client of it rather than an owner of it. Pretending otherwise would mean
 * inventing a settings endpoint the backend does not have.
 */
export default async function SettingsPage() {
  const [session, credential, customers, plans] = await Promise.all([
    getSession(),
    getCredential(),
    listCustomers(),
    listPlans(),
  ]);

  return (
    <>
      <PageHeader
        title="Settings"
        description="The credential this console is using, and what it is allowed to do."
        actions={<SignOutButton />}
      />

      <div className="grid max-w-4xl gap-6">
        <Section
          icon={<KeyRound className="size-4" aria-hidden />}
          title="Credential"
          description="What the console sends with every request."
        >
          <div className="flex flex-wrap items-center gap-3">
            <StatusBadge tone="brand">
              {session.kind === "jwt" ? "Bearer token" : "API key"}
            </StatusBadge>
            <span className="font-mono text-sm">{session.label}</span>
          </div>

          <dl className="mt-4 grid gap-x-6 gap-y-3 text-sm sm:grid-cols-2">
            <Row term="Stored in" value="httpOnly cookie, this origin only" />
            <Row term="Readable by JavaScript" value="no" />
            <Row term="Lifetime" value="7 days, then sign in again" />
            <Row term="Attached as" value={session.kind === "jwt" ? "Authorization: Bearer" : "X-Api-Key"} />
          </dl>

          <div className="mt-4 flex flex-wrap gap-3">
            <Link
              href="/docs/authentication"
              className="inline-flex items-center gap-1.5 text-sm font-medium text-brand-ink transition-colors hover:underline"
            >
              <BookOpen className="size-4" aria-hidden />
              How credentials work
            </Link>
            <Link
              href="/admin/credentials"
              className="inline-flex items-center gap-1.5 text-sm font-medium text-brand-ink transition-colors hover:underline"
            >
              <ShieldCheck className="size-4" aria-hidden />
              Credential details
            </Link>
          </div>
        </Section>

        <Section
          icon={<ExternalLink className="size-4" aria-hidden />}
          title="API access"
          description="Where the console's own requests go."
        >
          <dl className="grid gap-x-6 gap-y-3 text-sm sm:grid-cols-2">
            <Row term="Base path" value="/api/v1 (same origin)" />
            <Row term="Contract" value="apps/backend-go/api/openapi/openapi.yaml" mono />
            <Row term="CORS" value="not served — the API is not a browser API" />
            <Row term="Mutating requests" value="Idempotency-Key on every create" />
          </dl>

          <p className="mt-4 text-sm leading-6 text-muted-foreground">
            The console calls the API from the server where it can, and through a same-origin
            proxy where it cannot. Either way the browser only ever talks to this origin.
          </p>
        </Section>

        <Section
          icon={<Cookie className="size-4" aria-hidden />}
          title="This installation"
          description="Live counts from the API, so you can tell which environment you are in."
        >
          <dl className="grid gap-x-6 gap-y-3 text-sm sm:grid-cols-3">
            <Row term="Customers" value={String(customers.data.length)} mono />
            <Row term="Packages" value={String(plans.data.length)} mono />
            <Row term="Credential" value={credential?.kind ?? "none"} mono />
          </dl>
        </Section>
      </div>
    </>
  );
}

function Section({
  icon,
  title,
  description,
  children,
}: {
  icon: ReactNode;
  title: string;
  description: string;
  children: ReactNode;
}) {
  return (
    <section className="rounded-xl border border-border bg-card ring-1 ring-foreground/5">
      <div className="border-b border-border px-5 py-4">
        <h2 className="flex items-center gap-2 text-[15px] font-medium">
          <span className="text-brand">{icon}</span>
          {title}
        </h2>
        <p className="mt-0.5 text-[13px] text-muted-foreground">{description}</p>
      </div>
      <div className="px-5 py-4">{children}</div>
    </section>
  );
}

function Row({ term, value, mono }: { term: string; value: string; mono?: boolean }) {
  return (
    <div>
      <dt className="font-mono text-[11px] tracking-[0.12em] text-muted-foreground uppercase">
        {term}
      </dt>
      <dd className={`mt-0.5 ${mono ? "font-mono text-[13px]" : ""} break-words text-foreground`}>
        {value}
      </dd>
    </div>
  );
}
