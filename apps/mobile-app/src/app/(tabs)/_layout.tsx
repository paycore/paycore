import { Redirect } from 'expo-router';

import AppTabs from '@/components/app-tabs';
import { useOnboarding } from '@/hooks/use-onboarding';

export default function TabLayout() {
  const { completed } = useOnboarding();

  // The check is synchronous, so this decides on the first render: nobody sees
  // a flash of the tab bar before onboarding appears.
  if (!completed) {
    return <Redirect href="/onboarding" />;
  }

  return <AppTabs />;
}
