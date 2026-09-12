//
//  OnboardingView.swift
//  Paycore
//
//  A paged walkthrough: one progress bar, one illustration, one claim, one
//  action. The layout follows the reference; the palette is the app's own —
//  another company's brand colours are theirs, not ours to wear.
//

import Pow
import SwiftUI

struct OnboardingView: View {
    var onFinish: () -> Void
    var onSignUp: () -> Void
    var onLogIn: () -> Void
    var onApple: () -> Void

    init(
        onFinish: @escaping () -> Void,
        onSignUp: (() -> Void)? = nil,
        onLogIn: (() -> Void)? = nil,
        onApple: (() -> Void)? = nil,
        onContinueWithGoogle: (() -> Void)? = nil,
        onContinueWithApple: (() -> Void)? = nil,
        onContinueWithApp: (() -> Void)? = nil
    ) {
        self.onFinish = onFinish
        // Prefer new names, fall back to legacy aliases
        self.onSignUp = onSignUp ?? onContinueWithGoogle ?? {}
        self.onLogIn = onLogIn ?? {}
        self.onApple = onApple ?? onContinueWithApple ?? onContinueWithApp ?? {}
    }

    @Environment(\.accessibilityReduceMotion) private var reduceMotion
    @State private var index = 0
    @State private var finishes = 0

    private var pages: [OnboardingPage] { OnboardingPage.all }
    private var isLast: Bool { index == pages.count - 1 }

    var body: some View {
        VStack(spacing: 0) {
            ProgressTrack(progress: Double(index + 1) / Double(pages.count))
                .padding(.horizontal, Metrics.gutter)
                .padding(.top, 12)

            TabView(selection: $index) {
                ForEach(pages) { page in
                    PageBody(page: page)
                        .tag(page.id)
                }
            }
            .tabViewStyle(.page(indexDisplayMode: .never))

            footer
        }
        .background(Palette.canvas.ignoresSafeArea())
    }

    // MARK: Footer

    private var footer: some View {
        VStack(spacing: 14) {
            if isLast {
                // Final onboarding screen: explicit auth entry points — Sign up, Log in, Apple (black)
                VStack(spacing: 12) {
                    PrimaryButton(title: "Sign up") {
                        finishes += 1
                        onSignUp()
                    }
                    .motionEffect(.shine(duration: 0.9), value: isLast)
                    .hapticEffect(.success, value: finishes)

                    OutlineButton(title: "Log in") {
                        finishes += 1
                        onLogIn()
                    }
                    .hapticEffect(.success, value: finishes)

                    AppleButton(title: "Continue with Apple") {
                        finishes += 1
                        onApple()
                    }
                    .motionEffect(.spray(origin: .center) { Image(systemName: "apple.logo").font(.system(size: 14)) }, value: finishes)
                    .hapticEffect(.success, value: finishes)
                }

                Text("Create an account or log in to manage your packages and payments.")
                    .font(.paycore(13, .medium))
                    .foregroundStyle(Palette.inkMuted)
                    .multilineTextAlignment(.center)
                    .transition(.opacity)
            } else {
                PrimaryButton(title: "Continue") {
                    withAnimation(.spring(response: 0.4, dampingFraction: 0.85)) {
                        index += 1
                    }
                }

                Button("Skip") { onFinish() }
                    .font(.paycore(16, .semibold))
                    .foregroundStyle(Palette.inkMuted)
                    .buttonStyle(.plain)
            }
        }
        .padding(.horizontal, Metrics.gutter)
        .padding(.top, 8)
        .padding(.bottom, 12)
        .animation(.easeInOut(duration: 0.2), value: isLast)
    }
}

// MARK: - One page

private struct PageBody: View {
    let page: OnboardingPage

    var body: some View {
        VStack(spacing: 0) {
            Spacer(minLength: 12)

            ZStack {
                Circle()
                    .fill(page.tint.background.opacity(0.55))
                    .frame(width: 236, height: 236)
                    .blur(radius: 0.5)
                // Framed well below the artwork's own 256px so a 3x screen
                // barely upscales it.
                Image(page.asset)
                    .resizable()
                    .interpolation(.high)
                    .scaledToFit()
                    .frame(width: 116, height: 116)
            }

            Spacer(minLength: 20)

            VStack(spacing: 14) {
                Text(page.headline)
                    .font(.system(size: 36, weight: .black, design: .rounded))
                    .textCase(.uppercase)
                    .foregroundStyle(Palette.ink)
                    .multilineTextAlignment(.center)
                    .lineSpacing(-2)
                    .minimumScaleFactor(0.7)

                Text(page.body)
                    .font(.paycore(16, .medium))
                    .foregroundStyle(Palette.inkMuted)
                    .multilineTextAlignment(.center)
                    .lineSpacing(2)
            }
            .padding(.horizontal, 8)

            Spacer(minLength: 12)
        }
        .padding(.horizontal, Metrics.gutter)
        .accessibilityElement(children: .combine)
        .accessibilityLabel("\(page.headline). \(page.body)")
    }
}

// MARK: - Progress

private struct ProgressTrack: View {
    let progress: Double

    var body: some View {
        GeometryReader { geo in
            ZStack(alignment: .leading) {
                Capsule().fill(Palette.inset)
                Capsule()
                    .fill(Palette.ink)
                    .frame(width: max(geo.size.width * progress, 8))
            }
        }
        .frame(height: 8)
        .animation(.spring(response: 0.4, dampingFraction: 0.85), value: progress)
        .accessibilityHidden(true)
    }
}

#Preview {
    OnboardingView {}
}
