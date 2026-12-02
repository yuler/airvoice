import Foundation
import UIKit

enum AppDistribution {
    /// Public External TestFlight invite (also used when the TestFlight app handles the https URL).
    static let testFlightInviteURL = URL(string: "https://testflight.apple.com/join/BUEW184x")!

    /// True only for TestFlight-distributed Release builds (sandbox App Store receipt).
    /// Debug / Xcode / App Store production builds return false so the Settings entry stays hidden.
    static var isTestFlight: Bool {
        #if DEBUG
        return false
        #else
        guard let receiptURL = Bundle.main.appStoreReceiptURL else {
            return false
        }
        return receiptURL.lastPathComponent == "sandboxReceipt"
        #endif
    }

    @MainActor
    static func openTestFlight() {
        UIApplication.shared.open(testFlightInviteURL)
    }
}
