"use client";

import Link from "next/link";

import { DataTable, type Column } from "@/components/console/data-table";
import { StatusBadge } from "@/components/console/status-badge";
import {
  formatDate,
  formatIn,
  formatMoney,
  formatRelative,
  humanize,
  subscriptionStatus,
} from "@/lib/format";
import type { Customer, Plan, Subscription } from "@/lib/api/types";

const STATUS_OPTIONS = [
  { value: "ACTIVE", label: "Active" },
  { value: "TRIALING", label: "Trialing" },
  { value: "INCOMPLETE", label: "Incomplete" },
  { value: "PAST_DUE", label: "Past due" },
  { value: "CANCELED", label: "Canceled" },
];

export function SubscriptionsTable({
  subscriptions,
  plans,
  customers,
}: {
  subscriptions: Subscription[];
  plans: Plan[];
  customers: Customer[];
}) {
  const planById = new Map(plans.map((plan) => [plan.id, plan]));
  const customerById = new Map(customers.map((customer) => [customer.id, customer]));

  const columns: Array<Column<Subscription>> = [
    {
      key: "customer",
      header: "Customer",
      search: (subscription) => {
        const customer = customerById.get(subscription.customer_id);
        return `${customer?.email ?? ""} ${customer?.external_user_id ?? ""} ${subscription.customer_id}`;
      },
      render: (subscription) => {
        const customer = customerById.get(subscription.customer_id);
        return (
          <Link
            href={`/dashboard/customers/${subscription.customer_id}`}
            className="block rounded outline-none focus-visible:ring-3 focus-visible:ring-ring/50"
          >
            <span className="block font-medium transition-colors hover:text-brand-ink">
              {customer?.email ?? subscription.customer_id}
            </span>
            <span className="block font-mono text-xs text-muted-foreground">
              {customer?.external_user_id ?? "unknown"}
            </span>
          </Link>
        );
      },
    },
    {
      key: "plan",
      header: "Package",
      search: (subscription) => planById.get(subscription.plan_id)?.name ?? "",
      sort: (a, b) =>
        (planById.get(a.plan_id)?.name ?? "").localeCompare(planById.get(b.plan_id)?.name ?? ""),
      render: (subscription) => {
        const plan = planById.get(subscription.plan_id);
        return (
          <span>
            <span className="block font-medium">{plan?.name ?? "Unknown package"}</span>
            <span className="block text-xs text-muted-foreground">
              {plan
                ? `${formatMoney(plan.amount, plan.currency)} · ${humanize(plan.billing_interval)}`
                : subscription.plan_id}
            </span>
          </span>
        );
      },
    },
    {
      key: "status",
      header: "Status",
      search: (subscription) => subscription.status,
      render: (subscription) => {
        const appearance = subscriptionStatus(subscription.status);
        return (
          <span className="flex flex-wrap items-center gap-1.5">
            <StatusBadge tone={appearance.tone} hint={appearance.hint}>
              {appearance.label}
            </StatusBadge>
            {subscription.entitled ? (
              <span className="font-mono text-[11px] text-success" title="Entitled to the plan">
                ✓
              </span>
            ) : null}
          </span>
        );
      },
    },
    {
      key: "next",
      header: "Next billing",
      search: (subscription) => subscription.next_billing_at ?? "",
      sort: (a, b) => (a.next_billing_at ?? "").localeCompare(b.next_billing_at ?? ""),
      render: (subscription) =>
        subscription.next_billing_at ? (
          <span className="text-[13px]">
            <span className="block">{formatDate(subscription.next_billing_at)}</span>
            <span className="block text-xs text-muted-foreground">
              {formatIn(subscription.next_billing_at)}
            </span>
          </span>
        ) : (
          <span className="font-mono text-[13px] text-muted-foreground">—</span>
        ),
    },
    {
      key: "created",
      header: "Started",
      search: (subscription) => subscription.created_at,
      sort: (a, b) => a.created_at.localeCompare(b.created_at),
      render: (subscription) => (
        <span className="text-[13px] text-muted-foreground" title={formatDate(subscription.created_at)}>
          {formatRelative(subscription.created_at)}
        </span>
      ),
    },
  ];

  return (
    <DataTable
      items={subscriptions}
      columns={columns}
      rowKey={(subscription) => subscription.id}
      searchPlaceholder="Search by customer, package or id…"
      filter={{ label: "Status", options: STATUS_OPTIONS, get: (s) => s.status }}
      defaultSort={{ key: "created", direction: "desc" }}
      empty={{
        title: "No subscriptions",
        description:
          "Nothing has been subscribed to yet. The guided flow creates a customer, a package and a subscription in one go.",
      }}
    />
  );
}
