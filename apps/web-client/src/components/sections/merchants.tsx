import Image from "next/image";

import { Container } from "@/components/ui/container";
import { Reveal } from "@/components/ui/reveal";

/*
 * The human section. Wise runs founder portraits with quotes here; there are
 * no customers to quote yet, so this says who the platform is built for
 * instead — which is true, and reads as intent rather than as a borrowed
 * endorsement.
 */
export function Merchants() {
  return (
    <section className="relative isolate overflow-hidden">
      <div className="absolute inset-0 -z-10">
        <Image
          src="/images/market.jpg"
          alt=""
          aria-hidden
          fill
          sizes="100vw"
          className="object-cover object-center"
        />
        <div className="photo-scrim absolute inset-0" />
      </div>

      <Container className="py-24 sm:py-28 lg:py-36">
        <Reveal>
          <div className="max-w-2xl">
            <p className="font-mono text-xs tracking-[0.16em] text-brand-bright uppercase">
              Who it is for
            </p>
            <p className="mt-6 text-[1.7rem] leading-[1.3] font-semibold tracking-[-0.02em] text-balance text-white sm:text-[2.4rem]">
              The gym with two hundred members. The clinic billing monthly. The
              software company charging in kwacha instead of dollars.
            </p>
            <p className="mt-6 max-w-xl text-[17px] leading-8 text-white/80">
              Businesses that need to charge the same people every month
              without hiring someone to chase it. The money arrives the way
              their customers already pay — on the phone in their hand.
            </p>
          </div>
        </Reveal>
      </Container>
    </section>
  );
}
