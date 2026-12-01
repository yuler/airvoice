import Foundation
import Security

protocol TokenStore: AnyObject {
    func loadToken() -> String?
    @discardableResult
    func saveToken(_ token: String) -> Bool
    func deleteToken()

    func loadSecret(account: String) -> String?
    @discardableResult
    func saveSecret(_ value: String, account: String) -> Bool
    func deleteSecret(account: String)
}

final class KeychainTokenStore: TokenStore {
    let service: String
    let account: String

    init(service: String = "cc.yuler.airvoice", account: String = "pairingToken") {
        self.service = service
        self.account = account
    }

    func baseQuery(account: String? = nil) -> [String: Any] {
        [
            kSecClass as String: kSecClassGenericPassword,
            kSecAttrService as String: service,
            kSecAttrAccount as String: account ?? self.account,
        ]
    }

    func saveQuery(for data: Data, account: String? = nil) -> [String: Any] {
        var query = baseQuery(account: account)
        query[kSecValueData as String] = data
        query[kSecAttrAccessible as String] = kSecAttrAccessibleAfterFirstUnlockThisDeviceOnly
        return query
    }

    func loadToken() -> String? {
        loadSecret(account: account)
    }

    @discardableResult
    func saveToken(_ token: String) -> Bool {
        saveSecret(token, account: account)
    }

    func deleteToken() {
        deleteSecret(account: account)
    }

    func loadSecret(account: String) -> String? {
        var query = baseQuery(account: account)
        query[kSecReturnData as String] = true
        query[kSecMatchLimit as String] = kSecMatchLimitOne

        var result: AnyObject?
        let status = SecItemCopyMatching(query as CFDictionary, &result)
        guard status == errSecSuccess, let data = result as? Data else {
            return nil
        }
        return String(data: data, encoding: .utf8)
    }

    @discardableResult
    func saveSecret(_ value: String, account: String) -> Bool {
        guard let data = value.data(using: .utf8) else { return false }
        SecItemDelete(baseQuery(account: account) as CFDictionary)
        let status = SecItemAdd(saveQuery(for: data, account: account) as CFDictionary, nil)
        return status == errSecSuccess
    }

    func deleteSecret(account: String) {
        SecItemDelete(baseQuery(account: account) as CFDictionary)
    }
}
