import QtQuick
import Quickshell
import Quickshell.Io
import "Helpers.js" as Helpers

// Reactive client talking to the local airvoice daemon via daemon_bridge.py.
Item {
  id: root

  property string pluginDir: ""
  property var settings: null
  property var strings: null

  property bool daemonConnected: false
  property string daemonError: ""
  property var status: null
  property var pairing: null
  property var history: []
  property var stats: null
  property bool statsLoading: false
  property string statsError: ""

  property bool busy: false
  // Raw message and code of the last failed trigger; voiceTriggerErrorText
  // localizes known codes in the plugin language (phone text otherwise).
  property string voiceTriggerError: ""
  property string voiceTriggerCode: ""
  readonly property string voiceTriggerErrorText: {
    if (voiceTriggerError === "") return ""
    if (!strings || voiceTriggerCode === "") return voiceTriggerError
    return strings.t("voiceError." + voiceTriggerCode, voiceTriggerError)
  }
  property string configError: ""
  property string configSavedNotice: ""

  property bool relayTesting: false
  property bool relayTestOk: false
  property string relayTestMessage: ""

  readonly property var devices: (status && Array.isArray(status.devices)) ? status.devices : []
  readonly property bool connected: daemonConnected && devices.length > 0
  readonly property bool voiceListening: status !== null && status.voice_listening === true
  readonly property bool hasError: daemonConnected && Helpers.hasError(status)
  readonly property int historyTotal: (status && status.history_total) ? Number(status.history_total) : 0
  readonly property string language: (status && status.language) ? String(status.language) : ""
  readonly property string lanError: (status && status.lan_error) ? String(status.lan_error) : ""
  readonly property string relayError: (status && status.relay_error) ? String(status.relay_error) : ""

  readonly property bool firewallLikelyBlocked: status !== null && status.firewall && status.firewall.likely_blocked === true
  readonly property int firewallBlockedPort: firewallLikelyBlocked ? Number(status.firewall.port || 0) : 0
  readonly property string firewallFrontend: (status && status.firewall && status.firewall.frontend) ? String(status.firewall.frontend) : ""
  readonly property string firewallCommand: (status && status.firewall && status.firewall.allow_command) ? String(status.firewall.allow_command) : ""
  readonly property bool firewallDismissed: sysHelper.firewallDismissed
  readonly property bool firewallBusy: sysHelper.firewallBusy
  readonly property string firewallError: sysHelper.firewallError

  readonly property bool systemdEnabled: sysHelper.systemdEnabled
  readonly property bool systemdBusy: sysHelper.systemdBusy
  readonly property string systemdError: sysHelper.systemdError
  readonly property var devInfo: sysHelper.devInfo
  readonly property bool pluginReloading: sysHelper.pluginReloading

  signal stateUpdated()
  // A new text arrived from the phone (drives the bar icon pulse).
  signal textReceived()
  // Usage stats changed (new text received or stats reset).
  signal statsChanged()

  property var _callQueue: []
  property var _activeCall: null
  property bool _callExited: false
  property bool _callStreamDone: false
  property bool _callHaveResult: false
  property var _callResult: null

  SystemServiceHelper {
    id: sysHelper
    pluginDir: root.pluginDir
    strings: root.strings
    onFirewallUpdated: root.refreshWithFirewall()
  }

  Process {
    id: watchProc
    command: root.pluginDir ? ["python3", "-u", root.pluginDir + "/daemon_bridge.py", "watch"] : []
    running: root.pluginDir !== ""
    stdout: SplitParser {
      onRead: function(line) {
        var trimmed = String(line || "").trim()
        if (!trimmed) return
        try {
          var msg = JSON.parse(trimmed)
          root._handleWatchMessage(msg)
        } catch (e) {}
      }
    }
    onExited: function(exitCode, exitStatus) {
      root.daemonConnected = false
      if (root.pluginDir !== "") watchRestartTimer.restart()
    }
  }

  Timer {
    id: watchRestartTimer
    interval: 2000
    repeat: false
    onTriggered: {
      if (root.pluginDir !== "" && !watchProc.running) {
        watchProc.running = true
      }
    }
  }

  Process {
    id: callProc
    stdinEnabled: true
    running: false
    stdout: StdioCollector {
      waitForEnd: true
      onStreamFinished: {
        var res = { ok: false, status: 0, error: "empty_response", body: null }
        var trimmed = String(text || "").trim()
        if (trimmed) {
          try { res = JSON.parse(trimmed) } catch (e) { res.error = "invalid_json" }
        }
        root._noteCallStream(res)
      }
    }
    onExited: function(exitCode, exitStatus) {
      root._noteCallExited()
    }
  }

  Process {
    id: copyProc
    stdinEnabled: true
    running: false
  }

  function _handleWatchMessage(msg) {
    if (!msg || typeof msg !== "object") return
    if (msg.kind === "event") {
      if (msg.event && msg.event.type === "text_received") {
        root.textReceived()
        root.statsChanged()
      } else if (msg.event && msg.event.type === "stats_changed") {
        root.statsChanged()
      }
      return
    }
    if (msg.kind === "state") {
      if (msg.connected === true) {
        root.daemonConnected = true
        root.daemonError = ""
        root.status = msg.status || null
        if (msg.pairing) root.pairing = msg.pairing
        if (Array.isArray(msg.history)) root.history = msg.history
        sysHelper.syncBlockedPort(root.firewallBlockedPort)
        root.stateUpdated()
      } else {
        root.daemonConnected = false
        root.daemonError = String(msg.error || "daemon_not_running")
        root.status = null
        root.pairing = null
        root.history = []
        root.stats = null
        root.statsError = ""
        sysHelper.syncBlockedPort(0)
        root.stateUpdated()
      }
    }
  }

  function _call(method, path, payload, cb) {
    if (!root.pluginDir) {
      if (typeof cb === "function") cb({ ok: false, error: "plugin_dir_unset" })
      return
    }
    root._callQueue.push({
      method: method,
      path: path,
      payload: payload,
      cb: cb || null
    })
    root._pumpCalls()
  }

  function _pumpCalls() {
    if (root._activeCall !== null || root._callQueue.length === 0) return
    if (callProc.running) {
      Qt.callLater(root._pumpCalls)
      return
    }
    var next = root._callQueue.shift()
    root._activeCall = next
    root._callExited = false
    root._callStreamDone = false
    root._callHaveResult = false
    root._callResult = null
    root.busy = true

    var cmd = ["python3", "-u", root.pluginDir + "/daemon_bridge.py", "call", next.method, next.path]
    var hasBody = next.payload !== undefined && next.payload !== null
    if (hasBody) cmd.push("--stdin")

    callProc.command = cmd
    callProc.stdinEnabled = hasBody
    callProc.running = true
    if (hasBody) {
      callProc.write(JSON.stringify(next.payload) + "\n")
    }
  }

  function _noteCallStream(res) {
    if (root._activeCall === null || root._callStreamDone) return
    root._callStreamDone = true
    root._callResult = res
    root._callHaveResult = true
    root._maybeFinishCall()
  }

  function _noteCallExited() {
    if (root._activeCall === null || root._callExited) return
    root._callExited = true
    root._maybeFinishCall()
  }

  function _maybeFinishCall() {
    if (root._activeCall === null) return
    if (!root._callExited || !root._callStreamDone) return
    var res = root._callHaveResult
      ? root._callResult
      : { ok: false, status: 0, error: "process_error", body: null }
    var active = root._activeCall
    root._activeCall = null
    root.busy = root._callQueue.length > 0
    if (active && typeof active.cb === "function") {
      active.cb(res)
    }
    Qt.callLater(root._pumpCalls)
  }

  function refresh() {
    _call("GET", "/status", null, function(res) {
      if (res.ok && res.body) {
        root.daemonConnected = true
        root.status = res.body
        sysHelper.syncBlockedPort(root.firewallBlockedPort)
        root.stateUpdated()
      }
    })
    _call("GET", "/history?limit=5", null, function(res) {
      if (res.ok && Array.isArray(res.body)) {
        root.history = res.body
      }
    })
  }

  function refreshWithFirewall() {
    _call("GET", "/status?refresh_firewall=1", null, function(res) {
      if (res.ok && res.body) {
        root.daemonConnected = true
        root.status = res.body
        sysHelper.syncBlockedPort(root.firewallBlockedPort)
        root.stateUpdated()
      }
    })
  }

  function refreshPairing() {
    _call("GET", "/pairing", null, function(res) {
      if (res.ok && res.body) {
        root.pairing = res.body
      }
    })
  }

  function triggerVoice(action, device, cb) {
    root.voiceTriggerError = ""
    root.voiceTriggerCode = ""
    var body = { action: action || "toggle" }
    if (device) body.device = String(device)
    _call("POST", "/trigger", body, function(res) {
      if (!res.ok) {
        var msg = (res.body && res.body.message) ? String(res.body.message) : String(res.error || "Trigger failed")
        root.voiceTriggerCode = (res.body && res.body.code) ? String(res.body.code) : ""
        root.voiceTriggerError = msg
        if (typeof cb === "function") cb(false, msg)
        return
      }
      root.voiceTriggerError = ""
      root.refresh()
      if (typeof cb === "function") cb(true, res.body)
    })
  }

  function setVoiceDevice(deviceName, cb) {
    updateConfig({ voice_device: String(deviceName || "") }, cb)
  }

  // lang: "" (English default), "en-US", "zh-CN", or "system".
  function setLanguage(lang, cb) {
    updateConfig({ language: String(lang || "") }, cb)
  }

  function updateConfig(patch, cb) {
    root.configError = ""
    root.configSavedNotice = ""
    _call("POST", "/config", patch, function(res) {
      if (!res.ok) {
        root.configError = String(res.error || "Failed to save settings")
        if (typeof cb === "function") cb(false)
        return
      }
      if (res.body) {
        root.status = res.body
        sysHelper.syncBlockedPort(root.firewallBlockedPort)
      }
      root.configSavedNotice = root.strings ? root.strings.t("settings.saved") : "Saved"
      root.refreshPairing()
      root.stateUpdated()
      if (typeof cb === "function") cb(true)
    })
  }

  function rotateToken(cb) {
    _call("POST", "/token/rotate", null, function(res) {
      if (res.ok) {
        if (res.body) root.status = res.body
        root.refreshPairing()
        root.stateUpdated()
      }
      if (typeof cb === "function") cb(res.ok === true)
    })
  }

  // Full history for the history window: up to 100 entries, optionally
  // filtered server-side by query. cb(ok, items).
  function fetchHistory(query, cb) {
    var path = "/history?limit=100"
    var q = String(query || "").trim()
    if (q !== "") path += "&q=" + encodeURIComponent(q)
    _call("GET", path, null, function(res) {
      var ok = res.ok === true && Array.isArray(res.body)
      if (typeof cb === "function") cb(ok, ok ? res.body : [])
    })
  }

  function deleteHistoryItem(id, cb) {
    _call("DELETE", "/history/" + encodeURIComponent(String(id)), null, function(res) {
      if (res.ok) {
        var next = []
        for (var i = 0; i < root.history.length; i++)
          if (String(root.history[i].id) !== String(id)) next.push(root.history[i])
        root.history = next
        root.stateUpdated()
      }
      if (typeof cb === "function") cb(res.ok === true)
    })
  }

  function clearHistory(cb) {
    _call("DELETE", "/history", null, function(res) {
      if (res.ok) {
        root.history = []
        root.stateUpdated()
      }
      if (typeof cb === "function") cb(res.ok === true)
    })
  }

  function refreshStats(cb) {
    root.statsLoading = true
    root.statsError = ""
    _call("GET", "/stats", null, function(res) {
      root.statsLoading = false
      if (res.ok && res.body && typeof res.body === "object") {
        root.stats = res.body
        root.statsError = ""
        if (typeof cb === "function") cb(true, res.body)
        return
      }
      root.statsError = String(res.error || "Failed to load stats")
      if (typeof cb === "function") cb(false, null)
    })
  }

  function resetStats(cb) {
    root.statsError = ""
    _call("DELETE", "/stats", null, function(res) {
      if (res.ok) {
        root.refreshStats(function() {
          root.statsChanged()
          if (typeof cb === "function") cb(true)
        })
        return
      }
      root.statsError = String(res.error || "Failed to reset stats")
      if (typeof cb === "function") cb(false)
    })
  }

  function testRelay(url, authKey, cb) {
    var trimmed = String(url || "").trim()
    if (!trimmed) {
      root.relayTestOk = false
      root.relayTestMessage = root.strings ? root.strings.t("settings.relayTestEmpty") : "Enter a Relay URL first"
      if (typeof cb === "function") cb({ ok: false, error: "empty_url" })
      return
    }
    root.relayTesting = true
    root.relayTestOk = false
    root.relayTestMessage = ""
    _call("POST", "/relay/test", { url: trimmed, auth_key: String(authKey || "") }, function(res) {
      root.relayTesting = false
      var body = (res.ok && res.body) ? res.body : { ok: false, error: res.error || "unreachable" }
      root.relayTestOk = body.ok === true
      if (body.ok) {
        root.relayTestMessage = root.strings
          ? root.strings.t("settings.relayTestOk", "Reachable (%1 ms)").arg(body.latency_ms || 1)
          : ("Reachable (" + (body.latency_ms || 1) + " ms)")
      } else {
        root.relayTestMessage = root.strings
          ? root.strings.t("settings.relayTestFailed", "Failed: %1").arg(String(body.error || "unreachable"))
          : ("Failed: " + String(body.error || "unreachable"))
      }
      if (typeof cb === "function") cb(body)
    })
  }

  function copyText(text) {
    if (!root.pluginDir) return
    var s = String(text || "")
    if (!s) return
    copyProc.running = false
    copyProc.command = ["python3", "-u", root.pluginDir + "/daemon_bridge.py", "copy"]
    copyProc.stdinEnabled = true
    copyProc.running = true
    copyProc.write(JSON.stringify(s) + "\n")
  }

  function refreshSystemdStatus() { sysHelper.refreshSystemdStatus() }
  function setSystemdEnabled(enabled) { sysHelper.setSystemdEnabled(enabled) }
  function startDaemon() { sysHelper.startDaemon() }
  function restartDaemon() { sysHelper.restartDaemon() }
  function allowFirewallPort() { sysHelper.allowFirewallPort(root.firewallFrontend, root.firewallBlockedPort) }
  function dismissFirewallWarning() { sysHelper.dismissFirewallWarning() }
  function refreshDevInfo() { sysHelper.refreshDevInfo() }
  function reloadPlugin() { sysHelper.reloadPlugin() }
}
