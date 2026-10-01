import type { ReactNode } from "react";
import Link from "next/link";

import { cn } from "@/lib/utils";

/**
 * One number, with what it counts.
 *
 * Deliberately not four identical cards across the top of every screen: a
 * metric earns its place by being something you would act on. Pages that do
 * not have four such numbers show fewer.
 */
export function MetricTile({
  label,
  value,
  detail,
  tone = "neutral",
  href,
  className,
}: {
  label: string;
  value: ReactNode;
  detail?: ReactNode;
  tone?: "neutral" | "brand" | "warning" | "danger";
  href?: string;
  className?: string;
}) {
  const body = (
    <>
      <p className="font-mono text-[11px] tracking-[0.14em] text-muted-foreground uppercase">
        {label}
      </p>
      <p className="mt-2 text-[1.75rem] leading-none font-semibold tracking-[-0.03em] tabular-nums">
        {value}
      </p>
      {detail ? (
        <p className="mt-2 text-[13px] leading-5 text-muted-foreground">{detail}</p>
      ) : null}
    </>
  );

  const toneClass =
    tone === "brand"
      ? "text-brand-ink"
      : tone === "warning"
        ? "text-warning"
        : tone === "danger"
          ? "text-destructive"
          : "text-foreground";

  if (href) {
    return (
      <Link
        href={href}
        className={cn(
          "group rounded-xl border border-border bg-card px-4 py-4 ring-1 ring-foreground/5 transition-colors hover:border-border-strong focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none",
          toneClass,
          className,
        )}
      >
        {body}
      </Link>
    );
  }

  return (
    <div
      className={cn(
        "rounded-xl border border-border bg-card px-4 py-4 ring-1 ring-foreground/5",
        toneClass,
        className,
      )}
    >
      {body}
    </div>
  );
}
