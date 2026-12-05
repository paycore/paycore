import Link from "next/link";
import { notFound } from "next/navigation";
import { ArrowLeft, Mail, Phone, ShieldAlert } from "lucide-react";

import { PageHeader } from "@/components/console/page-header";
import { StatusBadge } from "@/components/console/status-badge";
import { EmptyState } from "@/components/console/states";
import { SubscriptionActions } from "@/components/console/subscription-actions";
import { CustomerPaymentsTable } from "@/components/console/customer-payments-table";
import {
  getCustomer,
  listCustomerPayments,
  listCustomerSubscriptions,
} from "@/lib/api/queries";
import {
  customerStatus,
  formatDate,
  formatIn,
  subscriptionStatus,
} from "@/lib/format";
import type { Subscription } from "@/lib/api/types";

export async function generateMetadata({ params }: { params: Promise<{ id: string }> }) {
  const { id } = await params;
  return { title: `Customer ${id.slice(0, 12)}…` };
}

export default async function CustomerDetailPage({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id } = await params;

  const customer = await getCustomer(id).catch((error) => {
    if (error && typeof error === "object" && "status" in error && error.status === 404) {
      notFound();
    }
    throw error;
  });

  const [subscriptions, payments] = await Promise.all([
    listCustomerSubscriptions(id),
    listCustomerPayments(id),
  ]);

  return (
    <>
      <Link
        href="/dashboard/customers"
        className="mb-4 inline-flex items-center gap-1.5 text-sm text-muted-foreground transition-colors hover:text-foreground"
      >
        <ArrowLeft className="size-4" aria-hidden />
        Customers
      </Link>

      <PageHeader
        title={customer.email ?? customer.external_user_id}
        description={
          <>
            <span className="font-mono text-[13px]">{customer.id}</span> — created{" "}
            {formatDate(customer.created_at)}
          </>
        }
        meta={
          <>
            <StatusBadge
              tone={customerStatus(customer.status).tone}
              hint={customerStatus(customer.status).hint}
            >
              {customerStatus(customer.status).label}
            </StatusBadge>
            <span className="inline-flex items-center gap-1.5 rounded-full border border-border bg-card px-2.5 py-1 font-mono text-xs text-muted-foreground">
              <ShieldAlert className="size-3.5" aria-hidden />
              {customer.country ?? "??"} · {customer.currency ?? "?"}
            </span>
          </>
        }
      />

      <div className="grid gap-4 sm:grid-cols-3">
        <Detail label="External id" value={customer.external_user_id} />
        <Detail
          label="Email"
          value={customer.email ?? "—"}
          icon={customer.email ? <Mail className="size-3.5" aria-hidden /> : undefined}
        />
        <Detail
          label="Phone"
          value={customer.phone ?? "—"}
          icon={customer.phone ? <Phone className="size-3.5" aria-hidden /> : undefined}
        />
      </div>

      <section className="mt-8">
        <h2 className="mb-3 text-lg font-semibold tracking-[-0.01em]">Subscriptions</h2>
        {subscriptions.data.length === 0 ? (
          <div className="rounded-xl border border-border bg-card">
            <EmptyState
              title="No subscriptions"
              description="This account exists but has not bought anything yet. Create one from the onboarding flow."
              action={
                <Link
                  href="/onboarding"
                  className="inline-flex h-8 items-center rounded-lg bg-primary px-3 text-sm font-medium text-primary-foreground"
                >
                  Start onboarding
                </Link>
              }
            />
          </div>
        ) : (
          <ul className="flex flex-col gap-3">
            {subscriptions.data.map((subscription) => (
              <SubscriptionRow key={subscription.id} subscription={subscription} />
            ))}
          </ul>
        )}
      </section>

      <section className="mt-8">
        <h2 className="mb-3 text-lg font-semibold tracking-[-0.01em]">Payments</h2>
        <CustomerPaymentsTable payments={payments.data} />
      </section>
    </>
  );
}

function Detail({
  label,
  value,
  icon,
}: {
  label: string;
  value: string;
  icon?: React.ReactNode;
}) {
  return (
    <div className="rounded-xl border border-border bg-card px-4 py-3.5 ring-1 ring-foreground/5">
      <p className="flex items-center gap-1.5 font-mono text-[11px] tracking-[0.14em] text-muted-foreground uppercase">
        {icon}
        {label}
      </p>
      <p className="mt-1.5 truncate text-[15px] font-medium break-all">{value}</p>
    </div>
  );
}

function SubscriptionRow({ subscription }: { subscription: Subscription }) {
  const appearance = subscriptionStatus(subscription.status);

  return (
    <li className="rounded-xl border border-border bg-card px-4 py-4 ring-1 ring-foreground/5">
      <div className="flex flex-wrap items-start justify-between gap-x-4 gap-y-3">
        <div className="min-w-0">
          <div className="flex flex-wrap items-center gap-2.5">
            <StatusBadge tone={appearance.tone} hint={appearance.hint}>
              {appearance.label}
            </StatusBadge>
            {subscription.entitled ? (
              <span className="font-mono text-xs text-success">entitled</span>
            ) : (
              <span className="font-mono text-xs text-muted-foreground">not entitled</span>
            )}
            {subscription.cancel_at_period_end ? (
              <span className="font-mono text-xs text-warning">cancels at period end</span>
            ) : null}
          </div>
          <p className="mt-2 font-mono text-xs text-muted-foreground">
            {subscription.id}
          </p>
        </div>

        <SubscriptionActions
          subscriptionId={subscription.id}
          cancelAtPeriodEnd={subscription.cancel_at_period_end}
          disabled={subscription.status === "CANCELED" || subscription.status === "EXPIRED"}
        />
      </div>

      <dl className="mt-4 grid gap-x-6 gap-y-2 border-t border-border pt-3.5 text-[13px] sm:grid-cols-2 lg:grid-cols-4">
        <Period label="Started" value={formatDate(subscription.started_at)} />
        <Period label="Period ends" value={formatDate(subscription.current_period_end)} />
        <Period
          label="Next billing"
          value={
            subscription.next_billing_at
              ? `${formatDate(subscription.next_billing_at)} (${formatIn(subscription.next_billing_at)})`
              : "—"
          }
        />
        <Period
          label="Trial ends"
          value={
            subscription.trial_end_at
              ? `${formatDate(subscription.trial_end_at)} (${formatIn(subscription.trial_end_at)})`
              : "—"
          }
        />
      </dl>
    </li>
  );
}

function Period({ label, value }: { label: string; value: string }) {
  return (
    <div>
      <dt className="font-mono text-[11px] tracking-[0.1em] text-muted-foreground uppercase">
        {label}
      </dt>
      <dd className="mt-0.5 text-foreground">{value}</dd>
    </div>
  );
}

