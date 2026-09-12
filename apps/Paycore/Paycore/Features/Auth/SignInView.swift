//
//  SignInView.swift
//  Paycore
//

import SwiftUI

struct SignInView: View {
    var onSignIn: () -> Void = {}
    var onSignUpTapped: () -> Void = {}
    var onForgotTapped: () -> Void = {}

    @State private var email = ""
    @State private var password = ""
    @State private var showPassword = false
    @FocusState private var focused: Field?

    private enum Field { case email, password }

    private var isEmailValid: Bool {
        let t = email.trimmingCharacters(in: .whitespaces)
        return t.contains("@") && t.contains(".") && t.count > 5
    }

    private var isValid: Bool {
        isEmailValid && password.count >= 6
    }

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 24) {
                VStack(alignment: .leading, spacing: 8) {
                    Wordmark(size: 32)
                    Text("Welcome back")
                        .font(.paycore(32, .heavy))
                        .foregroundStyle(Palette.ink)
                    Text("Sign in to manage your packages and payments.")
                        .font(.paycore(15, .medium))
                        .foregroundStyle(Palette.inkMuted)
                }
                .padding(.top, 8)

                VStack(spacing: 16) {
                    FieldBox(
                        label: "Email",
                        symbol: "envelope",
                        placeholder: "jane@example.com",
                        keyboard: .emailAddress,
                        content: .email,
                        text: $email
                    )
                    .focused($focused, equals: .email)
                    .textInputAutocapitalization(.never)
                    .autocorrectionDisabled(true)

                    VStack(alignment: .leading, spacing: 8) {
                        FieldBox(
                            label: "Password",
                            symbol: "lock",
                            placeholder: "Your password",
                            content: .password,
                            isSecure: !showPassword,
                            text: $password
                        )
                        .focused($focused, equals: .password)

                        HStack {
                            Button(showPassword ? "Hide" : "Show") { showPassword.toggle() }
                                .font(.paycore(13, .semibold))
                                .foregroundStyle(Palette.inkMuted)
                                .buttonStyle(.plain)
                            Spacer()
                            Button("Forgot password?") { onForgotTapped() }
                                .font(.paycore(13, .semibold))
                                .foregroundStyle(Palette.inkMuted)
                                .buttonStyle(.plain)
                        }
                        .padding(.horizontal, 4)
                    }
                }

                VStack(spacing: 12) {
                    PrimaryButton(title: "Sign in") { onSignIn() }
                        .opacity(isValid ? 1 : 0.5)
                        .disabled(!isValid)
                }

                HStack(spacing: 4) {
                    Text("Don't have an account?")
                        .font(.paycore(14, .medium))
                        .foregroundStyle(Palette.inkMuted)
                    Button("Sign up") { onSignUpTapped() }
                        .font(.paycore(14, .bold))
                        .foregroundStyle(Palette.ink)
                        .buttonStyle(.plain)
                }
                .frame(maxWidth: .infinity)
                .padding(.top, 4)
            }
            .padding(.horizontal, Metrics.gutter)
            .padding(.top, 16)
            .padding(.bottom, 24)
        }
        .scrollIndicators(.hidden)
        .background(Palette.canvas.ignoresSafeArea())
        .toolbar(.hidden, for: .navigationBar)
    }
}

#Preview {
    NavigationStack { SignInView() }
        .environment(PaycoreStore.sample())
}
