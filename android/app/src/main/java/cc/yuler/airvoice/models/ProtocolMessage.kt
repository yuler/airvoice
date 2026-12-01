package cc.yuler.airvoice.models

import kotlinx.serialization.Serializable

@Serializable
data class ProtocolMessage(
    val type: String,
    val id: String? = null,
    val device: String? = null,
    val app: String? = null,
    val content: String? = null,
    val ts: Long? = null,
    val host: String? = null,
    val version: String? = null,
    val os: String? = null,
    val capabilities: List<String>? = null,
    val key: String? = null,
    val modifiers: List<String>? = null,
    val ok: Boolean? = null,
    val code: String? = null,
    val message: String? = null
) {
    companion object {
        fun key(
            id: String,
            key: String,
            modifiers: List<String> = emptyList(),
            ts: Long = System.currentTimeMillis() / 1000L
        ): ProtocolMessage = ProtocolMessage(
            type = "key",
            id = id,
            key = key,
            modifiers = modifiers,
            ts = ts
        )
    }
}
