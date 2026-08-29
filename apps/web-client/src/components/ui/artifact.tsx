import type { ReactNode } from "react";

/**
 * A framed block of something the system actually produced — a request, a
 * response, an event log.
 *
 * This page has no product screenshots because the product has no screens:
 * it is an API. The artifacts are the demonstration, so they are framed like
 * exhibits, with the source labelled in the header strip.
 */
export function Artifact({
  label,
  meta,
  children,
  className = "",
}: {
  label: string;
  meta?: string;
  children: ReactNode;
  className?: string;
}) {
  return (
    <figure
      className={`overflow-hidden rounded-card border border-border bg-surface ${className}`}
    >
      <figcaption className="flex items-center justify-between gap-4 border-b border-border px-4 py-2.5">
        <span className="font-mono text-xs text-foreground">{label}</span>
        {meta ? (
          <span className="font-mono text-xs text-faint">{meta}</span>
        ) : null}
      </figcaption>
      <div className="overflow-x-auto">{children}</div>
    </figure>
  );
}

/** Monospace payload inside an Artifact. */
export function Payload({ code }: { code: string }) {
  return (
    <pre className="px-4 py-4 font-mono text-[13px] leading-6 text-muted">
      <code>{code}</code>
    </pre>
  );
}
