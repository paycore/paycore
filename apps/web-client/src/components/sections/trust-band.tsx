import { Banknote, RefreshCcw, Repeat, ScrollText } from "lucide-react";

import { Container } from "@/components/ui/container";

/*
 * Wise puts hard numbers here — volume, Trustpilot score. Paycore has no
 * numbers worth quoting yet, and inventing them would be the one thing a
 * payments company cannot come back from. These are capabilities instead:
 * every line is checkable against the running service.
 */
const facts = [
  { icon: Repeat, label: "Monthly, yearly or one-off" },
  { icon: Banknote, label: "Mobile money in ZMW" },
  { icon: RefreshCcw, label: "Failed payments retried" },
  { icon: ScrollText, label: "Every attempt on record" },
];

export function TrustBand() {
  return (
    <section className="border-y border-border bg-background">
      <Container className="grid gap-y-6 py-8 sm:grid-cols-2 lg:grid-cols-4">
        {facts.map((fact) => (
          <div key={fact.label} className="flex items-center gap-3">
            <fact.icon className="size-[18px] shrink-0 text-brand" aria-hidden />
            <span className="text-[15px] font-medium">{fact.label}</span>
          </div>
        ))}
      </Container>
    </section>
  );
}
