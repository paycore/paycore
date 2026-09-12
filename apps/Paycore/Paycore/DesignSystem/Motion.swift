//
//  Motion.swift
//  Paycore
//
//  Pow effects, gated on the system's motion setting.
//
//  Pow does not consult `accessibilityReduceMotion` itself, so every effect in
//  this app goes through here. `changeEffect` takes an `isEnabled` autoclosure,
//  which is the cheap place to switch them off: the haptic and the state change
//  still happen, only the animation is dropped.
//

import Pow
import SwiftUI

extension View {
    /// A Pow change effect that yields to Reduce Motion.
    func motionEffect<V: Equatable>(
        _ effect: AnyChangeEffect,
        value: V,
        enabled: Bool = true
    ) -> some View {
        modifier(MotionEffect(effect: effect, value: value, enabled: enabled))
    }
}

private struct MotionEffect<V: Equatable>: ViewModifier {
    @Environment(\.accessibilityReduceMotion) private var reduceMotion

    let effect: AnyChangeEffect
    let value: V
    let enabled: Bool

    func body(content: Content) -> some View {
        content.changeEffect(effect, value: value, isEnabled: enabled && !reduceMotion)
    }
}

/// Haptics are not motion — they stay on when animation is reduced, and are
/// often the only feedback a low-vision or motion-sensitive user gets.
extension View {
    func hapticEffect<V: Equatable>(
        _ type: UINotificationFeedbackGenerator.FeedbackType,
        value: V
    ) -> some View {
        changeEffect(.feedback(hapticNotification: type), value: value)
    }

    func hapticImpact<V: Equatable>(
        _ style: UIImpactFeedbackGenerator.FeedbackStyle,
        value: V
    ) -> some View {
        changeEffect(.feedback(hapticImpact: style), value: value)
    }
}

/// The press behaviour for every filled or outlined button in the app —
/// Pow's `pushDown` rather than a hand-rolled scale, and skipped entirely
/// when the system asks for reduced motion.
struct PressableButtonStyle: ButtonStyle {
    @Environment(\.accessibilityReduceMotion) private var reduceMotion

    func makeBody(configuration: Configuration) -> some View {
        configuration.label
            .conditionalEffect(.pushDown, condition: !reduceMotion && configuration.isPressed)
    }
}

extension ButtonStyle where Self == PressableButtonStyle {
    static var pressable: PressableButtonStyle { PressableButtonStyle() }
}
