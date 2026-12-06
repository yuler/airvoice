import Foundation
import UIKit

// Transport & WebSocket frame handling for ConnectionManager.
extension ConnectionManager {

    // MARK: - Request Builders

    static func makeWebSocketRequest(
        for payload: PairingPayload,
        allowRemote: Bool = false
    ) throws -> URLRequest {
        let validated = try payload.validate()
        guard !validated.needsConfirmation || allowRemote else {
            throw PairingValidationError.cleartextRemoteNotAllowed(host: validated.host)
        }
        if let relay = validated.relayChannel {
            let keys = try RelayCrypto.deriveKeys(fromBase64: relay.relayKey)
            return makeRelayWebSocketRequest(url: relay.url, keys: keys, authKey: relay.authKey)
        }
        guard let lan = validated.lanChannel else {
            throw PairingValidationError.invalidURL
        }
        return makeLANWebSocketRequest(url: lan.url, token: lan.token)
    }

    static func makeLANWebSocketRequest(url: URL, token: String) -> URLRequest {
        var request = URLRequest(url: url)
        request.setValue("Bearer \(token)", forHTTPHeaderField: "Authorization")
        return request
    }

    static func makeRelayWebSocketRequest(
        url: URL,
        keys: DerivedRelayKeys,
        authKey: String?
    ) -> URLRequest {
        var request = URLRequest(url: url)
        request.setValue(keys.roomID, forHTTPHeaderField: "X-Airvoice-Room")
        request.setValue("client", forHTTPHeaderField: "X-Airvoice-Role")
        request.setValue(keys.clientAuth, forHTTPHeaderField: "X-Airvoice-Auth")
        if let authKey, !authKey.isEmpty {
            request.setValue("Bearer \(authKey)", forHTTPHeaderField: "Authorization")
        }
        return request
    }

    // MARK: - Connection Establishment

    func connectHost(_ host: PairedHost) {
        if let handler = connectHandlerForTesting, let payload = host.pairingPayload {
            handler(payload)
            return
        }
        if let lan = host.lan {
            connectLAN(lan, fallbackRelay: host.relay)
        } else if let relay = host.relay {
            connectRelay(relay)
        } else {
            state = .error("无效的服务器地址")
        }
    }

    func connectLAN(_ lan: PairedHost.LANChannel, fallbackRelay: PairedHost.RelayChannel?) {
        cancelActiveSocket()
        guard let url = URL(string: lan.ws) else {
            if let fallbackRelay {
                connectRelay(fallbackRelay)
            } else {
                state = .error("无效的服务器地址")
            }
            return
        }

        connectingMode = .lan
        pendingFallbackRelay = fallbackRelay

        let request = Self.makeLANWebSocketRequest(url: url, token: lan.token)
        openSocket(with: request)

        if let fallbackRelay {
            let timeout = lanFallbackTimeoutNanoseconds
            lanFallbackTask = Task { @MainActor [weak self] in
                do {
                    try await Task.sleep(nanoseconds: timeout)
                } catch {
                    return
                }
                guard !Task.isCancelled, let self else { return }
                guard !self.isDisconnecting, self.state != .connected else { return }
                self.cancelActiveSocket()
                self.state = .connecting
                self.connectRelay(fallbackRelay)
            }
        }
    }

    func connectRelay(_ relay: PairedHost.RelayChannel) {
        cancelActiveSocket()
        guard let url = URL(string: relay.ws), let host = url.host else {
            state = .error("无效的服务器地址")
            return
        }

        do {
            let keys = try RelayCrypto.deriveKeys(fromBase64: relay.relayKey)
            self.relaySender = try RelaySender(key: keys.keyC2H, direction: .c2h, roomID: keys.roomID)
            self.relayGuard = try RelaySessionGuard(key: keys.keyH2C, direction: .h2c, roomID: keys.roomID)
            self.connectingMode = .relay(host: host)
            let request = Self.makeRelayWebSocketRequest(url: url, keys: keys, authKey: relay.authKey)
            openSocket(with: request)
        } catch {
            state = .error("无效的中继密钥")
        }
    }

    func openSocket(with request: URLRequest) {
        let proxy = WebSocketDelegate(owner: self)
        self.delegateProxy = proxy
        let session = URLSession(configuration: .default, delegate: proxy, delegateQueue: nil)
        self.session = session
        let task = session.webSocketTask(with: request)
        self.webSocketTask = task

        task.resume()
        receiveMessage(task: task)
    }

    // MARK: - Framing & Inbound Dispatch

    func sendPlaintextHello(task: URLSessionWebSocketTask) {
        let hello = makeOutboundHello()
        do {
            let data = try JSONEncoder().encode(hello)
            guard let jsonString = String(data: data, encoding: .utf8) else { return }
            sendFrame(jsonString, on: task, errorPrefix: "Hello failed")
        } catch {
            handleConnectionFailure(
                for: task,
                statusCode: nil,
                message: "Hello encoding failed: \(error.localizedDescription)"
            )
        }
    }

    func sendEncryptedHello(task: URLSessionWebSocketTask) {
        guard let sender = relaySender else { return }
        let hello = makeOutboundHello()
        do {
            let plaintext = try JSONEncoder().encode(hello)
            let envelope = try sender.seal(plaintext)
            let data = try JSONEncoder().encode(envelope)
            guard let jsonString = String(data: data, encoding: .utf8) else { return }
            sendFrame(jsonString, on: task, errorPrefix: "Hello failed")
        } catch {
            handleConnectionFailure(
                for: task,
                statusCode: nil,
                message: "Hello encryption failed: \(error.localizedDescription)"
            )
        }
    }

    private func makeOutboundHello() -> OutboundHello {
        let device = UIDevice.current.name
        let appVersion = Bundle.main.infoDictionary?["CFBundleShortVersionString"] as? String ?? "0.0.0"
        return OutboundHello(device: device, app: appVersion)
    }

    @discardableResult
    func sendVoiceAck(_ ack: OutboundVoiceAck) -> Bool {
        if let handler = sendVoiceAckHandlerForTesting {
            guard state == .connected else { return false }
            return handler(ack)
        }
        return sendEncryptedOrPlaintext(ack)
    }

    func sendFrame(_ text: String, on task: URLSessionWebSocketTask, errorPrefix: String) {
        task.send(.string(text)) { [weak self] error in
            if let error {
                Task { @MainActor [weak self] in
                    guard let self else { return }
                    self.handleConnectionFailure(
                        for: task,
                        statusCode: Self.httpStatusCode(from: task.response),
                        error: error,
                        message: "\(errorPrefix): \(error.localizedDescription)"
                    )
                }
            }
        }
    }

    func receiveMessage(task: URLSessionWebSocketTask) {
        task.receive { [weak self] result in
            Task { @MainActor [weak self] in
                guard let self, self.webSocketTask === task else { return }

                switch result {
                case .success(let message):
                    switch message {
                    case .string(let text):
                        self.processIncomingText(text, task: task)
                    case .data(let data):
                        if let text = String(data: data, encoding: .utf8) {
                            self.processIncomingText(text, task: task)
                        }
                    @unknown default:
                        break
                    }
                    self.receiveMessage(task: task)

                case .failure(let error):
                    self.handleConnectionFailure(
                        for: task,
                        statusCode: Self.httpStatusCode(from: task.response),
                        error: error,
                        message: "Connection lost: \(error.localizedDescription)"
                    )
                }
            }
        }
    }

    func processIncomingText(_ text: String, task: URLSessionWebSocketTask? = nil) {
        guard let data = text.data(using: .utf8) else { return }

        do {
            let msg = try JSONDecoder().decode(InboundMessage.self, from: data)
            if case .relay = activeTransport {
                handleRelayFrame(msg, rawData: data, task: task)
            } else {
                handleAppMessage(msg, isRelay: false)
            }
        } catch {
            #if DEBUG
            print("[airvoice] decode error: \(type(of: error)) len=\(text.count)")
            #endif
        }
    }

    private func handleRelayFrame(_ msg: InboundMessage, rawData: Data, task: URLSessionWebSocketTask?) {
        switch msg.type {
        case "peer_status":
            if msg.online == true {
                relayGuard?.retireCurrent()
                try? relaySender?.reset()
                if let task = task ?? webSocketTask {
                    sendEncryptedHello(task: task)
                }
            } else {
                relayGuard?.retireCurrent()
                resetHostInfo()
                state = .waitingForHost
            }

        case "error":
            if msg.code == "peer_offline" {
                resetHostInfo()
                state = .waitingForHost
            }
            if let code = msg.code {
                onRelayError?(code, msg.message)
            }

        case RelayCrypto.envelopeType:
            guard let guardObj = relayGuard,
                  let envelope = try? JSONDecoder().decode(RelayEnvelope.self, from: rawData),
                  let plaintext = try? guardObj.open(envelope),
                  let appMsg = try? JSONDecoder().decode(InboundMessage.self, from: plaintext) else {
                relayGuard?.retireCurrent()
                resetHostInfo()
                state = .waitingForHost
                return
            }
            handleAppMessage(appMsg, isRelay: true)

        default:
            break
        }
    }

    private func handleAppMessage(_ msg: InboundMessage, isRelay: Bool) {
        switch msg.type {
        case "hello":
            backoffNanoseconds = initialBackoffNanoseconds
            if !isRelay {
                cancelLANFallbackTimer()
                cancelLANProbe()
                activeTransport = .lan
            }
            state = .connected
            let trimmedHost = msg.host?.trimmingCharacters(in: .whitespacesAndNewlines)
            hostName = (trimmedHost?.isEmpty == false) ? trimmedHost : nil
            if let discovered = hostName {
                recordDiscoveredHostName(discovered)
            }
            hostOS = ShortcutOS.fromProtocolOS(msg.os)
            hostSupportsKey = msg.capabilities?.contains("key") ?? false
        case "ack":
            if let id = msg.id {
                onAck?(id, msg.ok ?? false, msg.code, msg.message)
            }
        case "voice":
            if let id = msg.id, let action = msg.action {
                onVoiceCommand?(VoiceCommand(id: id, action: action, ts: msg.ts))
            }
        case "pong":
            break
        default:
            break
        }
    }
}
