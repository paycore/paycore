import { Container } from "@/components/ui/container";

const columns = [
  {
    heading: "Product",
    links: [
      { href: "#capabilities", label: "What it does" },
      { href: "#lifecycle", label: "Lifecycle" },
      { href: "#guarantees", label: "Guarantees" },
    ],
  },
  {
    heading: "Developers",
    links: [
      { href: "#integrate", label: "Integrate" },
      { href: "#integrate", label: "Events" },
      { href: "#integrate", label: "Idempotency" },
    ],
  },
  {
    heading: "Platform",
    links: [
      { href: "#capabilities", label: "Subscriptions" },
      { href: "#capabilities", label: "Mobile money" },
      { href: "#capabilities", label: "Packages" },
    ],
  },
];

export function SiteFooter() {
  return (
    <footer className="mt-auto border-t border-border">
      <Container className="grid gap-10 py-14 sm:grid-cols-2 lg:grid-cols-[1.4fr_repeat(3,1fr)]">
        <div className="flex flex-col gap-3">
          <div className="flex items-center gap-2.5 text-[15px] font-semibold tracking-tight">
            <span
              aria-hidden
              className="block size-3 rounded-[2px] bg-foreground"
            />
            paycore
          </div>
          <p className="max-w-xs text-sm leading-6 text-muted">
            Payment and subscription infrastructure. Zambian mobile money
            today, through a provider adapter built to be replaced.
          </p>
        </div>

        {columns.map((column) => (
          <nav key={column.heading} aria-label={column.heading}>
            <h2 className="font-mono text-xs tracking-[0.18em] text-faint uppercase">
              {column.heading}
            </h2>
            <ul className="mt-4 flex flex-col gap-2.5">
              {column.links.map((link) => (
                <li key={link.label}>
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
        ))}
      </Container>

      <Container className="flex flex-col gap-2 border-t border-border py-6 sm:flex-row sm:items-center sm:justify-between">
        <p className="font-mono text-xs text-faint">
          Amounts in ZMW minor units. Never floating point.
        </p>
        <p className="font-mono text-xs text-faint">
          &copy; {new Date().getFullYear()} paycore
        </p>
      </Container>
    </footer>
  );
}
