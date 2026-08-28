/**
 * Below are the colors that are used in the app. The colors are defined in the light and dark mode.
 * There are many other ways to style your app. For example, [Nativewind](https://www.nativewind.dev/), [Tamagui](https://tamagui.dev/), [unistyles](https://reactnativeunistyles.vercel.app), etc.
 */

import '@/global.css';

import { Platform } from 'react-native';

/**
 * The palette is strictly monochrome: pure black and white with neutral greys
 * between them, and no hue anywhere. Emphasis comes from contrast, weight and
 * space rather than colour.
 *
 * `accent` is the high-contrast surface (black on light, white on dark) and
 * `onAccent` is what sits on top of it, so a primary button reads correctly in
 * both schemes without branching at the call site.
 */
export const Colors = {
  light: {
    text: '#000000',
    textSecondary: '#6B6B6B',
    textTertiary: '#9E9E9E',
    background: '#FFFFFF',
    backgroundElement: '#F2F2F2',
    backgroundSelected: '#E4E4E4',
    border: '#DCDCDC',
    accent: '#000000',
    onAccent: '#FFFFFF',
  },
  dark: {
    text: '#FFFFFF',
    textSecondary: '#9A9A9A',
    textTertiary: '#6B6B6B',
    background: '#000000',
    backgroundElement: '#141414',
    backgroundSelected: '#242424',
    border: '#2A2A2A',
    accent: '#FFFFFF',
    onAccent: '#000000',
  },
} as const;

export type ThemeColor = keyof typeof Colors.light & keyof typeof Colors.dark;

export const Fonts = Platform.select({
  ios: {
    /** iOS `UIFontDescriptorSystemDesignDefault` */
    sans: 'system-ui',
    /** iOS `UIFontDescriptorSystemDesignSerif` */
    serif: 'ui-serif',
    /** iOS `UIFontDescriptorSystemDesignRounded` */
    rounded: 'ui-rounded',
    /** iOS `UIFontDescriptorSystemDesignMonospaced` */
    mono: 'ui-monospace',
  },
  default: {
    sans: 'normal',
    serif: 'serif',
    rounded: 'normal',
    mono: 'monospace',
  },
  web: {
    sans: 'var(--font-display)',
    serif: 'var(--font-serif)',
    rounded: 'var(--font-rounded)',
    mono: 'var(--font-mono)',
  },
});

export const Spacing = {
  half: 2,
  one: 4,
  two: 8,
  three: 16,
  four: 24,
  five: 32,
  six: 64,
} as const;

export const BottomTabInset = Platform.select({ ios: 50, android: 80 }) ?? 0;
export const MaxContentWidth = 800;
