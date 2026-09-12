//
//  Components.swift
//  Paycore
//
//  The pieces every screen shares, so four tabs read as one app.
//

import Pow
import SwiftUI

/// Canvas, doodle wash, scrolling body and the standard title block.
struct ScreenScaffold<Content: View>: View {
    let title: String
    var subtitle: String?
    var leading: AnyView?
    var trailing: AnyView?
    /// Every tab sits on the soft yellow wash (gradients of the splash yellow).
    var wash: Bool = true
    @ViewBuilder var content: Content

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 22) {
                HStack(alignment: .top, spacing: 12) {
                    VStack(alignment: .leading, spacing: 12) {
                        if let leading { leading }
                        VStack(alignment: .leading, spacing: 4) {
                            Text(title)
                                .font(.paycore(34, .heavy))
                                .foregroundStyle(Palette.ink)
                            if let subtitle {
                                Text(subtitle)
                                    .font(.paycore(17, .medium))
                                    .foregroundStyle(Palette.inkMuted)
                            }
                        }
                    }
                    Spacer(minLength: 12)
                    if let trailing { trailing }
                }
                content
            }
            .padding(.horizontal, Metrics.gutter)
            .padding(.top, 8)
            .padding(.bottom, 24)
        }
        .scrollIndicators(.hidden)
        .background {
            if wash { AuroraWash() } else { Palette.canvas.ignoresSafeArea() }
        }
    }
}

struct SectionHeader: View {
    let title: String
    var caption: String?

    var body: some View {
        HStack(alignment: .firstTextBaseline) {
            Text(title)
                .font(.paycore(20, .bold))
                .foregroundStyle(Palette.ink)
            Spacer(minLength: 8)
            if let caption {
                Text(caption)
                    .font(.paycore(14, .semibold))
                    .foregroundStyle(Palette.inkMuted)
            }
        }
    }
}

/// A small status chip: a word plus the tint that carries the meaning.
struct StatusPill: View {
    let text: String
    let tint: TileTint

    var body: some View {
        Text(text)
            .font(.paycore(13, .bold))
            .foregroundStyle(tint.accent)
            .padding(.horizontal, 10)
            .padding(.vertical, 5)
            .background(Capsule().fill(tint.background))
    }
}

/// The white rounded container the lists sit in.
struct Card<Content: View>: View {
    var padding: CGFloat = 6
    var fill: Color = Palette.inset
    @ViewBuilder var content: Content

    var body: some View {
        VStack(spacing: 0) { content }
            .padding(.vertical, padding)
            .background(
                RoundedRectangle(cornerRadius: Metrics.tileRadius, style: .continuous)
                    .fill(fill)
            )
    }
}

struct RowDivider: View {
    /// Line up with where the row's text starts: past a leading glyph by
    /// default, flush with the label on rows that have none.
    var inset: CGFloat = 70

    var body: some View {
        Rectangle()
            .fill(Palette.ink.opacity(0.06))
            .frame(height: 1)
            .padding(.leading, inset)
    }
}

/// A label/value line, as used on the account screen.
struct InfoRow: View {
    let label: String
    let value: String
    var mono: Bool = false

    var body: some View {
        HStack(alignment: .firstTextBaseline, spacing: 12) {
            Text(label)
                .font(.paycore(15, .medium))
                .foregroundStyle(Palette.inkMuted)
            Spacer(minLength: 8)
            Text(value)
                .font(mono ? .system(size: 14, weight: .medium, design: .monospaced) : .paycore(15, .semibold))
                .foregroundStyle(Palette.ink)
                .multilineTextAlignment(.trailing)
        }
        .padding(.horizontal, 18)
        .padding(.vertical, 13)
    }
}

/// The blue pill that carries a screen's main action.
struct PrimaryButton: View {
    let title: String
    var action: () -> Void

    var body: some View {
        Button(action: action) {
            Text(title)
                .font(.paycore(19, .bold))
                .foregroundStyle(Palette.onColor)
                .frame(maxWidth: .infinity)
                .frame(height: Metrics.controlHeight)
                .background(Capsule().fill(Palette.accent))
        }
        .buttonStyle(.pressable)
    }
}

/// Shown when a list has nothing in it — said plainly, not dressed up.
struct EmptyNote: View {
    let symbol: String
    let message: String

    var body: some View {
        VStack(spacing: 8) {
            Image(systemName: symbol)
                .font(.system(size: 26, weight: .semibold))
                .foregroundStyle(Palette.inkMuted)
            Text(message)
                .font(.paycore(15, .medium))
                .foregroundStyle(Palette.inkMuted)
                .multilineTextAlignment(.center)
        }
        .frame(maxWidth: .infinity)
        .padding(.vertical, 36)
    }
}

// MARK: - Profile building blocks

/// A circular chrome button: back, edit, close.
struct CircleButton: View {
    let symbol: String
    var size: CGFloat = 44
    var action: () -> Void

    var body: some View {
        Button(action: action) {
            Image(systemName: symbol)
                .font(.system(size: size * 0.38, weight: .semibold))
                .foregroundStyle(Palette.ink)
                .frame(width: size, height: size)
                .background(Circle().fill(Palette.surface))
                .overlay(Circle().stroke(Palette.hairline, lineWidth: 1))
        }
        .buttonStyle(.plain)
    }
}

/// One of the three figures across the top of the profile.
struct StatTile: View {
    let value: String
    let label: String

    var body: some View {
        VStack(spacing: 2) {
            Text(value)
                .font(.paycore(22, .bold))
                .foregroundStyle(Palette.ink)
                .lineLimit(1)
                .minimumScaleFactor(0.6)
            Text(label)
                .font(.paycore(14, .medium))
                .foregroundStyle(Palette.inkMuted)
                .lineLimit(1)
        }
        .frame(maxWidth: .infinity)
        .padding(.vertical, 14)
        .background(
            RoundedRectangle(cornerRadius: Metrics.rowRadius, style: .continuous)
                .fill(Palette.inset)
        )
        .accessibilityElement(children: .combine)
        .accessibilityLabel("\(value) \(label)")
    }
}

/// A settings row: icon, label, and either a chevron, a value or a toggle.
struct SettingsRow<Trailing: View>: View {
    let symbol: String
    let title: String
    @ViewBuilder var trailing: Trailing

    var body: some View {
        HStack(spacing: 14) {
            Image(systemName: symbol)
                .font(.system(size: 18, weight: .medium))
                .foregroundStyle(Palette.ink)
                .frame(width: 24)
            Text(title)
                .font(.paycore(17, .medium))
                .foregroundStyle(Palette.ink)
            Spacer(minLength: 8)
            trailing
        }
        .padding(.horizontal, 18)
        .frame(height: Metrics.rowHeight)
        .background(
            RoundedRectangle(cornerRadius: Metrics.rowRadius, style: .continuous)
                .fill(Palette.inset)
        )
    }
}

/// The small grey caption above a group of rows.
struct GroupLabel: View {
    let text: String

    var body: some View {
        Text(text)
            .font(.paycore(14, .medium))
            .foregroundStyle(Palette.inkMuted)
            .padding(.leading, 4)
    }
}

/// A labelled, outlined text field with a leading icon.
struct FieldBox: View {
    let label: String
    let symbol: String
    var placeholder: String = ""
    var keyboard: UIKeyboardType = .default
    var content: TextContentType?
    var isSecure: Bool = false
    @Binding var text: String

    enum TextContentType { case name, email, phone, password }

    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            Text(label)
                .font(.paycore(15, .medium))
                .foregroundStyle(Palette.ink)
                .padding(.leading, 4)

            HStack(spacing: 12) {
                Image(systemName: symbol)
                    .font(.system(size: 17, weight: .medium))
                    .foregroundStyle(Palette.inkMuted)
                Group {
                    if isSecure {
                        SecureField(placeholder, text: $text)
                    } else {
                        TextField(placeholder, text: $text)
                    }
                }
                .font(.paycore(17, .medium))
                .foregroundStyle(Palette.ink)
                .keyboardType(keyboard)
                .textInputAutocapitalization(content == .name ? .words : .never)
                .autocorrectionDisabled(content != .name)
                .textContentType(uiContentType)
            }
            .padding(.horizontal, 18)
            .frame(height: 56)
            .background(
                RoundedRectangle(cornerRadius: Metrics.rowRadius, style: .continuous)
                    .fill(Palette.canvas)
                    .overlay(
                        RoundedRectangle(cornerRadius: Metrics.rowRadius, style: .continuous)
                            .stroke(Palette.hairline, lineWidth: 1)
                    )
            )
        }
    }

    private var uiContentType: UITextContentType? {
        switch content {
        case .name: .name
        case .email: .emailAddress
        case .phone: .telephoneNumber
        case .password: .password
        case nil: nil
        }
    }
}

/// White Google-style button — same capsule height as PrimaryButton.
struct GoogleButton: View {
    let title: String
    var action: () -> Void

    var body: some View {
        Button(action: action) {
            HStack(spacing: 10) {
                // Simple "G" mark — no asset needed, matches system weight
                Text("G")
                    .font(.system(size: 18, weight: .heavy, design: .rounded))
                    .foregroundStyle(Color(hex: 0x4285F4))
                    .frame(width: 22, height: 22)
                    .background(Circle().fill(Color.white))
                Text(title)
                    .font(.paycore(17, .semibold))
                    .foregroundStyle(Palette.ink)
            }
            .frame(maxWidth: .infinity)
            .frame(height: Metrics.controlHeight)
            .background(
                Capsule()
                    .fill(Color.white)
                    .shadow(color: .black.opacity(0.06), radius: 6, y: 2)
                    .overlay(Capsule().stroke(Palette.hairline, lineWidth: 1))
            )
        }
        .buttonStyle(.pressable)
    }
}

/// Black Apple-style button — same capsule height as PrimaryButton.
struct AppleButton: View {
    let title: String
    var action: () -> Void

    var body: some View {
        Button(action: action) {
            HStack(spacing: 10) {
                Image(systemName: "apple.logo")
                    .font(.system(size: 18, weight: .semibold))
                    .foregroundStyle(Color.white)
                Text(title)
                    .font(.paycore(17, .semibold))
                    .foregroundStyle(Color.white)
            }
            .frame(maxWidth: .infinity)
            .frame(height: Metrics.controlHeight)
            .background(Capsule().fill(Color.black))
        }
        .buttonStyle(.pressable)
    }
}

/// The outlined pill that carries a form's commit action.
struct OutlineButton: View {
    let title: String
    var enabled: Bool = true
    var action: () -> Void

    var body: some View {
        Button(action: action) {
            Text(title)
                .font(.paycore(18, .semibold))
                .foregroundStyle(enabled ? Palette.ink : Palette.inkMuted)
                .frame(maxWidth: .infinity)
                .frame(height: Metrics.controlHeight)
                .background(
                    Capsule()
                        .fill(Palette.canvas)
                        .overlay(Capsule().stroke(Palette.hairline, lineWidth: 1))
                )
        }
        .buttonStyle(.pressable)
        .disabled(!enabled)
    }
}

/// The radio mark on a single-choice list row.
struct RadioMark: View {
    let selected: Bool

    var body: some View {
        ZStack {
            if selected {
                Circle().fill(Palette.accent)
                Circle().stroke(Palette.ink, lineWidth: 1.5)
            } else {
                Circle().stroke(Palette.hairline, lineWidth: 1.5)
            }
        }
        .frame(width: 24, height: 24)
    }
}


/// Lets a pushed screen ask the shell to step the tab bar out of the way.
struct TabBarHiddenKey: PreferenceKey {
    static let defaultValue = false
    static func reduce(value: inout Bool, nextValue: () -> Bool) {
        value = value || nextValue()
    }
}
