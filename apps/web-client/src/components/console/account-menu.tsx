"use client";

import { useRouter } from "next/navigation";
import { useState } from "react";
import { ChevronDown, LogOut, Shield } from "lucide-react";

import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import type { Session } from "@/lib/api/session";

/**
 * Who the console is acting as, and the way out.
 *
 * The label is a shortened form of the credential — enough to tell two keys
 * apart, never the key itself. Signing out only clears the cookie; there is
 * no server-side session to tear down, because there was never a session to
 * begin with.
 */
export function AccountMenu({
  session,
  variant = "full",
}: {
  session: Session;
  variant?: "full" | "compact";
}) {
  const router = useRouter();
  const [busy, setBusy] = useState(false);

  async function signOut() {
    setBusy(true);
    try {
      await fetch("/api/session", { method: "DELETE" });
      router.push("/sign-in");
      router.refresh();
    } finally {
      setBusy(false);
    }
  }

  const initials =
    session.kind === "jwt" ? "JWT" : session.kind === "api_key" ? "KEY" : "—";

  if (variant === "compact") {
    return (
      <DropdownMenu>
        <DropdownMenuTrigger asChild>
          <button
            type="button"
            disabled={busy}
            className="inline-flex h-8 items-center gap-1.5 rounded-lg border border-border bg-background px-2 font-mono text-xs text-muted-foreground transition-colors hover:text-foreground focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none disabled:opacity-50"
          >
            {initials}
            <ChevronDown className="size-3.5" aria-hidden />
          </button>
        </DropdownMenuTrigger>
        <AccountMenuContent session={session} busy={busy} onSignOut={signOut} />
      </DropdownMenu>
    );
  }

  return (
    <DropdownMenu>
      <DropdownMenuTrigger asChild>
        <button
          type="button"
          disabled={busy}
          className="flex w-full items-center gap-2 rounded-lg border border-border bg-background px-2.5 py-2 text-left text-sm transition-colors hover:bg-muted focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none disabled:opacity-50"
        >
          <span className="grid size-6 shrink-0 place-items-center rounded bg-brand-tint font-mono text-[10px] font-semibold text-brand-ink">
            {initials}
          </span>
          <span className="min-w-0 grow truncate font-mono text-xs text-muted-foreground">
            {session.label ?? "not signed in"}
          </span>
          <ChevronDown className="size-3.5 shrink-0 text-muted-foreground" aria-hidden />
        </button>
      </DropdownMenuTrigger>
      <AccountMenuContent session={session} busy={busy} onSignOut={signOut} />
    </DropdownMenu>
  );
}

function AccountMenuContent({
  session,
  busy,
  onSignOut,
}: {
  session: Session;
  busy: boolean;
  onSignOut: () => void;
}) {
  return (
    <DropdownMenuContent align="start" className="w-64">
      <DropdownMenuLabel className="font-mono text-xs text-muted-foreground">
        {session.kind === "jwt" ? "Bearer token" : session.kind === "api_key" ? "API key" : "No credential"}
      </DropdownMenuLabel>
      <div className="px-2 pb-2 font-mono text-xs break-all text-foreground">
        {session.label ?? "—"}
      </div>
      <DropdownMenuSeparator />
      <DropdownMenuItem asChild>
        <a href="/admin/credentials">
          <Shield className="size-4" aria-hidden />
          How credentials work
        </a>
      </DropdownMenuItem>
      <DropdownMenuItem variant="destructive" disabled={busy} onSelect={onSignOut}>
        <LogOut className="size-4" aria-hidden />
        {busy ? "Signing out…" : "Sign out"}
      </DropdownMenuItem>
    </DropdownMenuContent>
  );
}
