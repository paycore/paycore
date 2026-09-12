//
//  CountryView.swift
//  Paycore
//
//  PATCH /customers/{id} — country and currency.
//
//  The mockup put a Language picker here. Nothing in paycore is localised and
//  the contract has no language field, so a picker here would change nothing.
//  Country is a real field on the customer, it decides the currency a package
//  is billed in, and it takes the same flag-and-radio list.
//

import Pow
import SwiftUI

struct Country: Identifiable, Hashable {
    let code: String
    let name: String
    let currency: String

    var id: String { code }
    var flag: String { Country.flag(for: code) }

    /// An ISO 3166 pair maps onto regional indicator symbols, so the flags
    /// need no assets and follow whatever the platform renders.
    static func flag(for code: String) -> String {
        let base: UInt32 = 0x1F1E6
        var out = ""
        for scalar in code.uppercased().unicodeScalars where scalar.value >= 65 && scalar.value <= 90 {
            if let flagScalar = UnicodeScalar(base + scalar.value - 65) {
                out.unicodeScalars.append(flagScalar)
            }
        }
        return out.isEmpty ? "🏳️" : out
    }

    /// Where Lipila collects today, plus the neighbours most likely next.
    static let supported: [Country] = [
        Country(code: "ZM", name: "Zambia", currency: "ZMW"),
        Country(code: "MW", name: "Malawi", currency: "MWK"),
        Country(code: "TZ", name: "Tanzania", currency: "TZS"),
        Country(code: "KE", name: "Kenya", currency: "KES"),
        Country(code: "ZW", name: "Zimbabwe", currency: "ZWG"),
        Country(code: "ZA", name: "South Africa", currency: "ZAR")
    ]
}

struct CountryView: View {
    @Environment(PaycoreStore.self) private var store
    @Environment(\.dismiss) private var dismiss
    @State private var warning: Country?

    var body: some View {
        ScreenScaffold(
            title: "Country",
            leading: AnyView(CircleButton(symbol: "chevron.left") { dismiss() }),
            wash: true
        ) {
            VStack(spacing: 0) {
                ForEach(Country.supported) { country in
                    row(country)
                    if country.id != Country.supported.last?.id {
                        Rectangle()
                            .fill(Palette.hairline)
                            .frame(height: 1)
                            .padding(.leading, 52)
                    }
                }
            }

            Text("Country sets the currency new packages are billed in. Packages you already hold keep the currency they were bought in.")
                .font(.paycore(13, .medium))
                .foregroundStyle(Palette.inkMuted)
                .padding(.horizontal, 4)
        }
        .toolbar(.hidden, for: .navigationBar)
        .alert("Change country?", isPresented: .init(
            get: { warning != nil },
            set: { if !$0 { warning = nil } }
        ), presenting: warning) { country in
            Button("Change to \(country.name)") {
                store.customer.country = country.code
                store.customer.currency = country.currency
                warning = nil
            }
            Button("Cancel", role: .cancel) { warning = nil }
        } message: { country in
            Text("New packages will be billed in \(country.currency). Your \(store.activeSubscriptions.count) existing package\(store.activeSubscriptions.count == 1 ? "" : "s") keep their current currency.")
        }
    }

    private func row(_ country: Country) -> some View {
        Button {
            guard country.code != store.customer.country else { return }
            warning = country
        } label: {
            HStack(spacing: 14) {
                Text(country.flag)
                    .font(.system(size: 30))
                    .frame(width: 38)
                Text(country.name)
                    .font(.paycore(17, .medium))
                    .foregroundStyle(Palette.ink)
                Spacer(minLength: 8)
                Text(country.currency)
                    .font(.paycore(14, .medium))
                    .foregroundStyle(Palette.inkMuted)
                RadioMark(selected: country.code == store.customer.country)
                    .motionEffect(
                        .ping(shape: Circle(), style: Palette.accent, count: 1),
                        value: country.code == store.customer.country,
                        // Only on gaining selection; the row losing it stays quiet.
                        enabled: country.code == store.customer.country
                    )
            }
            .padding(.vertical, 14)
            .contentShape(.rect)
        }
        .buttonStyle(.plain)
        .accessibilityAddTraits(country.code == store.customer.country ? [.isButton, .isSelected] : .isButton)
        .accessibilityLabel("\(country.name), \(country.currency)")
    }
}

#Preview {
    NavigationStack { CountryView() }
        .environment(PaycoreStore.sample())
}
