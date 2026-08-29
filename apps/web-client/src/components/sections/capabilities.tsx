import { Container } from "@/components/ui/container";
import { Eyebrow } from "@/components/ui/eyebrow";

const capabilities = [
  {
    index: "01",
    title: "Subscriptions",
    body: "Plans, trials, billing periods and grace periods. Renewals run themselves on a schedule that survives deploys, crashes and replicas.",
    detail: "Month-end billing clamps to the last day rather than drifting.",
  },
  {
    index: "02",
    title: "Mobile money",
    body: "Collections initiated here and confirmed by the provider out of band, on the customer's handset. Every attempt keeps its own record.",
    detail: "Failures are classified before anything is retried.",
  },
  {
    index: "03",
    title: "One-off packages",
    body: "The same API sells something bought once. It grants the entitlement outright, with no period end and nothing ever coming due again.",
    detail: "A plan is recurring or it is not. Nothing else changes.",
  },
];

/**
 * Three capabilities set as an editorial column list rather than as cards.
 * Hairlines separate them; nothing floats, glows or casts a shadow, because
 * none of that would tell the reader anything.
 */
export function Capabilities() {
  return (
    <section id="capabilities" className="scroll-mt-16 border-b border-border">
      <Container className="py-20 sm:py-24 lg:py-28">
        <div className="rise-on-scroll max-w-2xl">
          <Eyebrow>What it does</Eyebrow>
          <h2 className="mt-5 text-3xl leading-[1.15] font-semibold tracking-[-0.02em] text-balance sm:text-4xl">
            Three things, done properly.
          </h2>
        </div>

        <ul className="mt-14 grid border-t border-border lg:grid-cols-3">
          {capabilities.map((capability) => (
            <li
              key={capability.index}
              className="rise-on-scroll border-b border-border py-8 lg:border-b-0 lg:border-r lg:px-8 lg:first:pl-0 lg:last:border-r-0 lg:last:pr-0"
            >
              <p className="font-mono text-xs text-faint">{capability.index}</p>
              <h3 className="mt-4 text-xl font-semibold tracking-[-0.01em]">
                {capability.title}
              </h3>
              <p className="mt-3 text-[15px] leading-7 text-muted">
                {capability.body}
              </p>
              <p className="mt-4 border-t border-border pt-4 font-mono text-xs leading-5 text-faint">
                {capability.detail}
              </p>
            </li>
          ))}
        </ul>
      </Container>
    </section>
  );
}
