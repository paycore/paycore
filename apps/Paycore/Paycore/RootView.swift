//
//  RootView.swift
//  Paycore
//
//  The shell: a floating bar over the four things a customer does — see what
//  is due, buy a package, check what was paid, and manage the account money is
//  collected from.
//

import SwiftUI

enum RootTab: String, CaseIterable, Identifiable {
    case home, packages, payments, profile

    var id: String { rawValue }

    var title: String {
        switch self {
        case .home: "Home"
        case .packages: "Packages"
        case .payments: "Payments"
        case .profile: "Profile"
        }
    }

    /// Outline by default, filled when current — the standard iOS tab idiom,
    /// and what carries selection here alongside the chip. All of these are
    /// iOS 15 or earlier, so the 18.0 target reaches them.
    var symbol: String {
        switch self {
        case .home: "house"
        case .packages: "square.grid.2x2"
        case .payments: "banknote"
        case .profile: "person"
        }
    }

    var selectedSymbol: String {
        switch self {
        case .home: "house.fill"
        case .packages: "square.grid.2x2.fill"
        case .payments: "banknote.fill"
        case .profile: "person.fill"
        }
    }
}

struct RootView: View {
    var onLogout: () -> Void = {}
    @State private var tab: RootTab = .home
    @State private var tabBarHidden = false

    /// What the floating bar occupies, so a scroll can end above it.
    private var barClearance: CGFloat { tabBarHidden ? 0 : 90 }

    var body: some View {
        ZStack {
            Palette.canvas.ignoresSafeArea()

            switch tab {
            case .home: HomeView()
            case .packages: PackagesView()
            case .payments: PaymentsView()
            case .profile: ProfileView(onLogout: onLogout)
            }
        }
        // The bar floats *over* the content rather than sitting beside it, so
        // the glass has something to refract. Padding the safe area keeps the
        // last row of every screen reachable above it.
        .safeAreaPadding(.bottom, barClearance)
        .overlay(alignment: .bottom) {
            if !tabBarHidden {
                FloatingTabBar(selection: $tab)
                    .transition(.move(edge: .bottom).combined(with: .opacity))
            }
        }
        .onPreferenceChange(TabBarHiddenKey.self) { hidden in
            tabBarHidden = hidden
        }
        .animation(.easeInOut(duration: 0.22), value: tabBarHidden)
    }
}

// MARK: - The bar

private struct FloatingTabBar: View {
    @Binding var selection: RootTab
    @Environment(PaycoreStore.self) private var store

    private var attentionCount: Int { store.payingAttention.count }

    var body: some View {
        HStack(spacing: 2) {
            ForEach(RootTab.allCases) { tab in
                item(tab)
            }
        }
        .padding(6)
        .floatingBarSurface()
        .padding(.horizontal, 18)
        .padding(.bottom, 4)
    }

    private func item(_ tab: RootTab) -> some View {
        let isSelected = selection == tab
        return Button {
            withAnimation(.spring(response: 0.34, dampingFraction: 0.82)) {
                selection = tab
            }
        } label: {
            VStack(spacing: 4) {
                Image(systemName: isSelected ? tab.selectedSymbol : tab.symbol)
                    .font(.system(size: 20, weight: isSelected ? .semibold : .regular))
                    .overlay(alignment: .topTrailing) {
                        if tab == .payments && attentionCount > 0 {
                            Circle()
                                .fill(TileTint.peach.accent)
                                .frame(width: 8, height: 8)
                                .offset(x: 6, y: -4)
                        }
                    }
                Text(tab.title)
                    .font(.paycore(11, isSelected ? .semibold : .medium))
                    .lineLimit(1)
                    .minimumScaleFactor(0.75)
            }
            .foregroundStyle(isSelected ? Palette.ink : Palette.inkMuted)
            .frame(maxWidth: .infinity)
            .frame(height: 52)
            .background {
                if isSelected {
                    RoundedRectangle(cornerRadius: 16, style: .continuous)
                        .fill(Palette.ink.opacity(0.08))
                }
            }
            .contentShape(.rect(cornerRadius: 16))
        }
        .buttonStyle(.plain)
        .accessibilityLabel(tab.title)
        .accessibilityAddTraits(isSelected ? [.isButton, .isSelected] : .isButton)
        .accessibilityValue(tab == .payments && attentionCount > 0
                            ? "\(attentionCount) need attention" : "")
    }
}

private extension View {
    /// Liquid Glass where the OS has it, a material capsule where it does not.
    /// Both are the same floating shape — only the material differs.
    @ViewBuilder
    func floatingBarSurface() -> some View {
        if #available(iOS 26.0, *) {
            glassEffect(.regular.interactive(), in: Capsule())
        } else {
            background(.ultraThinMaterial, in: Capsule())
                .overlay(
                    Capsule().stroke(Palette.hairline, lineWidth: 1)
                )
                .shadow(color: .black.opacity(0.12), radius: 18, y: 6)
        }
    }
}

#Preview {
    RootView().environment(PaycoreStore.sample())
}
