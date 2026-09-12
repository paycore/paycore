//
//  Theme.swift
//  Paycore
//
//  The visual language: a white page, one bold highlight card, one blue
//  action, and a set of tints for package tiles.
//
//  Light and dark split along one line — *neutral chrome* flips, *coloured
//  surfaces* do not. The yellow card and the pastel tiles are objects with
//  their own colour, so they keep it in both modes and keep their dark text
//  with it (`Palette.onColor`). Only the page, the recessed containers and
//  the type colours follow the system appearance.
//

import SwiftUI
import UIKit

extension Color {
    init(hex: UInt32) {
        self.init(
            .sRGB,
            red: Double((hex >> 16) & 0xFF) / 255,
            green: Double((hex >> 8) & 0xFF) / 255,
            blue: Double(hex & 0xFF) / 255,
            opacity: 1
        )
    }

    /// Resolves per appearance, so views never branch on colour scheme.
    static func adaptive(light: UInt32, dark: UInt32) -> Color {
        Color(uiColor: UIColor { traits in
            UIColor(Color(hex: traits.userInterfaceStyle == .dark ? dark : light))
        })
    }
}

enum Palette {
    /// The page itself. The grey in the mockup is the backdrop the device
    /// frame was presented on, not the screen.
    static let canvas = Color.adaptive(light: 0xFFFFFF, dark: 0x0D0D0F)
    /// Raised chrome on the page: the tab bar.
    static let surface = Color.adaptive(light: 0xFFFFFF, dark: 0x17171A)
    /// A recessed tone for containers and rows sitting on the page — a white
    /// card on a white canvas has no edge to read.
    static let inset = Color.adaptive(light: 0xF9F9FB, dark: 0x18181C)
    /// A hairline for field outlines and dividers.
    static let hairline = Color.adaptive(light: 0xE6E6EA, dark: 0x2C2C33)

    static let ink = Color.adaptive(light: 0x121214, dark: 0xF4F4F7)
    static let inkMuted = Color.adaptive(light: 0x8B8B93, dark: 0x8E8E98)


    /// Text and marks drawn on a coloured surface — the yellow card, a pastel
    /// tile. Fixed dark in both modes, because the surface under it is fixed.
    static let onColor = Color(hex: 0x121214)
    /// White discs that sit on a coloured tile.
    static let onColorDisc = Color.white

    /// Coloured surfaces: the same in both appearances, because their dark
    /// labels are fixed too.
    ///
    /// The primary action colour — the splash-screen yellow. Its label is
    /// always `onColor` (dark) for contrast on the light yellow.
    static let highlight = Color(hex: 0xF2E04E)
    static let accent = highlight
    static let track = Color.white.opacity(0.65)
}

/// The tints used for package tiles and status chips. A subscription's status
/// picks the tint, so a glance at the grid says which packages are healthy.
enum TileTint: CaseIterable {
    case pink, lavender, mint, peach, slate

    var background: Color {
        switch self {
        case .pink: Color(hex: 0xF4C4E2)
        case .lavender: Color(hex: 0xCFC9F2)
        case .mint: Color(hex: 0xBEE4D0)
        case .peach: Color(hex: 0xF8CFB0)
        case .slate: Color(hex: 0xDBDBE1)
        }
    }

    /// The colour for text and monoline symbols drawn on this tint. Each one
    /// clears 4.5:1 against its own `background` — the pills are 13pt bold,
    /// which is below the large-text threshold, so they need the full ratio.
    var accent: Color {
        switch self {
        case .pink: Color(hex: 0xA1286F)
        case .lavender: Color(hex: 0x5649A9)
        case .mint: Color(hex: 0x126E43)
        case .peach: Color(hex: 0x9A4417)
        case .slate: Color(hex: 0x5F5F65)
        }
    }
}

extension Font {
    static func paycore(_ size: CGFloat, _ weight: Font.Weight) -> Font {
        .system(size: size, weight: weight, design: .rounded)
    }
}

enum Metrics {
    static let gutter: CGFloat = 20
    static let cardRadius: CGFloat = 28
    static let tileRadius: CGFloat = 24
    static let rowRadius: CGFloat = 18
    static let controlHeight: CGFloat = 58
    static let rowHeight: CGFloat = 58
}

/// The soft wash behind every tab screen — toned-down splash yellow
/// grounded with a touch of black. Light in light mode, barely there in
/// dark, and never behind body text it would fight with.
struct AuroraWash: View {
    @Environment(\.colorScheme) private var scheme

    var body: some View {
        ZStack {
            Palette.canvas
            GeometryReader { geo in
                ZStack {
                    // Yellow intensity cut ~60% vs previous 0.80-0.85
                    blob(0xFFF9B5, .init(x: 0.08, y: -0.02), geo, 0.34)
                    blob(0xF2E04E, .init(x: 0.54, y: -0.05), geo, 0.28)
                    // Black grounding — subtle, just enough to take the edge off the yellow
                    blob(0x121214, .init(x: 0.92, y: 0.10), geo, 0.09)
                    blob(0x1C1C1E, .init(x: 0.32, y: -0.06), geo, 0.06)
                }
                .blur(radius: 26)
            }
        }
        .ignoresSafeArea()
    }

    private func blob(_ hex: UInt32, _ center: UnitPoint, _ geo: GeometryProxy, _ strength: Double) -> some View {
        RadialGradient(
            colors: [Color(hex: hex).opacity(strength), Color(hex: hex).opacity(0)],
            center: center,
            startRadius: 0,
            endRadius: min(geo.size.width, geo.size.height) * 0.62
        )
        .opacity(washOpacity)
    }

    /// Dark mode gets a whisper of it; the light values would glare.
    private var washOpacity: Double { scheme == .dark ? 0.16 : 1.0 }
}
