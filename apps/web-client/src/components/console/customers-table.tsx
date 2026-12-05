"use client";

import Link from "next/link";

import { DataTable, type Column } from "@/components/console/data-table";
import { StatusBadge } from "@/components/console/status-badge";
import { customerStatus, formatDate, formatRelative } from "@/lib/format";
import type { Customer } from "@/lib/api/types";

const STATUS_OPTIONS = [
  { value: "ACTIVE", label: "Active" },
  { value: "INACTIVE", label: "Inactive" },
  { value: "BLOCKED", label: "Blocked" },
];

export function CustomersTable({ customers }: { customers: Customer[] }) {
  const columns: Array<Column<Customer>> = [
    {
      key: "customer",
      header: "Customer",
      search: (customer) =>
        `${customer.email ?? ""} ${customer.phone ?? ""} ${customer.external_user_id} ${customer.id}`,
      sort: (a, b) => (a.email ?? a.external_user_id).localeCompare(b.email ?? b.external_user_id),
      render: (customer) => (
        <Link
          href={`/dashboard/customers/${customer.id}`}
          className="block rounded outline-none focus-visible:ring-3 focus-visible:ring-ring/50"
        >
          <span className="block font-medium text-foreground transition-colors hover:text-brand-ink">
            {customer.email ?? customer.external_user_id}
          </span>
          <span className="block font-mono text-xs text-muted-foreground">
            {customer.external_user_id}
          </span>
        </Link>
      ),
    },
    {
      key: "phone",
      header: "Phone",
      search: (customer) => customer.phone ?? "",
      render: (customer) => (
        <span className="font-mono text-[13px] text-muted-foreground">
          {customer.phone ?? "—"}
        </span>
      ),
    },
    {
      key: "market",
      header: "Market",
      search: (customer) => `${customer.country ?? ""} ${customer.currency ?? ""}`,
      render: (customer) => (
        <span className="font-mono text-[13px] text-muted-foreground">
          {customer.country ?? "—"} · {customer.currency ?? "—"}
        </span>
      ),
    },
    {
      key: "status",
      header: "Status",
      search: (customer) => customer.status,
      sort: (a, b) => a.status.localeCompare(b.status),
      render: (customer) => {
        const appearance = customerStatus(customer.status);
        return (
          <StatusBadge tone={appearance.tone} hint={appearance.hint}>
            {appearance.label}
          </StatusBadge>
        );
      },
    },
    {
      key: "created",
      header: "Added",
      search: (customer) => customer.created_at,
      sort: (a, b) => a.created_at.localeCompare(b.created_at),
      render: (customer) => (
        <span title={formatDate(customer.created_at)} className="text-[13px] text-muted-foreground">
          {formatRelative(customer.created_at)}
        </span>
      ),
    },
  ];

  return (
    <DataTable
      items={customers}
      columns={columns}
      rowKey={(customer) => customer.id}
      searchPlaceholder="Search by email, phone or id…"
      filter={{ label: "Status", options: STATUS_OPTIONS, get: (customer) => customer.status }}
      defaultSort={{ key: "created", direction: "desc" }}
      empty={{
        title: "No customers yet",
        description:
          "A customer is the billing account — your backend creates one the first time a user checks out. Start with the guided flow.",
        action: (
          <Link
            href="/onboarding"
            className="inline-flex h-8 items-center rounded-lg bg-primary px-3 text-sm font-medium text-primary-foreground transition-colors hover:bg-primary/85"
          >
            Onboard a customer
          </Link>
        ),
      }}
    />
  );
}
