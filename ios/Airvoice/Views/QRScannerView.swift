import SwiftUI
import UIKit
import VisionKit

struct QRScannerView: View {
    let strings: AppStrings
    let theme: AppTheme
    var onScan: (String) -> Void
    var onError: (Error) -> Void

    @State private var showPasteAlert = false
    @State private var pastedInput = ""

    var body: some View {
        ZStack {
            QRScannerCameraView(onScan: onScan, onError: onError)
                .ignoresSafeArea(edges: .bottom)

            VStack {
                Spacer()

                RoundedRectangle(cornerRadius: 20, style: .continuous)
                    .strokeBorder(.white.opacity(0.9), lineWidth: 2.5)
                    .frame(width: 240, height: 240)
                    .allowsHitTesting(false)

                Text(strings.scannerAlignHint)
                    .font(.footnote.weight(.medium))
                    .foregroundStyle(.white)
                    .multilineTextAlignment(.center)
                    .padding(.horizontal, 28)
                    .padding(.top, 20)
                    .allowsHitTesting(false)

                Spacer()

                Button {
                    handlePasteButtonTap()
                } label: {
                    HStack(spacing: 8) {
                        Image(systemName: "doc.on.clipboard")
                            .font(.system(size: 14, weight: .semibold))
                        Text(strings.pastePairingLink)
                            .font(.subheadline.weight(.semibold))
                    }
                    .foregroundColor(.white)
                    .padding(.horizontal, 20)
                    .frame(height: 44)
                    .background(theme.accent)
                    .clipShape(Capsule())
                    .shadow(color: Color.black.opacity(0.3), radius: 8, y: 4)
                }
                .padding(.bottom, 36)
            }
        }
        .alert(strings.pasteLinkAlertTitle, isPresented: $showPasteAlert) {
            TextField(strings.pasteLinkPlaceholder, text: $pastedInput)
                .textInputAutocapitalization(.never)
                .autocorrectionDisabled(true)
            Button(strings.cancel, role: .cancel) {
                pastedInput = ""
            }
            Button(strings.pasteLinkConfirm) {
                let candidate = pastedInput.trimmingCharacters(in: .whitespacesAndNewlines)
                pastedInput = ""
                if !candidate.isEmpty {
                    onScan(candidate)
                }
            }
        }
    }

    private func handlePasteButtonTap() {
        let clipboard = UIPasteboard.general.string?.trimmingCharacters(in: .whitespacesAndNewlines) ?? ""
        if !clipboard.isEmpty, (try? PairingPayload.decode(from: clipboard)) != nil {
            onScan(clipboard)
            return
        }
        pastedInput = clipboard
        showPasteAlert = true
    }
}

private struct QRScannerCameraView: UIViewControllerRepresentable {
    var onScan: (String) -> Void
    var onError: (Error) -> Void

    class Coordinator: NSObject, DataScannerViewControllerDelegate {
        var parent: QRScannerCameraView

        init(parent: QRScannerCameraView) {
            self.parent = parent
        }

        func dataScanner(
            _ dataScanner: DataScannerViewController,
            didAdd addedItems: [RecognizedItem],
            allItems: [RecognizedItem]
        ) {
            for item in addedItems {
                if case .barcode(let barcode) = item, let stringValue = barcode.payloadStringValue {
                    parent.onScan(stringValue)
                    return
                }
            }
        }
    }

    func makeCoordinator() -> Coordinator {
        Coordinator(parent: self)
    }

    func makeUIViewController(context: Context) -> DataScannerViewController {
        let scanner = DataScannerViewController(
            recognizedDataTypes: [.barcode(symbologies: [.qr])],
            qualityLevel: .balanced,
            recognizesMultipleItems: false,
            isHighFrameRateTrackingEnabled: false,
            isHighlightingEnabled: false
        )
        scanner.delegate = context.coordinator
        return scanner
    }

    func updateUIViewController(_ uiViewController: DataScannerViewController, context: Context) {
        if DataScannerViewController.isSupported && DataScannerViewController.isAvailable {
            do {
                try uiViewController.startScanning()
            } catch {
                onError(error)
            }
        } else {
            onError(NSError(
                domain: "QRScannerView",
                code: 1,
                userInfo: [NSLocalizedDescriptionKey: "VisionKit DataScanner is not supported or available on this device."]
            ))
        }
    }

    static func dismantleUIViewController(_ uiViewController: DataScannerViewController, coordinator: Coordinator) {
        uiViewController.stopScanning()
    }
}
