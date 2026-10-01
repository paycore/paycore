import Link from "next/link";
import { ArrowRight } from "lucide-react";

import { Button } from "@/components/ui/button";
import { Container } from "@/components/ui/container";
import { Reveal } from "@/components/ui/reveal";

const create = `curl https://api.paycore.dev/v1/subscriptions \\
  -H 'X-Api-Key: $PAYCORE_KEY' \\
  -H 'Idempotency-Key: checkout-8f21' \\
  -d '{
    "customer_id": "cus_8Z9C4KQ4T6R0",
    "plan_id":     "plan_T0ZFRKZBCWZQ"
  }'`;

const events = [
  { at: "15:30:46", type: "subscription.created", state: "INCOMPLETE" },
  { at: "15:30:46", type: "payment.created", state: "PENDING" },
  { at: "15:30:47", type: "payment.processing", state: "PROCESSING" },
  { at: "15:30:48", type: "payment.succeeded", state: "SUCCEEDED" },
  { at: "15:30:48", type: "subscription.activated", state: "ACTIVE" },
];

export function Developers() {
  return (
    <section
      id="developers"
      className="scroll-mt-20 bg-background py-20 sm:py-24 lg:py-28"
    >
      <Container>
        <div className="grid gap-12 lg:grid-cols-[0.9fr_1.1fr] lg:gap-16">
          <Reveal>
            <p className="font-mono text-xs tracking-[0.16em] text-brand-ink uppercase">
              For developers
            </p>
            <h2 className="mt-4 text-3xl leading-[1.12] font-semibold tracking-[-0.025em] text-balance sm:text-[2.6rem]">
              One call to sell. One queue to listen on.
            </h2>
            <p className="mt-5 max-w-md text-[17px] leading-8 text-muted-foreground">
              A REST API your backend calls, and an event stream it subscribes
              to. No SDK to adopt, no webhook signature scheme to reinvent, no
              polling loop to babysit.
            </p>
            <p className="mt-5 max-w-md text-[15px] leading-7 text-muted-foreground">
              The response comes back{" "}
              <code className="rounded bg-secondary px-1.5 py-0.5 font-mono text-[13px] text-brand-ink">
                INCOMPLETE
              </code>{" "}
              on purpose — nobody is entitled to anything until the money
              actually moves.
            </p>
            <Button asChild variant="outline" className="mt-8 border-border-strong">
              <Link href="/docs/quickstart">
                Read the API
                <ArrowRight className="size-4" aria-hidden />
              </Link>
            </Button>
          </Reveal>

          <Reveal delay={0.08} className="min-w-0">
            <div className="overflow-hidden rounded-xl border border-border bg-ink">
              <div className="flex items-center justify-between border-b border-white/10 px-4 py-3">
                <span className="font-mono text-xs text-white/60">
                  Create a subscription
                </span>
                <span className="font-mono text-xs text-brand-bright">POST</span>
              </div>
              <div className="overflow-x-auto">
                <pre className="px-4 py-4 font-mono text-[13px] leading-6 text-white/85">
                  <code>{create}</code>
                </pre>
              </div>
            </div>

            <div className="mt-4 overflow-hidden rounded-xl border border-border bg-card">
              <div className="flex items-center justify-between border-b border-border px-4 py-3">
                <span className="font-mono text-xs text-muted-foreground">
                  Events published
                </span>
                <span className="font-mono text-xs text-brand-ink">
                  2 seconds later
                </span>
              </div>
              <div className="overflow-x-auto">
                <ol className="min-w-[30rem] divide-y divide-border font-mono text-[13px]">
                  {events.map((event) => (
                    <li
                      key={event.type}
                      className="flex items-center gap-4 px-4 py-2.5"
                    >
                      <span className="shrink-0 text-muted-foreground">
                        {event.at}
                      </span>
                      <span className="grow">{event.type}</span>
                      <span
                        className={
                          event.state === "ACTIVE" ||
                          event.state === "SUCCEEDED"
                            ? "shrink-0 text-brand-ink"
                            : "shrink-0 text-muted-foreground"
                        }
                      >
                        {event.state}
                      </span>
                    </li>
                  ))}
                </ol>
              </div>
            </div>
          </Reveal>
        </div>
      </Container>
    </section>
  );
}
