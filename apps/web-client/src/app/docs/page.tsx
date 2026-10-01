import Link from "next/link";
import { ArrowRight } from "lucide-react";

import { docsGroups } from "@/components/docs/content";

/**
 * The index. A docs home page should answer "where do I start" in one
 * screen rather than repeat the introduction at length.
 */
export default function DocsIndexPage() {
  return (
    <div className="flex flex-col gap-10">
      <div className="max-w-2xl">
        <h1 className="text-3xl leading-tight font-semibold tracking-[-0.025em] text-balance sm:text-[2.25rem]">
          How paycore works
        </h1>
        <p className="mt-4 text-[17px] leading-8 text-muted-foreground">
          A payment and subscription service that starts with recurring billing and
          mobile-money collections, and is structured so it can grow into ledger, payouts and
          multi-provider routing without rewriting the core.
        </p>
        <div className="mt-6 flex flex-wrap gap-3">
          <Link
            href="/docs/quickstart"
            className="inline-flex h-9 items-center gap-1.5 rounded-lg bg-primary px-3.5 text-sm font-medium text-primary-foreground transition-colors hover:bg-primary/85 focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none"
          >
            Start here
            <ArrowRight className="size-4" aria-hidden />
          </Link>
          <Link
            href="/onboarding"
            className="inline-flex h-9 items-center gap-1.5 rounded-lg border border-border bg-background px-3.5 text-sm font-medium transition-colors hover:bg-muted focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none"
          >
            Open the console
          </Link>
        </div>
      </div>

      <div className="grid gap-8 sm:grid-cols-2 xl:grid-cols-3">
        {docsGroups.map((group) => (
          <section key={group.heading}>
            <h2 className="font-mono text-xs tracking-[0.16em] text-muted-foreground uppercase">
              {group.heading}
            </h2>
            <ul className="mt-3 divide-y divide-border border-y border-border">
              {group.items.map((item) => (
                <li key={item.href}>
                  <Link
                    href={item.href}
                    className="group flex items-center justify-between gap-4 py-3 text-[15px] transition-colors hover:text-brand-ink"
                  >
                    {item.label}
                    <ArrowRight
                      className="size-4 shrink-0 text-muted-foreground transition-transform group-hover:translate-x-0.5 group-hover:text-brand"
                      aria-hidden
                    />
                  </Link>
                </li>
              ))}
            </ul>
          </section>
        ))}
      </div>

      <div className="rounded-xl border border-border bg-paper px-5 py-5">
        <p className="text-[15px] leading-7 text-muted-foreground">
          The authoritative contract is{" "}
          <code className="rounded border border-border bg-background px-1.5 py-0.5 font-mono text-[13px] text-brand-ink">
            apps/backend-go/api/openapi/openapi.yaml
          </code>
          . These pages explain it; they do not replace it.
        </p>
      </div>
    </div>
  );
}
