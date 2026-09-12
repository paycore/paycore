import type { Metadata } from "next";
import { IBM_Plex_Mono, Instrument_Sans } from "next/font/google";

import "./globals.css";

/*
 * Instrument Sans carries the voice — it has more character at display sizes
 * than a neutral grotesk. IBM Plex Mono sets everything the system emits:
 * identifiers, amounts, statuses. Keeping the two apart means a reader can
 * tell at a glance whether they are being told something or shown something.
 */
const instrumentSans = Instrument_Sans({
  variable: "--font-instrument-sans",
  subsets: ["latin"],
  display: "swap",
});

const plexMono = IBM_Plex_Mono({
  variable: "--font-plex-mono",
  subsets: ["latin"],
  weight: ["400", "500"],
  display: "swap",
});

export const metadata: Metadata = {
  metadataBase: new URL("https://paycore.example"),
  title: {
    default: "Paycore — get paid, on repeat",
    template: "%s — Paycore",
  },
  description:
    "Subscriptions and mobile money for Zambian businesses. Charge monthly or once, collect on the handset, and know exactly what settled.",
  openGraph: {
    title: "Paycore — get paid, on repeat",
    description:
      "Subscriptions and mobile money for Zambian businesses. Charge monthly or once, collect on the handset, and know exactly what settled.",
    type: "website",
    locale: "en_ZM",
  },
  robots: { index: true, follow: true },
};

export default function RootLayout({ children }: LayoutProps<"/">) {
  return (
    <html
      lang="en"
      className={`${instrumentSans.variable} ${plexMono.variable} h-full`}
    >
      <body className="flex min-h-full flex-col">
        <a
          href="#main"
          className="sr-only rounded-lg border border-border bg-background px-4 py-2 text-sm font-medium focus:not-sr-only focus:absolute focus:top-4 focus:left-4 focus:z-50"
        >
          Skip to content
        </a>
        {children}
      </body>
    </html>
  );
}
