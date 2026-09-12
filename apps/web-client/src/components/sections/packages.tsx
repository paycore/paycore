import { Check } from "lucide-react";

import { Badge } from "@/components/ui/badge";
import { Card, CardContent } from "@/components/ui/card";
import { Container } from "@/components/ui/container";
import { Reveal } from "@/components/ui/reveal";

const packages = [
  {
    name: "Recurring",
    price: "K250.00",
    cadence: "per month",
    tag: "Subscription",
    featured: true,
    body: "Renews on its own schedule. Trials, grace periods and retries are handled for you.",
    points: [
      "Monthly, yearly or any interval",
      "Free trial before the first charge",
      "Grace period when a renewal fails",
      "Cancels at period end, not mid-month",
    ],
  },
  {
    name: "One-off",
    price: "K50.00",
    cadence: "once",
    tag: "Package",
    featured: false,
    body: "Bought once and done. Grants access outright, with nothing ever coming due again.",
    points: [
      "Single charge, no renewal",
      "Same API as a subscription",
      "Access granted on confirmation",
      "Refundable in full or in part",
    ],
  },
];

export function Packages() {
  return (
    <section
      id="packages"
      className="scroll-mt-20 border-y border-border bg-paper py-20 sm:py-24 lg:py-28"
    >
      <Container>
        <Reveal>
          <div className="max-w-2xl">
            <p className="font-mono text-xs tracking-[0.16em] text-brand-ink uppercase">
              Packages
            </p>
            <h2 className="mt-4 text-3xl leading-[1.12] font-semibold tracking-[-0.025em] text-balance sm:text-[2.6rem]">
              Sell it monthly. Or sell it once.
            </h2>
            <p className="mt-5 text-[17px] leading-8 text-muted-foreground">
              Both are the same call. The package decides whether it renews, so
              you are not maintaining two payment flows to sell two things.
            </p>
          </div>
        </Reveal>

        <div className="mt-12 grid gap-5 lg:grid-cols-2">
          {packages.map((pkg, index) => (
            <Reveal key={pkg.name} delay={index * 0.08}>
              <Card
                className={
                  pkg.featured
                    ? "h-full border-brand/45 bg-card shadow-[0_20px_50px_-30px_rgb(180_80_26_/_0.5)]"
                    : "h-full border-border bg-card"
                }
              >
                <CardContent className="flex h-full flex-col px-6">
                  <div className="flex items-center justify-between gap-4">
                    <Badge
                      variant={pkg.featured ? "default" : "secondary"}
                      className="font-mono text-[11px] tracking-wider uppercase"
                    >
                      {pkg.tag}
                    </Badge>
                    <span className="text-[13px] text-muted-foreground">
                      {pkg.name}
                    </span>
                  </div>

                  <div className="mt-6 flex items-baseline gap-2">
                    <span className="font-mono text-4xl font-medium tracking-tight">
                      {pkg.price}
                    </span>
                    <span className="text-[15px] text-muted-foreground">
                      {pkg.cadence}
                    </span>
                  </div>

                  <p className="mt-4 text-[15px] leading-7 text-muted-foreground">
                    {pkg.body}
                  </p>

                  <ul className="mt-6 space-y-3 border-t border-border pt-6">
                    {pkg.points.map((point) => (
                      <li key={point} className="flex items-start gap-3">
                        <Check
                          className="mt-0.5 size-[18px] shrink-0 text-brand"
                          aria-hidden
                        />
                        <span className="text-[15px] leading-6">{point}</span>
                      </li>
                    ))}
                  </ul>
                </CardContent>
              </Card>
            </Reveal>
          ))}
        </div>

        <Reveal delay={0.16}>
          <p className="mt-8 font-mono text-[13px] text-muted-foreground">
            Amounts are shown in kwacha. Stored as integer minor units — 25000
            is K250.00 — so nothing is ever a rounded float.
          </p>
        </Reveal>
      </Container>
    </section>
  );
}
