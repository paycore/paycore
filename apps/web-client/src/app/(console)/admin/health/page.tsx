import Link from "next/link";
import { ArrowLeft, RefreshCw } from "lucide-react";

import { PageHeader } from "@/components/console/page-header";
import { SystemStatusPanel } from "@/components/console/system-status-panel";
import { RefreshStatusButton } from "@/components/console/refresh-status-button";
import { EmptyState } from "@/components/console/states";
import { readSystemStatus } from "@/lib/system-status";
import { listAllPayments } from "@/lib/api/queries";
import { countRetriesDueWithin } from "@/lib/format";

export const metadata = { title: "Health" };
export const dynamic = "force-dynamic";

/**
 * The same panel as the admin overview, plus what only makes sense when you
 * came here to diagnose something: the raw checks, and the backlog that
 * would be the symptom if something were wrong.
 */
export default async function HealthPage() {
  const [status, payments] = await Promise.all([readSystemStatus(), listAllPayments()]);

  const retries = payments.filter((payment) => payment.next_retry_at);
  const stuck = payments.filter((payment) => payment.status === "PROCESSING");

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
        title="Health"
        description="What the API checks before it will serve, and what the worker has queued behind it."
        actions={<RefreshStatusButton />}
      />

      <div className="grid gap-6">
        <SystemStatusPanel />

        <div className="grid gap-6 lg:grid-cols-2">
          <section className="rounded-xl border border-border bg-card ring-1 ring-foreground/5">
            <div className="border-b border-border px-4 py-3.5">
              <h2 className="text-[15px] font-medium">Readiness, raw</h2>
              <p className="mt-0.5 text-[13px] text-muted-foreground">
                <code className="font-mono text-[12px]">GET /readyz</code>, unedited.
              </p>
            </div>

            {status.readiness ? (
              <ul className="divide-y divide-border">
                {Object.entries(status.readiness.checks).map(([name, state]) => (
                  <li key={name} className="flex items-center justify-between gap-4 px-4 py-3">
                    <span className="font-mono text-[13px]">{name}</span>
                    <span
                      className={`font-mono text-[13px] ${
                        state === "ok" ? "text-success" : "text-destructive"
                      }`}
                    >
                      {state}
                    </span>
                  </li>
                ))}
              </ul>
            ) : (
              <EmptyState
                title="The API did not answer"
                description="readyz returned nothing. If healthz is also failing the process is not running; if only readyz fails, a dependency is down."
              />
            )}
          </section>

          <section className="rounded-xl border border-border bg-card ring-1 ring-foreground/5">
            <div className="border-b border-border px-4 py-3.5">
              <h2 className="text-[15px] font-medium">Work in flight</h2>
              <p className="mt-0.5 text-[13px] text-muted-foreground">
                What the worker has outstanding right now.
              </p>
            </div>

            <ul className="divide-y divide-border">
              <Count
                label="Payments waiting on a retry"
                value={retries.length}
                detail="transient failures with next_retry_at set"
              />
              <Count
                label="Payments with no answer"
                value={stuck.length}
                detail="PROCESSING — reconciliation will find these"
              />
              <Count
                label="Retries due in the next hour"
                value={countRetriesDueWithin(retries, 3_600_000)}
                detail="across every customer"
              />
            </ul>
          </section>
        </div>

        <p className="text-sm leading-6 text-muted-foreground">
          <RefreshCw className="mr-1.5 inline size-4" aria-hidden />
          This page is rendered per request and is never cached, so a green tick here means the
          API answered now — not at the last deploy.
        </p>
      </div>
    </>
  );
}

function Count({ label, value, detail }: { label: string; value: number; detail: string }) {
  return (
    <li className="flex items-center justify-between gap-4 px-4 py-3.5">
      <span>
        <span className="block text-[15px] font-medium">{label}</span>
        <span className="block text-[13px] text-muted-foreground">{detail}</span>
      </span>
      <span
        className={`font-mono text-xl tabular-nums ${value > 0 ? "text-warning" : "text-muted-foreground"}`}
      >
        {value}
      </span>
    </li>
  );
}
