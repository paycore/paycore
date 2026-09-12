//
//  PaycoreStore.swift
//  Paycore
//
//  One source of truth for every tab.
//
//  paycore is a back-office service: an API key is a full-access credential,
//  so this app never talks to it directly (README, "Where the boundary goes").
//  Each `load` below is where a call to *your* backend goes — the one that
//  holds the key and calls paycore. Until then they return a worked example.
//

import Foundation
import Observation

@Observable
final class PaycoreStore {
    var customer: Customer
    var subscriptions: [Subscription]
    var plans: [Plan]
    var payments: [Payment]

    init(customer: Customer, subscriptions: [Subscription], plans: [Plan], payments: [Payment]) {
        self.customer = customer
        self.subscriptions = subscriptions
        self.plans = plans
        self.payments = payments
    }

    // MARK: Derived

    /// The package the home screen leads with: the entitled, recurring one
    /// whose charge lands soonest. Falls back to whatever exists.
    var focus: Subscription? {
        subscriptions
            .filter { $0.entitled && $0.isRecurring && $0.nextBillingAt != nil }
            .min { ($0.nextBillingAt ?? .distantFuture) < ($1.nextBillingAt ?? .distantFuture) }
            ?? subscriptions.first
    }

    /// Everything except the one on the hero card.
    var otherSubscriptions: [Subscription] {
        guard let focus else { return subscriptions }
        return subscriptions.filter { $0.id != focus.id }
    }

    var activeSubscriptions: [Subscription] { subscriptions.filter(\.entitled) }

    /// Plans the customer already holds an entitled subscription to.
    var subscribedPlanIDs: Set<String> {
        Set(activeSubscriptions.map(\.plan.id))
    }

    /// Only active plans can be subscribed to: the service creates a plan
    /// inactive so a half-configured package cannot be bought by accident.
    var catalogue: [Plan] { plans.filter(\.active) }

    var payingAttention: [Payment] {
        payments.filter { $0.status.isFailure || $0.status.isInFlight }
    }

    /// What has actually been collected this calendar year.
    func paidThisYear(now: Date = .now) -> Money {
        let year = Calendar.current.component(.year, from: now)
        let settled = payments.filter {
            $0.status == .succeeded
                && Calendar.current.component(.year, from: $0.createdAt) == year
        }
        let total = settled.reduce(Int64(0)) { $0 + $1.amount.minorUnits }
        return Money(minorUnits: total, currency: customer.currency)
    }

    /// Payments newest first, bucketed by month for a sectioned list.
    var paymentsByMonth: [(month: Date, payments: [Payment])] {
        let cal = Calendar.current
        let groups = Dictionary(grouping: payments) { payment in
            cal.date(from: cal.dateComponents([.year, .month], from: payment.createdAt)) ?? payment.createdAt
        }
        return groups
            .map { (month: $0.key, payments: $0.value.sorted { $0.createdAt > $1.createdAt }) }
            .sorted { $0.month > $1.month }
    }
}
