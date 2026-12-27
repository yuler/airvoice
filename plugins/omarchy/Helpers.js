.pragma library

// Formatting and status helpers for the Airvoice Omarchy Shell plugin.

function neutralizeMarkup(text) {
  if (text === undefined || text === null) return ""
  return String(text)
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
}

function truncateText(text, maxLen) {
  var s = String(text || "")
  if (s.length <= maxLen) return s
  return s.slice(0, Math.max(0, maxLen - 1)) + "…"
}

function singleLinePreview(text, maxLen) {
  var s = String(text || "").replace(/\s+/g, " ").trim()
  return truncateText(s, maxLen || 120)
}

function formatIsoRelative(isoString, nowMs, strings) {
  if (!isoString) return ""
  var ts = Date.parse(String(isoString))
  if (isNaN(ts)) return ""
  var diff = Math.max(0, Math.floor((nowMs - ts) / 1000))
  if (diff < 10) return strings ? strings.t("time.justNow") : "just now"
  if (diff < 60) return diff + "s"
  var mins = Math.floor(diff / 60)
  if (mins < 60) return mins + "m"
  var hours = Math.floor(mins / 60)
  if (hours < 24) return hours + "h"
  return Math.floor(hours / 24) + "d"
}

function maskPairingLink(raw) {
  var s = String(raw || "")
  if (!s) return ""
  return s
    .replace(/([?&](?:key|token|auth)=)[^&]+/gi, "$1••••")
    .replace(/("(?:key|token|auth)"\s*:\s*")[^"]+"/gi, '$1••••"')
}

function hasError(status) {
  if (!status) return false
  if (String(status.lan_error || "").length > 0) return true
  if (String(status.relay_state || "") === "error" && String(status.relay_error || "").length > 0) return true
  return false
}

function statusBadgeInfo(status, strings) {
  function tr(key, fallback) {
    if (!strings) return fallback
    var val = strings.t(key)
    return (val && val !== key) ? val : fallback
  }
  if (!status) {
    return { label: tr("status.offline", "Offline"), tone: "muted" }
  }
  if (status.voice_listening === true) {
    return { label: tr("status.listening", "Listening…"), tone: "accent" }
  }
  var devices = Array.isArray(status.devices) ? status.devices : []
  if (devices.length > 0) {
    if (devices.length > 1) {
      return { label: tr("status.connectedMulti", "%1 devices").arg(devices.length), tone: "ok" }
    }
    var mode = String(devices[0].mode || status.mode || "lan")
    if (mode === "relay") {
      return { label: tr("status.connectedRelay", "Relay"), tone: "ok" }
    }
    return { label: tr("status.connectedLan", "LAN"), tone: "ok" }
  }
  if (hasError(status)) {
    return { label: tr("status.error", "Error"), tone: "error" }
  }
  if (status.lan_running === true) {
    if (String(status.relay_mode || "off") !== "off") {
      return { label: tr("status.waitingDual", "Waiting · LAN + Relay"), tone: "muted" }
    }
    return { label: tr("status.waiting", "Waiting for phone"), tone: "muted" }
  }
  if (String(status.relay_state || "") === "connecting") {
    return { label: tr("status.connecting", "Connecting…"), tone: "muted" }
  }
  return { label: tr("status.offline", "Offline"), tone: "muted" }
}
