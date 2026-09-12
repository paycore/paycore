import {
  Accordion,
  AccordionContent,
  AccordionItem,
  AccordionTrigger,
} from "@/components/ui/accordion";
import { Container } from "@/components/ui/container";
import { Reveal } from "@/components/ui/reveal";

const faqs = [
  {
    q: "What happens when a customer has no money on the 28th?",
    a: "The renewal fails and the subscription moves to past due, which keeps their access alive while the retries run. You choose how long that grace period lasts. If the retries are exhausted, it expires — nobody is cut off by a single failed collection.",
  },
  {
    q: "Do you hold my customers' money?",
    a: "No. The collection goes through the payment provider and settles to your account with them. Paycore records what happened, decides what it means for the subscription, and tells your systems.",
  },
  {
    q: "Can I sell something that is not a subscription?",
    a: "Yes. A package with a one-off price is charged once and grants access outright, with nothing ever coming due again. It is the same API call as a subscription; the package decides which it is.",
  },
  {
    q: "What if a payment succeeds but the webhook never arrives?",
    a: "A reconciliation job asks the provider what actually happened to every payment still believed to be in flight, and applies the answer. Webhooks are treated as a fast path, never as the only source of truth.",
  },
  {
    q: "How do I know who is paid up?",
    a: "Ask the API whether a customer is entitled, and cache the answer. It stays true through trials, grace periods and cancellations, so your application never has to work out the billing rules itself.",
  },
  {
    q: "Which currencies and providers do you support?",
    a: "Kwacha through Lipila today. The provider sits behind an adapter, so adding another one is a new adapter rather than a change to how subscriptions or payments work.",
  },
];

export function Faq() {
  return (
    <section
      id="faq"
      className="scroll-mt-20 border-t border-border bg-paper py-20 sm:py-24 lg:py-28"
    >
      <Container className="grid gap-12 lg:grid-cols-[0.8fr_1.2fr] lg:gap-16">
        <Reveal>
          <p className="font-mono text-xs tracking-[0.16em] text-brand-ink uppercase">
            Questions
          </p>
          <h2 className="mt-4 text-3xl leading-[1.12] font-semibold tracking-[-0.025em] text-balance sm:text-[2.6rem]">
            The things people ask first.
          </h2>
          <p className="mt-5 max-w-sm text-[17px] leading-8 text-muted-foreground">
            Mostly about what happens when something goes wrong, which is the
            right thing to ask a payments company.
          </p>
        </Reveal>

        <Reveal delay={0.08}>
          <Accordion type="single" collapsible className="w-full">
            {faqs.map((faq, index) => (
              <AccordionItem key={faq.q} value={`item-${index}`}>
                <AccordionTrigger className="py-5 text-left text-[17px] font-medium hover:no-underline">
                  {faq.q}
                </AccordionTrigger>
                <AccordionContent className="pb-5 text-[15px] leading-7 text-muted-foreground">
                  {faq.a}
                </AccordionContent>
              </AccordionItem>
            ))}
          </Accordion>
        </Reveal>
      </Container>
    </section>
  );
}
