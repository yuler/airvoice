import Foundation
import UIKit
import Combine

// Transport, request builders, and frame handling live in ConnectionManager+Transport.swift.
@MainActor
class ConnectionManager: ObservableObject {
    enum ConnectionState: Equatable {
        case disconnected
        case connecting
        case waitingForHost
        case connected
        case error(String)
    }

    enum ActiveTransport: Equatable {
        case none
        case lan
        case relay(host: String)
    }

    static let savedPayloadKey = PairingStore.savedPayloadKey
    static let savedMetadataKey = PairingStore.savedMetadataKey

    @Published var state: ConnectionState = .disconnected
    @Published var hostName: String? = nil
    @Published var hostOS: ShortcutOS? = nil
    @Published var hostSupportsKey: Bool = false
    @Published var activeTransport: ActiveTransport = .none
    @Published private(set) var pairedHosts: [PairedHost] = []
    @Published private(set) var activeHostId: String? = nil
    @Published private(set) var pairedHost: PairedHost?

    private var registry = PairedHostRegistry()

    var lastPayload: PairingPayload? { pairedHost?.pairingPayload }

    var onAck: ((String, Bool, String?, String?) -> Void)?
    var onVoiceCommand: ((VoiceCommand) -> Void)?
    var onTransportError: ((String) -> Void)?
    var onRelayError: ((String, String?) -> Void)?
    var onAuthExpired: (() -> Void)?
    var isIdleForSwitchBack: (() -> Bool)?

    private let userDefaults: UserDefaults
    private let tokenStore: TokenStore
    let initialBackoffNanoseconds: UInt64
    private let maxBackoffNanoseconds: UInt64
    let lanFallbackTimeoutNanoseconds: UInt64

    var webSocketTask: URLSessionWebSocketTask?
    var session: URLSession?
    var delegateProxy: WebSocketDelegate?
    private var reconnectTask: Task<Void, Never>?
    var lanFallbackTask: Task<Void, Never>?
    private var lanProbeTask: Task<Void, Never>?
    private var lanSwitchBackRetryTask: Task<Void, Never>?
    private let wifiMonitor: WiFiPathMonitor?
    private let lanSwitchBackIntervalNanoseconds: UInt64 = 15_000_000_000

    var backoffNanoseconds: UInt64
    var isDisconnecting = false
    private var isPaused = false
    var pendingFallbackRelay: PairedHost.RelayChannel?
    var connectingMode: ActiveTransport = .none

    // Relay E2E session state
    var relaySender: RelaySender?
    var relayGuard: RelaySessionGuard?

    /// Test hooks to intercept actual socket creation/sends/probes; nil uses URLSession.
    var connectHandlerForTesting: ((PairingPayload) -> Void)?
    var sendTextHandlerForTesting: ((String, String) -> Bool)?
    var sendKeyHandlerForTesting: ((String, String, [String]) -> Bool)?
    var sendVoiceAckHandlerForTesting: ((OutboundVoiceAck) -> Bool)?
    var lanProbeHandlerForTesting: ((URL, String) async -> Bool)?

    init(
        userDefaults: UserDefaults = .standard,
        tokenStore: TokenStore = KeychainTokenStore(),
        initialBackoffNanoseconds: UInt64 = 2_000_000_000,
        maxBackoffNanoseconds: UInt64 = 30_000_000_000,
        lanFallbackTimeoutNanoseconds: UInt64 = 1_800_000_000,
        startWiFiMonitor: Bool = true
    ) {
        self.userDefaults = userDefaults
        self.tokenStore = tokenStore
        self.initialBackoffNanoseconds = initialBackoffNanoseconds
        self.maxBackoffNanoseconds = maxBackoffNanoseconds
        self.lanFallbackTimeoutNanoseconds = lanFallbackTimeoutNanoseconds
        self.backoffNanoseconds = initialBackoffNanoseconds

        if startWiFiMonitor {
            let monitor = WiFiPathMonitor()
            self.wifiMonitor = monitor
            monitor.onWiFiRestored = { [weak self] in
                self?.handleWiFiRestored()
            }
            monitor.start()
        } else {
            self.wifiMonitor = nil
        }

        let loadedRegistry = PairingStore.loadRegistryAndMigrate(from: userDefaults, tokenStore: tokenStore)
        self.applyRegistry(loadedRegistry)
    }

    func resetHostInfo() {
        hostName = nil
        hostOS = nil
        hostSupportsKey = false
    }

    /// Auto-connect using the previously saved pairing on app launch.
    func connectSavedIfAvailable() {
        guard state == .disconnected, let host = pairedHost else { return }
        backoffNanoseconds = initialBackoffNanoseconds
        isDisconnecting = false
        isPaused = false
        state = .connecting
        resetHostInfo()
        connectHost(host)
    }

    func connect(payload: PairingPayload, allowRemote: Bool = false) {
        let validated: ValidatedPairing
        do {
            validated = try payload.validate()
        } catch let error as PairingValidationError {
            state = .error(error.errorDescription ?? "无效的服务器地址")
            return
        } catch {
            state = .error("无效的服务器地址")
            return
        }

        guard !validated.needsConfirmation || allowRemote else {
            state = .error("非局域网地址未经确认")
            return
        }

        cancelActiveSocket()
        cancelReconnectTimer()
        cancelLANProbe()

        let incoming = PairedHost.from(validated: validated, allowRemote: allowRemote)
        let updated = registry.upserting(incoming, hasExplicitId: validated.explicitHostId != nil)
        applyRegistry(updated)
        PairingStore.saveRegistry(updated, to: userDefaults, tokenStore: tokenStore)
        guard let activeHost = updated.activeHost else { return }

        backoffNanoseconds = initialBackoffNanoseconds
        isDisconnecting = false
        isPaused = false
        state = .connecting
        resetHostInfo()

        connectHost(activeHost)
    }

    func switchHost(id: String) {
        if id == activeHostId && state != .disconnected {
            return
        }
        let updated = registry.selecting(hostId: id)
        guard let target = updated.activeHost else { return }
        cancelActiveSocket()
        cancelReconnectTimer()
        cancelLANProbe()
        applyRegistry(updated)
        PairingStore.saveRegistry(updated, to: userDefaults, tokenStore: tokenStore)
        backoffNanoseconds = initialBackoffNanoseconds
        isDisconnecting = false
        isPaused = false
        activeTransport = .none
        state = .connecting
        resetHostInfo()
        connectHost(target)
    }

    func renameHost(id: String, to newName: String) {
        let updated = registry.renaming(hostId: id, to: newName)
        guard updated != registry else { return }
        applyRegistry(updated)
        PairingStore.saveRegistry(updated, to: userDefaults, tokenStore: tokenStore)
    }

    func removeHost(id: String) {
        let wasActive = (activeHostId == id)
        let updated = registry.removing(hostId: id)
        guard updated != registry else { return }
        PairingStore.deleteSecrets(forHostId: id, tokenStore: tokenStore)
        applyRegistry(updated)
        PairingStore.saveRegistry(updated, to: userDefaults, tokenStore: tokenStore)
        if wasActive {
            disconnect()
        }
    }

    func recordDiscoveredHostName(_ discoveredName: String) {
        guard let activeId = activeHostId else { return }
        let updated = registry.fillingNameIfMissing(hostId: activeId, discoveredName: discoveredName)
        guard updated != registry else { return }
        applyRegistry(updated)
        PairingStore.saveRegistry(updated, to: userDefaults, tokenStore: tokenStore)
    }

    private func applyRegistry(_ next: PairedHostRegistry) {
        registry = next
        pairedHosts = next.hosts
        activeHostId = next.activeHostId
        pairedHost = next.activeHost
    }

    /// Reconnect using the stored host. No-op if no host or already active.
    func reconnect() {
        guard let host = pairedHost else { return }
        guard state != .connected, state != .connecting, state != .waitingForHost else { return }

        cancelReconnectTimer()
        isDisconnecting = false
        state = .connecting
        resetHostInfo()

        connectHost(host)
    }

    func pauseReconnect() {
        isPaused = true
        cancelReconnectTimer()
        cancelLANProbe()
    }

    func resumeReconnect() {
        isPaused = false
        guard canReconnect else { return }
        if case .relay = activeTransport, state == .connected || state == .waitingForHost {
            startLANSwitchBackRetryIfNeeded()
            if wifiMonitor == nil || wifiMonitor?.isWiFiSatisfied == true {
                handleWiFiRestored()
            }
            return
        }
        guard state != .connected, state != .connecting, state != .waitingForHost else { return }
        backoffNanoseconds = initialBackoffNanoseconds
        reconnect()
    }

    func disconnect() {
        isDisconnecting = true
        cancelReconnectTimer()
        cancelLANProbe()
        cancelActiveSocket()
        activeTransport = .none
        state = .disconnected
        resetHostInfo()
    }

    func clearStoredPayload() {
        applyRegistry(PairedHostRegistry())
        PairingStore.clear(from: userDefaults, tokenStore: tokenStore)
    }

    func disconnectAndClear() {
        disconnect()
        clearStoredPayload()
    }

    var savedServerAddress: String? { pairedHost?.primaryAddress }
    var canReconnect: Bool { pairedHost != nil }
    var isReconnectScheduled: Bool { reconnectTask != nil }
    var currentBackoffNanoseconds: UInt64 { backoffNanoseconds }

    @discardableResult
    func sendText(id: String, content: String) -> Bool {
        if let handler = sendTextHandlerForTesting {
            guard state == .connected else { return false }
            return handler(id, content)
        }
        let outbound = OutboundText(
            id: id,
            content: content,
            ts: Int(Date().timeIntervalSince1970)
        )
        return sendEncryptedOrPlaintext(outbound)
    }

    @discardableResult
    func sendKey(id: String, key: String, modifiers: [String]) -> Bool {
        if let handler = sendKeyHandlerForTesting {
            guard state == .connected else { return false }
            return handler(id, key, modifiers)
        }
        let outbound = OutboundKey(id: id, key: key, modifiers: modifiers)
        return sendEncryptedOrPlaintext(outbound)
    }

    func sendEncryptedOrPlaintext<T: Encodable>(_ outbound: T) -> Bool {
        guard state == .connected, let task = webSocketTask else {
            return false
        }

        do {
            let plaintext = try JSONEncoder().encode(outbound)
            let wireString: String
            if case .relay = activeTransport {
                guard let sender = relaySender else { return false }
                let envelope = try sender.seal(plaintext)
                let envData = try JSONEncoder().encode(envelope)
                guard let str = String(data: envData, encoding: .utf8) else { return false }
                wireString = str
            } else {
                guard let str = String(data: plaintext, encoding: .utf8) else { return false }
                wireString = str
            }
            sendFrame(wireString, on: task, errorPrefix: "Send failed")
            return true
        } catch {
            onTransportError?("Encoding failed: \(error.localizedDescription)")
            return false
        }
    }

    static func loadSavedPayload(
        from defaults: UserDefaults,
        tokenStore: TokenStore = KeychainTokenStore()
    ) -> PairingPayload? {
        PairingStore.loadAndMigrate(from: defaults, tokenStore: tokenStore)?.pairingPayload
    }

    // MARK: - Wi-Fi Switch-Back

    func handleWiFiRestored() {
        guard !isDisconnecting, !isPaused else { return }
        guard case .relay = activeTransport else { return }
        guard state == .connected || state == .waitingForHost else { return }
        guard let host = pairedHost, let lan = host.lan, let lanURL = URL(string: lan.ws) else { return }
        guard isIdleForSwitchBack?() ?? true else { return }
        guard lanProbeTask == nil else { return }

        lanProbeTask = Task { @MainActor [weak self] in
            guard let self else { return }
            defer { self.lanProbeTask = nil }

            let reachable: Bool
            if let testProbe = self.lanProbeHandlerForTesting {
                reachable = await testProbe(lanURL, lan.token)
            } else {
                reachable = await LANProbe.probe(url: lanURL, token: lan.token)
            }

            guard !Task.isCancelled, reachable else { return }
            guard !self.isDisconnecting, !self.isPaused else { return }
            guard case .relay = self.activeTransport else { return }
            guard self.isIdleForSwitchBack?() ?? true else { return }
            guard let currentHost = self.pairedHost, let currentLAN = currentHost.lan else { return }

            self.cancelActiveSocket()
            self.state = .connecting
            self.connectLAN(currentLAN, fallbackRelay: currentHost.relay)
        }
    }

    // MARK: - Failure & Reconnect Handling

    static func httpStatusCode(from response: URLResponse?) -> Int? {
        (response as? HTTPURLResponse)?.statusCode
    }

    static func isUnauthorized(statusCode: Int?, error: Error? = nil) -> Bool {
        if statusCode == 401 {
            return true
        }
        if let urlError = error as? URLError, urlError.code == .userAuthenticationRequired {
            return true
        }
        return false
    }

    func handleConnectionFailure(
        for task: URLSessionWebSocketTask?,
        statusCode: Int?,
        error: Error? = nil,
        message: String
    ) {
        if let task {
            guard self.webSocketTask === task else { return }
        }
        guard !isDisconnecting else { return }

        let fallbackRelay = pendingFallbackRelay
        let wasRelay: Bool
        if case .relay = connectingMode { wasRelay = true } else if case .relay = activeTransport { wasRelay = true } else { wasRelay = false }

        cancelActiveSocket()
        resetHostInfo()
        activeTransport = .none

        // Fast fallback from LAN to Relay when both channels exist.
        if let fallbackRelay, !wasRelay {
            state = .connecting
            connectRelay(fallbackRelay)
            return
        }

        let isAuthError = Self.isUnauthorized(statusCode: statusCode, error: error)
            || (wasRelay && statusCode == 403)
        if isAuthError {
            cancelReconnectTimer()
            backoffNanoseconds = initialBackoffNanoseconds
            if let id = activeHostId {
                removeHost(id: id)
            } else {
                clearStoredPayload()
            }
            state = .disconnected
            onAuthExpired?()
            return
        }

        state = .error(message)
        onTransportError?(message)
        scheduleReconnect()
    }

    func handleWebSocketOpened(for task: URLSessionWebSocketTask) {
        guard self.webSocketTask === task, !isDisconnecting else { return }
        backoffNanoseconds = initialBackoffNanoseconds

        if case .relay(let host) = connectingMode {
            activeTransport = .relay(host: host)
            state = .waitingForHost
            startLANSwitchBackRetryIfNeeded()
        } else {
            sendPlaintextHello(task: task)
        }
    }

    func handleWebSocketClosed(for task: URLSessionWebSocketTask) {
        guard self.webSocketTask === task, !isDisconnecting else { return }
        let fallbackRelay = pendingFallbackRelay
        let wasRelay: Bool
        if case .relay = connectingMode { wasRelay = true } else if case .relay = activeTransport { wasRelay = true } else { wasRelay = false }

        cancelActiveSocket()
        resetHostInfo()
        activeTransport = .none

        if let fallbackRelay, !wasRelay {
            state = .connecting
            connectRelay(fallbackRelay)
            return
        }

        state = .disconnected
        onTransportError?("Connection closed")
        scheduleReconnect()
    }

    private func scheduleReconnect() {
        guard !isDisconnecting, !isPaused, pairedHost != nil else { return }

        cancelReconnectTimer()
        let delay = backoffNanoseconds
        backoffNanoseconds = min(backoffNanoseconds * 2, maxBackoffNanoseconds)

        reconnectTask = Task { @MainActor [weak self] in
            do {
                try await Task.sleep(nanoseconds: delay)
            } catch {
                return
            }
            guard !Task.isCancelled, let self else { return }
            self.reconnectTask = nil
            guard !self.isDisconnecting, !self.isPaused else { return }
            self.reconnect()
        }
    }

    private func cancelReconnectTimer() {
        reconnectTask?.cancel()
        reconnectTask = nil
    }

    func cancelLANFallbackTimer() {
        lanFallbackTask?.cancel()
        lanFallbackTask = nil
        pendingFallbackRelay = nil
    }

    func startLANSwitchBackRetryIfNeeded() {
        guard lanSwitchBackRetryTask == nil else { return }
        guard !isDisconnecting, !isPaused else { return }
        guard case .relay = activeTransport else { return }
        guard pairedHost?.lan != nil else { return }

        let interval = lanSwitchBackIntervalNanoseconds
        lanSwitchBackRetryTask = Task { @MainActor [weak self] in
            while !Task.isCancelled {
                do {
                    try await Task.sleep(nanoseconds: interval)
                } catch {
                    return
                }
                guard !Task.isCancelled, let self else { return }
                guard !self.isDisconnecting, !self.isPaused else { return }
                guard case .relay = self.activeTransport else { return }
                if self.wifiMonitor == nil || self.wifiMonitor?.isWiFiSatisfied == true {
                    self.handleWiFiRestored()
                }
            }
        }
    }

    func cancelLANProbe() {
        lanProbeTask?.cancel()
        lanProbeTask = nil
        lanSwitchBackRetryTask?.cancel()
        lanSwitchBackRetryTask = nil
    }

    func cancelActiveSocket() {
        cancelLANFallbackTimer()
        webSocketTask?.cancel(with: .normalClosure, reason: nil)
        webSocketTask = nil
        // Allow the normalClosure frame to flush to the relay/LAN server before
        // tearing down the session, avoiding a 90s half-open ghost peer.
        session?.finishTasksAndInvalidate()
        session = nil
        delegateProxy = nil
        relayGuard?.retireCurrent()
        relayGuard = nil
        relaySender = nil
        connectingMode = .none
    }

    final class WebSocketDelegate: NSObject, URLSessionWebSocketDelegate {
        weak var owner: ConnectionManager?

        init(owner: ConnectionManager) {
            self.owner = owner
        }

        func urlSession(
            _ session: URLSession,
            webSocketTask: URLSessionWebSocketTask,
            didOpenWithProtocol protocol: String?
        ) {
            let owner = self.owner
            Task { @MainActor [weak owner] in
                owner?.handleWebSocketOpened(for: webSocketTask)
            }
        }

        func urlSession(
            _ session: URLSession,
            webSocketTask: URLSessionWebSocketTask,
            didCloseWith closeCode: URLSessionWebSocketTask.CloseCode,
            reason: Data?
        ) {
            let owner = self.owner
            Task { @MainActor [weak owner] in
                owner?.handleWebSocketClosed(for: webSocketTask)
            }
        }

        func urlSession(
            _ session: URLSession,
            task: URLSessionTask,
            didCompleteWithError error: Error?
        ) {
            guard let wsTask = task as? URLSessionWebSocketTask else { return }
            let statusCode = (task.response as? HTTPURLResponse)?.statusCode
            let message = error?.localizedDescription ?? "Connection closed"
            let owner = self.owner
            Task { @MainActor [weak owner] in
                owner?.handleConnectionFailure(
                    for: wsTask,
                    statusCode: statusCode,
                    error: error,
                    message: message
                )
            }
        }
    }
}
