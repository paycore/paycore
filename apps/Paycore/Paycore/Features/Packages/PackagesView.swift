//
//  PackagesView.swift
//  Paycore
//
//  The catalogue: GET /plans. Recurring packages and one-off ones are kept
//  apart because they behave differently — a one-off grants its entitlement
//  outright, with no period end and no renewal to cancel.
//

import SwiftUI

struct PackagesView: View {
    @Environment(PaycoreStore.self) private var store
    @State private var pending: Plan?
    @State private var showAddSheet = false

    /// SwiftUI writes `false` here when the sheet is dismissed by a tap
    /// outside it; a `.constant` would swallow that and leave `pending` set.
    private var isChoosing: Binding<Bool> {
        Binding(get: { pending != nil }, set: { if !$0 { pending = nil } })
    }

    private var recurring: [Plan] { store.catalogue.filter(\.isRecurring) }
    private var oneOff: [Plan] { store.catalogue.filter { !$0.isRecurring } }

    var body: some View {
        ScreenScaffold(
            title: "Packages",
            subtitle: "\(store.catalogue.count) available · \(store.activeSubscriptions.count) yours",
            trailing: AnyView(
                Button {
                    showAddSheet = true
                } label: {
                    Image(systemName: "plus")
                        .font(.system(size: 18, weight: .semibold))
                        .foregroundStyle(Palette.ink)
                        .frame(width: 44, height: 44)
                        .background(Circle().fill(Palette.surface))
                        .overlay(Circle().stroke(Palette.hairline, lineWidth: 1))
                }
                .buttonStyle(.plain)
                .accessibilityLabel("Add new package")
            ),
            wash: true
        ) {
            if !recurring.isEmpty {
                VStack(alignment: .leading, spacing: 14) {
                    SectionHeader(title: "Recurring", caption: "renews until cancelled")
                    planList(recurring)
                }
            }

            if !oneOff.isEmpty {
                VStack(alignment: .leading, spacing: 14) {
                    SectionHeader(title: "One-off", caption: "paid once")
                    planList(oneOff)
                }
            }

            Text("Prices and billing intervals never change on a package you already hold — a new price ships as a new package.")
                .font(.paycore(13, .medium))
                .foregroundStyle(Palette.inkMuted)
                .padding(.top, 4)
        }
        .sheet(isPresented: isChoosing) {
            if let plan = pending {
                AddPackageSheet(
                    plan: plan,
                    isSubscribed: store.subscribedPlanIDs.contains(plan.id),
                    onConfirm: { pending = nil },
                    onCancel: { pending = nil }
                )
                .presentationDetents([.medium, .large])
                .presentationDragIndicator(.visible)
                .presentationCornerRadius(Metrics.cardRadius)
                .presentationBackground(Palette.canvas)
            }
        }
        .sheet(isPresented: $showAddSheet) {
            NewPackageTypeSheet { newPlan in
                store.plans.append(newPlan)
                showAddSheet = false
            }
            .presentationDetents([.large])
            .presentationDragIndicator(.visible)
            .presentationCornerRadius(Metrics.cardRadius)
            .presentationBackground(Palette.canvas)
        }
    }

    private func planList(_ plans: [Plan]) -> some View {
        Card(fill: .clear) {
            ForEach(Array(plans.enumerated()), id: \.element.id) { index, plan in
                PlanRow(
                    plan: plan,
                    isSubscribed: store.subscribedPlanIDs.contains(plan.id),
                    action: { pending = plan }
                )
                if index < plans.count - 1 { RowDivider() }
            }
        }
    }
}

/// Bottom sheet for the "add new package" / subscribe flow.
/// Replaces the old confirmationDialog — same copy, now as a draggable sheet.
private struct AddPackageSheet: View {
    let plan: Plan
    let isSubscribed: Bool
    var onConfirm: () -> Void
    var onCancel: () -> Void

    var body: some View {
        VStack(spacing: 0) {
            VStack(spacing: 16) {
                ZStack {
                    Circle().fill(TileTint.slate.background)
                        .frame(width: 64, height: 64)
                    plan.glyph.image(size: 32)
                }

                VStack(spacing: 6) {
                    Text(plan.name)
                        .font(.paycore(22, .bold))
                        .foregroundStyle(Palette.ink)
                    Text(plan.isRecurring ? plan.priceLine : "\(plan.price.formatted) · once")
                        .font(.paycore(16, .semibold))
                        .foregroundStyle(Palette.inkMuted)
                    if plan.trialDays > 0 && !isSubscribed {
                        StatusPill(text: "\(plan.trialDays)-day trial", tint: .lavender)
                    }
                }

                Text(
                    plan.isRecurring
                        ? "\(plan.priceLine). Approve the prompt on your phone to confirm. Nothing is granted until the payment clears."
                        : "\(plan.price.formatted), once. Approve the prompt on your phone to confirm."
                )
                .font(.paycore(14, .medium))
                .foregroundStyle(Palette.inkMuted)
                .multilineTextAlignment(.center)
                .padding(.horizontal, 8)
            }
            .padding(.top, 24)
            .padding(.horizontal, Metrics.gutter)

            Spacer(minLength: 24)

            VStack(spacing: 12) {
                if isSubscribed {
                    StatusPill(text: "Already yours", tint: .mint)
                        .frame(maxWidth: .infinity)
                    OutlineButton(title: "Close", action: onCancel)
                } else {
                    PrimaryButton(
                        title: plan.trialDays > 0 ? "Start \(plan.trialDays)-day trial" : "Pay \(plan.price.formatted)",
                        action: onConfirm
                    )
                    Button("Cancel", action: onCancel)
                        .font(.paycore(16, .semibold))
                        .foregroundStyle(Palette.inkMuted)
                        .frame(maxWidth: .infinity)
                        .padding(.vertical, 6)
                }
            }
            .padding(.horizontal, Metrics.gutter)
            .padding(.bottom, 16)
        }
        .background(Palette.canvas)
        .accessibilityElement(children: .contain)
    }
}

/// Bottom sheet that creates a new package type.
/// Uses the app's FieldBox / PrimaryButton / OutlineButton so it reads as one app.
private struct NewPackageTypeSheet: View {
    var onCreate: (Plan) -> Void
    @Environment(\.dismiss) private var dismiss
    @Environment(PaycoreStore.self) private var store

    @State private var name = ""
    @State private var priceText = ""
    @State private var interval: BillingInterval = .month
    @State private var trialDaysText = ""

    private var priceMinorUnits: Int64? {
        let trimmed = priceText.trimmingCharacters(in: .whitespaces)
        guard !trimmed.isEmpty, let value = Double(trimmed) else { return nil }
        guard value >= 0 else { return nil }
        return Int64((value * 100).rounded())
    }

    private var trialDays: Int {
        Int(trialDaysText) ?? 0
    }

    private var isValid: Bool {
        !name.trimmingCharacters(in: .whitespaces).isEmpty && priceMinorUnits != nil
    }

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 22) {
                VStack(alignment: .leading, spacing: 4) {
                    Text("Add new package")
                        .font(.paycore(24, .bold))
                        .foregroundStyle(Palette.ink)
                    Text("Create a package type your customers can subscribe to.")
                        .font(.paycore(14, .medium))
                        .foregroundStyle(Palette.inkMuted)
                }

                VStack(spacing: 16) {
                    FieldBox(
                        label: "Package name",
                        symbol: "shippingbox",
                        placeholder: "e.g. Premium",
                        content: .name,
                        text: $name
                    )

                    FieldBox(
                        label: "Price (\(store.customer.currency))",
                        symbol: "banknote",
                        placeholder: "e.g. 250",
                        keyboard: .decimalPad,
                        text: $priceText
                    )

                    VStack(alignment: .leading, spacing: 8) {
                        Text("Billing interval")
                            .font(.paycore(15, .medium))
                            .foregroundStyle(Palette.ink)
                            .padding(.leading, 4)
                        Picker("Interval", selection: $interval) {
                            Text("One-time").tag(BillingInterval.oneTime)
                            Text("Daily").tag(BillingInterval.day)
                            Text("Weekly").tag(BillingInterval.week)
                            Text("Monthly").tag(BillingInterval.month)
                            Text("Yearly").tag(BillingInterval.year)
                        }
                        .pickerStyle(.segmented)
                    }

                    if interval != .oneTime {
                        FieldBox(
                            label: "Trial days (optional)",
                            symbol: "clock",
                            placeholder: "e.g. 7",
                            keyboard: .numberPad,
                            text: $trialDaysText
                        )
                    }
                }

                VStack(spacing: 12) {
                    PrimaryButton(
                        title: "Create package"
                    ) {
                        guard let minor = priceMinorUnits else { return }
                        let plan = Plan(
                            id: UUID().uuidString,
                            name: name.trimmingCharacters(in: .whitespaces),
                            price: Money(minorUnits: minor, currency: store.customer.currency),
                            interval: interval,
                            intervalCount: 1,
                            summary: "",
                            trialDays: interval == .oneTime ? 0 : max(0, trialDays),
                            active: true,
                            glyph: .coin
                        )
                        onCreate(plan)
                    }
                    .opacity(isValid ? 1 : 0.5)
                    .disabled(!isValid)

                    OutlineButton(title: "Cancel") { dismiss() }
                }
                .padding(.top, 8)
            }
            .padding(.horizontal, Metrics.gutter)
            .padding(.top, 24)
            .padding(.bottom, 16)
        }
        .background(Palette.canvas)
        .scrollIndicators(.hidden)
    }
}

private struct PlanRow: View {
    let plan: Plan
    let isSubscribed: Bool
    var action: () -> Void

    var body: some View {
        HStack(spacing: 14) {
            ZStack {
                Circle().fill(TileTint.slate.background)
                plan.glyph.image(size: 28)
            }
            .frame(width: 52, height: 52)

            VStack(alignment: .leading, spacing: 3) {
                HStack(spacing: 6) {
                    Text(plan.name)
                        .font(.paycore(17, .semibold))
                        .foregroundStyle(Palette.ink)
                    if plan.trialDays > 0 && !isSubscribed {
                        StatusPill(text: "\(plan.trialDays)-day trial", tint: .lavender)
                    }
                }
                Text(plan.isRecurring ? plan.priceLine : "\(plan.price.formatted) · once")
                    .font(.paycore(14, .medium))
                    .foregroundStyle(Palette.inkMuted)
            }

            Spacer(minLength: 8)

            if isSubscribed {
                StatusPill(text: "Yours", tint: .mint)
            } else {
                Button(action: action) {
                    Text("Get")
                        .font(.paycore(15, .bold))
                        .foregroundStyle(Palette.onColor)
                        .padding(.horizontal, 18)
                        .padding(.vertical, 9)
                        .background(Capsule().fill(Palette.accent))
                }
                .buttonStyle(.pressable)
            }
        }
        .padding(.horizontal, 14)
        .padding(.vertical, 10)
        .accessibilityElement(children: .combine)
        .accessibilityLabel("\(plan.name), \(plan.priceLine)\(isSubscribed ? ", already yours" : "")")
    }
}

#Preview {
    RootView().environment(PaycoreStore.sample())
}
