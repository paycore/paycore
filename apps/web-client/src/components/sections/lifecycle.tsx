import { Artifact } from "@/components/ui/artifact";
import { Container } from "@/components/ui/container";
import { Eyebrow } from "@/components/ui/eyebrow";

/* The six events one checkout actually publishes, in the order they arrive. */
const events = [
  { at: "15:30:46", type: "customer.created", aggregate: "customer", state: "" },
  { at: "15:30:46", type: "subscription.created", aggregate: "subscription", state: "INCOMPLETE" },
  { at: "15:30:46", type: "payment.created", aggregate: "payment", state: "PENDING" },
  { at: "15:30:47", type: "payment.processing", aggregate: "payment", state: "PROCESSING" },
  { at: "15:30:48", type: "payment.succeeded", aggregate: "payment", state: "SUCCEEDED" },
  { at: "15:30:48", type: "subscription.activated", aggregate: "subscription", state: "ACTIVE" },
];

const states = [
  { name: "INCOMPLETE", note: "awaiting first payment" },
  { name: "TRIALING", note: "entitled, not yet charged" },
  { name: "ACTIVE", note: "paid and entitled" },
  { name: "PAST_DUE", note: "renewal failed, in grace" },
  { name: "CANCELED", note: "terminal" },
  { name: "EXPIRED", note: "terminal" },
];

/**
 * The product demonstration.
 *
 * An API has no screens to photograph, so what gets exhibited is the thing it
 * emits: the event stream from one real checkout, two seconds start to finish.
 */
export function Lifecycle() {
  return (
    <section id="lifecycle" className="scroll-mt-16 border-b border-border">
      <Container className="py-20 sm:py-24 lg:py-28">
        <div className="grid gap-14 lg:grid-cols-[0.85fr_1.15fr] lg:gap-16">
          <div className="rise-on-scroll">
            <Eyebrow>The lifecycle</Eyebrow>
            <h2 className="mt-5 text-3xl leading-[1.15] font-semibold tracking-[-0.02em] text-balance sm:text-4xl">
              Watch a payment settle.
            </h2>
            <p className="mt-6 max-w-md text-[15px] leading-7 text-muted">
              One checkout publishes six events. Your service subscribes to the
              ones it cares about and learns the outcome without polling
              anything.
            </p>
            <p className="mt-4 max-w-md text-[15px] leading-7 text-muted">
              Events are written to the database in the same transaction as the
              state change that produced them, then published from there. A
              crash between the two leaves a row to recover, not a lost event.
            </p>
            <p className="mt-6 max-w-md border-l border-border-strong pl-4 font-mono text-xs leading-6 text-faint">
              Delivery is at least once. Consumers deduplicate on event_id,
              tolerate unknown fields, and never assume order.
            </p>
          </div>

          <div className="rise-on-scroll">
            <Artifact label="paycore.events" meta="topic exchange">
              <ol className="min-w-[34rem] divide-y divide-border font-mono text-[13px]">
                {events.map((event) => (
                  <li
                    key={event.type}
                    className="flex items-center gap-5 px-4 py-2.5"
                  >
                    <span className="shrink-0 text-faint">{event.at}</span>
                    <span className="shrink-0 grow text-foreground">
                      {event.type}
                    </span>
                    <span className="shrink-0 text-faint">
                      {event.aggregate}
                    </span>
                    <span className="w-24 shrink-0 text-right text-muted">
                      {event.state}
                    </span>
                  </li>
                ))}
              </ol>
            </Artifact>

            <div className="mt-10">
              <h3 className="font-mono text-xs tracking-[0.18em] text-faint uppercase">
                States a subscription can hold
              </h3>
              <dl className="mt-4 grid gap-x-8 gap-y-3 sm:grid-cols-2">
                {states.map((state) => (
                  <div
                    key={state.name}
                    className="flex items-baseline gap-3 border-b border-border pb-3"
                  >
                    <dt className="font-mono text-[13px] text-foreground">
                      {state.name}
                    </dt>
                    <dd className="text-[13px] text-faint">{state.note}</dd>
                  </div>
                ))}
              </dl>
              <p className="mt-5 text-[15px] leading-7 text-muted">
                Every transition is validated. There is no code path that sets
                a subscription active without a payment behind it.
              </p>
            </div>
          </div>
        </div>
      </Container>
    </section>
  );
}
