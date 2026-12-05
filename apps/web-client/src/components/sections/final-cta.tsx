import Image from "next/image";
import Link from "next/link";
import { ArrowRight } from "lucide-react";

import { Button } from "@/components/ui/button";
import { Container } from "@/components/ui/container";
import { Reveal } from "@/components/ui/reveal";

export function FinalCta() {
  return (
    <section id="start" className="scroll-mt-20 bg-background py-20 sm:py-24 lg:py-28">
      <Container>
        <Reveal>
          <div className="grid overflow-hidden rounded-2xl bg-brand lg:grid-cols-[1.1fr_0.9fr]">
            <div className="px-6 py-12 sm:px-10 sm:py-14 lg:px-14 lg:py-16">
              <h2 className="text-3xl leading-[1.12] font-semibold tracking-[-0.025em] text-balance text-white sm:text-[2.6rem]">
                Take your first payment this week.
              </h2>
              <p className="mt-5 max-w-md text-[17px] leading-8 text-white/85">
                Set up a package, add a customer, and watch a collection settle.
                Provider credentials can come later — there is a sandbox that
                behaves exactly like the real thing.
              </p>

              <div className="mt-9 flex flex-col gap-3 sm:flex-row">
                <Button
                  asChild
                  size="lg"
                  className="h-12 bg-white px-6 text-[15px] text-brand-ink hover:bg-white/90"
                >
                  <Link href="/onboarding">
                    Open an account
                    <ArrowRight className="size-4" aria-hidden />
                  </Link>
                </Button>
                <Button
                  asChild
                  size="lg"
                  variant="outline"
                  className="h-12 border-white/35 bg-transparent px-6 text-[15px] text-white hover:bg-white/10 hover:text-white"
                >
                  <Link href="/docs/quickstart">Read the quickstart</Link>
                </Button>
              </div>
            </div>

            <div className="relative min-h-[16rem] lg:min-h-full">
              <Image
                src="/images/counter.jpg"
                alt="A shop owner at her counter"
                fill
                sizes="(max-width: 1024px) 100vw, 40vw"
                className="object-cover"
              />
            </div>
          </div>
        </Reveal>
      </Container>
    </section>
  );
}
