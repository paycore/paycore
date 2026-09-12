//
//  PackageTile.swift
//  Paycore
//
//  One package in the grid. The tint comes from the subscription's status, so
//  a glance says which packages are healthy and which need attention.
//

import SwiftUI

struct PackageTile: View {
    let subscription: Subscription
    var action: () -> Void = {}

    private var tint: TileTint { subscription.status.tint }

    var body: some View {
        Button(action: action) {
            VStack(spacing: 10) {
                ZStack {
                    Circle().fill(Palette.onColorDisc.opacity(0.5))
                    subscription.glyph.image(size: 34, tint: tint.accent)
                }
                .frame(width: 62, height: 62)
                .overlay(alignment: .topTrailing) {
                    if !subscription.entitled {
                        Circle()
                            .fill(Color(hex: 0xD9662A))
                            .frame(width: 12, height: 12)
                            .overlay(Circle().stroke(tint.background, lineWidth: 2))
                            .offset(x: 2, y: -2)
                    }
                }

                VStack(spacing: 2) {
                    Text(subscription.plan.name)
                        .font(.paycore(15, .medium))
                        .foregroundStyle(Palette.onColor.opacity(0.75))
                        .lineLimit(1)
                    Text(subscription.plan.price.compact)
                        .font(.paycore(20, .bold))
                        .foregroundStyle(Palette.onColor)
                }
            }
            .padding(.vertical, 18)
            .frame(maxWidth: .infinity)
            .frame(height: 168)
            .background(
                RoundedRectangle(cornerRadius: Metrics.tileRadius, style: .continuous)
                    .fill(tint.background)
            )
        }
        .buttonStyle(.plain)
        .accessibilityLabel("\(subscription.plan.name), \(subscription.plan.priceLine), \(subscription.status.label)")
    }
}

/// The trailing tile in the grid: subscribe to something new.
struct AddPackageTile: View {
    var action: () -> Void = {}

    var body: some View {
        Button(action: action) {
            ZStack {
                Circle().fill(Palette.onColorDisc)
                    .frame(width: 62, height: 62)
                Image(systemName: "plus")
                    .font(.system(size: 26, weight: .semibold))
                    .foregroundStyle(Palette.onColor)
            }
            .frame(maxWidth: .infinity)
            .frame(height: 168)
            .background(
                RoundedRectangle(cornerRadius: Metrics.tileRadius, style: .continuous)
                    .fill(TileTint.slate.background)
            )
        }
        .buttonStyle(.plain)
        .accessibilityLabel("Browse packages")
    }
}

#Preview {
    LazyVGrid(
        columns: [GridItem(.flexible(), spacing: 14), GridItem(.flexible(), spacing: 14)],
        spacing: 14
    ) {
        ForEach(PaycoreStore.sample().otherSubscriptions) { PackageTile(subscription: $0) }
        AddPackageTile()
    }
    .padding()
    .background(Palette.canvas)
}
