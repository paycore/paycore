import Link from "next/link";
import type { ReactNode } from "react";

import { DocsNav } from "@/components/docs/docs-nav";
import { docsGroups } from "@/components/docs/content";

export const metadata = {
  title: "Documentation",
  description:
    "How paycore works: authentication, money, subscriptions, payments, events and the rules the API enforces.",
};

/**
 * Docs sit outside the console guard — they are read before anyone has a
 * credential, which is the whole point of having them.
 *
 * The shell is its own thing rather than the marketing header: reading docs
 * wants a persistent index and no sales navigation competing for attention.
 */
export default function DocsLayout({ children }: { children: ReactNode }) {
  return (
    <div className="flex min-h-screen flex-col bg-background">
      <header className="sticky top-0 z-40 border-b border-border bg-background/95 backdrop-blur-sm">
        <div className="mx-auto flex h-16 w-full max-w-7xl items-center gap-6 px-5 sm:px-8">
          <Link
            href="/"
            className="flex shrink-0 items-center gap-2.5 text-lg font-semibold tracking-tight outline-none focus-visible:ring-3 focus-visible:ring-ring/50"
          >
            <span
              aria-hidden
              className="grid size-8 place-items-center rounded-lg bg-brand text-sm font-bold text-white"
            >
              p
            </span>
            paycore
            <span className="hidden rounded border border-border bg-paper px-1.5 py-0.5 font-mono text-[10px] font-medium tracking-[0.1em] text-muted-foreground uppercase sm:inline">
              docs
            </span>
          </Link>

          <nav aria-label="Docs sections" className="hidden md:block">
            <ul className="flex items-center gap-6">
              {docsGroups.flatMap((group) =>
                group.items.slice(0, 1).map((item) => (
                  <li key={item.href}>
                    <Link
                      href={item.href}
                      className="text-sm font-medium text-muted-foreground transition-colors hover:text-foreground"
                    >
                      {group.heading}
                    </Link>
                  </li>
                )),
              )}
            </ul>
          </nav>

          <div className="ml-auto flex items-center gap-2">
            <Link
              href="/sign-in"
              className="inline-flex h-8 items-center rounded-lg px-2.5 text-sm font-medium text-muted-foreground transition-colors hover:bg-muted hover:text-foreground focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none"
            >
              Sign in
            </Link>
            <Link
              href="/onboarding"
              className="inline-flex h-8 items-center rounded-lg bg-primary px-3 text-sm font-medium text-primary-foreground transition-colors hover:bg-primary/85 focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none"
            >
              Open an account
            </Link>
          </div>
        </div>
      </header>

      <div className="mx-auto grid w-full max-w-7xl flex-1 gap-10 px-5 py-10 sm:px-8 lg:grid-cols-[16rem_minmax(0,1fr)]">
        <DocsNav />
        <main id="main" className="min-w-0">
          {children}
        </main>
      </div>

      <footer className="border-t border-border bg-paper">
        <div className="mx-auto flex w-full max-w-7xl flex-col gap-3 px-5 py-6 text-sm text-muted-foreground sm:flex-row sm:items-center sm:justify-between sm:px-8">
          <p>
            The contract is{" "}
            <code className="font-mono text-[13px] text-foreground">
              apps/backend-go/api/openapi/openapi.yaml
            </code>
            .
          </p>
          <div className="flex gap-5">
            <Link href="/docs/quickstart" className="transition-colors hover:text-brand-ink">
              Quickstart
            </Link>
            <Link href="/" className="transition-colors hover:text-brand-ink">
              paycore.dev
            </Link>
          </div>
        </div>
      </footer>
    </div>
  );
}
