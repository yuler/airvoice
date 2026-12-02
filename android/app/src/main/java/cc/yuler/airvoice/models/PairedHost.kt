package cc.yuler.airvoice.models

import kotlinx.serialization.Serializable

const val OFFICIAL_RELAY_HOST = "relay-airvoice.yuler.cc"

@Serializable
data class LanChannel(
    val ws: String,
    val token: String,
    val allowRemote: Boolean = false
)

@Serializable
data class RelayChannel(
    val ws: String,
    val relayKey: String,
    val authKey: String? = null,
    val allowCustomHost: Boolean = false
)

@Serializable
data class PairedHost(
    val id: String = DEFAULT_ID,
    val name: String? = null,
    val lan: LanChannel? = null,
    val relay: RelayChannel? = null
) {
    val hasAnyChannel: Boolean
        get() = lan != null || relay != null

    val hasLan: Boolean
        get() = lan != null

    val hasRelay: Boolean
        get() = relay != null

    val primaryDisplayUrl: String?
        get() = lan?.ws ?: relay?.ws

    val displayName: String
        get() = name?.trim()?.takeIf { it.isNotEmpty() }
            ?: lan?.ws?.let { PairingValidator.extractHost(it) }
            ?: relay?.ws?.let { PairingValidator.extractHost(it) }
            ?: id

    companion object {
        const val DEFAULT_ID = "default"
    }
}

@Serializable
data class PairedHostRegistry(
    val hosts: List<PairedHost> = emptyList(),
    val activeHostId: String? = null
) {
    val activeHost: PairedHost?
        get() = activeHostId?.let { id -> hosts.firstOrNull { it.id == id } }

    fun upsert(incoming: PairedHost, hasExplicitId: Boolean): PairedHostRegistry {
        val existingIdx = findMatchingIndex(incoming, hasExplicitId)
        if (existingIdx >= 0) {
            val existing = hosts[existingIdx]
            val resolvedName = existing.name?.trim()?.takeIf { it.isNotEmpty() }
                ?: incoming.name?.trim()?.takeIf { it.isNotEmpty() }
            val merged = incoming.copy(
                id = if (hasExplicitId) incoming.id else existing.id,
                name = resolvedName
            )
            val updated = hosts.toMutableList()
            updated[existingIdx] = merged
            return PairedHostRegistry(hosts = updated, activeHostId = merged.id)
        }
        return PairedHostRegistry(
            hosts = hosts + incoming,
            activeHostId = incoming.id
        )
    }

    fun select(hostId: String): PairedHostRegistry {
        if (hosts.none { it.id == hostId }) return this
        return copy(activeHostId = hostId)
    }

    fun rename(hostId: String, newName: String): PairedHostRegistry {
        val trimmed = newName.trim().takeIf { it.isNotEmpty() }
        val updated = hosts.map { host ->
            if (host.id == hostId) host.copy(name = trimmed) else host
        }
        return copy(hosts = updated)
    }

    fun fillNameIfMissing(hostId: String, discoveredName: String): PairedHostRegistry {
        val trimmed = discoveredName.trim().takeIf { it.isNotEmpty() } ?: return this
        val target = hosts.firstOrNull { it.id == hostId } ?: return this
        if (!target.name.isNullOrBlank()) return this
        return rename(hostId, trimmed)
    }

    fun remove(hostId: String): PairedHostRegistry {
        val updated = hosts.filterNot { it.id == hostId }
        val nextActive = if (activeHostId == hostId) null else activeHostId
        return PairedHostRegistry(hosts = updated, activeHostId = nextActive)
    }

    private fun findMatchingIndex(incoming: PairedHost, hasExplicitId: Boolean): Int {
        if (hasExplicitId) {
            val byId = hosts.indexOfFirst { it.id == incoming.id }
            if (byId >= 0) return byId
        }
        val incomingRelayKey = incoming.relay?.relayKey?.takeIf { it.isNotEmpty() }
        if (incomingRelayKey != null) {
            val byRelayKey = hosts.indexOfFirst { it.relay?.relayKey == incomingRelayKey }
            if (byRelayKey >= 0) return byRelayKey
        }
        val incomingLanWs = incoming.lan?.ws?.takeIf { it.isNotEmpty() }
        if (incomingLanWs != null) {
            val byLanWs = hosts.indexOfFirst { it.lan?.ws == incomingLanWs }
            if (byLanWs >= 0) return byLanWs
        }
        return -1
    }
}
