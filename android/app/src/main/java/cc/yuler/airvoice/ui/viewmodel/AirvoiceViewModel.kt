package cc.yuler.airvoice.ui.viewmodel

import android.app.Application
import android.util.Log
import androidx.lifecycle.AndroidViewModel
import androidx.lifecycle.viewModelScope
import cc.yuler.airvoice.AirvoiceApplication
import cc.yuler.airvoice.models.AppLanguage
import cc.yuler.airvoice.models.AppSettings
import cc.yuler.airvoice.models.PairedHost
import cc.yuler.airvoice.models.PairedHostRegistry
import cc.yuler.airvoice.models.PairingPayload
import cc.yuler.airvoice.models.PairingValidationResult
import cc.yuler.airvoice.models.PairingValidator
import cc.yuler.airvoice.models.ProtocolMessage
import cc.yuler.airvoice.models.ShortcutKey
import cc.yuler.airvoice.models.ShortcutOS
import cc.yuler.airvoice.models.ThemeMode
import cc.yuler.airvoice.models.VoiceCalibrationKey
import cc.yuler.airvoice.models.VoiceCalibrationTarget
import cc.yuler.airvoice.models.VoicePoint
import cc.yuler.airvoice.services.AccessibilityTapDispatcher
import cc.yuler.airvoice.services.ActiveTransport
import cc.yuler.airvoice.services.AirvoiceAccessibilityService
import cc.yuler.airvoice.services.AndroidImeInfoProvider
import cc.yuler.airvoice.services.AutoSendController
import cc.yuler.airvoice.services.ConnectionManager
import cc.yuler.airvoice.services.ConnectionStatus
import cc.yuler.airvoice.services.ImeInfoProvider
import cc.yuler.airvoice.services.RemoteVoiceController
import cc.yuler.airvoice.services.SendResult
import cc.yuler.airvoice.services.SendTrigger
import cc.yuler.airvoice.services.ShortcutStore
import cc.yuler.airvoice.services.StorageManager
import cc.yuler.airvoice.services.TapDispatcher
import cc.yuler.airvoice.services.UsageStatsStore
import cc.yuler.airvoice.services.VoiceCalibrationStore
import cc.yuler.airvoice.services.WifiNetworkMonitor
import cc.yuler.airvoice.ui.i18n.AppStrings
import cc.yuler.airvoice.ui.i18n.remoteVoice
import cc.yuler.airvoice.ui.i18n.stringsFor
import cc.yuler.airvoice.utils.VibratorHelper
import java.util.UUID
import java.util.concurrent.ConcurrentHashMap
import java.util.concurrent.atomic.AtomicBoolean
import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.channels.BufferOverflow
import kotlinx.coroutines.channels.Channel
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.MutableSharedFlow
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.SharedFlow
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asSharedFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.collectLatest
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.flow.stateIn
import kotlinx.coroutines.launch
import kotlinx.coroutines.plus

class AirvoiceViewModel internal constructor(
    application: Application,
    private val storage: StorageManager,
    val connectionManager: ConnectionManager,
    enableWifiMonitor: Boolean = false,
    val shortcutStore: ShortcutStore = ShortcutStore(application),
    val voiceCalibrationStore: VoiceCalibrationStore = VoiceCalibrationStore(application),
    val usageStatsStore: UsageStatsStore = UsageStatsStore(application),
    private val imeInfoProvider: ImeInfoProvider = AndroidImeInfoProvider(application),
    tapDispatcher: TapDispatcher = AccessibilityTapDispatcher
) : AndroidViewModel(application) {
    constructor(application: Application) : this(
        application = application,
        storage = StorageManager(application),
        connectionManager = ConnectionManager((application as AirvoiceApplication).okHttpClient),
        enableWifiMonitor = true,
        shortcutStore = ShortcutStore(application),
        voiceCalibrationStore = VoiceCalibrationStore(application),
        usageStatsStore = UsageStatsStore(application),
        imeInfoProvider = AndroidImeInfoProvider(application),
        tapDispatcher = AccessibilityTapDispatcher
    )

    private val vibratorHelper = VibratorHelper(application)
    private val persistenceQueue = Channel<suspend () -> Unit>(Channel.UNLIMITED)
    private val settingsTouched = AtomicBoolean(false)
    private val pairingTouched = AtomicBoolean(false)

    private val _settings = MutableStateFlow(AppSettings())
    val settings: StateFlow<AppSettings> = _settings.asStateFlow()

    private val _hostRegistry = MutableStateFlow(PairedHostRegistry())

    private val _pairedHosts = MutableStateFlow<List<PairedHost>>(emptyList())
    val pairedHosts: StateFlow<List<PairedHost>> = _pairedHosts.asStateFlow()

    private val _activeHostId = MutableStateFlow<String?>(null)
    val activeHostId: StateFlow<String?> = _activeHostId.asStateFlow()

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
    val remoteVoiceController: RemoteVoiceController
    private val pendingKeyIds: MutableSet<String> = ConcurrentHashMap.newKeySet()
    private val appendEnterOnNextAck = AtomicBoolean(false)
    private var wifiMonitor: WifiNetworkMonitor? = null

    @Volatile private var isAppInForeground = false
    private val _isImeVisible = MutableStateFlow(false)
    @Volatile private var editorTapPoint: VoicePoint? = null
    private val _pendingCalibration = MutableStateFlow<VoiceCalibrationTarget?>(null)
    val pendingCalibration: StateFlow<VoiceCalibrationTarget?> = _pendingCalibration.asStateFlow()
    private val _editorFocusRequests = MutableSharedFlow<Unit>(
        extraBufferCapacity = 1,
        onBufferOverflow = BufferOverflow.DROP_OLDEST
    )
    val editorFocusRequests: SharedFlow<Unit> = _editorFocusRequests.asSharedFlow()

    private var isRetry = false
    private var retryJob: Job? = null
    private var toastJob: Job? = null
    private var calibrationJob: Job? = null

    init {
        viewModelScope.launch(Dispatchers.IO) {
            for (op in persistenceQueue) {
                op()
            }
        }

        viewModelScope.launch {
            storage.migrateRemoteVoiceIfCalibrated(voiceCalibrationStore.calibrations.value.isNotEmpty())
            val loadedSettings = storage.settingsFlow.first()
            if (!settingsTouched.get()) {
                _settings.value = loadedSettings
            }

            val registry = storage.readPairedHostRegistryAndMigrateLegacy()
            if (!pairingTouched.get() && registry.hosts.isNotEmpty()) {
                applyRegistry(registry)
                val active = registry.activeHost
                if (active != null && active.hasAnyChannel) {
                    connectionManager.connect(active)
                }
            }
        }

        viewModelScope.launch {
            connectionManager.status.collect { status ->
                if (status is ConnectionStatus.Connected) {
                    val discoveredName = status.host?.trim().orEmpty()
                    val activeId = _hostRegistry.value.activeHostId
                    if (discoveredName.isNotEmpty() && activeId != null) {
                        val updated = _hostRegistry.value.fillNameIfMissing(activeId, discoveredName)
                        if (updated != _hostRegistry.value) {
                            applyRegistry(updated)
                            persistenceQueue.trySend { storage.savePairedHostRegistry(updated) }
                        }
                    }
                }
            }
        }

        viewModelScope.launch {
            connectionManager.authExpiredEvents.collect {
                cancelPendingRetry()
                pairingTouched.set(true)
                val activeId = _hostRegistry.value.activeHostId
                val updated = if (activeId != null) {
                    _hostRegistry.value.remove(activeId)
                } else {
                    PairedHostRegistry()
                }
                applyRegistry(updated)
                persistenceQueue.trySend { storage.savePairedHostRegistry(updated) }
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

        autoSendController = AutoSendController(
            textFlow = _inputText,
            connectionManager = connectionManager,
            settingsProvider = { _settings.value },
            onSentAck = { result, sentText, trigger ->
                handleSentAck(result, sentText, trigger)
            }
        )

        remoteVoiceController = RemoteVoiceController(
            scope = viewModelScope,
            calibrationStore = voiceCalibrationStore,
            imeInfoProvider = imeInfoProvider,
            tapDispatcher = tapDispatcher,
            sendAck = { connectionManager.send(it) },
            isAppInForeground = { isAppInForeground },
            isImeVisible = { _isImeVisible.value },
            requestEditorFocusAndKeyboard = { _editorFocusRequests.tryEmit(Unit) },
            getEditorTapPoint = { editorTapPoint },
            getEditorText = { _inputText.value },
            sendEditorTextImmediately = { text -> sendRemoteVoiceText(text) },
            onHapticFeedback = {
                if (_settings.value.hapticFeedbackEnabled) {
                    vibratorHelper.triggerHapticClick()
                }
            },
            stringsProvider = { currentStrings() },
            isEnabled = { _settings.value.remoteVoiceTriggerEnabled }
        )

        viewModelScope.launch(Dispatchers.Default) {
            connectionManager.incomingMessages.collect { msg ->
                when (msg.type) {
                    "ack" -> {
                        val msgId = msg.id ?: return@collect
                        if (pendingKeyIds.remove(msgId) && msg.ok == false) {
                            showToast(
                                currentStrings().keyAckErrorToast(msg.code, msg.message),
                                isError = true
                            )
                        }
                    }
                    "voice" -> remoteVoiceController.handleVoiceCommand(msg)
                }
            }
        }

        viewModelScope.launch(Dispatchers.Default) {
            connectionManager.status.collect { status ->
                if (status !is ConnectionStatus.Connected) {
                    pendingKeyIds.clear()
                    appendEnterOnNextAck.set(false)
                    remoteVoiceController.resetToIdle()
                }
            }
        }

        if (enableWifiMonitor) {
            val monitor = WifiNetworkMonitor(
                context = application,
                onWifiAvailable = {
                    connectionManager.probeLanAndSwitchBack {
                        !autoSendController.inFlight.value && _inputText.value.isBlank()
                    }
                },
                onNetworkChanged = {
                    connectionManager.ensureAliveOrReconnect()
                }
            ).also { it.start() }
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

    fun clearInput() {
        if (_inputText.value.isEmpty()) return
        _inputText.value = ""
        autoSendController.textDidChange("")
        if (_settings.value.hapticFeedbackEnabled) {
            vibratorHelper.triggerHapticClick()
        }
    }

    fun triggerImmediateSend() {
        autoSendController.triggerImmediateSend()
    }

    fun setAppInForeground(foreground: Boolean) {
        isAppInForeground = foreground
        if (foreground) {
            connectionManager.ensureAliveOrReconnect()
        } else {
            remoteVoiceController.resetToIdle()
            cancelVoiceCalibration()
        }
    }

    fun setImeVisible(visible: Boolean) {
        _isImeVisible.value = visible
    }

    fun setEditorTapPoint(point: VoicePoint?) {
        editorTapPoint = point
    }

    fun cancelVoiceCalibration() {
        calibrationJob?.cancel()
        calibrationJob = null
        _pendingCalibration.value = null
        AirvoiceAccessibilityService.dismissCalibrationOverlay()
    }

    fun currentCalibrationKey(): VoiceCalibrationKey = imeInfoProvider.currentKey()

    fun clearCurrentVoiceCalibration() {
        voiceCalibrationStore.clear(imeInfoProvider.currentKey())
    }

    fun startVoiceCalibration(target: VoiceCalibrationTarget) {
        val voiceStrings = currentStrings().remoteVoice
        if (!AirvoiceAccessibilityService.isServiceEnabled()) {
            showToast(voiceStrings.toastEnableAccessibilityFirst, isError = true)
            return
        }
        cancelVoiceCalibration()
        _pendingCalibration.value = target
        _editorFocusRequests.tryEmit(Unit)
        calibrationJob = viewModelScope.launch {
            _isImeVisible.first { it }
            delay(150L)
            _pendingCalibration.value = null
            val currentVoiceStrings = currentStrings().remoteVoice
            val prompt = when (target) {
                VoiceCalibrationTarget.START -> currentVoiceStrings.overlayPromptStart
                VoiceCalibrationTarget.STOP -> currentVoiceStrings.overlayPromptStop
            }
            val shown = AirvoiceAccessibilityService.showCalibrationOverlay(
                prompt = prompt,
                cancelLabel = currentVoiceStrings.overlayCancel,
                onCaptured = { point ->
                    val key = imeInfoProvider.currentKey()
                    when (target) {
                        VoiceCalibrationTarget.START -> {
                            voiceCalibrationStore.saveStart(key, point)
                            showToast(currentStrings().remoteVoice.toastCalibratedStart, isError = false)
                        }
                        VoiceCalibrationTarget.STOP -> {
                            voiceCalibrationStore.saveStop(key, point)
                            showToast(currentStrings().remoteVoice.toastCalibratedStop, isError = false)
                        }
                    }
                    if (_settings.value.hapticFeedbackEnabled) {
                        vibratorHelper.triggerHapticClick()
                    }
                },
                onCancelled = {}
            )
            if (!shown) {
                showToast(currentStrings().remoteVoice.toastEnableAccessibilityFirst, isError = true)
            }
        }
    }

    private fun sendRemoteVoiceText(text: String) {
        if (text.trim().isEmpty()) return
        if (connectionManager.status.value !is ConnectionStatus.Connected) return
        if (autoSendController.inFlight.value) return
        autoSendController.cancelCountdown()
        cancelPendingRetry()
        _sendTimedOut.value = false
        viewModelScope.launch {
            autoSendController.attemptSend(text, SendTrigger.MANUAL)
        }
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

    fun toggleAutoSend() {
        val next = !_settings.value.autoSendEnabled
        setAutoSendEnabled(next)
        if (_settings.value.hapticFeedbackEnabled) {
            vibratorHelper.triggerHapticClick()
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

    fun setRemoteVoiceTriggerEnabled(enabled: Boolean) {
        updateSettings { it.copy(remoteVoiceTriggerEnabled = enabled) }
        if (!enabled) {
            // Stop any in-progress IME dictation (tap/flush/send) instead of only flipping state.
            remoteVoiceController.stopListeningLocally()
        }
    }

    fun toggleRemoteVoiceTrigger() {
        val next = !_settings.value.remoteVoiceTriggerEnabled
        setRemoteVoiceTriggerEnabled(next)
        if (_settings.value.hapticFeedbackEnabled) {
            vibratorHelper.triggerHapticClick()
        }
        if (next) {
            val hasAccessibility = AirvoiceAccessibilityService.isConnected.value
            val hasCalibration = voiceCalibrationStore.calibrations.value[currentCalibrationKey().storageKey] != null
            if (!hasAccessibility || !hasCalibration) {
                showToast(currentStrings().remoteVoice.toastSetupNeeded, isError = false)
            }
        }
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

    fun manualSend(appendEnter: Boolean = false) {
        val strings = currentStrings()
        if (connectionManager.status.value !is ConnectionStatus.Connected) {
            showToast(strings.toastConnectFirst, isError = true)
            return
        }
        if (appendEnter && !connectionManager.hostSupportsKey.value) {
            showToast(strings.toastUpdatePcForShortcuts, isError = true)
            return
        }
        if (autoSendController.inFlight.value) {
            showToast(strings.toastSendInFlight, isError = true)
            return
        }
        val currentText = _inputText.value
        if (currentText.trim().isEmpty()) {
            if (appendEnter) {
                sendShortcutKey(ShortcutKey(key = "enter"))
            } else {
                showToast(strings.toastEnterText, isError = true)
            }
            return
        }
        cancelPendingRetry()
        _sendTimedOut.value = false
        appendEnterOnNextAck.set(appendEnter)
        viewModelScope.launch {
            autoSendController.attemptSend(currentText, SendTrigger.MANUAL)
        }
    }

    fun cancelSend() {
        val hadPendingRetry = retryJob?.isActive == true
        cancelPendingRetry()
        appendEnterOnNextAck.set(false)
        if (autoSendController.inFlight.value || hadPendingRetry) {
            autoSendController.clearInFlight()
            showToast(currentStrings().toastSendCancelled, isError = false)
        }
    }

    private fun sendEnterKeyAfterAck(): Boolean {
        if (connectionManager.status.value !is ConnectionStatus.Connected) return false
        if (!connectionManager.hostSupportsKey.value) return false
        val msgId = UUID.randomUUID().toString()
        pendingKeyIds.add(msgId)
        val sent = connectionManager.send(
            ProtocolMessage.key(id = msgId, key = "enter", modifiers = emptyList())
        )
        if (!sent) {
            pendingKeyIds.remove(msgId)
            return false
        }
        viewModelScope.launch {
            delay(10_000L)
            pendingKeyIds.remove(msgId)
        }
        return true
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
        val shouldAppendEnter = appendEnterOnNextAck.getAndSet(false) && trigger == SendTrigger.MANUAL
        when (result) {
            SendResult.SUCCESS -> {
                val targetHost = _pairedHost.value?.displayName
                    ?: (connectionManager.status.value as? ConnectionStatus.Connected)?.host
                    ?: strings.defaultHostName
                usageStatsStore.record(sentText, targetHost)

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
                remoteVoiceController.onTextSent()
                if (_settings.value.hapticFeedbackEnabled) {
                    vibratorHelper.triggerHapticClick()
                }
                if (shouldAppendEnter) {
                    val enterSent = sendEnterKeyAfterAck()
                    showToast(
                        if (enterSent) strings.toastSentWithEnter else strings.toastSentToPc,
                        isError = false
                    )
                } else {
                    showToast(strings.toastSentToPc, isError = false)
                }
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

    private fun applyRegistry(registry: PairedHostRegistry) {
        _hostRegistry.value = registry
        _pairedHosts.value = registry.hosts
        _activeHostId.value = registry.activeHostId
        val active = registry.activeHost
        _pairedHost.value = active
        _pairedWsUrl.value = active?.primaryDisplayUrl
    }

    private fun connectValidated(valid: PairingValidationResult.Valid, confirmed: Boolean) {
        val incoming = valid.pairedHost.copy(
            lan = valid.pairedHost.lan?.copy(allowRemote = confirmed || !valid.requiresConfirmation),
            relay = valid.pairedHost.relay?.copy(allowCustomHost = confirmed || valid.isOfficialRelay)
        )
        pairingTouched.set(true)
        val updated = _hostRegistry.value.upsert(incoming, hasExplicitId = valid.hasExplicitHostId)
        applyRegistry(updated)
        val active = updated.activeHost ?: return
        cancelPendingRetry()
        autoSendController.resetLastAcked()
        persistenceQueue.trySend { storage.savePairedHostRegistry(updated) }
        connectionManager.connect(active)
    }

    fun switchHost(hostId: String) {
        val updated = _hostRegistry.value.select(hostId)
        val target = updated.activeHost ?: return
        pairingTouched.set(true)
        applyRegistry(updated)
        _sendTimedOut.value = false
        cancelPendingRetry()
        autoSendController.cancelCountdown()
        autoSendController.clearInFlight()
        autoSendController.resetLastAcked()
        persistenceQueue.trySend { storage.savePairedHostRegistry(updated) }
        connectionManager.connect(target)
    }

    fun renameHost(hostId: String, newName: String, showToast: Boolean = false) {
        val updated = _hostRegistry.value.rename(hostId, newName)
        if (updated == _hostRegistry.value) return
        pairingTouched.set(true)
        applyRegistry(updated)
        persistenceQueue.trySend { storage.savePairedHostRegistry(updated) }
        if (showToast) {
            showToast(currentStrings().toastDeviceRenamed, isError = false)
        }
    }

    fun removeHost(hostId: String, showToast: Boolean = true) {
        val wasActive = _hostRegistry.value.activeHostId == hostId
        val updated = _hostRegistry.value.remove(hostId)
        if (updated == _hostRegistry.value) return
        pairingTouched.set(true)
        applyRegistry(updated)
        if (wasActive) {
            _sendTimedOut.value = false
            cancelPendingRetry()
            autoSendController.cancelCountdown()
            autoSendController.clearInFlight()
            connectionManager.disconnect()
        }
        persistenceQueue.trySend { storage.savePairedHostRegistry(updated) }
        if (showToast) {
            showToast(currentStrings().toastDeviceRemoved, isError = false)
        }
    }

    fun disconnectAndClear(showToast: Boolean = true) {
        pairingTouched.set(true)
        applyRegistry(PairedHostRegistry())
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
        calibrationJob?.cancel()
        AirvoiceAccessibilityService.dismissCalibrationOverlay()
        cancelPendingRetry()
        pendingKeyIds.clear()
        persistenceQueue.close()
        connectionManager.disconnect()
        autoSendController.cleanup()
    }
}
