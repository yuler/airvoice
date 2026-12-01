import Foundation
import Network

/// Monitors network path changes using NWPathMonitor and notifies whenever
/// Wi-Fi is active (including when cellular is turned off while Wi-Fi is on)
/// so ConnectionManager can probe LAN and switch back from Relay.
final class WiFiPathMonitor {
    private let monitor = NWPathMonitor()
    private let queue = DispatchQueue(label: "cc.yuler.airvoice.wifi-monitor")
    private let lock = NSLock()
    private var _isWiFiSatisfied = false
    private var isStarted = false

    var onWiFiRestored: (@MainActor @Sendable () -> Void)?

    var isWiFiSatisfied: Bool {
        lock.lock()
        defer { lock.unlock() }
        return _isWiFiSatisfied
    }

    func start() {
        guard !isStarted else { return }
        isStarted = true
        monitor.pathUpdateHandler = { [weak self] path in
            guard let self else { return }
            let wifiUp = (path.status == .satisfied && path.usesInterfaceType(.wifi))
            self.lock.lock()
            self._isWiFiSatisfied = wifiUp
            self.lock.unlock()
            if wifiUp, let handler = self.onWiFiRestored {
                Task { @MainActor in
                    handler()
                }
            }
        }
        monitor.start(queue: queue)
    }

    func stop() {
        guard isStarted else { return }
        isStarted = false
        monitor.cancel()
    }

    deinit {
        if isStarted {
            monitor.cancel()
        }
    }
}

/// Lightweight background probe to test whether a saved LAN WebSocket endpoint
/// is reachable before seamlessly switching from Relay back to LAN.
enum LANProbe {
    static func probe(
        url: URL,
        token: String,
        timeoutNanoseconds: UInt64 = 1_500_000_000
    ) async -> Bool {
        var request = URLRequest(url: url)
        request.setValue("Bearer \(token)", forHTTPHeaderField: "Authorization")

        let probeDelegate = ProbeDelegate()
        let session = URLSession(configuration: .ephemeral, delegate: probeDelegate, delegateQueue: nil)
        let task = session.webSocketTask(with: request)

        return await withTaskGroup(of: Bool.self) { group in
            group.addTask {
                await withCheckedContinuation { continuation in
                    probeDelegate.setContinuation(continuation)
                    task.resume()
                }
            }
            group.addTask {
                try? await Task.sleep(nanoseconds: timeoutNanoseconds)
                return false
            }

            let result = await group.next() ?? false
            group.cancelAll()
            probeDelegate.finish(with: false)
            task.cancel(with: .normalClosure, reason: nil)
            session.invalidateAndCancel()
            return result
        }
    }

    private final class ProbeDelegate: NSObject, URLSessionWebSocketDelegate, @unchecked Sendable {
        private let lock = NSLock()
        private var continuation: CheckedContinuation<Bool, Never>?

        func setContinuation(_ continuation: CheckedContinuation<Bool, Never>) {
            lock.lock()
            self.continuation = continuation
            lock.unlock()
        }

        func finish(with success: Bool) {
            lock.lock()
            let cont = continuation
            continuation = nil
            lock.unlock()
            cont?.resume(returning: success)
        }

        func urlSession(
            _ session: URLSession,
            webSocketTask: URLSessionWebSocketTask,
            didOpenWithProtocol protocol: String?
        ) {
            finish(with: true)
        }

        func urlSession(
            _ session: URLSession,
            task: URLSessionTask,
            didCompleteWithError error: Error?
        ) {
            finish(with: false)
        }
    }
}
