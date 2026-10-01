"use client";

import { DataTable, type Column } from "@/components/console/data-table";
import { StatusBadge } from "@/components/console/status-badge";
import { formatDate, formatMoney, formatRelative, humanize, paymentStatus } from "@/lib/format";
import type { Payment } from "@/lib/api/types";

const STATUS_OPTIONS = [
  { value: "SUCCEEDED", label: "Succeeded" },
  { value: "PROCESSING", label: "Processing" },
  { value: "PENDING", label: "Pending" },
  { value: "FAILED", label: "Failed" },
  { value: "CANCELED", label: "Canceled" },
];

/**
 * One customer's payments.
 *
 * The platform-wide table is a separate component because its columns
 * include a customer join — and columns are functions, which means they have
 * to be declared in client code: a server component cannot hand a function
 * to a client component across the render boundary.
 */
export function CustomerPaymentsTable({ payments }: { payments: Payment[] }) {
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
            {payment.provider ? ` · ${payment.provider}` : ""}
          </span>
        </span>
      ),
    },
    {
      key: "amount",
      header: "Amount",
      align: "end",
      sort: (a, b) => a.amount - b.amount,
      search: (payment) => String(payment.amount),
      render: (payment) => (
        <span className="font-mono tabular-nums">
          {formatMoney(payment.amount, payment.currency)}
        </span>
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
      searchPlaceholder="Search this customer's payments…"
      filter={{ label: "Status", options: STATUS_OPTIONS, get: (payment) => payment.status }}
      defaultSort={{ key: "created", direction: "desc" }}
      pageSize={10}
      empty={{
        title: "No payments",
        description:
          "Nothing has been collected from this account yet. A payment appears as soon as a subscription is created.",
      }}
    />
  );
}
