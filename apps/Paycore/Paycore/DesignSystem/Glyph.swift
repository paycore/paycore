//
//  Glyph.swift
//  Paycore
//
//  Two kinds of icon, picked by job.
//
//  `.asset` is a Fluent Emoji "Flat" SVG (MIT, see LICENSES/): full colour,
//  chunky, and the thing that gives a package tile its character. SF Symbols
//  cannot do this — they are monoline and take a single tint.
//
//  `.system` is an SF Symbol: it ships with the OS, weight-matches the system
//  font and follows Dynamic Type, which is what you want for chrome — the tab
//  bar, the overflow button, the add tile.
//

import SwiftUI

enum Glyph: Hashable {
    case asset(String)
    case system(String)

    @ViewBuilder
    func image(size: CGFloat, tint: Color = Palette.ink) -> some View {
        switch self {
        case .asset(let name):
            // The artwork fills its own viewBox, so it needs no optical inset.
            Image(name)
                .resizable()
                .interpolation(.high)
                .scaledToFit()
                .frame(width: size, height: size)
        case .system(let name):
            // SF Symbols already carry padding inside their box; match the
            // asset's optical weight by drawing them a little smaller.
            Image(systemName: name)
                .font(.system(size: size * 0.82, weight: .semibold))
                .foregroundStyle(tint)
        }
    }
}

/// The glyphs vendored into Assets.xcassets/Glyphs. Keeping them as named
/// constants means a typo is a build error rather than a blank tile.
extension Glyph {
    static let highVoltage = Glyph.asset("high_voltage")
    static let antennaBars = Glyph.asset("antenna_bars")
    static let bustsInSilhouette = Glyph.asset("busts_in_silhouette")
    static let ticket = Glyph.asset("ticket")
    static let creditCard = Glyph.asset("credit_card")
    static let coin = Glyph.asset("coin")
    static let moneyBag = Glyph.asset("money_bag")
    static let bank = Glyph.asset("bank")
}
