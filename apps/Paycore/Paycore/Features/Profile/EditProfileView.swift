//
//  EditProfileView.swift
//  Paycore
//
//  PATCH /customers/{id} — the four fields the contract lets you change:
//  email, phone, country and currency.
//
//  The mockup had a Password field. paycore has none: it issues no passwords,
//  no sign-up and no session (README, "Accounts and login"). Credentials live
//  in your identity provider. The slot goes to the mobile-money number, which
//  is the field that actually decides where renewals are collected from.
//

import Pow
import SwiftUI

struct EditProfileView: View {
    @Environment(PaycoreStore.self) private var store
    @Environment(\.dismiss) private var dismiss

    @State private var name = ""
    @State private var email = ""
    @State private var phone = ""
    @State private var loaded = false
    @State private var saves = 0

    var body: some View {
        ScreenScaffold(
            title: "Edit Profile",
            leading: AnyView(CircleButton(symbol: "chevron.left") { dismiss() }),
            wash: true
        ) {
            HStack {
                Spacer()
                Avatar(initials: initials, size: 104, badge: true)
                Spacer()
            }
            .padding(.vertical, 4)

            VStack(spacing: 18) {
                FieldBox(
                    label: "Name",
                    symbol: "person",
                    placeholder: "Your name",
                    content: .name,
                    text: $name
                )
                FieldBox(
                    label: "Email",
                    symbol: "envelope",
                    placeholder: "you@example.com",
                    keyboard: .emailAddress,
                    content: .email,
                    text: $email
                )
                FieldBox(
                    label: "Mobile money number",
                    symbol: "phone",
                    placeholder: "+260 …",
                    keyboard: .phonePad,
                    content: .phone,
                    text: $phone
                )
                Text("Renewals are collected from this number. Changing it moves future collections.")
                    .font(.paycore(13, .medium))
                    .foregroundStyle(Palette.inkMuted)
                    .padding(.horizontal, 4)
            }

            OutlineButton(title: "Save Changes", enabled: isDirty && isValid) {
                store.customer.email = email.trimmed
                store.customer.phone = phone.trimmed
                saves += 1
                dismiss()
            }
            .padding(.top, 8)
            .hapticEffect(.success, value: saves)
        }
        .toolbar(.hidden, for: .navigationBar)
        .onAppear {
            // Seed once, or typing would be overwritten on every redraw.
            guard !loaded else { return }
            name = store.customer.name
            email = store.customer.email
            phone = store.customer.phone
            loaded = true
        }
    }

    private var initials: String {
        let source = name.trimmed.isEmpty ? store.customer.name : name.trimmed
        return source.split(separator: " ").prefix(2)
            .compactMap { $0.first.map(String.init) }
            .joined()
            .uppercased()
    }

    private var isDirty: Bool {
        email.trimmed != store.customer.email || phone.trimmed != store.customer.phone
    }

    /// The service requires at least one of email or phone, and rejects an
    /// address it cannot route to — so catch the obvious cases here.
    private var isValid: Bool {
        let e = email.trimmed, p = phone.trimmed
        guard !e.isEmpty || !p.isEmpty else { return false }
        if !e.isEmpty {
            let parts = e.split(separator: "@")
            guard parts.count == 2, !parts[0].isEmpty, parts[1].contains(".") else { return false }
        }
        if !p.isEmpty {
            guard p.filter(\.isNumber).count >= 9 else { return false }
        }
        return true
    }
}

extension String {
    var trimmed: String { trimmingCharacters(in: .whitespacesAndNewlines) }
}

#Preview {
    NavigationStack { EditProfileView() }
        .environment(PaycoreStore.sample())
}
