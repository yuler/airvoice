import SwiftUI

struct ContentView: View {
    @Binding var incomingURL: URL?

    init(incomingURL: Binding<URL?> = .constant(nil)) {
        self._incomingURL = incomingURL
    }

    var body: some View {
        HomeView(incomingURL: $incomingURL)
    }
}

#Preview {
    ContentView()
}
