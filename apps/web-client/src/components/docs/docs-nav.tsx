"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { useMemo, useState } from "react";
import { Search } from "lucide-react";

import { docsGroups } from "./content";
import { cn } from "@/lib/utils";

/**
 * The docs index.
 *
 * Filterable because the list is small enough that typing is faster than
 * scanning, and because a reader who knows the word they want should not
 * have to walk three groups to find it. The filter is client-side over a
 * list that is baked into the bundle — there is no server to ask.
 */
export function DocsNav() {
  const pathname = usePathname();
  const [query, setQuery] = useState("");

  const groups = useMemo(() => {
    const needle = query.trim().toLowerCase();
    if (!needle) return docsGroups;

    return docsGroups
      .map((group) => ({
        ...group,
        items: group.items.filter(
          (item) =>
            item.label.toLowerCase().includes(needle) ||
            group.heading.toLowerCase().includes(needle),
        ),
      }))
      .filter((group) => group.items.length > 0);
  }, [query]);

  const nothing = groups.length === 0;

  return (
    <nav aria-label="Documentation" className="lg:sticky lg:top-24 lg:self-start">
      <div className="relative">
        <Search
          className="pointer-events-none absolute top-1/2 left-2.5 size-4 -translate-y-1/2 text-muted-foreground"
          aria-hidden
        />
        <input
          type="search"
          value={query}
          onChange={(event) => setQuery(event.target.value)}
          placeholder="Filter"
          aria-label="Filter documentation"
          className="h-8 w-full rounded-lg border border-input bg-background pr-2.5 pl-8 text-sm transition-colors outline-none focus-visible:ring-3 focus-visible:ring-ring/50"
        />
      </div>

      {nothing ? (
        <p className="mt-4 text-sm text-muted-foreground">
          Nothing matches <span className="font-medium text-foreground">{query}</span>.
        </p>
      ) : (
        <div className="mt-5 flex flex-col gap-6">
          {groups.map((group) => (
            <div key={group.heading}>
              <h2 className="font-mono text-[11px] tracking-[0.16em] text-muted-foreground uppercase">
                {group.heading}
              </h2>
              <ul className="mt-2 flex flex-col gap-0.5">
                {group.items.map((item) => {
                  const active =
                    item.href === "/docs" ? pathname === "/docs" : pathname === item.href;

                  return (
                    <li key={item.href}>
                      <Link
                        href={item.href}
                        aria-current={active ? "page" : undefined}
                        className={cn(
                          "block rounded-lg px-2.5 py-1.5 text-sm transition-colors outline-none focus-visible:ring-3 focus-visible:ring-ring/50",
                          active
                            ? "bg-brand-tint font-medium text-brand-ink"
                            : "text-muted-foreground hover:bg-muted hover:text-foreground",
                        )}
                      >
                        {item.label}
                      </Link>
                    </li>
                  );
                })}
              </ul>
            </div>
          ))}
        </div>
      )}
    </nav>
  );
}
