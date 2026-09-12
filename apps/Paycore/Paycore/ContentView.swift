//
//  ContentView.swift
//  Paycore
//
//  Created by martintembo on 12/09/2026.
//

import Pow
import SwiftUI

struct ContentView: View {
    /// Set from Profile → Preferences → Dark Mode, applied to the whole app.
    @AppStorage("darkMode") private var darkMode = false
    @AppStorage("hasOnboarded") private var hasOnboarded = false
    @AppStorage("isSignedIn") private var isSignedIn = false

    @Environment(\.accessibilityReduceMotion) private var reduceMotion
    @State private var phase: Phase = .splash
    @State private var authMode: AuthMode = .signUp

    private enum Phase { case splash, onboarding, auth, app }
    enum AuthMode { case signIn, signUp }

    var body: some View {
        ZStack {
            switch phase {
            case .splash:
                SplashView()
                    .transition(splashExit)
            case .onboarding:
                OnboardingView(
                    onFinish: {
                        hasOnboarded = true
                        withAnimation(.easeInOut(duration: 0.3)) { phase = .app }
                    },
                    onSignUp: {
                        hasOnboarded = true
                        withAnimation(.easeInOut(duration: 0.3)) { phase = .auth }
                        authMode = .signUp
                    },
                    onLogIn: {
                        hasOnboarded = true
                        withAnimation(.easeInOut(duration: 0.3)) { phase = .auth }
                        authMode = .signIn
                    },
                    onApple: {
                        hasOnboarded = true
                        isSignedIn = true
                        withAnimation(.easeInOut(duration: 0.3)) { phase = .app }
                    }
                )
                .transition(.opacity)
            case .auth:
                authContainer
                    .transition(.opacity)
            case .app:
                RootView(onLogout: {
                    hasOnboarded = false
                    isSignedIn = false
                    withAnimation(.easeInOut(duration: 0.3)) { phase = .onboarding }
                })
                    .transition(.opacity)
            }
        }
        .preferredColorScheme(darkMode ? .dark : .light)
        .task {
            // Long enough to read the wordmark, short enough not to be a wait.
            try? await Task.sleep(for: .seconds(1.1))
            withAnimation(.easeInOut(duration: 0.35)) {
                if hasOnboarded {
                    phase = isSignedIn ? .app : .auth
                } else {
                    phase = .onboarding
                }
            }
        }
    }

    @ViewBuilder
    private var authContainer: some View {
        NavigationStack {
            Group {
                switch authMode {
                case .signUp:
                    SignUpView(
                        onSignUp: {
                            isSignedIn = true
                            withAnimation(.easeInOut(duration: 0.3)) { phase = .app }
                        },
                        onSignInTapped: { withAnimation { authMode = .signIn } }
                    )
                case .signIn:
                    SignInView(
                        onSignIn: {
                            isSignedIn = true
                            withAnimation(.easeInOut(duration: 0.3)) { phase = .app }
                        },
                        onSignUpTapped: { withAnimation { authMode = .signUp } },
                        onForgotTapped: {}
                    )
                }
            }
        }
    }

    /// Pow's blur dissolve on the way out, unless motion is reduced.
    private var splashExit: AnyTransition {
        reduceMotion ? .opacity : .movingParts.blur
    }
}

#Preview {
    ContentView().environment(PaycoreStore.sample())
}
