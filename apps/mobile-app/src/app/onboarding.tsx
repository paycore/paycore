import * as Haptics from 'expo-haptics';
import { useRouter } from 'expo-router';
import { useCallback, useState } from 'react';
import { Pressable, View, useWindowDimensions } from 'react-native';
import Animated, {
  interpolate,
  runOnJS,
  useAnimatedRef,
  useAnimatedReaction,
  useAnimatedStyle,
  useDerivedValue,
  useScrollViewOffset,
  type SharedValue,
} from 'react-native-reanimated';
import { useSafeAreaInsets } from 'react-native-safe-area-context';

import { OnboardingButton } from '@/components/onboarding/onboarding-button';
import { OnboardingProgress } from '@/components/onboarding/onboarding-progress';
import { OnboardingVisual } from '@/components/onboarding/onboarding-visual';
import { ThemedText } from '@/components/themed-text';
import { ONBOARDING_STEPS, type OnboardingStep } from '@/constants/onboarding';
import { MaxContentWidth, Spacing } from '@/constants/theme';
import { useOnboarding } from '@/hooks/use-onboarding';
import { useTheme } from '@/hooks/use-theme';

export default function OnboardingScreen() {
  const theme = useTheme();
  const router = useRouter();
  const insets = useSafeAreaInsets();
  const { width } = useWindowDimensions();
  const { complete } = useOnboarding();

  const scrollRef = useAnimatedRef<Animated.ScrollView>();
  const offset = useScrollViewOffset(scrollRef);
  const [index, setIndex] = useState(0);

  // Fractional page position: 1.5 means halfway between the second and third
  // step. Everything on screen is driven from this, so the whole page tracks
  // the finger instead of snapping when the swipe ends.
  const page = useDerivedValue(() => (width > 0 ? offset.value / width : 0));

  useAnimatedReaction(
    () => Math.round(page.value),
    (current, previous) => {
      if (previous !== null && current !== previous) {
        runOnJS(setIndex)(current);
      }
    }
  );

  const finish = useCallback(() => {
    complete();
    router.replace('/');
  }, [complete, router]);

  const advance = useCallback(() => {
    if (index >= ONBOARDING_STEPS.length - 1) {
      finish();
      return;
    }
    scrollRef.current?.scrollTo({ x: (index + 1) * width, animated: true });
  }, [finish, index, scrollRef, width]);

  const skip = useCallback(() => {
    if (process.env.EXPO_OS === 'ios') {
      Haptics.selectionAsync();
    }
    finish();
  }, [finish]);

  const isLastStep = index === ONBOARDING_STEPS.length - 1;

  // The skip control retires on the final step, where the primary action says
  // the same thing.
  const skipStyle = useAnimatedStyle(() => ({
    opacity: interpolate(page.value, [ONBOARDING_STEPS.length - 2, ONBOARDING_STEPS.length - 1], [1, 0], 'clamp'),
  }));

  return (
    <View style={{ flex: 1, backgroundColor: theme.background }}>
      <View
        style={{
          paddingTop: insets.top + Spacing.three,
          paddingHorizontal: Spacing.four,
          flexDirection: 'row',
          alignItems: 'center',
          justifyContent: 'space-between',
        }}>
        <OnboardingProgress count={ONBOARDING_STEPS.length} page={page} />

        <Animated.View style={skipStyle} pointerEvents={isLastStep ? 'none' : 'auto'}>
          <Pressable
            accessibilityRole="button"
            accessibilityLabel="Skip onboarding"
            hitSlop={12}
            onPress={skip}>
            <ThemedText type="small" themeColor="textSecondary">
              Skip
            </ThemedText>
          </Pressable>
        </Animated.View>
      </View>

      <Animated.ScrollView
        ref={scrollRef}
        horizontal
        pagingEnabled
        showsHorizontalScrollIndicator={false}
        scrollEventThrottle={16}
        style={{ flex: 1 }}>
        {ONBOARDING_STEPS.map((step, stepIndex) => (
          <Step key={step.key} step={step} index={stepIndex} page={page} width={width} />
        ))}
      </Animated.ScrollView>

      <View
        style={{
          paddingHorizontal: Spacing.four,
          paddingBottom: insets.bottom + Spacing.four,
          paddingTop: Spacing.three,
          gap: Spacing.three,
          width: '100%',
          maxWidth: MaxContentWidth,
          alignSelf: 'center',
        }}>
        <OnboardingButton label={isLastStep ? 'Get started' : 'Continue'} onPress={advance} />
      </View>
    </View>
  );
}

function Step({
  step,
  index,
  page,
  width,
}: {
  step: OnboardingStep;
  index: number;
  page: SharedValue<number>;
  width: number;
}) {
  // The visual travels furthest, the copy trails it, which reads as depth
  // rather than as one flat pane sliding by.
  const visualStyle = useAnimatedStyle(() => {
    const distance = page.value - index;
    return {
      opacity: interpolate(distance, [-1, 0, 1], [0, 1, 0], 'clamp'),
      transform: [
        { translateX: interpolate(distance, [-1, 0, 1], [width * 0.3, 0, -width * 0.3], 'clamp') },
        { scale: interpolate(distance, [-1, 0, 1], [0.82, 1, 0.82], 'clamp') },
      ],
    };
  });

  const copyStyle = useAnimatedStyle(() => {
    const distance = page.value - index;
    return {
      opacity: interpolate(distance, [-0.7, 0, 0.7], [0, 1, 0], 'clamp'),
      transform: [
        { translateX: interpolate(distance, [-1, 0, 1], [width * 0.12, 0, -width * 0.12], 'clamp') },
        { translateY: interpolate(distance, [-1, 0, 1], [24, 0, 24], 'clamp') },
      ],
    };
  });

  return (
    <View
      style={{
        width,
        alignItems: 'center',
        justifyContent: 'center',
        paddingHorizontal: Spacing.four,
        gap: Spacing.five,
      }}>
      <Animated.View style={visualStyle}>
        <OnboardingVisual step={step.key} />
      </Animated.View>

      <Animated.View
        style={[
          { gap: Spacing.three, width: '100%', maxWidth: 420, alignSelf: 'center' },
          copyStyle,
        ]}>
        <ThemedText
          type="small"
          themeColor="textTertiary"
          style={{ textTransform: 'uppercase', letterSpacing: 1.6, fontWeight: '600' }}>
          {step.eyebrow}
        </ThemedText>

        <ThemedText style={{ fontSize: 40, lineHeight: 44, fontWeight: '600', letterSpacing: -1 }}>
          {step.title}
        </ThemedText>

        <ThemedText themeColor="textSecondary" style={{ fontSize: 16, lineHeight: 24 }}>
          {step.body}
        </ThemedText>
      </Animated.View>
    </View>
  );
}
