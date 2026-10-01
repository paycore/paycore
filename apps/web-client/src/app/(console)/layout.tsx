import type { ReactNode } from "react";

import { ConsoleShell } from "@/components/console/console-shell";
import { requireSession } from "@/lib/api/server";

/**
 * Everything under /dashboard and /admin shares this: the guard, the rail,
 * the top bar. A route group keeps it out of the URL, so the two sections
 * read as one console rather than two apps bolted together.
 */
export default async function ConsoleLayout({ children }: { children: ReactNode }) {
  const session = await requireSession();
  return <ConsoleShell session={session}>{children}</ConsoleShell>;
}
