import Image from "next/image";
import { ArrowRight, ShieldCheck } from "lucide-react";

import { Button } from "@/components/ui/button";
import { Container } from "@/components/ui/container";
import { Reveal } from "@/components/ui/reveal";

export function Hero() {
  return (
    <section className="relative overflow-hidden bg-paper">
      {/* A single copper wash, placed so it sits behind the photograph rather
          than behind the copy. Decoration that stays out of the reading path. */}
      <div
        aria-hidden
        className="pointer-events-none absolute top-[-18rem] right-[-14rem] hidden size-[46rem] rounded-full bg-brand-tint-deep/70 blur-3xl lg:block"
      />

      <Container className="relative grid items-center gap-14 py-16 sm:py-20 lg:grid-cols-[1.02fr_1fr] lg:gap-16 lg:py-24">
        <div>
          <Reveal>
            <span className="inline-flex items-center gap-2 rounded-full border border-brand-tint-deep bg-brand-tint px-3.5 py-1.5 text-[13px] font-medium text-brand-ink">
              <span className="size-1.5 rounded-full bg-brand" aria-hidden />
              Built for Zambia. Collections in ZMW.
            </span>
          </Reveal>

          <Reveal delay={0.06}>
            <h1 className="mt-6 text-[2.75rem] leading-[1.03] font-semibold tracking-[-0.035em] text-balance sm:text-6xl lg:text-[4.25rem]">
              Get paid,{" "}
              <span className="text-brand-ink">on repeat</span>.
            </h1>
          </Reveal>

          <Reveal delay={0.12}>
            <p className="mt-6 max-w-xl text-lg leading-8 text-muted-foreground">
              Charge your customers every month, or just once. Paycore collects
              on their phone, chases the payments that fail, and tells you
              exactly who is paid up — so you can stop running billing out of a
              spreadsheet.
            </p>
          </Reveal>

          <Reveal delay={0.18}>
            <div className="mt-9 flex flex-col gap-3 sm:flex-row sm:items-center">
              <Button asChild size="lg" className="h-12 px-6 text-[15px]">
                <a href="#start">
                  Open an account
                  <ArrowRight className="size-4" aria-hidden />
                </a>
              </Button>
              <Button
                asChild
                size="lg"
                variant="outline"
                className="h-12 border-border-strong px-6 text-[15px]"
              >
                <a href="#how">See how it works</a>
              </Button>
            </div>
          </Reveal>

          <Reveal delay={0.24}>
            <p className="mt-8 flex items-center gap-2.5 text-sm text-muted-foreground">
              <ShieldCheck className="size-4 shrink-0 text-brand" aria-hidden />
              No card details ever touch your servers. Every payment is
              reconciled against the provider.
            </p>
          </Reveal>
        </div>

        <Reveal delay={0.1} className="relative">
          <div className="relative aspect-4/5 overflow-hidden rounded-2xl bg-secondary sm:aspect-3/2 lg:aspect-4/5">
            <Image
              src="/images/merchant-phone.jpg"
              alt="A trader at her fruit stall, taking a payment on her phone"
              fill
              priority
              sizes="(max-width: 1024px) 100vw, 44vw"
              className="object-cover"
            />
          </div>

          {/*
            The tangible proof point, the way Wise puts a live rate calculator
            in its hero: what the customer is actually on, and what happens
            next. Real shapes from the API, not a decorative chart.
          */}
          <div className="absolute -bottom-6 -left-2 w-[19rem] max-w-[88%] rounded-xl border border-border bg-card p-5 shadow-[0_18px_40px_-18px_rgb(23_18_15_/_0.35)] sm:-left-6">
            <div className="flex items-start justify-between gap-4">
              <div>
                <p className="text-[13px] text-muted-foreground">
                  Standard monthly
                </p>
                <p className="mt-1 font-mono text-2xl font-medium tracking-tight">
                  K250.00
                </p>
              </div>
              <span className="inline-flex items-center gap-1.5 rounded-full bg-brand-tint px-2.5 py-1 font-mono text-[11px] font-medium text-brand-ink">
                <span className="size-1.5 rounded-full bg-brand" aria-hidden />
                ACTIVE
              </span>
            </div>

            <dl className="mt-4 space-y-2 border-t border-border pt-4 text-[13px]">
              <div className="flex items-center justify-between gap-4">
                <dt className="text-muted-foreground">Next charge</dt>
                <dd className="font-mono">28 Sep</dd>
              </div>
              <div className="flex items-center justify-between gap-4">
                <dt className="text-muted-foreground">Collected by</dt>
                <dd className="font-mono">Mobile money</dd>
              </div>
            </dl>
          </div>
        </Reveal>
      </Container>
    </section>
  );
}
