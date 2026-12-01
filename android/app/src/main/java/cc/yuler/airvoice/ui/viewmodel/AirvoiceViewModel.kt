package cc.yuler.airvoice.ui.viewmodel

import android.app.Application
import android.util.Log
import androidx.lifecycle.AndroidViewModel
import androidx.lifecycle.viewModelScope
import cc.yuler.airvoice.AirvoiceApplication
import cc.yuler.airvoice.models.AppLanguage
import cc.yuler.airvoice.models.AppSettings
import cc.yuler.airvoice.models.PairedHost
import cc.yuler.airvoice.models.PairingPayload
import cc.yuler.airvoice.models.PairingValidationResult
import cc.yuler.airvoice.models.PairingValidator
import cc.yuler.airvoice.models.ProtocolMessage
import cc.yuler.airvoice.models.ShortcutKey
import cc.yuler.airvoice.models.ShortcutOS
import cc.yuler.airvoice.models.ThemeMode
import cc.yuler.airvoice.services.ActiveTransport
import cc.yuler.airvoice.services.AutoSendController
import cc.yuler.airvoice.services.ConnectionManager
import cc.yuler.airvoice.services.ConnectionStatus
import cc.yuler.airvoice.services.SendResult
import cc.yuler.airvoice.services.SendTrigger
import cc.yuler.airvoice.services.ShortcutStore
import cc.yuler.airvoice.services.StorageManager
import cc.yuler.airvoice.services.WifiNetworkMonitor
import cc.yuler.airvoice.ui.i18n.AppStrings
import cc.yuler.airvoice.ui.i18n.stringsFor
import cc.yuler.airvoice.utils.VibratorHelper
import java.util.UUID
import java.util.concurrent.ConcurrentHashMap
import java.util.concurrent.atomic.AtomicBoolean
import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.channels.Channel
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.collectLatest
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.flow.stateIn
import kotlinx.coroutines.launch
import kotlinx.coroutines.plus

enum class Screen {
    SCANNER,
    HOME
}

class AirvoiceViewModel internal constructor(
    application: Application,
    private val storage: StorageManager,
    val connectionManager: ConnectionManager,
    enableWifiMonitor: Boolean = false,
    val shortcutStore: ShortcutStore = ShortcutStore(application)
) : AndroidViewModel(application) {
    constructor(application: Application) : this(
        application = application,
        storage = StorageManager(application),
        connectionManager = ConnectionManager((application as AirvoiceApplication).okHttpClient),
        enableWifiMonitor = true,
        shortcutStore = ShortcutStore(application)
    )

    private val vibratorHelper = VibratorHelper(application)
    private val persistenceQueue = Channel<suspend () -> Unit>(Channel.UNLIMITED)
    private val settingsTouched = AtomicBoolean(false)
    private val pairingTouched = AtomicBoolean(false)

    private val _settings = MutableStateFlow(AppSettings())
    val settings: StateFlow<AppSettings> = _settings.asStateFlow()

    private val _pairedHost = MutableStateFlow<PairedHost?>(null)
    val pairedHost: StateFlow<PairedHost?> = _pairedHost.asStateFlow()

    private val _pairedWsUrl = MutableStateFlow<String?>(null)
    val pairedWsUrl: StateFlow<String?> = _pairedWsUrl.asStateFlow()

    private val _pendingPairingConfirmation = MutableStateFlow<PairingValidationResult.Valid?>(null)
    val pendingPairingConfirmation: StateFlow<PairingValidationResult.Valid?> =
        _pendingPairingConfirmation.asStateFlow()

    private val _inputText = MutableStateFlow("")
    val inputText: StateFlow<String> = _inputText.asStateFlow()

    private val _toastMessage = MutableStateFlow<String?>(null)
    val toastMessage: StateFlow<String?> = _toastMessage.asStateFlow()

    private val _isToastError = MutableStateFlow(false)
    val isToastError: StateFlow<Boolean> = _isToastError.asStateFlow()

    private val _sendTimedOut = MutableStateFlow(false)
    val sendTimedOut: StateFlow<Boolean> = _sendTimedOut.asStateFlow()

    val activeShortcutOS: StateFlow<ShortcutOS> = combine(
        connectionManager.hostOS,
        _settings
    ) { hostOs, currentSettings ->
        hostOs ?: currentSettings.defaultShortcutOS
    }.stateIn(viewModelScope + Dispatchers.Default, SharingStarted.Eagerly, ShortcutOS.MACOS)

    val autoSendController: AutoSendController
    private val pendingKeyIds: MutableSet<String> = ConcurrentHashMap.newKeySet()
    private var wifiMonitor: WifiNetworkMonitor? = null

    private var isRetry = false
    private var retryJob: Job? = null
    private var toastJob: Job? = null

    init {
        viewModelScope.launch(Dispatchers.IO) {
            for (op in persistenceQueue) {
                op()
            }
        }

        viewModelScope.launch {
            val loadedSettings = storage.settingsFlow.first()
            if (!settingsTouched.get()) {
                _settings.value = loadedSettings
            }

            val host = storage.readPairedHostAndMigrateLegacy()
            if (!pairingTouched.get() && host != null && host.hasAnyChannel) {
                _pairedHost.value = host
                _pairedWsUrl.value = host.primaryDisplayUrl
                connectionManager.connect(host)
            }
        }

        viewModelScope.launch {
            connectionManager.authExpiredEvents.collect {
                cancelPendingRetry()
                pairingTouched.set(true)
                _pairedHost.value = null
                _pairedWsUrl.value = null
                persistenceQueue.trySend { storage.clearConnection() }
                showToast(currentStrings().toastAuthExpired, isError = true)
            }
        }

        viewModelScope.launch {
            connectionManager.relayErrorEvents.collect { event ->
                if (event.code != "peer_offline") {
                    showToast(currentStrings().relayErrorToast(event.code, event.message), isError = true)
                }
            }
        }

        viewModelScope.launch(Dispatchers.Default) {
            connectionManager.incomingMessages.collect { msg ->
                if (msg.type == "ack") {
                    val msgId = msg.id ?: return@collect
                    if (pendingKeyIds.remove(msgId) && msg.ok == false) {
                        showToast(
                            currentStrings().keyAckErrorToast(msg.code, msg.message),
                            isError = true
                        )
                    }
                }
            }
        }

        viewModelScope.launch(Dispatchers.Default) {
            connectionManager.status.collect { status ->
                if (status !is ConnectionStatus.Connected) {
                    pendingKeyIds.clear()
                }
            }
        }

        autoSendController = AutoSendController(
            textFlow = _inputText,
            connectionManager = connectionManager,
            settingsProvider = { _settings.value },
            onSentAck = { result, sentText, trigger ->
                handleSentAck(result, sentText, trigger)
            }
        )

        if (enableWifiMonitor) {
            val monitor = WifiNetworkMonitor(application) {
                connectionManager.probeLanAndSwitchBack {
                    !autoSendController.inFlight.value && _inputText.value.isBlank()
                }
            }.also { it.start() }
            wifiMonitor = monitor

            viewModelScope.launch {
                connectionManager.activeTransport.collectLatest { transport ->
                    if (transport !is ActiveTransport.Relay) return@collectLatest
                    while (true) {
                        delay(15_000L)
                        if (monitor.isWifiActive()) {
                            connectionManager.probeLanAndSwitchBack {
                                !autoSendController.inFlight.value && _inputText.value.isBlank()
                            }
                        }
                    }
                }
            }
        }
    }

    fun currentStrings(): AppStrings = stringsFor(_settings.value.language)

    fun updateInputText(text: String) {
        _inputText.value = text
        autoSendController.textDidChange(text)
    }

    fun triggerImmediateSend() {
        autoSendController.triggerImmediateSend()
    }

    private fun updateSettings(transform: (AppSettings) -> AppSettings) {
        settingsTouched.set(true)
        val next = transform(_settings.value)
        _settings.value = next
        persistenceQueue.trySend { storage.saveSettings(next) }
    }

    fun setThemeMode(mode: ThemeMode) {
        updateSettings { it.copy(themeMode = mode) }
    }

    fun setLanguage(language: AppLanguage) {
        updateSettings { it.copy(language = language) }
    }

    fun setAutoSendEnabled(enabled: Boolean) {
        updateSettings { it.copy(autoSendEnabled = enabled) }
        if (!enabled) {
            autoSendController.cancelCountdown()
        }
    }

    fun setAutoSendDelayMs(delayMs: Long) {
        val sanitized = AppSettings.sanitizeDelayMs(delayMs)
        updateSettings { it.copy(autoSendDelayMs = sanitized) }
    }

    fun setHapticFeedbackEnabled(enabled: Boolean) {
        updateSettings { it.copy(hapticFeedbackEnabled = enabled) }
    }

    fun setKeepScreenAwake(enabled: Boolean) {
        updateSettings { it.copy(keepScreenAwake = enabled) }
    }

    fun setShowInputTips(enabled: Boolean) {
        updateSettings { it.copy(showInputTips = enabled) }
    }

    fun setSendTimeoutMs(timeoutMs: Long) {
        val sanitized = AppSettings.sanitizeTimeoutMs(timeoutMs)
        updateSettings { it.copy(sendTimeoutMs = sanitized) }
    }

    fun setShowShortcutBar(enabled: Boolean) {
        updateSettings { it.copy(showShortcutBar = enabled) }
    }

    fun setDefaultShortcutOS(os: ShortcutOS) {
        updateSettings { it.copy(defaultShortcutOS = os) }
    }

    fun sendShortcutKey(shortcut: ShortcutKey): Boolean {
        val strings = currentStrings()
        if (connectionManager.status.value !is ConnectionStatus.Connected) {
            return false
        }
        if (!connectionManager.hostSupportsKey.value) {
            showToast(strings.toastUpdatePcForShortcuts, isError = true)
            return false
        }
        if (_settings.value.hapticFeedbackEnabled) {
            vibratorHelper.triggerHapticClick()
        }
        val msgId = UUID.randomUUID().toString()
        pendingKeyIds.add(msgId)
        val msg = ProtocolMessage.key(
            id = msgId,
            key = shortcut.key,
            modifiers = shortcut.modifiers
        )
        val sent = connectionManager.send(msg)
        if (!sent) {
            pendingKeyIds.remove(msgId)
            showToast(strings.toastSendFailed, isError = true)
            return false
        }
        viewModelScope.launch {
            delay(10_000L)
            pendingKeyIds.remove(msgId)
        }
        return true
    }

    fun resetSettings(showToast: Boolean = true) {
        settingsTouched.set(true)
        _settings.value = AppSettings()
        persistenceQueue.trySend { storage.resetSettings() }
        if (showToast) {
            showToast(currentStrings().toastSettingsReset, isError = false)
        }
    }

    internal suspend fun awaitPendingPersistence() {
        val marker = CompletableDeferred<Unit>()
        persistenceQueue.send { marker.complete(Unit) }
        marker.await()
    }

    fun showToast(message: String, isError: Boolean = false) {
        _isToastError.value = isError
        _toastMessage.value = message
        toastJob?.cancel()
        toastJob = viewModelScope.launch {
            delay(2000)
            _toastMessage.value = null
        }
    }

    fun manualSend() {
        val strings = currentStrings()
        val currentText = _inputText.value
        if (currentText.trim().isEmpty()) {
            showToast(strings.toastEnterText, isError = true)
            return
        }
        if (connectionManager.status.value !is ConnectionStatus.Connected) {
            showToast(strings.toastConnectFirst, isError = true)
            return
        }
        if (autoSendController.inFlight.value) {
            showToast(strings.toastSendInFlight, isError = true)
            return
        }
        cancelPendingRetry()
        _sendTimedOut.value = false
        viewModelScope.launch {
            autoSendController.attemptSend(currentText, SendTrigger.MANUAL)
        }
    }

    fun cancelSend() {
        val hadPendingRetry = retryJob?.isActive == true
        cancelPendingRetry()
        if (autoSendController.inFlight.value || hadPendingRetry) {
            autoSendController.clearInFlight()
            showToast(currentStrings().toastSendCancelled, isError = false)
        }
    }

    private fun cancelPendingRetry() {
        retryJob?.cancel()
        retryJob = null
        isRetry = false
    }

    internal fun handleSentAck(result: SendResult, sentText: String, trigger: SendTrigger) {
        Log.d(
            "AirvoiceViewModel",
            "handleSentAck: result=$result, sentLen=${sentText.length}, currentLen=${_inputText.value.length}, trigger=$trigger"
        )
        val strings = currentStrings()
        when (result) {
            SendResult.SUCCESS -> {
                val currentText = _inputText.value
                val remaining = if (currentText.startsWith(sentText)) {
                    currentText.removePrefix(sentText)
                } else {
                    currentText
                }
                _inputText.value = remaining
                autoSendController.textDidChange(remaining)
                _sendTimedOut.value = false
                cancelPendingRetry()
                if (_settings.value.hapticFeedbackEnabled) {
                    vibratorHelper.triggerHapticClick()
                }
                showToast(strings.toastSentToPc, isError = false)
            }
            SendResult.CANCELLED -> {
                cancelPendingRetry()
            }
            SendResult.FAILED -> {
                val shouldRetry = (trigger == SendTrigger.AUTO) && !isRetry
                Log.d("AirvoiceViewModel", "handleSentAck failure: shouldRetry=$shouldRetry")
                if (shouldRetry && sentText.trim().isNotEmpty()) {
                    isRetry = true
                    retryJob?.cancel()
                    retryJob = viewModelScope.launch {
                        delay(400)
                        retryJob = null
                        if (connectionManager.status.value is ConnectionStatus.Connected && !autoSendController.inFlight.value) {
                            autoSendController.attemptSend(sentText, SendTrigger.AUTO)
                        } else {
                            isRetry = false
                        }
                    }
                } else {
                    _sendTimedOut.value = true
                    cancelPendingRetry()
                    showToast(strings.toastSendFailed, isError = true)
                }
            }
        }
    }

    /**
     * Handles an incoming pairing string (from deep link, QR code, or pasted link).
     * Official relay and local LAN connect directly; custom relay and remote LAN prompt confirmation.
     */
    fun handlePairingInput(rawInput: String): Boolean {
        val strings = currentStrings()
        return when (val result = PairingValidator.parseAndValidate(rawInput)) {
            is PairingValidationResult.Invalid -> {
                showToast(PairingValidator.errorMessage(result.reason, strings), isError = true)
                false
            }
            is PairingValidationResult.Valid -> {
                handleValidatedPairing(result)
                true
            }
        }
    }

    fun handleValidatedPairing(valid: PairingValidationResult.Valid) {
        if (valid.requiresConfirmation) {
            _pendingPairingConfirmation.value = valid
        } else {
            connectValidated(valid, confirmed = true)
        }
    }

    fun confirmPendingPairing() {
        val pending = _pendingPairingConfirmation.value ?: return
        _pendingPairingConfirmation.value = null
        connectValidated(pending, confirmed = true)
    }

    fun dismissPendingPairing() {
        _pendingPairingConfirmation.value = null
    }

    fun pairAndConnect(payload: PairingPayload, allowRemote: Boolean = false) {
        val strings = currentStrings()
        val validation = PairingValidator.validate(payload)
        if (validation is PairingValidationResult.Invalid) {
            showToast(PairingValidator.errorMessage(validation.reason, strings), isError = true)
            return
        }
        val valid = validation as PairingValidationResult.Valid
        if (valid.requiresConfirmation && !allowRemote) {
            showToast(strings.errUnconfirmedRemote, isError = true)
            return
        }
        connectValidated(valid, confirmed = allowRemote)
    }

    private fun connectValidated(valid: PairingValidationResult.Valid, confirmed: Boolean) {
        val host = valid.pairedHost.copy(
            lan = valid.pairedHost.lan?.copy(allowRemote = confirmed || !valid.requiresConfirmation),
            relay = valid.pairedHost.relay?.copy(allowCustomHost = confirmed || valid.isOfficialRelay)
        )
        pairingTouched.set(true)
        _pairedHost.value = host
        _pairedWsUrl.value = host.primaryDisplayUrl
        cancelPendingRetry()
        autoSendController.resetLastAcked()
        persistenceQueue.trySend { storage.savePairedHost(host) }
        connectionManager.connect(host)
    }

    fun disconnectAndClear(showToast: Boolean = true) {
        pairingTouched.set(true)
        _pairedHost.value = null
        _pairedWsUrl.value = null
        _pendingPairingConfirmation.value = null
        _inputText.value = ""
        _sendTimedOut.value = false
        cancelPendingRetry()
        autoSendController.cancelCountdown()
        autoSendController.clearInFlight()
        connectionManager.disconnect()
        persistenceQueue.trySend { storage.clearConnection() }
        if (showToast) {
            showToast(currentStrings().toastPairingCleared, isError = false)
        }
    }

    override fun onCleared() {
        super.onCleared()
        wifiMonitor?.stop()
        wifiMonitor = null
        cancelPendingRetry()
        pendingKeyIds.clear()
        persistenceQueue.close()
        connectionManager.disconnect()
        autoSendController.cleanup()
    }
}
