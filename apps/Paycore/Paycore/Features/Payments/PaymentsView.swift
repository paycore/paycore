//
//  PaymentsView.swift
//  Paycore
//
//  The ledger: GET /customers/{id}/payments, newest first, bucketed by month.
//  A failed payment says why and whether a retry is already scheduled — the
//  service distinguishes a transient failure from a hard decline, so the
//  screen does too rather than offering a retry that will not happen.
//

import SwiftUI

struct PaymentsView: View {
    @Environment(PaycoreStore.self) private var store

    var body: some View {
        ScreenScaffold(
            title: "Payments",
            subtitle: "\(store.payments.count) in total",
            wash: true
        ) {
            TotalCard(total: store.paidThisYear(), settled: settledCount)

            if !store.payingAttention.isEmpty {
                VStack(alignment: .leading, spacing: 14) {
                    SectionHeader(title: "Needs attention")
                    Card {
                        ForEach(Array(store.payingAttention.enumerated()), id: \.element.id) { index, payment in
                            PaymentRow(payment: payment)
                            if index < store.payingAttention.count - 1 { RowDivider() }
                        }
                    }
                }
            }

            if store.payments.isEmpty {
                EmptyNote(symbol: "tray", message: "No payments yet.")
            } else {
                ForEach(store.paymentsByMonth, id: \.month) { group in
                    VStack(alignment: .leading, spacing: 14) {
                        SectionHeader(
                            title: group.month.formatted(.dateTime.month(.wide).year()),
                            caption: monthTotal(group.payments)
                        )
                        Card {
                            ForEach(Array(group.payments.enumerated()), id: \.element.id) { index, payment in
                                PaymentRow(payment: payment)
                                if index < group.payments.count - 1 { RowDivider() }
                            }
                        }
                    }
                }
            }
        }
    }

    private var settledCount: Int {
        store.payments.filter { $0.status == .succeeded }.count
    }

    /// Only settled money counts toward a month's total.
    private func monthTotal(_ payments: [Payment]) -> String {
        let total = payments
            .filter { $0.status == .succeeded }
            .reduce(Int64(0)) { $0 + $1.amount.minorUnits }
        return Money(minorUnits: total, currency: store.customer.currency).compact
    }
}

/// The highlight card, carrying the one number this screen is about.
private struct TotalCard: View {
    let total: Money
    let settled: Int

    var body: some View {
        VStack(alignment: .leading, spacing: 6) {
            Text("Paid this year")
                .font(.paycore(15, .semibold))
                .foregroundStyle(Palette.onColor.opacity(0.55))
            Text(total.formatted)
                .font(.paycore(40, .heavy))
                .foregroundStyle(Palette.onColor)
            Text("across \(settled) settled payment\(settled == 1 ? "" : "s")")
                .font(.paycore(15, .semibold))
                .foregroundStyle(Palette.onColor.opacity(0.55))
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
    }
}

private struct PaymentRow: View {
    let payment: Payment

    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            HStack(spacing: 14) {
                ZStack {
                    Circle().fill(payment.status.tint.background)
                    Image(systemName: payment.status.symbol)
                        .font(.system(size: 17, weight: .bold))
                        .foregroundStyle(payment.status.tint.accent)
                }
                .frame(width: 44, height: 44)

                VStack(alignment: .leading, spacing: 3) {
                    Text(payment.title)
                        .font(.paycore(17, .semibold))
                        .foregroundStyle(Palette.ink)
                        .lineLimit(1)
                    Text("\(payment.type.label) · \(payment.createdAt.formatted(.dateTime.day().month(.abbreviated)))")
                        .font(.paycore(14, .medium))
                        .foregroundStyle(Palette.inkMuted)
                }

                Spacer(minLength: 8)

                VStack(alignment: .trailing, spacing: 3) {
                    Text(payment.amount.compact)
                        .font(.paycore(17, .bold))
                        .foregroundStyle(payment.status == .succeeded ? Palette.ink : Palette.inkMuted)
                    Text(payment.status.label)
                        .font(.paycore(13, .semibold))
                        .foregroundStyle(payment.status.tint.accent)
                }
            }

            if payment.status.isFailure || payment.attemptCount > 1 {
                failureNote
            }
        }
        .padding(.horizontal, 14)
        .padding(.vertical, 10)
        .accessibilityElement(children: .combine)
    }

    @ViewBuilder
    private var failureNote: some View {
        VStack(alignment: .leading, spacing: 4) {
            if let message = payment.failureMessage {
                Text(message)
                    .font(.paycore(13, .medium))
                    .foregroundStyle(Palette.ink.opacity(0.7))
            }
            HStack(spacing: 6) {
                if payment.attemptCount > 1 {
                    Text("\(payment.attemptCount) attempts")
                        .font(.paycore(13, .semibold))
                        .foregroundStyle(Palette.inkMuted)
                }
                if let retry = payment.retryLine() {
                    if payment.attemptCount > 1 {
                        Text("·").foregroundStyle(Palette.inkMuted)
                    }
                    Text(retry)
                        .font(.paycore(13, .semibold))
                        .foregroundStyle(TileTint.peach.accent)
                } else if payment.status.isFailure {
                    Text("No retry scheduled")
                        .font(.paycore(13, .semibold))
                        .foregroundStyle(Palette.inkMuted)
                }
            }
        }
        .padding(.leading, 58)
    }
}

#Preview {
    RootView().environment(PaycoreStore.sample())
}
