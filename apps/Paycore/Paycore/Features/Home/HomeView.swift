//
//  HomeView.swift
//  Paycore
//
//  The home screen: the package being paid for next, the action that pays it,
//  and the rest of the customer's packages underneath.
//

import Pow
import SwiftUI

struct HomeView: View {
    @Environment(PaycoreStore.self) private var store
    @State private var payingNow = false
    @State private var payRequests = 0
    @State private var showPackageSheet = false

    var body: some View {
        Group {
            if let focus = store.focus {
                loaded(focus)
            } else {
                ScreenScaffold(title: "Hi, \(store.customer.firstName)", subtitle: "No packages yet", wash: true) {
                    EmptyNote(symbol: "shippingbox", message: "Nothing to pay for.\nBrowse packages to get started.")
                }
            }
        }
        .sheet(isPresented: $showPackageSheet) {
            NavigationStack {
                PackagesView()
                    .toolbar {
                        ToolbarItem(placement: .topBarTrailing) {
                            Button("Done") { showPackageSheet = false }
                                .font(.paycore(16, .semibold))
                        }
                    }
            }
            .presentationDetents([.medium, .large])
            .presentationDragIndicator(.visible)
            .presentationCornerRadius(Metrics.cardRadius)
        }
    }

    private func loaded(_ focus: Subscription) -> some View {
        ScreenScaffold(
            title: focus.plan.name,
            subtitle: focus.renewalLine(),
            leading: AnyView(avatar),
            wash: true
        ) {
            RenewalCard(subscription: focus)
            actions(focus)
            packages
        }
        .alert("Payment requested", isPresented: $payingNow) {
            Button("Done", role: .cancel) {}
        } message: {
            Text("\(focus.plan.price.formatted) for \(focus.plan.name). Approve the prompt on your phone to confirm.")
        }
    }

    private var avatar: some View {
        Button {
            // Account
        } label: {
            Text(store.customer.initials)
                .font(.paycore(16, .bold))
                .foregroundStyle(Palette.ink)
                .frame(width: 46, height: 46)
                .background(Circle().fill(Palette.inset))
        }
        .buttonStyle(.plain)
        .accessibilityLabel("Account, \(store.customer.name)")
    }

    private func actions(_ focus: Subscription) -> some View {
        HStack(spacing: 12) {
            PrimaryButton(title: focus.status == .pastDue ? "Settle now" : "Pay now") {
                payRequests += 1
                payingNow = true
            }
            .motionEffect(.rise(origin: .top) { Glyph.coin.image(size: 20) }, value: payRequests)
            .hapticImpact(.medium, value: payRequests)

            Menu {
                Button("Change package") {}
                if focus.cancelAtPeriodEnd {
                    Button("Keep subscription") {}
                } else {
                    Button("Cancel at period end", role: .destructive) {}
                }
            } label: {
                Image(systemName: "ellipsis")
                    .font(.system(size: 20, weight: .semibold))
                    .foregroundStyle(Palette.inkMuted)
                    .frame(width: Metrics.controlHeight, height: Metrics.controlHeight)
            }
            .accessibilityLabel("Manage subscription")
        }
    }

    private var packages: some View {
        VStack(alignment: .leading, spacing: 14) {
            SectionHeader(title: "Your packages")

            LazyVGrid(
                columns: [GridItem(.flexible(), spacing: 14), GridItem(.flexible(), spacing: 14)],
                spacing: 14
            ) {
                ForEach(store.otherSubscriptions) { subscription in
                    PackageTile(subscription: subscription)
                }
                AddPackageTile { showPackageSheet = true }
            }
        }
    }
}

#Preview {
    RootView().environment(PaycoreStore.sample())
}
