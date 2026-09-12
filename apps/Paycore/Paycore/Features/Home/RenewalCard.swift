//
//  RenewalCard.swift
//  Paycore
//
//  The yellow highlight card: what is owed next, and how far through the
//  current billing period the customer is.
//

import SwiftUI

struct RenewalCard: View {
    let subscription: Subscription
    var now: Date = .now

    private var progress: Double { subscription.periodProgress(now: now) }

    private var countdown: String {
        guard subscription.isRecurring else { return "one-off" }
        guard let days = subscription.daysUntilRenewal(now: now) else { return subscription.status.label }
        return days == 1 ? "in 1 day" : "in \(days) days"
    }

    private var footnote: String {
        guard subscription.isRecurring else { return "No renewal — paid once" }
        return "\(Int((progress * 100).rounded()))% through this period"
    }

    private var renewalDate: String? {
        guard subscription.isRecurring, let next = subscription.nextBillingAt else { return nil }
        return next.formatted(.dateTime.day().month(.abbreviated))
    }

    var body: some View {
        VStack(alignment: .leading, spacing: 18) {
            HStack(alignment: .firstTextBaseline, spacing: 10) {
                Text(subscription.plan.price.formatted)
                    .font(.paycore(44, .heavy))
                    .foregroundStyle(Palette.onColor)
                Text(countdown)
                    .font(.paycore(17, .semibold))
                    .foregroundStyle(Palette.onColor.opacity(0.45))
                Spacer(minLength: 0)
            }

            PeriodBar(progress: progress)

            HStack(spacing: 8) {
                Text(footnote)
                    .font(.paycore(15, .semibold))
                    .foregroundStyle(Palette.onColor.opacity(0.65))
                Spacer(minLength: 0)
                if let renewalDate {
                    Text(renewalDate)
                        .font(.paycore(15, .semibold))
                        .foregroundStyle(Palette.onColor.opacity(0.45))
                }
            }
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
        .accessibilityElement(children: .ignore)
        .accessibilityLabel("\(subscription.plan.name), \(subscription.plan.price.formatted) due \(countdown). \(footnote).")
    }
}

/// The billing-period bar: filled for the part of the period already elapsed.
private struct PeriodBar: View {
    let progress: Double

    var body: some View {
        GeometryReader { geo in
            ZStack(alignment: .leading) {
                Capsule().fill(Palette.track)
                Capsule()
                    .fill(Palette.onColor)
                    .frame(width: max(geo.size.width * progress, 14))
            }
        }
        .frame(height: 14)
    }
}

#Preview {
    RenewalCard(subscription: PaycoreStore.sample().focus!)
        .padding()
        .background(Palette.canvas)
}
