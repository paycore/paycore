"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import { Loader2, Power } from "lucide-react";

import { DataTable, type Column } from "@/components/console/data-table";
import { StatusBadge } from "@/components/console/status-badge";
import { apiPatch, ApiError } from "@/lib/api/client";
import { formatInterval, formatMoney, formatDate } from "@/lib/format";
import type { Plan } from "@/lib/api/types";

/**
 * Publishing and unpublishing.
 *
 * `active` is the one mutable field that changes behaviour, so it is the one
 * control on this screen. Turning a plan off does not touch anyone already
 * subscribed to it — which is exactly why the action is worth having.
 */
function PublishToggle({ plan }: { plan: Plan }) {
  const router = useRouter();
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function toggle() {
    setBusy(true);
    setError(null);
    try {
      await apiPatch(`/api/v1/plans/${plan.id}`, { active: !plan.active });
      router.refresh();
    } catch (caught) {
      setError(caught instanceof ApiError ? caught.message : "That request did not reach the API.");
    } finally {
      setBusy(false);
    }
  }

  return (
    <span className="flex items-center justify-end gap-2">
      {error ? (
        <span role="alert" className="text-xs text-destructive" title={error}>
          failed
        </span>
      ) : null}
      <button
        type="button"
        onClick={toggle}
        disabled={busy}
        aria-label={`${plan.active ? "Unpublish" : "Publish"} ${plan.name}`}
        className="inline-flex h-7 items-center gap-1.5 rounded-lg border border-border bg-background px-2.5 text-xs font-medium transition-colors hover:bg-muted focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none disabled:opacity-50"
      >
        {busy ? (
          <Loader2 className="size-3.5 animate-spin" aria-hidden />
        ) : (
          <Power className="size-3.5" aria-hidden />
        )}
        {plan.active ? "Unpublish" : "Publish"}
      </button>
    </span>
  );
}

export function PlansTable({ plans }: { plans: Plan[] }) {
  const columns: Array<Column<Plan>> = [
    {
      key: "name",
      header: "Package",
      search: (plan) => `${plan.name} ${plan.description ?? ""}`,
      sort: (a, b) => a.name.localeCompare(b.name),
      render: (plan) => (
        <span>
          <span className="block font-medium">{plan.name}</span>
          <span className="block max-w-md truncate text-[13px] text-muted-foreground">
            {plan.description ?? "No description"}
          </span>
        </span>
      ),
    },
    {
      key: "price",
      header: "Price",
      align: "end",
      sort: (a, b) => a.amount - b.amount,
      search: (plan) => String(plan.amount),
      render: (plan) => (
        <span>
          <span className="block font-mono tabular-nums">{formatMoney(plan.amount, plan.currency)}</span>
          <span className="block text-xs text-muted-foreground">
            {formatInterval(plan.billing_interval, plan.billing_interval_count)}
          </span>
        </span>
      ),
    },
    {
      key: "trial",
      header: "Trial",
      align: "end",
      search: (plan) => String(plan.trial_days),
      sort: (a, b) => a.trial_days - b.trial_days,
      render: (plan) => (
        <span className="font-mono text-[13px] text-muted-foreground tabular-nums">
          {plan.trial_days > 0 ? `${plan.trial_days}d` : "—"}
        </span>
      ),
    },
    {
      key: "status",
      header: "Status",
      search: (plan) => (plan.active ? "active" : "draft"),
      render: (plan) => (
        <StatusBadge
          tone={plan.active ? "success" : "neutral"}
          hint={
            plan.active
              ? "Available to new subscriptions."
              : "Hidden from new subscriptions; existing subscribers are untouched."
          }
        >
          {plan.active ? "Published" : "Draft"}
        </StatusBadge>
      ),
    },
    {
      key: "created",
      header: "Added",
      search: (plan) => plan.created_at,
      sort: (a, b) => a.created_at.localeCompare(b.created_at),
      render: (plan) => (
        <span className="text-[13px] text-muted-foreground">{formatDate(plan.created_at)}</span>
      ),
    },
    {
      key: "actions",
      header: "",
      align: "end",
      search: () => "",
      render: (plan) => <PublishToggle plan={plan} />,
    },
  ];

  return (
    <DataTable
      items={plans}
      columns={columns}
      rowKey={(plan) => plan.id}
      searchPlaceholder="Search packages…"
      filter={{
        label: "Status",
        options: [
          { value: "true", label: "Published" },
          { value: "false", label: "Draft" },
        ],
        get: (plan) => String(plan.active),
      }}
      defaultSort={{ key: "created", direction: "desc" }}
      empty={{
        title: "No packages yet",
        description:
          "A package is what you sell: a recurring plan, or a one-off purchase. Create one to make subscriptions possible.",
      }}
    />
  );
}
