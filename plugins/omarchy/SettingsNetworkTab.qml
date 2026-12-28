import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import qs.Commons
import qs.Commons as Commons
import qs.Ui

// Network settings tab: LAN port, Relay on/off switch with Official / Custom server,
// Custom Relay URL & AuthKey, connectivity probe, and UFW/firewalld status.
Column {
  id: root

  property var daemon: null
  property var strings: null
  property bool showHints: false
  property color foreground: Commons.Color.foreground
  property color accent: Commons.Color.accent
  property color urgent: Commons.Color.urgent
  property color dim: Qt.darker(foreground, 1.45)
  property string fontFamily: Style.font.family

  property string selectedRelayMode: "off"

  readonly property bool inputFocused: portField.activeFocus || relayUrlField.activeFocus || relayAuthField.activeFocus

  signal toggleHints()

  spacing: Style.space(8)

  function t(key) {
    return strings ? strings.t(key) : key
  }

  function alpha(c, a) {
    return Qt.rgba(c.r, c.g, c.b, a)
  }

  function syncFromStatus() {
    if (!daemon || !daemon.status) return
    var st = daemon.status
    portField.text = String(st.configured_port || st.port || 7654)
    root.selectedRelayMode = String(st.relay_mode || "off")
    if (st.relay_mode === "custom" && st.relay_url) {
      relayUrlField.text = String(st.relay_url)
    }
    relayAuthField.text = ""
  }

  function applyPort() {
    if (!daemon || daemon.busy) return
    var p = parseInt(portField.text.trim(), 10)
    if (isNaN(p)) return
    daemon.updateConfig({ port: p }, function(ok) {
      if (ok) root.syncFromStatus()
    })
  }

  function selectRelayMode(mode) {
    root.selectedRelayMode = mode
    if (!daemon || daemon.busy) return
    if (mode === "off" || mode === "official") {
      daemon.relayTestMessage = ""
      daemon.updateConfig({ relay_mode: mode }, function(ok) {
        if (ok) root.syncFromStatus()
      })
    }
  }

  function saveCustomRelay() {
    if (!daemon || daemon.busy) return
    var patch = {
      relay_mode: "custom",
      relay_url: relayUrlField.text.trim()
    }
    if (relayAuthField.text.length > 0) {
      patch.relay_auth_key = relayAuthField.text.trim()
    }
    daemon.updateConfig(patch, function(ok) {
      if (ok) root.syncFromStatus()
    })
  }

  function runRelayTest() {
    if (!daemon || daemon.relayTesting) return
    var targetUrl = root.selectedRelayMode === "custom"
      ? relayUrlField.text.trim()
      : (daemon.status && daemon.status.relay_url ? String(daemon.status.relay_url) : "wss://relay-airvoice.yuler.cc/ws")
    daemon.testRelay(targetUrl, relayAuthField.text.trim())
  }

  function handleKey(event) {
    var text = String(event.text || "")
    if (!daemon || !daemon.daemonConnected) return false
    if (text === "t" && root.selectedRelayMode !== "off") {
      root.runRelayTest()
      return true
    }
    if (event.key === Qt.Key_Return || event.key === Qt.Key_Enter) {
      if (root.selectedRelayMode === "custom") root.saveCustomRelay()
      else root.applyPort()
      return true
    }
    return false
  }

  // ---------- LAN Port ----------
  Column {
    width: parent.width
    spacing: Style.space(4)

    Text {
      width: parent.width
      textFormat: Text.PlainText
      text: root.t("settings.lanPort")
      color: root.foreground
      font.family: root.fontFamily
      font.pixelSize: Style.font.caption
      font.bold: true
    }

    RowLayout {
      width: parent.width
      spacing: Style.space(6)

      TextField {
        id: portField
        Layout.fillWidth: true
        placeholderText: "7654"
        color: root.foreground
        placeholderTextColor: root.dim
        font.family: root.fontFamily
        font.pixelSize: Style.font.caption
        background: Rectangle {
          radius: Math.min(2, Style.cornerRadius)
          color: root.alpha(root.foreground, 0.05)
          border.width: 1
          border.color: portField.activeFocus ? root.accent : root.alpha(root.foreground, 0.16)
        }
        onAccepted: root.applyPort()
      }

      Button {
        text: root.t("action.apply")
        bordered: true
        foreground: root.foreground
        accent: root.accent
        fontFamily: root.fontFamily
        fontSize: Math.max(10, Style.font.caption - 1)
        horizontalPadding: Style.space(8)
        verticalPadding: Style.space(4)
        onClicked: root.applyPort()
      }
    }
  }

  // Firewall warning inside Network settings too
  FirewallWarningCard {
    visible: daemon !== null && daemon.firewallBlockedPort > 0
    width: parent.width
    daemon: root.daemon
    strings: root.strings
    dismissible: false
    foreground: root.foreground
    accent: root.accent
    urgent: root.urgent
    dim: root.dim
    fontFamily: root.fontFamily
  }

  PanelSeparator {
    width: parent.width
    foreground: root.foreground
  }

  // ---------- Relay: on/off switch, then Official / Custom ----------
  Column {
    width: parent.width
    spacing: Style.space(6)

    RowLayout {
      width: parent.width
      spacing: Style.space(8)

      Text {
        Layout.fillWidth: true
        textFormat: Text.PlainText
        text: root.t("settings.relayMode")
        color: root.foreground
        font.family: root.fontFamily
        font.pixelSize: Style.font.caption
        font.bold: true
      }

      // Turning Relay on starts with the Official server.
      ToggleSwitch {
        checked: root.selectedRelayMode !== "off"
        busy: daemon !== null && daemon.busy
        foreground: root.foreground
        accent: root.accent
        onToggled: root.selectRelayMode(checked ? "off" : "official")
      }
    }

    RowLayout {
      visible: root.selectedRelayMode !== "off"
      width: parent.width
      spacing: Style.space(4)

      Repeater {
        model: [
          { value: "official", label: root.t("relay.official") },
          { value: "custom", label: root.t("relay.custom") }
        ]

        Button {
          required property var modelData
          Layout.fillWidth: true
          text: String(modelData.label)
          bordered: true
          selected: root.selectedRelayMode === String(modelData.value)
          foreground: root.foreground
          accent: root.accent
          fontFamily: root.fontFamily
          fontSize: Math.max(10, Style.font.caption - 1)
          horizontalPadding: Style.space(6)
          verticalPadding: Style.space(4)
          onClicked: root.selectRelayMode(String(modelData.value))
        }
      }
    }

    // Custom Relay URL + AuthKey inputs
    Column {
      visible: root.selectedRelayMode === "custom"
      width: parent.width
      spacing: Style.space(6)

      TextField {
        id: relayUrlField
        width: parent.width
        placeholderText: "wss://relay.example.com/ws"
        color: root.foreground
        placeholderTextColor: root.dim
        font.family: root.fontFamily
        font.pixelSize: Style.font.caption
        background: Rectangle {
          radius: Math.min(2, Style.cornerRadius)
          color: root.alpha(root.foreground, 0.05)
          border.width: 1
          border.color: relayUrlField.activeFocus ? root.accent : root.alpha(root.foreground, 0.16)
        }
        onAccepted: root.saveCustomRelay()
      }

      TextField {
        id: relayAuthField
        width: parent.width
        echoMode: TextInput.Password
        placeholderText: (daemon && daemon.status && daemon.status.relay_has_auth)
          ? root.t("settings.relayAuthKeep")
          : root.t("settings.relayAuthPlaceholder")
        color: root.foreground
        placeholderTextColor: root.dim
        font.family: root.fontFamily
        font.pixelSize: Style.font.caption
        background: Rectangle {
          radius: Math.min(2, Style.cornerRadius)
          color: root.alpha(root.foreground, 0.05)
          border.width: 1
          border.color: relayAuthField.activeFocus ? root.accent : root.alpha(root.foreground, 0.16)
        }
        onAccepted: root.saveCustomRelay()
      }

      RowLayout {
        width: parent.width
        spacing: Style.space(6)

        Item {
          Layout.fillWidth: true
          implicitHeight: testBtn.implicitHeight

          Button {
            id: testBtn
            width: parent.width
            text: (daemon && daemon.relayTesting) ? root.t("settings.relayTesting") : root.t("settings.relayTest")
            bordered: true
            foreground: root.foreground
            accent: root.accent
            fontFamily: root.fontFamily
            fontSize: Math.max(10, Style.font.caption - 1)
            onClicked: root.runRelayTest()
          }

          HotkeyBadge {
            label: "t"
            shown: root.showHints
            mode: "corner"
            accent: root.accent
            fontFamily: root.fontFamily
          }
        }

        Button {
          Layout.fillWidth: true
          text: root.t("action.save")
          bordered: true
          selected: true
          foreground: root.foreground
          accent: root.accent
          fontFamily: root.fontFamily
          fontSize: Math.max(10, Style.font.caption - 1)
          onClicked: root.saveCustomRelay()
        }
      }
    }

    // Official Relay quick test button
    RowLayout {
      visible: root.selectedRelayMode === "official"
      width: parent.width
      spacing: Style.space(6)

      Text {
        Layout.fillWidth: true
        textFormat: Text.PlainText
        text: "wss://relay-airvoice.yuler.cc/ws"
        color: root.dim
        font.family: root.fontFamily
        font.pixelSize: Math.max(9, Style.font.caption - 2)
        elide: Text.ElideMiddle
      }

      Button {
        text: (daemon && daemon.relayTesting) ? root.t("settings.relayTesting") : root.t("settings.relayTest")
        bordered: true
        foreground: root.foreground
        accent: root.accent
        fontFamily: root.fontFamily
        fontSize: Math.max(10, Style.font.caption - 1)
        horizontalPadding: Style.space(8)
        verticalPadding: Style.space(3)
        onClicked: root.runRelayTest()
      }
    }

    Text {
      visible: daemon !== null && daemon.relayTestMessage !== ""
      width: parent.width
      textFormat: Text.PlainText
      text: daemon ? daemon.relayTestMessage : ""
      color: (daemon && daemon.relayTestOk) ? root.accent : root.urgent
      font.family: root.fontFamily
      font.pixelSize: Math.max(10, Style.font.caption - 1)
      wrapMode: Text.WordWrap
    }
  }
}
