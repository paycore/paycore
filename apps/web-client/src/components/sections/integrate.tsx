import { Artifact, Payload } from "@/components/ui/artifact";
import { Container } from "@/components/ui/container";
import { Eyebrow } from "@/components/ui/eyebrow";

const create = `curl https://api.paycore.dev/api/v1/subscriptions \\
  -H 'X-Api-Key: $PAYCORE_KEY' \\
  -H 'Idempotency-Key: checkout-8f21' \\
  -d '{
    "customer_id": "cus_...",
    "plan_id":     "plan_..."
  }'`;

const entitle = `GET /api/v1/customers/cus_.../subscriptions

{
  "data": [
    {
      "status":             "ACTIVE",
      "entitled":           true,
      "current_period_end": "2026-09-28T15:30:48Z"
    }
  ]
}`;

const steps = [
  {
    index: "01",
    title: "Your backend holds the key",
    body: "An API key is a full-access credential, so it stays server-side. Your users' devices talk to your application; your application talks to paycore.",
  },
  {
    index: "02",
    title: "Map your users onto customers",
    body: "One customer per user, linked by the id your system already uses. Creation is idempotent on it, so you can do it lazily at first checkout.",
  },
  {
    index: "03",
    title: "Ask one question at request time",
    body: "Is this customer entitled? Cache the answer, invalidate it on the subscription events, and keep the network call out of your hot path.",
  },
];

export function Integrate() {
  return (
    <section id="integrate" className="scroll-mt-16 border-b border-border">
      <Container className="py-20 sm:py-24 lg:py-28">
        <div className="rise-on-scroll max-w-2xl">
          <Eyebrow>Integrate</Eyebrow>
          <h2 className="mt-5 text-3xl leading-[1.15] font-semibold tracking-[-0.02em] text-balance sm:text-4xl">
            Two calls and a queue.
          </h2>
          <p className="mt-6 text-[15px] leading-7 text-muted">
            Sell the package, then ask whether the customer may use it. The
            event stream keeps your side in step without polling.
          </p>
        </div>

        <div className="mt-14 grid gap-4 lg:grid-cols-2">
          <Artifact
            label="Sell a package"
            meta="POST"
            className="rise-on-scroll"
          >
            <Payload code={create} />
          </Artifact>
          <Artifact
            label="Check entitlement"
            meta="GET"
            className="rise-on-scroll"
          >
            <Payload code={entitle} />
          </Artifact>
        </div>

        <ol className="mt-14 grid border-t border-border lg:grid-cols-3">
          {steps.map((step) => (
            <li
              key={step.index}
              className="rise-on-scroll border-b border-border py-8 lg:border-b-0 lg:border-r lg:px-8 lg:first:pl-0 lg:last:border-r-0 lg:last:pr-0"
            >
              <p className="font-mono text-xs text-faint">{step.index}</p>
              <h3 className="mt-4 text-base font-semibold tracking-[-0.01em]">
                {step.title}
              </h3>
              <p className="mt-3 text-[15px] leading-7 text-muted">
                {step.body}
              </p>
            </li>
          ))}
        </ol>
      </Container>
    </section>
  );
}
