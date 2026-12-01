import SwiftUI

@main
struct AirvoiceApp: App {
    @State private var incomingURL: URL?

    var body: some Scene {
        WindowGroup {
            ContentView(incomingURL: $incomingURL)
                .onOpenURL { url in
                    if url.scheme?.lowercased() == "airvoice" {
                        incomingURL = url
                    }
                }
        }
    }
}
