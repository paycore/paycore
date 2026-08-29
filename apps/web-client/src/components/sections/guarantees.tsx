import { Container } from "@/components/ui/container";
import { Eyebrow } from "@/components/ui/eyebrow";

const guarantees = [
  {
    rule: "Never charges twice",
    body: "Idempotency keys are enforced by a unique constraint, not by a read-then-write. Two concurrent requests carrying the same key cannot both proceed.",
  },
  {
    rule: "Never uses floating point for money",
    body: "Amounts are integer minor units carried with their currency. 25000 ZMW is K250.00, and it is exact at every step.",
  },
  {
    rule: "Never overwrites a payment",
    body: "Attempts append. A payment that failed twice and succeeded on the third try keeps all three records, with the provider's reference on each.",
  },
  {
    rule: "Never trusts the client",
    body: "A subscription activates when the provider confirms the collection. No response from a browser or an app is treated as proof that money moved.",
  },
  {
    rule: "Never loses an event",
    body: "State changes and the events describing them commit together, then a worker publishes them. A broker outage delays delivery; it does not drop it.",
  },
  {
    rule: "Never assumes the webhook arrived",
    body: "Webhooks get lost. A reconciliation job asks the provider what actually happened to every payment still believed to be in flight.",
  },
];

/**
 * What replaces social proof.
 *
 * There are no customer logos or uptime figures here because there is nothing
 * true to put in them yet, and inventing them would be the fastest way to lose
 * a reader who reads carefully. What can be shown honestly is what the system
 * refuses to do.
 */
export function Guarantees() {
  return (
    <section id="guarantees" className="scroll-mt-16 border-b border-border">
      <Container className="py-20 sm:py-24 lg:py-28">
        <div className="rise-on-scroll max-w-2xl">
          <Eyebrow>Guarantees</Eyebrow>
          <h2 className="mt-5 text-3xl leading-[1.15] font-semibold tracking-[-0.02em] text-balance sm:text-4xl">
            The interesting part is what it refuses to do.
          </h2>
          <p className="mt-6 text-[15px] leading-7 text-muted">
            Money is unforgiving about the cases that only happen once a month.
            These are enforced in the domain and in the database, not left to
            the caller to remember.
          </p>
        </div>

        <dl className="mt-14 grid border-t border-border sm:grid-cols-2">
          {guarantees.map((guarantee) => (
            <div
              key={guarantee.rule}
              className="rise-on-scroll border-b border-border py-8 sm:odd:border-r sm:odd:pr-10 sm:even:pl-10"
            >
              <dt className="text-lg font-semibold tracking-[-0.01em]">
                {guarantee.rule}
              </dt>
              <dd className="mt-3 max-w-md text-[15px] leading-7 text-muted">
                {guarantee.body}
              </dd>
            </div>
          ))}
        </dl>
      </Container>
    </section>
  );
}
