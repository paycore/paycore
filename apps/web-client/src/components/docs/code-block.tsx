import type { ReactNode } from "react";

import { cn } from "@/lib/utils";

/**
 * The one way a request or a snippet is shown, wherever it appears: a dark
 * panel with a label, because code is a different material from the prose
 * around it and should look like one.
 */
export function CodeBlock({
  label,
  code,
  className,
}: {
  label?: string;
  code: string;
  className?: string;
}) {
  return (
    <figure className={cn("overflow-hidden rounded-xl border border-border bg-ink", className)}>
      {label ? (
        <figcaption className="flex items-center justify-between border-b border-white/10 px-4 py-2.5">
          <span className="font-mono text-xs text-white/55">{label}</span>
        </figcaption>
      ) : null}
      <div className="overflow-x-auto">
        <pre className="px-4 py-3.5 font-mono text-[13px] leading-6 text-white/85">
          <code>{code}</code>
        </pre>
      </div>
    </figure>
  );
}

/** Body copy at reading size, for explanations outside the docs renderer. */
export function Prose({ children, className }: { children: ReactNode; className?: string }) {
  return (
    <div
      className={cn(
        "flex max-w-2xl flex-col gap-4 text-[16px] leading-8 text-foreground/85",
        className,
      )}
    >
      {children}
    </div>
  );
}
