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
    val action: String? = null,
    val state: String? = null,
    val ok: Boolean? = null,
    val code: String? = null,
    val message: String? = null
) {
    companion object {
        const val CAPABILITY_VOICE_TRIGGER = "voice_trigger"

        fun clientHello(
            device: String = "Android Phone",
            app: String = "airvoice-android",
            ts: Long? = null
        ): ProtocolMessage = ProtocolMessage(
            type = "hello",
            device = device,
            app = app,
            capabilities = listOf(CAPABILITY_VOICE_TRIGGER),
            ts = ts
        )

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

        fun voiceAckOk(
            id: String,
            state: String,
            ts: Long = System.currentTimeMillis() / 1000L
        ): ProtocolMessage = ProtocolMessage(
            type = "voice_ack",
            id = id,
            ok = true,
            state = state,
            ts = ts
        )

        fun voiceAckError(
            id: String,
            code: String,
            message: String,
            ts: Long = System.currentTimeMillis() / 1000L
        ): ProtocolMessage = ProtocolMessage(
            type = "voice_ack",
            id = id,
            ok = false,
            code = code,
            message = message,
            ts = ts
        )

        fun ping(
            ts: Long = System.currentTimeMillis() / 1000L
        ): ProtocolMessage = ProtocolMessage(
            type = "ping",
            ts = ts
        )
    }
}
