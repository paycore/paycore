import type { ReactNode } from "react";

import { cn } from "@/lib/utils";
import type { Tone } from "@/lib/format";

/**
 * A state, rendered as a state.
 *
 * Statuses are the most looked-at thing in the console, so they get a
 * consistent shape — a dot, a word, a tone from the token set — rather than
 * a colour picked per table. The dot is not decoration: it is what lets the
 * eye find the failures in a column of twenty rows.
 */
export function StatusBadge({
  tone,
  children,
  hint,
  className,
}: {
  tone: Tone;
  children: ReactNode;
  hint?: string;
  className?: string;
}) {
  return (
    <span
      title={hint}
      className={cn(
        "inline-flex h-6 max-w-full items-center gap-1.5 rounded-full border px-2.5 font-mono text-[11px] font-medium tracking-[0.06em] whitespace-nowrap uppercase",
        `tone-${tone}`,
        className,
      )}
    >
      <span aria-hidden className="size-1.5 shrink-0 rounded-full bg-current" />
      <span className="truncate">{children}</span>
    </span>
  );
}
