import Foundation

struct OutboundHello: Encodable {
    let type = "hello"
    let device: String
    let app: String
    let capabilities: [String]
    let ts: Int64

    init(
        device: String,
        app: String,
        capabilities: [String] = ["voice_trigger"],
        ts: Int64 = Int64(Date().timeIntervalSince1970)
    ) {
        self.device = device
        self.app = app
        self.capabilities = capabilities
        self.ts = ts
    }
}

struct OutboundText: Encodable {
    let type = "text"
    let id: String
    let content: String
    let ts: Int
}

struct OutboundKey: Encodable {
    let type = "key"
    let id: String
    let key: String
    let modifiers: [String]
    let ts: Int64

    init(
        id: String,
        key: String,
        modifiers: [String] = [],
        ts: Int64 = Int64(Date().timeIntervalSince1970)
    ) {
        self.id = id
        self.key = key
        self.modifiers = modifiers
        self.ts = ts
    }
}

enum VoiceAction: String, Equatable {
    case toggle
    case start
    case stop
}

struct VoiceCommand: Equatable {
    let id: String
    let action: String
    let ts: Int64?

    var parsedAction: VoiceAction? {
        VoiceAction(rawValue: action)
    }
}

enum VoiceTriggerState: String, Equatable {
    case listening
    case stopped
}

enum VoiceAckErrorCode: String, Equatable {
    case appNotInForeground = "app_not_in_foreground"
    case permissionDenied = "permission_denied"
    case speechUnavailable = "speech_unavailable"
    case unsupported = "unsupported"
}

struct OutboundVoiceAck: Encodable, Equatable {
    let type = "voice_ack"
    let id: String
    let ok: Bool
    let state: String?
    let code: String?
    let message: String?
    let ts: Int64

    static func success(
        id: String,
        state: VoiceTriggerState,
        ts: Int64 = Int64(Date().timeIntervalSince1970)
    ) -> OutboundVoiceAck {
        OutboundVoiceAck(id: id, ok: true, state: state.rawValue, code: nil, message: nil, ts: ts)
    }

    static func failure(
        id: String,
        code: VoiceAckErrorCode,
        message: String,
        ts: Int64 = Int64(Date().timeIntervalSince1970)
    ) -> OutboundVoiceAck {
        OutboundVoiceAck(id: id, ok: false, state: nil, code: code.rawValue, message: message, ts: ts)
    }
}

struct InboundMessage: Decodable {
    let type: String
    let host: String?
    let os: String?
    let capabilities: [String]?
    let message: String?
    let id: String?
    let action: String?
    let ok: Bool?
    let online: Bool?
    let code: String?
    let ts: Int64?
}
