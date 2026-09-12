//
//  InstrumentView.swift
//  Paycore
//
//  What money is actually collected from, and the account record behind it.
//

import SwiftUI

struct InstrumentView: View {
    @Environment(PaycoreStore.self) private var store
    @Environment(\.dismiss) private var dismiss

    private var customer: Customer { store.customer }

    var body: some View {
        ScreenScaffold(
            title: "Mobile money",
            leading: AnyView(CircleButton(symbol: "chevron.left") { dismiss() }),
            wash: true
        ) {
            instrumentCard

            VStack(alignment: .leading, spacing: 10) {
                GroupLabel(text: "Account")
                Card(padding: 0) {
                    InfoRow(label: "Name", value: customer.name)
                    RowDivider(inset: 18)
                    InfoRow(label: "Email", value: customer.email)
                    RowDivider(inset: 18)
                    InfoRow(label: "Country", value: "\(Country.flag(for: customer.country)) \(customer.country)")
                    RowDivider(inset: 18)
                    InfoRow(label: "Currency", value: customer.currency)
                    RowDivider(inset: 18)
                    InfoRow(label: "Status", value: customer.status.label)
                    RowDivider(inset: 18)
                    InfoRow(label: "Customer ID", value: customer.id, mono: true)
                }
            }

            Text("paycore verifies who you are but does not sign you in — accounts live in your identity provider, and this record is the billing account linked to it.")
                .font(.paycore(13, .medium))
                .foregroundStyle(Palette.inkMuted)
                .padding(.horizontal, 4)
        }
        .toolbar(.hidden, for: .navigationBar)
    }

    private var instrumentCard: some View {
        VStack(alignment: .leading, spacing: 14) {
            HStack(spacing: 10) {
                Glyph.coin.image(size: 30)
                Text("Mobile money")
                    .font(.paycore(15, .bold))
                    .foregroundStyle(Palette.onColor.opacity(0.6))
                Spacer(minLength: 0)
                StatusPill(text: "Lipila", tint: .slate)
            }

            Text(customer.phone)
                .font(.system(size: 26, weight: .bold, design: .rounded))
                .foregroundStyle(Palette.onColor)

            Text("Renewals are collected from this number. You approve each one on your phone.")
                .font(.paycore(14, .medium))
                .foregroundStyle(Palette.onColor.opacity(0.6))
        }
        .padding(22)
        .frame(maxWidth: .infinity, alignment: .leading)
        .background {
            RoundedRectangle(cornerRadius: Metrics.cardRadius, style: .continuous)
                .fill(Palette.highlight)
                .overlay {
                    DoodleLayer(doodles: DoodleLayer.card, opacity: 0.16)
                        .clipShape(RoundedRectangle(cornerRadius: Metrics.cardRadius, style: .continuous))
                }
        }
        .accessibilityElement(children: .combine)
        .accessibilityLabel("Mobile money via Lipila, \(customer.phone)")
    }
}

struct EntitlementsView: View {
    @Environment(PaycoreStore.self) private var store
    @Environment(\.dismiss) private var dismiss

    var body: some View {
        ScreenScaffold(
            title: "Entitlements",
            subtitle: "What you are entitled to right now",
            leading: AnyView(CircleButton(symbol: "chevron.left") { dismiss() }),
            wash: true
        ) {
            if store.activeSubscriptions.isEmpty {
                Card { EmptyNote(symbol: "shippingbox", message: "No active packages.") }
            } else {
                Card {
                    ForEach(Array(store.activeSubscriptions.enumerated()), id: \.element.id) { index, sub in
                        EntitlementRow(subscription: sub)
                        if index < store.activeSubscriptions.count - 1 { RowDivider() }
                    }
                }
            }

            Text("A package is entitled while it is active, on trial, or late but still inside its grace period.")
                .font(.paycore(13, .medium))
                .foregroundStyle(Palette.inkMuted)
                .padding(.horizontal, 4)
        }
        .toolbar(.hidden, for: .navigationBar)
    }
}

struct EntitlementRow: View {
    let subscription: Subscription

    var body: some View {
        HStack(spacing: 14) {
            ZStack {
                Circle().fill(subscription.status.tint.background)
                subscription.glyph.image(size: 26)
            }
            .frame(width: 46, height: 46)

            VStack(alignment: .leading, spacing: 3) {
                Text(subscription.plan.name)
                    .font(.paycore(16, .semibold))
                    .foregroundStyle(Palette.ink)
                Text(subscription.renewalLine())
                    .font(.paycore(14, .medium))
                    .foregroundStyle(Palette.inkMuted)
            }

            Spacer(minLength: 8)
            StatusPill(text: subscription.status.label, tint: subscription.status.tint)
        }
        .padding(.horizontal, 14)
        .padding(.vertical, 10)
        .accessibilityElement(children: .combine)
    }
}

#Preview {
    NavigationStack { InstrumentView() }
        .environment(PaycoreStore.sample())
}
