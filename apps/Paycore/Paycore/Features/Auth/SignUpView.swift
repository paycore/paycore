//
//  SignUpView.swift
//  Paycore
//
//  Create account — email or phone plus password.
//

import SwiftUI

struct SignUpView: View {
    var onSignUp: () -> Void = {}
    var onSignInTapped: () -> Void = {}

    @State private var name = ""
    @State private var email = ""
    @State private var phone = ""
    @State private var password = ""
    @State private var confirmPassword = ""
    @State private var showPassword = false
    @FocusState private var focused: Field?

    private enum Field { case name, email, phone, password, confirm }

    private var isValid: Bool {
        !name.trimmingCharacters(in: .whitespaces).isEmpty
        && isEmailValid
        && !phone.trimmingCharacters(in: .whitespaces).isEmpty
        && password.count >= 6
        && password == confirmPassword
    }

    private var isEmailValid: Bool {
        let t = email.trimmingCharacters(in: .whitespaces)
        return t.contains("@") && t.contains(".") && t.count > 5
    }

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 24) {
                // Header
                VStack(alignment: .leading, spacing: 8) {
                    Wordmark(size: 32)
                    Text("Create account")
                        .font(.paycore(32, .heavy))
                        .foregroundStyle(Palette.ink)
                    Text("Start collecting with paycore — packages, payments and mobile money in one place.")
                        .font(.paycore(15, .medium))
                        .foregroundStyle(Palette.inkMuted)
                }
                .padding(.top, 8)

                // Form
                VStack(spacing: 16) {
                    FieldBox(
                        label: "Full name",
                        symbol: "person",
                        placeholder: "Jane Doe",
                        content: .name,
                        text: $name
                    )
                    .focused($focused, equals: .name)
                    .textContentType(.name)

                    FieldBox(
                        label: "Email",
                        symbol: "envelope",
                        placeholder: "jane@example.com",
                        keyboard: .emailAddress,
                        content: .email,
                        text: $email
                    )
                    .focused($focused, equals: .email)
                    .autocorrectionDisabled(true)
                    .textInputAutocapitalization(.never)

                    FieldBox(
                        label: "Phone",
                        symbol: "phone",
                        placeholder: "+260 9…",
                        keyboard: .phonePad,
                        content: .phone,
                        text: $phone
                    )
                    .focused($focused, equals: .phone)

                    VStack(alignment: .leading, spacing: 8) {
                        FieldBox(
                            label: "Password",
                            symbol: "lock",
                            placeholder: "At least 6 characters",
                            content: .password,
                            isSecure: !showPassword,
                            text: $password
                        )
                        .focused($focused, equals: .password)

                        FieldBox(
                            label: "Confirm password",
                            symbol: "lock.fill",
                            placeholder: "Repeat password",
                            content: .password,
                            isSecure: !showPassword,
                            text: $confirmPassword
                        )
                        .focused($focused, equals: .confirm)

                        Button(showPassword ? "Hide passwords" : "Show passwords") {
                            showPassword.toggle()
                        }
                        .font(.paycore(13, .semibold))
                        .foregroundStyle(Palette.inkMuted)
                        .buttonStyle(.plain)
                        .padding(.leading, 4)
                    }
                }

                // Actions
                VStack(spacing: 12) {
                    PrimaryButton(title: "Create account") { onSignUp() }
                        .opacity(isValid ? 1 : 0.5)
                        .disabled(!isValid)

                    Text("By creating an account you agree to our Terms and acknowledge our Privacy Policy.")
                        .font(.paycore(12, .medium))
                        .foregroundStyle(Palette.inkMuted)
                        .multilineTextAlignment(.center)
                        .padding(.horizontal, 8)
                }

                // Footer
                HStack(spacing: 4) {
                    Text("Already have an account?")
                        .font(.paycore(14, .medium))
                        .foregroundStyle(Palette.inkMuted)
                    Button("Sign in") { onSignInTapped() }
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
    NavigationStack {
        SignUpView()
    }
    .environment(PaycoreStore.sample())
}
