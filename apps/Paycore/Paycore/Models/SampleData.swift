//
//  SampleData.swift
//  Paycore
//
//  A worked example that exercises the states worth designing for: a healthy
//  renewal, a trial, a one-off purchase, a payment awaiting approval and a
//  transient failure with a retry scheduled.
//

import Foundation

extension PaycoreStore {
    static func sample(now: Date = .now) -> PaycoreStore {
        let cal = Calendar.current
        func day(_ offset: Int) -> Date { cal.date(byAdding: .day, value: offset, to: now)! }

        // MARK: Catalogue

        let standard = Plan(
            id: "plan_std_monthly",
            name: "Standard monthly",
            price: .zmw(25_000),
            interval: .month,
            summary: "Everything, billed each month.",
            glyph: .highVoltage
        )
        let data = Plan(
            id: "plan_data_weekly",
            name: "Data bundle",
            price: .zmw(7_500),
            interval: .week,
            summary: "Topped up every week.",
            glyph: .antennaBars
        )
        let family = Plan(
            id: "plan_family_yearly",
            name: "Family plan",
            price: .zmw(240_000),
            interval: .year,
            summary: "Up to five people on one bill.",
            trialDays: 14,
            glyph: .bustsInSilhouette
        )
        let dayPass = Plan(
            id: "plan_day_pass",
            name: "Day pass",
            price: .zmw(5_000),
            interval: .oneTime,
            summary: "One day, paid once, never renews.",
            glyph: .ticket
        )
        let quarterly = Plan(
            id: "plan_std_quarterly",
            name: "Standard quarterly",
            price: .zmw(67_500),
            interval: .month,
            intervalCount: 3,
            summary: "The monthly package, three months at a time.",
            glyph: .bank
        )
        let merchant = Plan(
            id: "plan_merchant",
            name: "Merchant settlement",
            price: .zmw(150_000),
            interval: .month,
            summary: "For businesses collecting on paycore.",
            glyph: .moneyBag
        )
        let topUp = Plan(
            id: "plan_airtime",
            name: "Airtime top-up",
            price: .zmw(2_000),
            interval: .oneTime,
            summary: "A single top-up, bought when you need it.",
            glyph: .coin
        )

        // MARK: Subscriptions

        let subscriptions: [Subscription] = [
            Subscription(
                id: "sub_01J8Z9C4KQ4T6R0Q7E8H1M2N3P",
                plan: standard,
                status: .active,
                currentPeriodStart: day(-19),
                currentPeriodEnd: day(11),
                nextBillingAt: day(11)
            ),
            Subscription(
                id: "sub_data_weekly",
                plan: data,
                status: .active,
                currentPeriodStart: day(-3),
                currentPeriodEnd: day(4),
                nextBillingAt: day(4)
            ),
            Subscription(
                id: "sub_family_yearly",
                plan: family,
                status: .trialing,
                currentPeriodStart: day(-2),
                currentPeriodEnd: day(12),
                nextBillingAt: day(12)
            ),
            Subscription(
                id: "sub_day_pass",
                plan: dayPass,
                status: .active
            )
        ]

        // MARK: Payments

        let payments: [Payment] = [
            Payment(
                id: "pay_001",
                amount: data.price,
                status: .processing,
                type: .renewal,
                planName: data.name,
                createdAt: day(-3),
                completedAt: nil
            ),
            Payment(
                id: "pay_002",
                amount: standard.price,
                status: .failed,
                type: .renewal,
                planName: standard.name,
                attemptCount: 2,
                nextRetryAt: day(2),
                failureMessage: "Not enough balance on the mobile money account.",
                createdAt: day(-5)
            ),
            Payment(
                id: "pay_003",
                amount: standard.price,
                status: .succeeded,
                type: .renewal,
                planName: standard.name,
                createdAt: day(-19),
                completedAt: day(-19)
            ),
            Payment(
                id: "pay_004",
                amount: dayPass.price,
                status: .succeeded,
                type: .oneTime,
                planName: dayPass.name,
                createdAt: day(-24),
                completedAt: day(-24)
            ),
            Payment(
                id: "pay_005",
                amount: data.price,
                status: .succeeded,
                type: .renewal,
                planName: data.name,
                createdAt: day(-38),
                completedAt: day(-38)
            ),
            Payment(
                id: "pay_006",
                amount: standard.price,
                status: .succeeded,
                type: .initialSubscription,
                planName: standard.name,
                createdAt: day(-49),
                completedAt: day(-49)
            ),
            Payment(
                id: "pay_007",
                amount: .zmw(12_000),
                status: .refunded,
                type: .manual,
                planName: nil,
                createdAt: day(-63),
                completedAt: day(-61)
            )
        ]

        return PaycoreStore(
            customer: Customer(
                id: "cus_01J8Z9C4KQ4T6R0Q7E8H1M2N3P",
                name: "Ada Mwansa",
                email: "ada@example.com",
                phone: "+260 97 000 0042",
                country: "ZM",
                currency: "ZMW"
            ),
            subscriptions: subscriptions,
            plans: [standard, quarterly, data, family, dayPass, topUp, merchant],
            payments: payments
        )
    }
}
