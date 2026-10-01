import type { ReactNode } from "react";
import { Database, Rabbit, Server, Zap } from "lucide-react";

import { StatusBadge } from "@/components/console/status-badge";
import { readSystemStatus } from "@/lib/system-status";

/**
 * Is the stack healthy, and is anything queued up.
 *
 * Read on every render rather than cached, because a health panel that
 * shows a stale "ok" is worse than no panel at all.
 */
export async function SystemStatusPanel() {
  const status = await readSystemStatus();
  const allChecks = status.readiness?.checks ?? {};
  const checks = Object.entries(allChecks);
  const healthy =
    status.api.reachable &&
    status.readiness?.status === "ok" &&
    checks.every(([, value]) => value === "ok");

  return (
    <section className="rounded-xl border border-border bg-card ring-1 ring-foreground/5">
      <div className="flex flex-wrap items-center justify-between gap-3 border-b border-border px-4 py-3.5">
        <h2 className="flex items-center gap-2 text-[15px] font-medium">
          <Server className="size-4 text-muted-foreground" aria-hidden />
          System status
        </h2>
        <StatusBadge
          tone={healthy ? "success" : status.api.reachable ? "warning" : "danger"}
          hint={
            healthy
              ? "The API answered and every dependency it checked is up."
              : "At least one dependency is not answering."
          }
        >
          {healthy ? "All systems go" : status.api.reachable ? "Degraded" : "API unreachable"}
        </StatusBadge>
      </div>

      <div className="grid gap-px bg-border sm:grid-cols-2 lg:grid-cols-4">
        <Check
          icon={<Zap className="size-4" aria-hidden />}
          name="API"
          state={status.api.reachable ? "ok" : "down"}
          detail={status.api.reachable ? "healthz answered" : "no response"}
        />
        {checks.length > 0 ? (
          checks.map(([name, state]) => (
            <Check
              key={name}
              icon={
                name === "postgres" ? (
                  <Database className="size-4" aria-hidden />
                ) : name === "rabbitmq" ? (
                  <Rabbit className="size-4" aria-hidden />
                ) : (
                  <Server className="size-4" aria-hidden />
                )
              }
              name={name}
              state={state}
              detail={state === "ok" ? "readyz reports ok" : "reported by readyz"}
            />
          ))
        ) : (
          <Check name="Dependencies" state="unknown" detail="readyz did not answer" />
        )}

        <Check
          icon={<Rabbit className="size-4" aria-hidden />}
          name="Broker"
          state={
            !status.broker.configured
              ? "unknown"
              : status.broker.available
                ? "ok"
                : "down"
          }
          detail={
            !status.broker.configured
              ? "RABBITMQ_MANAGEMENT_URL not set"
              : status.broker.available
                ? `${status.broker.queues.length} queue(s)`
                : (status.broker.error ?? "unavailable")
          }
        />
      </div>

      {status.broker.available && status.broker.queues.length > 0 ? (
        <div className="border-t border-border">
          <h3 className="px-4 pt-4 font-mono text-[11px] tracking-[0.16em] text-muted-foreground uppercase">
            Queues
          </h3>
          <ul className="divide-y divide-border px-4 pb-4">
            {status.broker.queues.map((queue) => (
              <li key={queue.name} className="flex items-center justify-between gap-4 py-2.5">
                <span className="min-w-0">
                  <span className="block truncate font-mono text-[13px]">{queue.name}</span>
                  <span className="block text-xs text-muted-foreground">
                    {queue.consumers} consumer(s) · {queue.state}
                  </span>
                </span>
                <span
                  className={`font-mono text-sm tabular-nums ${
                    queue.messages > 0 ? "text-warning" : "text-muted-foreground"
                  }`}
                  title={`${queue.messages} message(s) waiting`}
                >
                  {queue.messages}
                </span>
              </li>
            ))}
          </ul>
        </div>
      ) : null}

      {!status.broker.configured ? (
        <p className="border-t border-border px-4 py-3 text-[13px] text-muted-foreground">
          Set <code className="font-mono text-[12px] text-foreground">RABBITMQ_MANAGEMENT_URL</code>{" "}
          in <code className="font-mono text-[12px] text-foreground">.env.local</code> to read queue
          depth from the broker.
        </p>
      ) : null}
    </section>
  );
}

function Check({
  icon,
  name,
  state,
  detail,
}: {
  icon?: ReactNode;
  name: string;
  state: string;
  detail: string;
}) {
  const tone = state === "ok" ? "success" : state === "down" ? "danger" : "neutral";

  return (
    <div className="bg-card px-4 py-4">
      <p className="flex items-center gap-2 font-mono text-[11px] tracking-[0.14em] text-muted-foreground uppercase">
        {icon}
        {name}
      </p>
      <div className="mt-2.5">
        <StatusBadge tone={tone}>{state}</StatusBadge>
      </div>
      <p className="mt-2 truncate text-[13px] text-muted-foreground" title={detail}>
        {detail}
      </p>
    </div>
  );
}
