import type { ReactNode } from "react";
import Link from "next/link";
import { BookOpen, ExternalLink } from "lucide-react";

import { AccountMenu } from "@/components/console/account-menu";
import { NavList } from "@/components/console/nav";
import { MobileNav } from "@/components/console/mobile-nav";
import type { Session } from "@/lib/api/session";

/**
 * The frame every console page sits inside.
 *
 * Server-rendered: only the two pieces that need state — the mobile drawer
 * and the account menu — are client components. The rail, the top bar and
 * the content column are all plain markup, so a console page costs almost
 * no JavaScript before it becomes interactive.
 */

function Brand() {
  return (
    <Link
      href="/"
      className="flex items-center gap-2.5 rounded-lg text-lg font-semibold tracking-tight outline-none focus-visible:ring-3 focus-visible:ring-ring/50"
    >
      <span
        aria-hidden
        className="grid size-8 place-items-center rounded-lg bg-brand text-sm font-bold text-white"
      >
        p
      </span>
      <span>
        paycore
        <span className="ml-2 rounded border border-border bg-background px-1.5 py-0.5 font-mono text-[10px] font-medium tracking-[0.1em] text-muted-foreground uppercase">
          console
        </span>
      </span>
    </Link>
  );
}

function RailFooter({ session }: { session: Session }) {
  return (
    <div className="mt-auto flex flex-col gap-3 border-t border-border px-5 py-4">
      <p className="truncate font-mono text-xs text-muted-foreground" title={session.label}>
        {session.label ?? "no credential"}
      </p>
      <AccountMenu session={session} />
    </div>
  );
}

export function ConsoleShell({ session, children }: { session: Session; children: ReactNode }) {
  return (
    <div className="min-h-screen bg-paper">
      <a
        href="#main"
        className="sr-only rounded-lg border border-border bg-background px-4 py-2 text-sm font-medium focus:not-sr-only focus:absolute focus:top-4 focus:left-4 focus:z-50"
      >
        Skip to content
      </a>

      {/* Desktop rail. Fixed, so the content column can simply pad past it. */}
      <aside className="fixed inset-y-0 left-0 z-40 hidden w-64 flex-col border-r border-border bg-paper lg:flex">
        <div className="border-b border-border px-5 py-5">
          <Brand />
        </div>
        <div className="flex-1 overflow-y-auto px-3 py-6">
          <NavList />
        </div>
        <RailFooter session={session} />
      </aside>

      <div className="lg:pl-64">
        <header className="sticky top-0 z-30 border-b border-border bg-background/95 backdrop-blur-sm">
          <div className="flex h-14 items-center gap-4 px-4 sm:px-6">
            <div className="lg:hidden">
              <MobileNav session={session} />
            </div>

            <div className="hidden items-center gap-1.5 font-mono text-xs text-muted-foreground lg:flex">
              <span>api</span>
              <span aria-hidden>/</span>
              <span>v1</span>
            </div>

            <div className="ml-auto flex items-center gap-1.5">
              <Link
                href="/docs"
                className="inline-flex h-8 items-center gap-1.5 rounded-lg px-2.5 text-sm font-medium text-muted-foreground transition-colors hover:bg-muted hover:text-foreground focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none"
              >
                <BookOpen className="size-4" aria-hidden />
                <span className="hidden sm:inline">Docs</span>
              </Link>
              <Link
                href="/"
                className="inline-flex h-8 items-center gap-1.5 rounded-lg px-2.5 text-sm font-medium text-muted-foreground transition-colors hover:bg-muted hover:text-foreground focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none"
              >
                <ExternalLink className="size-4" aria-hidden />
                <span className="hidden sm:inline">View site</span>
              </Link>
              <div className="ml-1 border-l border-border pl-2">
                <AccountMenu session={session} variant="compact" />
              </div>
            </div>
          </div>
        </header>

        <main id="main" className="px-4 py-8 sm:px-6 lg:px-10 lg:py-10">
          {children}
        </main>
      </div>
    </div>
  );
}
