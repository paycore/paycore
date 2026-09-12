//
//  OnboardingContent.swift
//  Paycore
//
//  What the onboarding claims. Every line here is something the service
//  actually does, so nothing promised on the way in goes missing later.
//

import SwiftUI

struct OnboardingPage: Identifiable {
    let id: Int
    let asset: String
    let tint: TileTint
    let headline: String
    let body: String

    static let all: [OnboardingPage] = [
        OnboardingPage(
            id: 0,
            asset: "il_package",
            tint: .lavender,
            headline: "Packages that renew themselves",
            body: "Subscribe once and it keeps going, or buy a one-off package that never renews. You choose which at the till."
        ),
        OnboardingPage(
            id: 1,
            asset: "il_mobile_phone",
            tint: .mint,
            headline: "Pay with mobile money",
            body: "Collections run through Lipila against your own number. No card, no bank details to hand over."
        ),
        OnboardingPage(
            id: 2,
            asset: "il_check_mark_button",
            tint: .peach,
            headline: "You approve every collection",
            body: "Nothing is taken until you say yes on your phone. No package is granted before its payment clears."
        ),
        OnboardingPage(
            id: 3,
            asset: "il_locked",
            tint: .pink,
            headline: "Nothing is charged twice",
            body: "Every payment carries an idempotency key, so a dropped connection or a retry can never take your money twice."
        ),
        OnboardingPage(
            id: 4,
            asset: "il_coin",
            tint: .slate,
            headline: "One account for every package",
            body: "Your packages, your payments and the number they are collected from, in one place."
        )
    ]
}
