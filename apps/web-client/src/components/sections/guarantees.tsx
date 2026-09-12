import { Container } from "@/components/ui/container";
import { Reveal } from "@/components/ui/reveal";

const guarantees = [
  {
    rule: "Never charges twice",
    body: "Retries carry the same key, and the database enforces it. A dropped connection cannot become a second charge.",
  },
  {
    rule: "Never rounds your money",
    body: "Amounts are whole numbers of ngwee with the currency attached. No floating point anywhere near a balance.",
  },
  {
    rule: "Never overwrites a payment",
    body: "Every attempt keeps its own record with the provider's reference. Failed twice, paid on the third — all three are there.",
  },
  {
    rule: "Never takes your word for it",
    body: "A subscription activates when the provider confirms the money moved. Nothing a browser or an app says counts as proof.",
  },
  {
    rule: "Never loses an event",
    body: "Changes and the events describing them are written together, then published. An outage delays delivery; it does not drop it.",
  },
  {
    rule: "Never trusts the webhook alone",
    body: "Webhooks go missing. A reconciliation job asks the provider what really happened to anything still in flight.",
  },
];

/**
 * The dark band.
 *
 * This is where a Wise-style page would put testimonials and a Trustpilot
 * score. Paycore has no customers to quote yet, and fabricating them is not on
 * the table — so the trust argument is made out of what the system refuses to
 * do, which is verifiable today.
 */
export function Guarantees() {
  return (
    <section className="bg-ink py-20 text-white sm:py-24 lg:py-28">
      <Container>
        <Reveal>
          <div className="max-w-2xl">
            <p className="font-mono text-xs tracking-[0.16em] text-brand-bright uppercase">
              Where the money is concerned
            </p>
            <h2 className="mt-4 text-3xl leading-[1.12] font-semibold tracking-[-0.025em] text-balance sm:text-[2.6rem]">
              The promises worth making are the negative ones.
            </h2>
            <p className="mt-5 text-[17px] leading-8 text-white/70">
              Anyone can say they are reliable. These are the specific things
              the platform will not do, enforced in the code and in the database
              rather than left to whoever writes the next feature.
            </p>
          </div>
        </Reveal>

        <dl className="mt-14 grid gap-x-12 gap-y-10 sm:grid-cols-2">
          {guarantees.map((guarantee, index) => (
            <Reveal key={guarantee.rule} delay={(index % 2) * 0.08}>
              <div className="border-t border-white/15 pt-6">
                <dt className="flex items-baseline gap-3 text-lg font-semibold tracking-[-0.01em]">
                  <span
                    aria-hidden
                    className="size-1.5 shrink-0 translate-y-[-3px] rounded-full bg-brand-bright"
                  />
                  {guarantee.rule}
                </dt>
                <dd className="mt-3 text-[15px] leading-7 text-white/70">
                  {guarantee.body}
                </dd>
              </div>
            </Reveal>
          ))}
        </dl>
      </Container>
    </section>
  );
}
