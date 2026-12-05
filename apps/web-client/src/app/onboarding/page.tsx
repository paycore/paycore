import type { Metadata } from "next";

import { OnboardingWizard } from "@/components/onboarding/wizard";
import { getSession } from "@/lib/api/server";

export const metadata: Metadata = {
  title: "Get started",
  description:
    "Set up paycore end to end: a credential, your billing details, a package, a customer, and a first subscription that actually settles.",
};

/**
 * Onboarding is a client wizard because every step is a write against the
 * API and the whole thing is one continuous conversation with it — but the
 * session check is done here, on the server, so the wizard knows whether to
 * open by asking for a credential.
 */
export default async function OnboardingPage() {
  const session = await getSession();

  return (
    <div className="min-h-screen bg-paper">
      <OnboardingWizard hasSession={session.authenticated} sessionLabel={session.label} />
    </div>
  );
}
