"use client";

import { Menu } from "lucide-react";

import {
  Dialog,
  DialogContent,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog";
import { NavList } from "@/components/console/nav";
import { AccountMenu } from "@/components/console/account-menu";
import type { Session } from "@/lib/api/session";

/**
 * The rail, on a small screen.
 *
 * Built on the Dialog primitive rather than a hand-rolled overlay, because
 * the drawer still has to trap focus, close on Escape and hand focus back to
 * the trigger — the three things a `fixed` div quietly does not do.
 */
export function MobileNav({ session }: { session: Session }) {
  return (
    <Dialog>
      <DialogTrigger asChild>
        <button
          type="button"
          className="inline-flex size-8 items-center justify-center rounded-lg text-muted-foreground transition-colors hover:bg-muted hover:text-foreground focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none"
        >
          <Menu className="size-5" aria-hidden />
          <span className="sr-only">Open navigation</span>
        </button>
      </DialogTrigger>

      <DialogContent
        className="data-open:slide-in-from-left data-closed:slide-out-to-left top-0 left-0 h-full w-72 max-w-[85vw] translate-x-0 translate-y-0 gap-0 rounded-none border-r border-border bg-paper p-0 text-foreground shadow-none ring-0 data-open:zoom-in-100 data-closed:zoom-out-100"
      >
        <DialogTitle className="sr-only">Console navigation</DialogTitle>

        <div className="flex min-h-0 flex-1 flex-col">
          <div className="shrink-0 border-b border-border px-5 py-5">
            <span className="flex items-center gap-2.5 text-lg font-semibold tracking-tight">
              <span
                aria-hidden
                className="grid size-8 place-items-center rounded-lg bg-brand text-sm font-bold text-white"
              >
                p
              </span>
              paycore
              <span className="rounded border border-border bg-background px-1.5 py-0.5 font-mono text-[10px] font-medium tracking-[0.1em] text-muted-foreground uppercase">
                console
              </span>
            </span>
          </div>

          <div className="min-h-0 grow overflow-y-auto px-3 py-6">
            <NavList />
          </div>

          <div className="shrink-0 border-t border-border px-5 py-4">
            <p className="truncate font-mono text-xs text-muted-foreground" title={session.label}>
              {session.label ?? "no credential"}
            </p>
            <div className="mt-3">
              <AccountMenu session={session} />
            </div>
          </div>
        </div>
      </DialogContent>
    </Dialog>
  );
}
