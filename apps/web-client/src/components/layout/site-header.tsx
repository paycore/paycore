import Link from "next/link";

import { ButtonLink } from "@/components/ui/button";
import { Container } from "@/components/ui/container";

const links = [
  { href: "#capabilities", label: "What it does" },
  { href: "#lifecycle", label: "Lifecycle" },
  { href: "#guarantees", label: "Guarantees" },
  { href: "#integrate", label: "Integrate" },
];

/**
 * Four links and one action, all of which fit on a phone without a menu — so
 * there is no hamburger, no drawer and no client JavaScript. On narrow screens
 * the links drop and the action stays, because the action is the point.
 */
export function SiteHeader() {
  return (
    <header className="sticky top-0 z-40 border-b border-border bg-background">
      <Container className="flex h-16 items-center justify-between gap-6">
        <Link
          href="/"
          className="flex items-center gap-2.5 text-[15px] font-semibold tracking-tight"
        >
          <span
            aria-hidden
            className="block size-3 rounded-[2px] bg-foreground"
          />
          paycore
        </Link>

        <nav aria-label="Sections" className="hidden md:block">
          <ul className="flex items-center gap-7">
            {links.map((link) => (
              <li key={link.href}>
                <a
                  href={link.href}
                  className="inline-block py-1 text-sm text-muted transition-colors hover:text-foreground"
                >
                  {link.label}
                </a>
              </li>
            ))}
          </ul>
        </nav>

        <ButtonLink href="#integrate" className="h-10 px-4">
          Start building
        </ButtonLink>
      </Container>
    </header>
  );
}
