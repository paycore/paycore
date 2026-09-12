import Image from "next/image";
import { CheckCircle2, Send, Users } from "lucide-react";

import { Card, CardContent } from "@/components/ui/card";
import { Container } from "@/components/ui/container";
import { Reveal } from "@/components/ui/reveal";

const steps = [
  {
    icon: Users,
    step: "Step 1",
    title: "Add your customer",
    body: "Bring across the people you already bill. One record each, linked to whatever id your system uses, with their phone number for collections.",
  },
  {
    icon: Send,
    step: "Step 2",
    title: "Put them on a package",
    body: "Pick monthly, yearly or a one-off. Paycore asks for the money and the customer approves it on their handset, wherever they are.",
  },
  {
    icon: CheckCircle2,
    step: "Step 3",
    title: "Get told what settled",
    body: "The moment the provider confirms, the subscription goes active and your systems hear about it. Failures get retried on a schedule you set.",
  },
];

export function HowItWorks() {
  return (
    <section id="how" className="scroll-mt-20 bg-background py-20 sm:py-24 lg:py-28">
      <Container>
        <div className="grid gap-12 lg:grid-cols-[0.95fr_1.05fr] lg:items-center lg:gap-16">
          <Reveal>
            <div className="relative aspect-4/3 overflow-hidden rounded-2xl bg-secondary">
              <Image
                src="/images/shopkeeper.jpg"
                alt="A shop owner in an apron checking a payment on his phone"
                fill
                sizes="(max-width: 1024px) 100vw, 46vw"
                className="object-cover"
              />
            </div>
          </Reveal>

          <div>
            <Reveal>
              <p className="font-mono text-xs tracking-[0.16em] text-brand-ink uppercase">
                How it works
              </p>
              <h2 className="mt-4 text-3xl leading-[1.12] font-semibold tracking-[-0.025em] text-balance sm:text-[2.6rem]">
                Billing that runs without you.
              </h2>
              <p className="mt-5 max-w-lg text-[17px] leading-8 text-muted-foreground">
                Three steps to set up, then it keeps going on its own — through
                renewals, retries and the awkward month where someone&rsquo;s
                wallet is empty on the 28th.
              </p>
            </Reveal>

            <ol className="mt-10 space-y-4">
              {steps.map((step, index) => (
                <Reveal key={step.title} delay={index * 0.08}>
                  <li>
                    <Card className="border-border transition-colors hover:border-brand/40">
                      <CardContent className="flex gap-4 px-5">
                        <span
                          aria-hidden
                          className="mt-0.5 grid size-10 shrink-0 place-items-center rounded-lg bg-brand-tint text-brand-ink"
                        >
                          <step.icon className="size-5" />
                        </span>
                        <div>
                          <p className="font-mono text-[11px] tracking-[0.14em] text-muted-foreground uppercase">
                            {step.step}
                          </p>
                          <h3 className="mt-1.5 text-lg font-semibold tracking-[-0.01em]">
                            {step.title}
                          </h3>
                          <p className="mt-2 text-[15px] leading-7 text-muted-foreground">
                            {step.body}
                          </p>
                        </div>
                      </CardContent>
                    </Card>
                  </li>
                </Reveal>
              ))}
            </ol>
          </div>
        </div>
      </Container>
    </section>
  );
}
