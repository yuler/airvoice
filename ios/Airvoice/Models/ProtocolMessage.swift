import Foundation

struct OutboundHello: Encodable {
    let type = "hello"
    let device: String
    let app: String
    let ts: Int64

    init(device: String, app: String, ts: Int64 = Int64(Date().timeIntervalSince1970)) {
        self.device = device
        self.app = app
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

struct InboundMessage: Decodable {
    let type: String
    let host: String?
    let os: String?
    let capabilities: [String]?
    let message: String?
    let id: String?
    let ok: Bool?
    let online: Bool?
    let code: String?
    let ts: Int64?
}
