"use client";

import Link from "next/link";

import { DataTable, type Column } from "@/components/console/data-table";
import { StatusBadge } from "@/components/console/status-badge";
import {
  formatDate,
  formatMoney,
  formatRelative,
  humanize,
  paymentStatus,
} from "@/lib/format";
import type { Customer, Payment } from "@/lib/api/types";

const STATUS_OPTIONS = [
  { value: "SUCCEEDED", label: "Succeeded" },
  { value: "PROCESSING", label: "Processing" },
  { value: "PENDING", label: "Pending" },
  { value: "FAILED", label: "Failed" },
  { value: "CANCELED", label: "Canceled" },
  { value: "REFUNDED", label: "Refunded" },
];

export function PaymentsTable({
  payments,
  customers,
}: {
  payments: Payment[];
  customers: Customer[];
}) {
  const customerById = new Map(customers.map((customer) => [customer.id, customer]));

  const columns: Array<Column<Payment>> = [
    {
      key: "description",
      header: "What",
      search: (payment) =>
        `${payment.description ?? ""} ${payment.id} ${payment.payment_type} ${payment.provider ?? ""}`,
      render: (payment) => (
        <span className="min-w-0">
          <span className="block truncate font-medium">
            {payment.description ?? humanize(payment.payment_type)}
          </span>
          <span className="block truncate font-mono text-xs text-muted-foreground">
            {payment.id}
          </span>
        </span>
      ),
    },
    {
      key: "customer",
      header: "Customer",
      search: (payment) => {
        const customer = customerById.get(payment.customer_id);
        return `${customer?.email ?? ""} ${payment.customer_id}`;
      },
      render: (payment) => {
        const customer = customerById.get(payment.customer_id);
        if (!customer) {
          return <span className="font-mono text-[13px] text-muted-foreground">—</span>;
        }
        return (
          <Link
            href={`/dashboard/customers/${customer.id}`}
            className="block rounded text-[14px] outline-none transition-colors hover:text-brand-ink focus-visible:ring-3 focus-visible:ring-ring/50"
          >
            {customer.email ?? customer.external_user_id}
          </Link>
        );
      },
    },
    {
      key: "amount",
      header: "Amount",
      align: "end",
      sort: (a, b) => a.amount - b.amount,
      search: (payment) => String(payment.amount),
      render: (payment) => (
        <span className="font-mono tabular-nums">{formatMoney(payment.amount, payment.currency)}</span>
      ),
    },
    {
      key: "status",
      header: "Status",
      search: (payment) => `${payment.status} ${payment.failure_code ?? ""}`,
      render: (payment) => {
        const appearance = paymentStatus(payment.status);
        return (
          <span className="flex flex-col items-start gap-1">
            <StatusBadge tone={appearance.tone} hint={appearance.hint}>
              {appearance.label}
            </StatusBadge>
            {payment.failure_code ? (
              <span className="font-mono text-[11px] text-destructive" title={payment.failure_message}>
                {payment.failure_code}
              </span>
            ) : null}
            {payment.next_retry_at ? (
              <span className="font-mono text-[11px] text-warning" title={formatDate(payment.next_retry_at)}>
                retry {formatRelative(payment.next_retry_at)}
              </span>
            ) : null}
          </span>
        );
      },
    },
    {
      key: "attempts",
      header: "Tries",
      align: "end",
      sort: (a, b) => a.attempt_count - b.attempt_count,
      search: (payment) => String(payment.attempt_count),
      render: (payment) => (
        <span className="font-mono text-[13px] text-muted-foreground tabular-nums">
          {payment.attempt_count}
        </span>
      ),
    },
    {
      key: "created",
      header: "When",
      search: (payment) => payment.created_at,
      sort: (a, b) => a.created_at.localeCompare(b.created_at),
      render: (payment) => (
        <span className="text-[13px] text-muted-foreground" title={formatDate(payment.created_at)}>
          {formatRelative(payment.created_at)}
        </span>
      ),
    },
  ];

  return (
    <DataTable
      items={payments}
      columns={columns}
      rowKey={(payment) => payment.id}
      searchPlaceholder="Search payments…"
      filter={{ label: "Status", options: STATUS_OPTIONS, get: (payment) => payment.status }}
      defaultSort={{ key: "created", direction: "desc" }}
      empty={{
        title: "No payments",
        description:
          "Nothing has been collected yet. Create a subscription, or send a one-off charge from the button above.",
      }}
    />
  );
}
