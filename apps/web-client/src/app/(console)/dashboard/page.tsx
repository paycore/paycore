import Link from "next/link";
import type { ReactNode } from "react";
import { ArrowRight, CreditCard, Package, RefreshCw, TriangleAlert, UserPlus } from "lucide-react";

import { PageHeader } from "@/components/console/page-header";
import { MetricTile } from "@/components/console/metric-tile";
import { StatusBadge } from "@/components/console/status-badge";
import { EmptyState } from "@/components/console/states";
import { VolumeChart } from "@/components/console/volume-chart";
import { Button } from "@/components/ui/button";
import { loadOverview } from "@/lib/api/queries";
import { formatMoney, formatRelative, paymentStatus, subscriptionStatus } from "@/lib/format";

export const metadata = { title: "Overview" };

/**
 * The overview answers three questions and no more: is money coming in, is
 * anything broken, and what just happened. Everything it shows is computed
 * from endpoints the API already exposes — the aggregation lives in
 * `lib/api/queries.ts`, not in a second source of truth.
 */
export default async function DashboardPage() {
  const { overview, plans, recentPayments, recentSubscriptions, recentCustomers } =
    await loadOverview();

  const attention = recentSubscriptions.filter((subscription) =>
    ["INCOMPLETE", "PAST_DUE", "UNPAID"].includes(subscription.status),
  );

  return (
    <>
      <PageHeader
        title="Overview"
        description="What the platform collected, what it owes you next, and where it needs a decision."
        actions={
          <>
            <Button asChild variant="outline">
              <Link href="/dashboard/plans/new">
                <Package className="size-4" aria-hidden />
                New package
              </Link>
            </Button>
            <Button asChild>
              <Link href="/onboarding">
                <UserPlus className="size-4" aria-hidden />
                Onboard a customer
              </Link>
            </Button>
          </>
        }
      />

      <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
        <MetricTile
          label="Collected"
          value={formatMoney(overview.collectedMinor)}
          detail={`${overview.collectedCount} settled payments`}
        />
        <MetricTile
          label="Monthly recurring"
          value={formatMoney(overview.monthlyRecurringMinor)}
          detail={`${overview.activeSubscriptions} active subscriptions`}
          tone="brand"
        />
        <MetricTile
          label="Customers"
          value={overview.customers}
          detail={`${overview.trialing} still in a trial`}
        />
        <MetricTile
          label="Needs attention"
          value={overview.needsAttention}
          detail={
            overview.needsAttention === 0
              ? "nothing is waiting on you"
              : "incomplete or past due"
          }
          tone={overview.needsAttention > 0 ? "warning" : "neutral"}
          href={overview.needsAttention > 0 ? "/dashboard/subscriptions" : undefined}
        />
      </div>

      <div className="mt-6 grid gap-6 xl:grid-cols-[minmax(0,1.35fr)_minmax(0,1fr)]">
        <section className="rounded-xl border border-border bg-card ring-1 ring-foreground/5">
          <div className="flex flex-wrap items-start justify-between gap-3 border-b border-border px-4 py-3.5">
            <div>
              <h2 className="text-[15px] font-medium">Collected, last 14 days</h2>
              <p className="mt-0.5 text-[13px] text-muted-foreground">
                Settled payments only, in ZMW minor units.
              </p>
            </div>
            <div className="text-right">
              <p className="text-[15px] font-semibold tabular-nums">
                {formatMoney(overview.dueSoonMinor)}
              </p>
              <p className="text-[13px] text-muted-foreground">
                due in 30 days ({overview.dueSoonCount})
              </p>
            </div>
          </div>
          <div className="px-4 py-5">
            <VolumeChart points={overview.volume} />
          </div>
        </section>

        <section className="rounded-xl border border-border bg-card ring-1 ring-foreground/5">
          <div className="flex items-center justify-between border-b border-border px-4 py-3.5">
            <h2 className="text-[15px] font-medium">Needs a decision</h2>
            <Link
              href="/dashboard/subscriptions"
              className="inline-flex items-center gap-1 text-[13px] text-muted-foreground transition-colors hover:text-brand-ink"
            >
              All subscriptions
              <ArrowRight className="size-3.5" aria-hidden />
            </Link>
          </div>

          {attention.length === 0 ? (
            <EmptyState
              icon={<RefreshCw className="size-5" aria-hidden />}
              title="Nothing outstanding"
              description="Every subscription is active, trialing or already closed. New problems appear here as soon as the provider reports one."
            />
          ) : (
            <ul className="divide-y divide-border">
              {attention.map((subscription) => {
                const appearance = subscriptionStatus(subscription.status);
                return (
                  <li key={subscription.id}>
                    <Link
                      href={`/dashboard/customers/${subscription.customer_id}`}
                      className="flex items-center justify-between gap-3 px-4 py-3 transition-colors hover:bg-paper"
                    >
                      <span className="min-w-0">
                        <span className="block truncate font-mono text-[13px]">
                          {subscription.id.slice(0, 18)}…
                        </span>
                        <span className="text-[13px] text-muted-foreground">
                          {appearance.hint}
                        </span>
                      </span>
                      <StatusBadge tone={appearance.tone} hint={appearance.hint}>
                        {appearance.label}
                      </StatusBadge>
                    </Link>
                  </li>
                );
              })}
            </ul>
          )}
        </section>
      </div>

      <div className="mt-6 grid gap-6 lg:grid-cols-2">
        <RecentPanel
          title="Recent payments"
          href="/dashboard/payments"
          icon={<CreditCard className="size-4" aria-hidden />}
          empty={recentPayments.length === 0}
          emptyTitle="No payments yet"
          emptyDescription="A payment appears as soon as a subscription is created or you send a one-off charge."
        >
          {recentPayments.map((payment) => {
            const appearance = paymentStatus(payment.status);
            return (
              <li key={payment.id} className="flex items-center justify-between gap-3 px-4 py-3">
                <span className="min-w-0">
                  <span className="block truncate text-[15px] font-medium">
                    {payment.description ?? payment.id}
                  </span>
                  <span className="font-mono text-xs text-muted-foreground">
                    {formatRelative(payment.created_at)}
                    {payment.attempt_count > 1 ? ` · ${payment.attempt_count} attempts` : ""}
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
        </RecentPanel>

        <RecentPanel
          title="Recent activity"
          href="/dashboard/customers"
          icon={<TriangleAlert className="size-4" aria-hidden />}
          empty={recentCustomers.length === 0}
          emptyTitle="Nothing has happened yet"
          emptyDescription="Customers and subscriptions you create will show up here in the order they happened."
        >
          {recentCustomers.map((customer) => (
            <li key={customer.id}>
              <Link
                href={`/dashboard/customers/${customer.id}`}
                className="flex items-center justify-between gap-3 px-4 py-3 transition-colors hover:bg-paper"
              >
                <span className="min-w-0">
                  <span className="block truncate text-[15px] font-medium">
                    {customer.email ?? customer.external_user_id}
                  </span>
                  <span className="font-mono text-xs text-muted-foreground">
                    {customer.id} · {formatRelative(customer.created_at)}
                  </span>
                </span>
                <span className="font-mono text-xs text-muted-foreground">
                  {plans.length} packages
                </span>
              </Link>
            </li>
          ))}
        </RecentPanel>
      </div>
    </>
  );
}

function RecentPanel({
  title,
  href,
  icon,
  empty,
  emptyTitle,
  emptyDescription,
  children,
}: {
  title: string;
  href: string;
  icon: ReactNode;
  empty: boolean;
  emptyTitle: string;
  emptyDescription: string;
  children: ReactNode;
}) {
  return (
    <section className="rounded-xl border border-border bg-card ring-1 ring-foreground/5">
      <div className="flex items-center justify-between border-b border-border px-4 py-3.5">
        <h2 className="flex items-center gap-2 text-[15px] font-medium">
          {icon}
          {title}
        </h2>
        <Link
          href={href}
          className="inline-flex items-center gap-1 text-[13px] text-muted-foreground transition-colors hover:text-brand-ink"
        >
          View all
          <ArrowRight className="size-3.5" aria-hidden />
        </Link>
      </div>
      {empty ? (
        <EmptyState title={emptyTitle} description={emptyDescription} />
      ) : (
        <ul className="divide-y divide-border">{children}</ul>
      )}
    </section>
  );
}
