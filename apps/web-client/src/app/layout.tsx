import type { Metadata } from "next";
import { IBM_Plex_Mono, Instrument_Sans } from "next/font/google";

import "./globals.css";

/*
 * Instrument Sans has more character at display sizes than a neutral grotesk,
 * which matters on a page carrying no colour and no imagery. IBM Plex Mono
 * sets everything the system actually emits — identifiers, statuses, payloads
 * — so the machine's voice is visibly distinct from ours.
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
    default: "Paycore — subscriptions and payments, exactly once",
    template: "%s — Paycore",
  },
  description:
    "Recurring billing and mobile-money collections for Zambia on one API. Idempotent by construction, auditable by default.",
  openGraph: {
    title: "Paycore — subscriptions and payments, exactly once",
    description:
      "Recurring billing and mobile-money collections for Zambia on one API. Idempotent by construction, auditable by default.",
    type: "website",
    locale: "en_ZM",
  },
  robots: { index: true, follow: true },
};

export default function RootLayout({ children }: LayoutProps<"/">) {
  return (
    <html
      lang="en"
      className={`${instrumentSans.variable} ${plexMono.variable} h-full antialiased`}
    >
      <body className="flex min-h-full flex-col bg-background text-foreground">
        <a
          href="#main"
          className="sr-only rounded-card border border-border bg-background px-4 py-2 text-sm focus:not-sr-only focus:absolute focus:top-4 focus:left-4 focus:z-50"
        >
          Skip to content
        </a>
        {children}
      </body>
    </html>
  );
}
