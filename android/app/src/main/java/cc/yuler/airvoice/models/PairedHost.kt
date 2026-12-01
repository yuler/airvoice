package cc.yuler.airvoice.models

import kotlinx.serialization.Serializable

const val OFFICIAL_RELAY_HOST = "relay.airvoice.yuler.cc"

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

    companion object {
        const val DEFAULT_ID = "default"
    }
}
