import { useCallback } from 'react';

import { useStorage } from '@/hooks/use-storage';

const ONBOARDING_KEY = 'onboarding.completed.v1';

/**
 * Whether the person has been through onboarding.
 *
 * The key is versioned so a future rewrite of the flow can show itself again
 * without having to reason about what an old value meant.
 */
export function useOnboarding() {
  const [completed, setCompleted] = useStorage(ONBOARDING_KEY, false);

  const complete = useCallback(() => setCompleted(true), [setCompleted]);
  const reset = useCallback(() => setCompleted(false), [setCompleted]);

  return { completed, complete, reset };
}
