import Link from "next/link";

import { Button } from "@/components/ui/button";
import { Container } from "@/components/ui/container";

const links = [
  { href: "#how", label: "How it works" },
  { href: "#packages", label: "Packages" },
  { href: "#developers", label: "Developers" },
  { href: "/docs", label: "Docs" },
  { href: "#faq", label: "FAQ" },
];

export function SiteHeader() {
  return (
    <header className="sticky top-0 z-50 border-b border-border/80 bg-background/95 backdrop-blur-sm">
      <Container className="flex h-18 items-center justify-between gap-6">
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

        <nav aria-label="Sections" className="hidden lg:block">
          <ul className="flex items-center gap-8">
            {links.map((link) => (
              <li key={link.href}>
                {link.href.startsWith("/") ? (
                  <Link
                    href={link.href}
                    className="inline-block py-1 text-[15px] font-medium text-muted-foreground transition-colors hover:text-foreground"
                  >
                    {link.label}
                  </Link>
                ) : (
                  <a
                    href={link.href}
                    className="inline-block py-1 text-[15px] font-medium text-muted-foreground transition-colors hover:text-foreground"
                  >
                    {link.label}
                  </a>
                )}
              </li>
            ))}
          </ul>
        </nav>

        <div className="flex items-center gap-2 sm:gap-3">
          <Button asChild variant="ghost" className="hidden font-medium sm:inline-flex">
            <Link href="/sign-in">Sign in</Link>
          </Button>
          <Button asChild variant="outline" className="hidden font-medium md:inline-flex">
            <Link href="/dashboard">Console</Link>
          </Button>
          <Button asChild className="font-medium">
            <Link href="/onboarding">Open an account</Link>
          </Button>
        </div>
      </Container>
    </header>
  );
}
