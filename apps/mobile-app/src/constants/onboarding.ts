/** The four things someone needs to understand before they start. */
export type OnboardingStep = {
  /** Visual to render; each has a bespoke composition in onboarding-visual. */
  key: 'recurring' | 'collect' | 'ledger' | 'ready';
  eyebrow: string;
  title: string;
  body: string;
};

export const ONBOARDING_STEPS: readonly OnboardingStep[] = [
  {
    key: 'recurring',
    eyebrow: 'Subscriptions',
    title: 'Billing that\nruns itself',
    body: 'Plans renew on their own schedule. Trials, grace periods and retries are handled without anyone watching the calendar.',
  },
  {
    key: 'collect',
    eyebrow: 'Payments',
    title: 'Collect on\nthe handset',
    body: 'Mobile money and Card collection initiated from here and confirmed by the provider. A payment is never marked paid because a screen said so.',
  },
  {
    key: 'ledger',
    eyebrow: 'Records',
    title: 'Every attempt\nwritten down',
    body: 'Each try keeps its own record, with the provider reference attached. Nothing is overwritten and nothing disappears.',
  },
  {
    key: 'ready',
    eyebrow: 'Ready',
    title: 'That is the\nwhole idea',
    body: 'A small, correct core you can build a financial platform on. Start with a plan and take your first payment.',
  },
] as const;
