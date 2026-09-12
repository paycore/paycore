//
//  SplashView.swift
//  Paycore
//
//  The first second: the wordmark on the app's own highlight colour.
//

import Pow
import SwiftUI

struct SplashView: View {
    @Environment(\.accessibilityReduceMotion) private var reduceMotion
    @State private var shown = false

    var body: some View {
        ZStack {
            Palette.highlight.ignoresSafeArea()

            DoodleLayer(doodles: DoodleLayer.card, opacity: 0.10)
                .ignoresSafeArea()

            if shown {
                Wordmark(size: 44)
                    .transition(reduceMotion ? .opacity : .movingParts.pop(Palette.onColor))
            }
        }
        .onAppear {
            withAnimation(.spring(response: 0.5, dampingFraction: 0.75)) { shown = true }
        }
        .accessibilityElement(children: .ignore)
        .accessibilityLabel("Paycore")
    }
}

/// Type, not a logo file — there is no brand asset in the repository to use.
struct Wordmark: View {
    var size: CGFloat = 44
    var color: Color = Palette.onColor

    var body: some View {
        HStack(spacing: size * 0.16) {
            ZStack {
                RoundedRectangle(cornerRadius: size * 0.28, style: .continuous)
                    .fill(color)
                Text("p")
                    .font(.system(size: size * 0.68, weight: .black, design: .rounded))
                    .foregroundStyle(Palette.highlight)
                    .offset(y: -size * 0.04)
            }
            .frame(width: size, height: size)

            Text("paycore")
                .font(.system(size: size * 0.82, weight: .black, design: .rounded))
                .foregroundStyle(color)
        }
    }
}

#Preview {
    SplashView()
}
