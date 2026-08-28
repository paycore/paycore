import { useEffect } from 'react';
import { View } from 'react-native';
import Animated, {
  cancelAnimation,
  Easing,
  interpolate,
  useAnimatedStyle,
  useReducedMotion,
  useSharedValue,
  withRepeat,
  withTiming,
} from 'react-native-reanimated';

import type { OnboardingStep } from '@/constants/onboarding';
import { useTheme } from '@/hooks/use-theme';

/**
 * The four onboarding visuals.
 *
 * They are drawn from views rather than images: shapes stay crisp at any
 * density, invert cleanly between light and dark, and cost nothing to ship.
 * Everything here is black, white or a neutral grey — the compositions carry
 * the meaning, not colour.
 */

export const VISUAL_SIZE = 240;

/** A progress value that loops from 0 to 1 forever. */
function useLoop(duration: number, reverse = false) {
  const progress = useSharedValue(0);
  const reducedMotion = useReducedMotion();

  useEffect(() => {
    if (reducedMotion) {
      // Respect the system setting: hold the composition at rest rather than
      // animating it at all.
      progress.value = reverse ? 0.5 : 0;
      return;
    }

    progress.value = 0;
    progress.value = withRepeat(
      withTiming(1, { duration, easing: reverse ? Easing.inOut(Easing.quad) : Easing.linear }),
      -1,
      reverse
    );

    return () => cancelAnimation(progress);
  }, [duration, progress, reducedMotion, reverse]);

  return progress;
}

export function OnboardingVisual({ step }: { step: OnboardingStep['key'] }) {
  switch (step) {
    case 'recurring':
      return <RecurringVisual />;
    case 'collect':
      return <CollectVisual />;
    case 'ledger':
      return <LedgerVisual />;
    case 'ready':
      return <ReadyVisual />;
  }
}

/** Concentric rings with a dot orbiting them: a cycle that keeps coming round. */
function RecurringVisual() {
  const theme = useTheme();
  const spin = useLoop(14000);
  const counterSpin = useLoop(9000);

  const orbit = useAnimatedStyle(() => ({
    transform: [{ rotate: `${interpolate(spin.value, [0, 1], [0, 360])}deg` }],
  }));

  const innerOrbit = useAnimatedStyle(() => ({
    transform: [{ rotate: `${interpolate(counterSpin.value, [0, 1], [360, 0])}deg` }],
  }));

  return (
    <View style={{ width: VISUAL_SIZE, height: VISUAL_SIZE, alignItems: 'center', justifyContent: 'center' }}>
      <View
        style={{
          position: 'absolute',
          width: VISUAL_SIZE,
          height: VISUAL_SIZE,
          borderRadius: VISUAL_SIZE / 2,
          borderWidth: 1,
          borderColor: theme.border,
          borderStyle: 'dashed',
        }}
      />

      <Animated.View
        style={[
          {
            position: 'absolute',
            width: VISUAL_SIZE,
            height: VISUAL_SIZE,
            alignItems: 'center',
          },
          orbit,
        ]}>
        <View
          style={{
            width: 14,
            height: 14,
            borderRadius: 7,
            backgroundColor: theme.text,
            marginTop: -7,
          }}
        />
      </Animated.View>

      <View
        style={{
          position: 'absolute',
          width: 164,
          height: 164,
          borderRadius: 82,
          borderWidth: 1.5,
          borderColor: theme.text,
        }}
      />

      <Animated.View
        style={[
          { position: 'absolute', width: 164, height: 164, alignItems: 'center' },
          innerOrbit,
        ]}>
        <View
          style={{
            width: 8,
            height: 8,
            borderRadius: 4,
            backgroundColor: theme.textSecondary,
            marginTop: -4,
          }}
        />
      </Animated.View>

      <View
        style={{
          width: 88,
          height: 88,
          borderRadius: 44,
          backgroundColor: theme.text,
          alignItems: 'center',
          justifyContent: 'center',
        }}>
        <View
          style={{
            width: 30,
            height: 30,
            borderRadius: 15,
            borderWidth: 3,
            borderColor: theme.background,
            borderRightColor: 'transparent',
          }}
        />
      </View>
    </View>
  );
}

/** A handset with a request pulsing out of it. */
function CollectVisual() {
  const theme = useTheme();
  const pulse = useLoop(2600);

  // Two rings share one clock, offset by half a cycle so they leave in
  // sequence. Written out rather than generated in a loop: useAnimatedStyle is
  // a hook and must be called unconditionally.
  const firstRing = useAnimatedStyle(() => ({
    opacity: interpolate(pulse.value, [0, 0.15, 1], [0, 0.5, 0], 'clamp'),
    transform: [{ scale: interpolate(pulse.value, [0, 1], [0.7, 1.9], 'clamp') }],
  }));

  const secondRing = useAnimatedStyle(() => {
    const shifted = (pulse.value + 0.5) % 1;
    return {
      opacity: interpolate(shifted, [0, 0.15, 1], [0, 0.5, 0], 'clamp'),
      transform: [{ scale: interpolate(shifted, [0, 1], [0.7, 1.9], 'clamp') }],
    };
  });

  return (
    <View style={{ width: VISUAL_SIZE, height: VISUAL_SIZE, alignItems: 'center', justifyContent: 'center' }}>
      {[firstRing, secondRing].map((style, index) => (
        <Animated.View
          key={index}
          style={[
            {
              position: 'absolute',
              width: 150,
              height: 150,
              borderRadius: 75,
              borderWidth: 1.5,
              borderColor: theme.text,
            },
            style,
          ]}
        />
      ))}

      <View
        style={{
          width: 116,
          height: 188,
          borderRadius: 26,
          borderCurve: 'continuous',
          borderWidth: 1.5,
          borderColor: theme.text,
          backgroundColor: theme.background,
          padding: 14,
          gap: 10,
          justifyContent: 'center',
        }}>
        <View style={{ height: 8, width: '55%', borderRadius: 4, backgroundColor: theme.backgroundSelected }} />
        <View style={{ height: 8, width: '80%', borderRadius: 4, backgroundColor: theme.backgroundSelected }} />
        <View
          style={{
            marginTop: 6,
            height: 34,
            borderRadius: 10,
            borderCurve: 'continuous',
            backgroundColor: theme.text,
          }}
        />
        <View style={{ height: 8, width: '40%', borderRadius: 4, backgroundColor: theme.backgroundSelected }} />
      </View>
    </View>
  );
}

/** A ledger: rows of records with a marker travelling down them. */
function LedgerVisual() {
  const theme = useTheme();
  const scan = useLoop(3800);

  const rows = [0.9, 0.62, 0.78, 0.45, 0.7];
  const rowHeight = 30;

  const marker = useAnimatedStyle(() => ({
    transform: [
      { translateY: interpolate(scan.value, [0, 1], [0, rowHeight * (rows.length - 1)]) },
    ],
  }));

  return (
    <View style={{ width: VISUAL_SIZE, height: VISUAL_SIZE, justifyContent: 'center' }}>
      <View style={{ flexDirection: 'row', gap: 16 }}>
        <View style={{ width: 1.5, backgroundColor: theme.border, borderRadius: 1 }} />

        <View style={{ flex: 1 }}>
          <Animated.View
            style={[
              {
                position: 'absolute',
                left: -24,
                width: 8,
                height: 8,
                borderRadius: 4,
                backgroundColor: theme.text,
                top: rowHeight / 2 - 4,
              },
              marker,
            ]}
          />

          {rows.map((width, index) => (
            <View
              key={index}
              style={{
                height: rowHeight,
                justifyContent: 'center',
                gap: 6,
              }}>
              <View
                style={{
                  height: 10,
                  width: `${width * 100}%`,
                  borderRadius: 5,
                  backgroundColor: index === rows.length - 1 ? theme.text : theme.backgroundSelected,
                }}
              />
            </View>
          ))}
        </View>

        <View
          style={{
            width: 44,
            height: 44,
            borderRadius: 22,
            borderWidth: 1.5,
            borderColor: theme.text,
            alignSelf: 'flex-end',
            alignItems: 'center',
            justifyContent: 'center',
          }}>
          <View
            style={{
              width: 16,
              height: 9,
              borderLeftWidth: 2.5,
              borderBottomWidth: 2.5,
              borderColor: theme.text,
              transform: [{ rotate: '-45deg' }],
              marginTop: -4,
            }}
          />
        </View>
      </View>
    </View>
  );
}

/** A core that breathes, with the ring closing around it. */
function ReadyVisual() {
  const theme = useTheme();
  const breathe = useLoop(2400, true);

  const core = useAnimatedStyle(() => ({
    transform: [{ scale: interpolate(breathe.value, [0, 1], [0.94, 1.06]) }],
  }));

  const halo = useAnimatedStyle(() => ({
    opacity: interpolate(breathe.value, [0, 1], [0.25, 0.6]),
    transform: [{ scale: interpolate(breathe.value, [0, 1], [1.06, 0.94]) }],
  }));

  return (
    <View style={{ width: VISUAL_SIZE, height: VISUAL_SIZE, alignItems: 'center', justifyContent: 'center' }}>
      <Animated.View
        style={[
          {
            position: 'absolute',
            width: 214,
            height: 214,
            borderRadius: 107,
            borderWidth: 1,
            borderColor: theme.text,
          },
          halo,
        ]}
      />

      <View
        style={{
          position: 'absolute',
          width: 168,
          height: 168,
          borderRadius: 84,
          borderWidth: 1.5,
          borderColor: theme.border,
        }}
      />

      <Animated.View
        style={[
          {
            width: 116,
            height: 116,
            borderRadius: 58,
            backgroundColor: theme.text,
            alignItems: 'center',
            justifyContent: 'center',
          },
          core,
        ]}>
        <View
          style={{
            width: 22,
            height: 22,
            borderTopWidth: 3,
            borderRightWidth: 3,
            borderColor: theme.background,
            transform: [{ rotate: '45deg' }],
            marginLeft: -6,
          }}
        />
      </Animated.View>
    </View>
  );
}
