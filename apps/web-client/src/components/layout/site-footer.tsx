import Link from "next/link";

import { Container } from "@/components/ui/container";

const columns = [
  {
    heading: "Product",
    links: [
      { href: "#how", label: "How it works" },
      { href: "#packages", label: "Packages" },
      { href: "/onboarding", label: "Open an account" },
      { href: "/dashboard", label: "Console" },
    ],
  },
  {
    heading: "Developers",
    links: [
      { href: "/docs/quickstart", label: "Quickstart" },
      { href: "/docs/authentication", label: "Authentication" },
      { href: "/docs/events", label: "Events" },
      { href: "/docs/idempotency", label: "Idempotency" },
    ],
  },
  {
    heading: "Reference",
    links: [
      { href: "/docs", label: "Documentation" },
      { href: "/docs/payments", label: "Payments" },
      { href: "/docs/money", label: "Money" },
      { href: "/docs/errors", label: "Errors" },
    ],
  },
];

export function SiteFooter() {
  return (
    <footer className="mt-auto border-t border-border bg-paper">
      <Container className="grid gap-10 py-16 sm:grid-cols-2 lg:grid-cols-[1.5fr_repeat(3,1fr)]">
        <div>
          <Link
            href="/"
            className="flex items-center gap-2.5 text-lg font-semibold tracking-tight"
          >
            <span
              aria-hidden
              className="grid size-8 place-items-center rounded-lg bg-brand text-sm font-bold text-white"
            >
              p
            </span>
            paycore
          </Link>
          <p className="mt-4 max-w-xs text-[15px] leading-7 text-muted-foreground">
            Subscriptions and mobile money for Zambian businesses. Built on
            Lipila, through an adapter designed to be replaced.
          </p>
        </div>

        {columns.map((column) => (
          <nav key={column.heading} aria-label={column.heading}>
            <h2 className="font-mono text-xs tracking-[0.16em] text-foreground uppercase">
              {column.heading}
            </h2>
            <ul className="mt-5 flex flex-col gap-3">
              {column.links.map((link) => (
                <li key={link.label}>
                  {link.href.startsWith("/") ? (
                    <Link
                      href={link.href}
                      className="inline-block py-0.5 text-[15px] text-muted-foreground transition-colors hover:text-brand-ink"
                    >
                      {link.label}
                    </Link>
                  ) : (
                    <a
                      href={link.href}
                      className="inline-block py-0.5 text-[15px] text-muted-foreground transition-colors hover:text-brand-ink"
                    >
                      {link.label}
                    </a>
                  )}
                </li>
              ))}
            </ul>
          </nav>
        ))}
      </Container>

      <Container className="flex flex-col gap-3 border-t border-border py-6 sm:flex-row sm:items-center sm:justify-between">
        <p className="font-mono text-[13px] text-muted-foreground">
          Amounts in ZMW minor units. Never floating point.
        </p>
        <p className="font-mono text-[13px] text-muted-foreground">
          &copy; {new Date().getFullYear()} paycore
        </p>
      </Container>
    </footer>
  );
}
