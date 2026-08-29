import { Artifact, Payload } from "@/components/ui/artifact";
import { ButtonLink } from "@/components/ui/button";
import { Container } from "@/components/ui/container";
import { Eyebrow } from "@/components/ui/eyebrow";

/*
 * A real request and its real response, taken from the running service.
 *
 * It is the whole product argument in twelve lines: you ask for a
 * subscription, and what comes back is INCOMPLETE. Nobody is entitled to
 * anything until the money actually moves.
 */
const request = `POST /api/v1/subscriptions
Idempotency-Key: checkout-8f21

{
  "customer_id": "cus_01M14FXCSVTFF85MT0XDWB8BSK",
  "plan_id":     "plan_01M14FXCT0ZFRKZBCWZQEMH8H4"
}`;

const response = `201 Created

{
  "subscription": {
    "id":       "sub_01M14FXCT5P73985YBSW53011S",
    "status":   "INCOMPLETE",
    "entitled": false
  },
  "payment_id": "pay_01M14FXCTBKY0GMQRBM6QNM3EY"
}`;

export function Hero() {
  return (
    <section className="border-b border-border">
      <Container className="grid gap-14 py-20 sm:py-24 lg:grid-cols-[1.05fr_1fr] lg:gap-16 lg:py-28">
        <div className="flex flex-col items-start">
          <div className="rise-in">
            <Eyebrow>Payments infrastructure &middot; Zambia</Eyebrow>
          </div>

          <h1 className="rise-in rise-delay-1 mt-6 text-[2.6rem] leading-[1.04] font-semibold tracking-[-0.035em] text-balance sm:text-6xl lg:text-[4.15rem]">
            Subscriptions and payments, exactly once.
          </h1>

          <p className="rise-in rise-delay-2 mt-6 max-w-xl text-lg leading-8 text-muted">
            Recurring billing and mobile-money collections on one API.
            Idempotent by construction, auditable by default, and honest about
            what has not settled yet.
          </p>

          <div className="rise-in rise-delay-3 mt-9 flex flex-col gap-3 sm:flex-row sm:items-center">
            <ButtonLink href="#integrate">Start building</ButtonLink>
            <ButtonLink href="#lifecycle" variant="secondary">
              See a payment settle
            </ButtonLink>
          </div>

          <p className="rise-in rise-delay-3 mt-8 font-mono text-xs leading-6 text-faint">
            Collections through Lipila. The provider is an adapter, not a
            dependency.
          </p>
        </div>

        <div className="rise-in rise-delay-2 flex flex-col gap-3">
          <Artifact label="Request" meta="your backend">
            <Payload code={request} />
          </Artifact>

          <Artifact label="Response" meta="paycore">
            <Payload code={response} />
          </Artifact>

          <p className="px-1 text-sm leading-6 text-muted">
            <span className="font-mono text-foreground">INCOMPLETE</span> is the
            correct answer. The subscription becomes active when the provider
            confirms the money moved — never because a client said so.
          </p>
        </div>
      </Container>
    </section>
  );
}
