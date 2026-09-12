//
//  ProfileView.swift
//  Paycore
//
//  The customer record: GET/PATCH /customers/{id}.
//
//  The mockup's fourth tab was "Card". paycore has no card: there is no
//  payment-method entity in the contract and no endpoint that stores one.
//  Collections run through Lipila against a mobile-money number, so that
//  number *is* the instrument and this screen shows it as one.
//

import SwiftUI

enum ProfileRoute: Hashable {
    case edit
    case country
    case instrument
    case entitlements
}

struct ProfileView: View {
    @Environment(PaycoreStore.self) private var store
    @AppStorage("darkMode") private var darkMode = false
    @AppStorage("renewalReminders") private var renewalReminders = true
    var onLogout: () -> Void = {}

    @State private var path = NavigationPath()
    @State private var showLogoutConfirm = false

    private var customer: Customer { store.customer }

    var body: some View {
        ZStack {
            NavigationStack(path: $path) {
                ScreenScaffold(title: "Profile", wash: true) {
                    identity
                    stats
                    general
                    preferences
                    logoutButton
                }
                .toolbar(.hidden, for: .navigationBar)
                .navigationDestination(for: ProfileRoute.self) { route in
                    switch route {
                    case .edit: EditProfileView()
                    case .country: CountryView()
                    case .instrument: InstrumentView()
                    case .entitlements: EntitlementsView()
                    }
                }
            }
            .preference(key: TabBarHiddenKey.self, value: !path.isEmpty)

            if showLogoutConfirm {
                logoutConfirmOverlay
            }
        }
    }

    // MARK: Identity

    private var identity: some View {
        NavigationLink(value: ProfileRoute.edit) {
            HStack(spacing: 16) {
                Avatar(initials: customer.initials, size: 76, badge: true)
                VStack(alignment: .leading, spacing: 2) {
                    Text(customer.name)
                        .font(.paycore(28, .bold))
                        .foregroundStyle(Palette.ink)
                        .lineLimit(1)
                        .minimumScaleFactor(0.7)
                    Text(customer.email)
                        .font(.paycore(15, .medium))
                        .foregroundStyle(Palette.inkMuted)
                        .lineLimit(1)
                }
                Spacer(minLength: 0)
            }
        }
        .buttonStyle(.plain)
        .accessibilityLabel("\(customer.name), \(customer.email). Edit profile")
    }

    // MARK: Stats

    private var stats: some View {
        HStack(spacing: 12) {
            StatTile(
                value: String(format: "%02d", store.activeSubscriptions.count),
                label: "Packages"
            )
            StatTile(
                value: String(format: "%02d", store.payments.count),
                label: "Payments"
            )
            StatTile(
                value: store.paidThisYear().compact,
                label: "Paid"
            )
        }
    }

    // MARK: Groups

    private var general: some View {
        VStack(alignment: .leading, spacing: 10) {
            GroupLabel(text: "General")
            NavigationLink(value: ProfileRoute.instrument) {
                SettingsRow(symbol: "wave.3.right.circle", title: "Mobile money") {
                    HStack(spacing: 8) {
                        Text(customer.phone)
                            .font(.paycore(15, .medium))
                            .foregroundStyle(Palette.inkMuted)
                            .lineLimit(1)
                        Chevron()
                    }
                }
            }
            .buttonStyle(.plain)

            NavigationLink(value: ProfileRoute.entitlements) {
                SettingsRow(symbol: "checkmark.seal", title: "Entitlements") {
                    HStack(spacing: 8) {
                        Text("\(store.activeSubscriptions.count)")
                            .font(.paycore(15, .medium))
                            .foregroundStyle(Palette.inkMuted)
                        Chevron()
                    }
                }
            }
            .buttonStyle(.plain)
        }
    }

    private var preferences: some View {
        VStack(alignment: .leading, spacing: 10) {
            GroupLabel(text: "Preferences")

            SettingsRow(symbol: "moon", title: "Dark Mode") {
                Toggle("", isOn: $darkMode)
                    .labelsHidden()
                    .tint(Palette.accent)
            }
            .accessibilityElement(children: .combine)

            SettingsRow(symbol: "bell", title: "Renewal reminders") {
                Toggle("", isOn: $renewalReminders)
                    .labelsHidden()
                    .tint(Palette.accent)
            }
            .accessibilityElement(children: .combine)

            NavigationLink(value: ProfileRoute.country) {
                SettingsRow(symbol: "globe", title: "Country") {
                    HStack(spacing: 8) {
                        Text("\(Country.flag(for: customer.country)) \(customer.currency)")
                            .font(.paycore(15, .medium))
                            .foregroundStyle(Palette.inkMuted)
                        Chevron()
                    }
                }
            }
            .buttonStyle(.plain)
        }
    }

    private var logoutButton: some View {
        Button {
            withAnimation(.spring(response: 0.32, dampingFraction: 0.85)) { showLogoutConfirm = true }
        } label: {
            HStack(spacing: 8) {
                Image(systemName: "rectangle.portrait.and.arrow.right")
                    .font(.system(size: 16, weight: .semibold))
                Text("Log out")
                    .font(.paycore(17, .semibold))
            }
            .foregroundStyle(Color.red)
            .frame(maxWidth: .infinity)
            .frame(height: Metrics.controlHeight)
            .background(
                Capsule()
                    .fill(Color.red.opacity(0.09))
                    .overlay(Capsule().stroke(Color.red.opacity(0.14), lineWidth: 1))
            )
        }
        .buttonStyle(.pressable)
        .accessibilityLabel("Log out")
        .padding(.top, 8)
    }

    private var logoutConfirmOverlay: some View {
        ZStack {
            Color.black.opacity(0.42).ignoresSafeArea()
                .onTapGesture { withAnimation(.easeInOut(duration: 0.2)) { showLogoutConfirm = false } }

            VStack(spacing: 18) {
                VStack(spacing: 8) {
                    Text("Are you sure?")
                        .font(.paycore(22, .heavy))
                        .foregroundStyle(Palette.ink)
                    Text("You will be signed out and returned to onboarding.")
                        .font(.paycore(14, .medium))
                        .foregroundStyle(Palette.inkMuted)
                        .multilineTextAlignment(.center)
                        .padding(.horizontal, 8)
                }

                VStack(spacing: 12) {
                    Button {
                        showLogoutConfirm = false
                        DispatchQueue.main.asyncAfter(deadline: .now() + 0.12) { onLogout() }
                    } label: {
                        Text("Log out")
                            .font(.paycore(17, .bold))
                            .foregroundStyle(Color.white)
                            .frame(maxWidth: .infinity)
                            .frame(height: Metrics.controlHeight)
                            .background(Capsule().fill(Color.red))
                    }
                    .buttonStyle(.pressable)
                    .accessibilityLabel("Confirm log out")

                    Button {
                        withAnimation(.easeInOut(duration: 0.2)) { showLogoutConfirm = false }
                    } label: {
                        Text("Cancel")
                            .font(.paycore(17, .semibold))
                            .foregroundStyle(Palette.ink)
                            .frame(maxWidth: .infinity)
                            .frame(height: Metrics.controlHeight)
                            .background(
                                Capsule()
                                    .fill(Palette.canvas)
                                    .overlay(Capsule().stroke(Palette.hairline, lineWidth: 1))
                            )
                    }
                    .buttonStyle(.pressable)
                    .accessibilityLabel("Cancel log out")
                }
            }
            .padding(22)
            .background(
                RoundedRectangle(cornerRadius: Metrics.cardRadius, style: .continuous)
                    .fill(Palette.surface)
                    .shadow(color: .black.opacity(0.14), radius: 24, y: 12)
            )
            .padding(.horizontal, 24)
        }
        .transition(.opacity.combined(with: .scale(scale: 0.98)))
        .zIndex(10)
    }
}

// MARK: - Shared pieces

/// Initials rather than a photo: paycore stores no avatar, and inventing an
/// upload would imply an endpoint that does not exist.
struct Avatar: View {
    let initials: String
    var size: CGFloat = 76
    var badge: Bool = false

    var body: some View {
        Text(initials)
            .font(.paycore(size * 0.34, .bold))
            .foregroundStyle(Palette.ink)
            .frame(width: size, height: size)
            .background(Circle().fill(Palette.inset))
            .overlay(Circle().stroke(Palette.hairline, lineWidth: 1))
            .overlay(alignment: .bottomTrailing) {
                if badge {
                    Image(systemName: "pencil")
                        .font(.system(size: size * 0.17, weight: .bold))
                        .foregroundStyle(Palette.canvas)
                        .frame(width: size * 0.31, height: size * 0.31)
                        .background(Circle().fill(Palette.ink))
                        .overlay(Circle().stroke(Palette.canvas, lineWidth: 2))
                }
            }
            .accessibilityHidden(true)
    }
}

struct Chevron: View {
    var body: some View {
        Image(systemName: "chevron.right")
            .font(.system(size: 14, weight: .semibold))
            .foregroundStyle(Palette.inkMuted)
    }
}

#Preview {
    RootView().environment(PaycoreStore.sample())
}
