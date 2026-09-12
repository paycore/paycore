//
//  PaycoreApp.swift
//  Paycore
//
//  Created by martintembo on 12/09/2026.
//

import SwiftUI

@main
struct PaycoreApp: App {
    /// One store, shared by every tab. Swap `.sample()` for a load from your
    /// own backend — this app must not hold a paycore API key.
    @State private var store = PaycoreStore.sample()

    var body: some Scene {
        WindowGroup {
            ContentView()
                .environment(store)
        }
    }
}
