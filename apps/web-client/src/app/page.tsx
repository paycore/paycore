import { SiteFooter } from "@/components/layout/site-footer";
import { SiteHeader } from "@/components/layout/site-header";
import { Developers } from "@/components/sections/developers";
import { Faq } from "@/components/sections/faq";
import { FinalCta } from "@/components/sections/final-cta";
import { Guarantees } from "@/components/sections/guarantees";
import { Hero } from "@/components/sections/hero";
import { HowItWorks } from "@/components/sections/how-it-works";
import { Merchants } from "@/components/sections/merchants";
import { Packages } from "@/components/sections/packages";
import { TrustBand } from "@/components/sections/trust-band";

/*
 * The page alternates paper, white and ink so it has rhythm when you scroll
 * it, and puts a photograph or a real artefact in every other section so it
 * never becomes a wall of text.
 */
export default function Home() {
  return (
    <>
      <SiteHeader />
      <main id="main">
        <Hero />
        <TrustBand />
        <HowItWorks />
        <Packages />
        <Guarantees />
        <Merchants />
        <Developers />
        <Faq />
        <FinalCta />
      </main>
      <SiteFooter />
    </>
  );
}
