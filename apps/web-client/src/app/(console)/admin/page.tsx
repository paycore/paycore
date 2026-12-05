import Link from "next/link";
import { Activity, ArrowRight, KeyRound, Server, TriangleAlert } from "lucide-react";

import { PageHeader } from "@/components/console/page-header";
import { MetricTile } from "@/components/console/metric-tile";
import { StatusBadge } from "@/components/console/status-badge";
import { EmptyState } from "@/components/console/states";
import { SystemStatusPanel } from "@/components/console/system-status-panel";
import { loadOverview } from "@/lib/api/queries";
import { formatMoney, paymentStatus } from "@/lib/format";

export const metadata = { title: "Admin" };
export const dynamic = "force-dynamic";

/**
 * The platform side of the console.
 *
 * Where the dashboard asks "how is the business doing", this asks "how is
 * the system doing" — and it only reports what is actually observable: the
 * API's own readiness, the broker's queue depth, and the aggregate picture
 * across every record it can reach. Nothing here is invented to fill space.
 */
export default async function AdminPage() {
  const { overview, failedPayments: payments } = await loadOverview();

  return (
    <>
      <PageHeader
        title="Admin"
        description="Platform health, what needs a decision, and the credential this console is running on."
        actions={
          <>
            <Link
              href="/admin/health"
              className="inline-flex h-8 items-center gap-1.5 rounded-lg border border-border bg-background px-3 text-sm font-medium transition-colors hover:bg-muted focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none"
            >
              <Activity className="size-4" aria-hidden />
              Health
            </Link>
            <Link
              href="/admin/credentials"
              className="inline-flex h-8 items-center gap-1.5 rounded-lg border border-border bg-background px-3 text-sm font-medium transition-colors hover:bg-muted focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none"
            >
              <KeyRound className="size-4" aria-hidden />
              Credentials
            </Link>
          </>
        }
      />

      <SystemStatusPanel />

      <div className="mt-6 grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
        <MetricTile label="Records" value={overview.customers} detail="customers" />
        <MetricTile
          label="Settled"
          value={formatMoney(overview.collectedMinor)}
          detail={`${overview.collectedCount} payments`}
          tone="brand"
        />
        <MetricTile
          label="Failed payments"
          value={payments.length}
          detail="terminal failures"
          tone={payments.length > 0 ? "danger" : "neutral"}
        />
        <MetricTile
          label="Open subscriptions"
          value={overview.activeSubscriptions + overview.trialing}
          detail={`${overview.needsAttention} need attention`}
          tone={overview.needsAttention > 0 ? "warning" : "neutral"}
        />
      </div>

      <section className="mt-6 rounded-xl border border-border bg-card ring-1 ring-foreground/5">
        <div className="flex items-center justify-between border-b border-border px-4 py-3.5">
          <h2 className="flex items-center gap-2 text-[15px] font-medium">
            <TriangleAlert className="size-4 text-destructive" aria-hidden />
            Failed payments
          </h2>
          <Link
            href="/dashboard/payments"
            className="inline-flex items-center gap-1 text-[13px] text-muted-foreground transition-colors hover:text-brand-ink"
          >
            All payments
            <ArrowRight className="size-3.5" aria-hidden />
          </Link>
        </div>

        {payments.length === 0 ? (
          <EmptyState
            title="No terminal failures"
            description="Nothing has failed permanently. Transient failures stay out of this list while they are still being retried."
          />
        ) : (
          <ul className="divide-y divide-border">
            {payments.map((payment) => {
              const appearance = paymentStatus(payment.status);
              return (
                <li key={payment.id} className="flex items-center justify-between gap-4 px-4 py-3">
                  <span className="min-w-0">
                    <span className="block truncate text-[15px] font-medium">
                      {payment.description ?? payment.id}
                    </span>
                    <span className="block truncate font-mono text-xs text-muted-foreground">
                      {payment.failure_code ?? "no failure code"} ·{" "}
                      {payment.failure_message ?? "no message"}
                    </span>
                  </span>
                  <span className="flex shrink-0 items-center gap-3">
                    <span className="font-mono text-sm tabular-nums">
                      {formatMoney(payment.amount, payment.currency)}
                    </span>
                    <StatusBadge tone={appearance.tone} hint={appearance.hint}>
                      {appearance.label}
                    </StatusBadge>
                  </span>
                </li>
              );
            })}
          </ul>
        )}
      </section>

      <div className="mt-6 flex flex-wrap items-center gap-3 text-sm text-muted-foreground">
        <Server className="size-4" aria-hidden />
        <span>
          Outbox depth, rate-limit configuration and audit history are not exposed by the API, so
          they are not shown here.
        </span>
        <Link href="/docs/console" className="font-medium text-brand-ink hover:underline">
          What the console can and cannot know
        </Link>
      </div>
    </>
  );
}
