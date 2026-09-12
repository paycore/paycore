//
//  PaycoreModels.swift
//  Paycore
//
//  The client-side shape of the paycore contract in
//  apps/backend-go/api/openapi/openapi.yaml. Amounts are integer minor units
//  throughout, exactly as the service stores them: 25000 ZMW is K250.00.
//

import Foundation

// MARK: - Money

struct Money: Hashable {
    let minorUnits: Int64
    let currency: String

    static func zmw(_ minorUnits: Int64) -> Money {
        Money(minorUnits: minorUnits, currency: "ZMW")
    }

    private var symbol: String {
        switch currency {
        case "ZMW": "K"
        case "USD": "$"
        case "EUR": "€"
        case "GBP": "£"
        default: currency + " "
        }
    }

    /// "K250.00" — the full amount, for the figure a person is asked to pay.
    var formatted: String {
        let major = Double(minorUnits) / 100
        return symbol + major.formatted(.number.precision(.fractionLength(2)).grouping(.automatic))
    }

    /// "K250" — drops empty cents, for tiles and rows where space is tight.
    var compact: String {
        let major = Double(minorUnits) / 100
        let digits = minorUnits % 100 == 0 ? 0 : 2
        return symbol + major.formatted(.number.precision(.fractionLength(digits)).grouping(.automatic))
    }
}

// MARK: - Plan

enum BillingInterval: String, Hashable {
    case oneTime = "ONE_TIME"
    case day = "DAY"
    case week = "WEEK"
    case month = "MONTH"
    case year = "YEAR"

    /// "a month", "every 3 months", "once" — reads after a price.
    func cadence(count: Int) -> String {
        guard self != .oneTime else { return "once" }
        let unit: String
        switch self {
        case .day: unit = "day"
        case .week: unit = "week"
        case .month: unit = "month"
        case .year: unit = "year"
        case .oneTime: unit = ""
        }
        return count == 1 ? "a \(unit)" : "every \(count) \(unit)s"
    }
}

struct Plan: Identifiable, Hashable {
    let id: String
    let name: String
    let price: Money
    let interval: BillingInterval
    var intervalCount: Int = 1
    var summary: String = ""
    var trialDays: Int = 0
    var active: Bool = true
    var glyph: Glyph = .coin

    var isRecurring: Bool { interval != .oneTime }
    var cadence: String { interval.cadence(count: intervalCount) }

    /// "K250.00 a month"
    var priceLine: String { "\(price.formatted) \(cadence)" }
}

// MARK: - Subscription

enum SubscriptionStatus: String, Hashable {
    case incomplete = "INCOMPLETE"
    case trialing = "TRIALING"
    case active = "ACTIVE"
    case pastDue = "PAST_DUE"
    case canceled = "CANCELED"
    case expired = "EXPIRED"
    case paused = "PAUSED"
    case unpaid = "UNPAID"
    case suspended = "SUSPENDED"

    var label: String {
        switch self {
        case .incomplete: "Awaiting payment"
        case .trialing: "On trial"
        case .active: "Active"
        case .pastDue: "Payment late"
        case .canceled: "Canceled"
        case .expired: "Expired"
        case .paused: "Paused"
        case .unpaid: "Unpaid"
        case .suspended: "Suspended"
        }
    }

    /// Mirrors the service's own `entitled` rule: the benefits are on for
    /// ACTIVE, TRIALING and PAST_DUE (still inside its grace period).
    var entitled: Bool {
        self == .active || self == .trialing || self == .pastDue
    }

    var tint: TileTint {
        switch self {
        case .active: .mint
        case .trialing: .lavender
        case .pastDue, .unpaid: .peach
        case .incomplete: .pink
        default: .slate
        }
    }
}

struct Subscription: Identifiable, Hashable {
    let id: String
    let plan: Plan
    let status: SubscriptionStatus
    var currentPeriodStart: Date?
    var currentPeriodEnd: Date?
    var nextBillingAt: Date?
    var cancelAtPeriodEnd: Bool = false

    /// The glyph belongs to the catalogue item, not the agreement.
    var glyph: Glyph { plan.glyph }
    var entitled: Bool { status.entitled }

    /// A one-off package has no period and no renewal, so nothing to count down.
    var isRecurring: Bool { plan.isRecurring }

    /// How far through the current billing period we are, 0...1.
    func periodProgress(now: Date = .now) -> Double {
        guard let start = currentPeriodStart, let end = currentPeriodEnd,
              end > start else { return 0 }
        let elapsed = now.timeIntervalSince(start)
        let total = end.timeIntervalSince(start)
        return min(max(elapsed / total, 0), 1)
    }

    /// Whole days until the next charge, floored at zero.
    func daysUntilRenewal(now: Date = .now) -> Int? {
        guard let next = nextBillingAt else { return nil }
        let days = Calendar.current.dateComponents([.day], from: now, to: next).day ?? 0
        return max(days, 0)
    }

    /// The line under the screen title: what happens next, in plain words.
    func renewalLine(now: Date = .now) -> String {
        guard isRecurring else { return "Bought once · yours to keep" }
        if cancelAtPeriodEnd, let end = currentPeriodEnd {
            return "Ends \(end.formatted(.dateTime.day().month(.abbreviated)))"
        }
        guard let days = daysUntilRenewal(now: now) else { return status.label }
        switch days {
        case 0: return "Renews today"
        case 1: return "Renews tomorrow"
        default: return "Renews in \(days) days"
        }
    }
}

// MARK: - Payment

enum PaymentStatus: String, Hashable {
    case pending = "PENDING"
    case processing = "PROCESSING"
    case succeeded = "SUCCEEDED"
    case failed = "FAILED"
    case canceled = "CANCELED"
    case expired = "EXPIRED"
    case refunded = "REFUNDED"
    case partiallyRefunded = "PARTIALLY_REFUNDED"

    var label: String {
        switch self {
        case .pending: "Pending"
        case .processing: "Processing"
        case .succeeded: "Paid"
        case .failed: "Failed"
        case .canceled: "Canceled"
        case .expired: "Expired"
        case .refunded: "Refunded"
        case .partiallyRefunded: "Part refunded"
        }
    }

    /// Waiting on the provider — the customer may still need to approve it.
    var isInFlight: Bool { self == .pending || self == .processing }
    var isFailure: Bool { self == .failed || self == .expired }

    var symbol: String {
        switch self {
        case .succeeded: "checkmark"
        case .failed, .expired: "exclamationmark"
        case .pending, .processing: "clock"
        case .canceled: "xmark"
        case .refunded, .partiallyRefunded: "arrow.uturn.backward"
        }
    }

    var tint: TileTint {
        switch self {
        case .succeeded: .mint
        case .failed, .expired: .peach
        case .pending, .processing: .lavender
        case .refunded, .partiallyRefunded: .pink
        case .canceled: .slate
        }
    }
}

enum PaymentType: String, Hashable {
    case initialSubscription = "INITIAL_SUBSCRIPTION"
    case renewal = "RENEWAL"
    case oneTime = "ONE_TIME"
    case upgrade = "UPGRADE"
    case downgrade = "DOWNGRADE"
    case manual = "MANUAL"

    var label: String {
        switch self {
        case .initialSubscription: "First payment"
        case .renewal: "Renewal"
        case .oneTime: "One-off"
        case .upgrade: "Upgrade"
        case .downgrade: "Downgrade"
        case .manual: "Manual"
        }
    }
}

struct Payment: Identifiable, Hashable {
    let id: String
    let amount: Money
    let status: PaymentStatus
    let type: PaymentType
    /// The package this paid for. `nil` for a payment taken outside a plan.
    var planName: String?
    var provider: String = "lipila"
    var attemptCount: Int = 1
    var nextRetryAt: Date?
    var failureMessage: String?
    let createdAt: Date
    var completedAt: Date?

    var title: String { planName ?? type.label }

    /// Only a transient failure gets a retry scheduled; a hard decline does not.
    var willRetry: Bool { status.isFailure && nextRetryAt != nil }

    func retryLine(now: Date = .now) -> String? {
        guard let next = nextRetryAt else { return nil }
        let days = Calendar.current.dateComponents([.day], from: now, to: next).day ?? 0
        switch days {
        case ..<0: return "Retrying shortly"
        case 0: return "Retrying today"
        case 1: return "Retrying tomorrow"
        default: return "Retrying in \(days) days"
        }
    }
}

// MARK: - Customer

enum CustomerStatus: String, Hashable {
    case active = "ACTIVE"
    case inactive = "INACTIVE"
    case blocked = "BLOCKED"

    var label: String {
        switch self {
        case .active: "Active"
        case .inactive: "Inactive"
        case .blocked: "Blocked"
        }
    }
}

struct Customer: Identifiable, Hashable {
    let id: String
    let name: String
    var email: String
    /// The mobile-money number Lipila collects from. This is the payment
    /// instrument: paycore has no card on file, and no endpoint that stores one.
    var phone: String
    var country: String
    var currency: String
    var status: CustomerStatus = .active

    var initials: String {
        name.split(separator: " ").prefix(2)
            .compactMap { $0.first.map(String.init) }
            .joined()
            .uppercased()
    }

    var firstName: String {
        name.split(separator: " ").first.map(String.init) ?? name
    }
}
