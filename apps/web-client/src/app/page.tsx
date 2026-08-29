import { SiteFooter } from "@/components/layout/site-footer";
import { SiteHeader } from "@/components/layout/site-header";
import { Capabilities } from "@/components/sections/capabilities";
import { FinalCta } from "@/components/sections/final-cta";
import { Guarantees } from "@/components/sections/guarantees";
import { Hero } from "@/components/sections/hero";
import { Integrate } from "@/components/sections/integrate";
import { Lifecycle } from "@/components/sections/lifecycle";

/*
 * The landing page. Every part of it is a Server Component: there is no
 * interactivity here that HTML and CSS cannot express, so the page ships no
 * client JavaScript of its own.
 */
export default function Home() {
  return (
    <>
      <SiteHeader />
      <main id="main">
        <Hero />
        <Capabilities />
        <Lifecycle />
        <Guarantees />
        <Integrate />
        <FinalCta />
      </main>
      <SiteFooter />
    </>
  );
}
