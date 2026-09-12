//
//  DoodleLayer.swift
//  Paycore
//
//  The hand-drawn scatter inside the yellow highlight card. Positions are
//  fixed rather than random so the card looks the same on every launch.
//

import SwiftUI

struct Doodle: Identifiable {
    let id = UUID()
    let symbol: String
    /// Unit position within the container, 0...1.
    let x: CGFloat
    let y: CGFloat
    let size: CGFloat
    let rotation: Double
}

struct DoodleLayer: View {
    let doodles: [Doodle]
    var color: Color = Palette.onColor
    var opacity: Double = 0.10
    var lineWidth: CGFloat = 2

    var body: some View {
        GeometryReader { geo in
            ForEach(doodles) { doodle in
                Image(systemName: doodle.symbol)
                    .font(.system(size: doodle.size, weight: .regular))
                    .foregroundStyle(color)
                    .rotationEffect(.degrees(doodle.rotation))
                    .position(x: geo.size.width * doodle.x, y: geo.size.height * doodle.y)
            }
        }
        .opacity(opacity)
        .allowsHitTesting(false)
        .accessibilityHidden(true)
    }
}

extension DoodleLayer {
    /// The dense scatter that sits inside the highlight card.
    static let card: [Doodle] = [
        Doodle(symbol: "star", x: 0.42, y: 0.30, size: 38, rotation: -8),
        Doodle(symbol: "trophy", x: 0.70, y: 0.24, size: 34, rotation: 6),
        Doodle(symbol: "creditcard", x: 0.93, y: 0.26, size: 32, rotation: -12),
        Doodle(symbol: "heart", x: 0.34, y: 0.82, size: 36, rotation: 10),
        Doodle(symbol: "checkmark.square", x: 0.56, y: 0.78, size: 30, rotation: -6),
        Doodle(symbol: "leaf", x: 0.88, y: 0.86, size: 28, rotation: 14),
        Doodle(symbol: "sparkles", x: 0.12, y: 0.18, size: 24, rotation: 0)
    ]
}
