import type { ReactNode } from "react";

/**
 * The small monospace label above a heading. It carries the section's index or
 * category — the page's only navigational furniture inside the content.
 */
export function Eyebrow({ children }: { children: ReactNode }) {
  return (
    <p className="font-mono text-xs tracking-[0.18em] text-faint uppercase">
      {children}
    </p>
  );
}
