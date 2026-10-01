"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import {
  Activity,
  CreditCard,
  Gauge,
  KeyRound,
  Package,
  RefreshCw,
  Settings,
  Shield,
  Users,
  type LucideIcon,
} from "lucide-react";

import { cn } from "@/lib/utils";

export interface NavItem {
  href: string;
  label: string;
  icon: LucideIcon;
  /** Match the path exactly — used by index routes that are a prefix of others. */
  exact?: boolean;
}

export interface NavGroup {
  heading: string;
  items: NavItem[];
}

/**
 * One navigation model, rendered by both the desktop rail and the mobile
 * drawer, so the two can never drift apart.
 *
 * The split between the two groups is by audience rather than by entity:
 * everything a business runs its billing from sits under "Console", and
 * everything about the platform itself sits under "Platform".
 */
export const consoleNav: NavGroup[] = [
  {
    heading: "Console",
    items: [
      { href: "/dashboard", label: "Overview", icon: Gauge, exact: true },
      { href: "/dashboard/customers", label: "Customers", icon: Users },
      { href: "/dashboard/plans", label: "Packages", icon: Package },
      { href: "/dashboard/subscriptions", label: "Subscriptions", icon: RefreshCw },
      { href: "/dashboard/payments", label: "Payments", icon: CreditCard },
    ],
  },
  {
    heading: "Platform",
    items: [
      { href: "/admin", label: "Admin", icon: Shield, exact: true },
      { href: "/admin/health", label: "Health", icon: Activity },
      { href: "/admin/credentials", label: "Credentials", icon: KeyRound },
    ],
  },
  {
    heading: "Account",
    items: [{ href: "/dashboard/settings", label: "Settings", icon: Settings }],
  },
];

export function isActive(pathname: string, item: NavItem): boolean {
  if (item.exact) return pathname === item.href;
  return pathname === item.href || pathname.startsWith(`${item.href}/`);
}

export function NavList({
  onNavigate,
  className,
}: {
  onNavigate?: () => void;
  className?: string;
}) {
  const pathname = usePathname();

  return (
    <nav aria-label="Console" className={cn("flex flex-col gap-7", className)}>
      {consoleNav.map((group) => (
        <div key={group.heading}>
          <h2 className="px-3 font-mono text-[11px] tracking-[0.16em] text-muted-foreground uppercase">
            {group.heading}
          </h2>
          <ul className="mt-2 flex flex-col gap-0.5">
            {group.items.map((item) => {
              const active = isActive(pathname, item);
              const Icon = item.icon;

              return (
                <li key={item.href}>
                  <Link
                    href={item.href}
                    onClick={onNavigate}
                    aria-current={active ? "page" : undefined}
                    className={cn(
                      "flex items-center gap-3 rounded-lg px-3 py-2 text-sm transition-colors outline-none",
                      "focus-visible:ring-3 focus-visible:ring-ring/50",
                      active
                        ? "bg-brand-tint font-medium text-brand-ink"
                        : "text-muted-foreground hover:bg-muted hover:text-foreground",
                    )}
                  >
                    <Icon
                      className={cn("size-4 shrink-0", active ? "text-brand" : "text-muted-foreground")}
                      aria-hidden
                    />
                    {item.label}
                  </Link>
                </li>
              );
            })}
          </ul>
        </div>
      ))}
    </nav>
  );
}
