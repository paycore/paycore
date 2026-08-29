import { ButtonLink } from "@/components/ui/button";
import { Container } from "@/components/ui/container";

export function FinalCta() {
  return (
    <section className="border-b border-border">
      <Container className="py-20 sm:py-24 lg:py-28">
        <div className="rise-on-scroll flex flex-col items-start gap-8 rounded-card border border-border px-6 py-12 sm:px-10 lg:flex-row lg:items-center lg:justify-between lg:px-14 lg:py-16">
          <div className="max-w-xl">
            <h2 className="text-3xl leading-[1.15] font-semibold tracking-[-0.02em] text-balance sm:text-4xl">
              Take your first payment.
            </h2>
            <p className="mt-4 text-[15px] leading-7 text-muted">
              Start with a plan and a customer. The provider credentials can
              wait — there is a local stub that settles collections the same way
              the real one does.
            </p>
          </div>

          <div className="flex shrink-0 flex-col gap-3 sm:flex-row">
            <ButtonLink href="#integrate">Start building</ButtonLink>
            <ButtonLink href="#lifecycle" variant="secondary">
              Read the API
            </ButtonLink>
          </div>
        </div>
      </Container>
    </section>
  );
}
