import QtQuick
import QtQuick.Layouts
import qs.Commons
import qs.Commons as Commons
import qs.Ui
import "Helpers.js" as Helpers

// Smart Main Screen:
// - When no phone is connected: renders pairing QR inline so scanning takes zero extra clicks.
// - When connected: shows Voice Trigger bar + connected devices (with voice target switch).
// - Always shows active errors, UFW/firewalld warning card, and recent 20 received texts.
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

  property string copiedItemId: ""
  property bool linkCopied: false
  property bool confirmingClear: false

  signal openPair()
  signal openSettings(string tab)
  signal toggleHints()

  spacing: Style.space(8)

  function t(key) {
    return strings ? strings.t(key) : key
  }

  function alpha(c, a) {
    return Qt.rgba(c.r, c.g, c.b, a)
  }

  function flashCopied(id) {
    copiedItemId = String(id || "")
    copiedTimer.restart()
  }

  function handleEscape() {
    if (root.confirmingClear) {
      root.confirmingClear = false
      return true
    }
    return false
  }

  Timer {
    id: copiedTimer
    interval: 1200
    repeat: false
    onTriggered: root.copiedItemId = ""
  }

  Timer {
    id: linkCopiedTimer
    interval: 1400
    repeat: false
    onTriggered: root.linkCopied = false
  }

  readonly property var devices: daemon ? daemon.devices : []
  readonly property bool hasDevices: devices.length > 0
  readonly property var historyItems: (daemon && Array.isArray(daemon.history)) ? daemon.history : []
  readonly property string qrPayload: (daemon && daemon.pairing && daemon.pairing.qr_payload) ? String(daemon.pairing.qr_payload) : ""
  readonly property string pairingUri: (daemon && daemon.pairing && daemon.pairing.pairing_uri) ? String(daemon.pairing.pairing_uri) : ""

  // ---------- Inline LAN/Relay Error ----------
  RowLayout {
    visible: daemon !== null && daemon.hasError
    width: parent.width
    spacing: Style.space(6)

    Rectangle {
      width: 2
      Layout.fillHeight: true
      color: root.urgent
    }

    Column {
      Layout.fillWidth: true
      spacing: Style.space(2)

      Text {
        width: parent.width
        textFormat: Text.PlainText
        text: root.t("error.transportTitle")
        color: root.urgent
        font.family: root.fontFamily
        font.pixelSize: Style.font.caption
        font.bold: true
      }

      Text {
        width: parent.width
        textFormat: Text.PlainText
        text: daemon ? (daemon.lanError || daemon.relayError) : ""
        color: root.dim
        font.family: root.fontFamily
        font.pixelSize: Math.max(10, Style.font.caption - 1)
        wrapMode: Text.WordWrap
      }
    }

    Button {
      text: root.t("settings.title")
      bordered: true
      foreground: root.urgent
      accent: root.urgent
      fontFamily: root.fontFamily
      fontSize: Math.max(10, Style.font.caption - 1)
      horizontalPadding: Style.space(6)
      verticalPadding: Style.space(3)
      onClicked: root.openSettings("network")
    }
  }

  // ---------- Firewall Warning Card (UFW / firewalld) ----------
  FirewallWarningCard {
    visible: daemon !== null && daemon.firewallBlockedPort > 0 && !daemon.firewallDismissed
    width: parent.width
    daemon: root.daemon
    strings: root.strings
    dismissible: true
    foreground: root.foreground
    accent: root.accent
    urgent: root.urgent
    dim: root.dim
    fontFamily: root.fontFamily
  }

  // ---------- Disconnected: Inline Pairing QR ----------
  Column {
    visible: !root.hasDevices
    width: parent.width
    spacing: Style.space(6)

    Text {
      width: parent.width
      textFormat: Text.PlainText
      text: root.t("main.scanHint")
      color: root.dim
      font.family: root.fontFamily
      font.pixelSize: Style.font.caption
      wrapMode: Text.WordWrap
    }

    Item {
      width: parent.width
      height: inlineQr.visible ? (inlineQr.height + Style.space(4)) : Style.space(24)

      QRCodeView {
        id: inlineQr
        anchors.horizontalCenter: parent.horizontalCenter
        anchors.verticalCenter: parent.verticalCenter
        value: root.qrPayload
        qrSize: Style.space(168)
      }

      Text {
        visible: !inlineQr.visible
        anchors.centerIn: parent
        textFormat: Text.PlainText
        text: root.t("pair.loading")
        color: root.dim
        font.family: root.fontFamily
        font.pixelSize: Style.font.caption
      }
    }

    RowLayout {
      width: parent.width
      spacing: Style.space(6)

      Text {
        Layout.fillWidth: true
        textFormat: Text.PlainText
        text: (daemon && daemon.status && daemon.status.lan_addr)
          ? ("LAN: " + daemon.status.lan_addr + (daemon.status.relay_mode !== "off" ? (" · Relay: " + daemon.status.relay_mode) : ""))
          : (daemon && daemon.status && daemon.status.relay_mode !== "off" ? ("Relay: " + daemon.status.relay_mode) : "")
        color: root.dim
        font.family: root.fontFamily
        font.pixelSize: Math.max(10, Style.font.caption - 1)
        elide: Text.ElideRight
      }

      IconButton {
        iconName: root.linkCopied ? "check" : "copy"
        text: root.linkCopied ? root.t("action.copied") : root.t("action.copyLink")
        bordered: true
        foreground: root.linkCopied ? root.accent : root.foreground
        accent: root.accent
        fontFamily: root.fontFamily
        fontSize: Math.max(10, Style.font.caption - 1)
        horizontalPadding: Style.space(6)
        verticalPadding: Style.space(3)
        onClicked: {
          if (daemon && root.pairingUri) {
            daemon.copyText(root.pairingUri)
            root.linkCopied = true
            linkCopiedTimer.restart()
          }
        }
      }
    }
  }

  // ---------- Connected: Voice Trigger + Devices List ----------
  Column {
    visible: root.hasDevices
    width: parent.width
    spacing: Style.space(6)

    // Primary Voice Trigger button
    Item {
      width: parent.width
      height: voiceBtn.implicitHeight

      IconButton {
        id: voiceBtn
        width: parent.width
        iconName: "mic"
        text: (daemon && daemon.voiceListening) ? root.t("action.stopVoice") : root.t("action.triggerVoice")
        bordered: true
        selected: daemon !== null && daemon.voiceListening
        foreground: root.foreground
        accent: root.accent
        fontFamily: root.fontFamily
        fontSize: Style.font.body
        onClicked: if (daemon) daemon.triggerVoice("toggle")
      }

      HotkeyBadge {
        label: "v"
        shown: root.showHints
        mode: "corner"
        accent: root.accent
        fontFamily: root.fontFamily
      }
    }

    Text {
      visible: daemon !== null && daemon.voiceTriggerError !== ""
      width: parent.width
      textFormat: Text.PlainText
      text: daemon ? daemon.voiceTriggerError : ""
      color: root.urgent
      font.family: root.fontFamily
      font.pixelSize: Math.max(10, Style.font.caption - 1)
      wrapMode: Text.WordWrap
    }

    // Section title
    Text {
      width: parent.width
      textFormat: Text.PlainText
      text: root.t("main.devices")
      color: root.dim
      font.family: root.fontFamily
      font.pixelSize: Math.max(10, Style.font.caption - 1)
      font.bold: true
    }

    Repeater {
      model: root.devices

      Rectangle {
        id: devRow
        required property var modelData
        readonly property bool isTarget: modelData.voice_target === true
        readonly property bool isCapable: modelData.voice_capable === true
        readonly property string devName: String(modelData.name || root.t("status.connectedLan"))
        readonly property string devMode: String(modelData.mode || "lan")

        width: parent.width
        implicitHeight: devLayout.implicitHeight + Style.space(10)
        radius: Math.min(2, Style.cornerRadius)
        color: root.alpha(root.foreground, 0.04)
        border.width: 1
        border.color: isTarget ? root.alpha(root.accent, 0.50) : root.alpha(root.foreground, 0.10)

        RowLayout {
          id: devLayout
          anchors.left: parent.left
          anchors.right: parent.right
          anchors.verticalCenter: parent.verticalCenter
          anchors.leftMargin: Style.space(8)
          anchors.rightMargin: Style.space(8)
          spacing: Style.space(6)

          SvgIcon {
            name: "smartphone"
            size: Style.space(13)
            color: devRow.isTarget ? root.accent : root.dim
          }

          Column {
            Layout.fillWidth: true
            spacing: Style.space(1)

            Text {
              width: parent.width
              textFormat: Text.PlainText
              text: devRow.devName
              color: root.foreground
              font.family: root.fontFamily
              font.pixelSize: Style.font.caption
              font.bold: true
              elide: Text.ElideRight
            }

            Text {
              visible: Boolean(devRow.modelData.addr)
              width: parent.width
              textFormat: Text.PlainText
              text: String(devRow.modelData.addr || "")
              color: root.dim
              font.family: root.fontFamily
              font.pixelSize: Math.max(9, Style.font.caption - 2)
              elide: Text.ElideRight
            }
          }

          // Voice target badge or switch button
          Rectangle {
            visible: devRow.isTarget
            implicitWidth: vtRow.implicitWidth + Style.space(8)
            implicitHeight: Style.space(18)
            radius: Math.min(2, Style.cornerRadius)
            color: root.alpha(root.accent, 0.16)
            border.width: 1
            border.color: root.alpha(root.accent, 0.45)

            Row {
              id: vtRow
              anchors.centerIn: parent
              spacing: Style.space(3)
              SvgIcon { name: "mic"; size: Style.space(9); color: root.accent; anchors.verticalCenter: parent.verticalCenter }
              Text {
                textFormat: Text.PlainText
                text: root.t("device.voiceTarget")
                color: root.accent
                font.family: root.fontFamily
                font.pixelSize: Math.max(9, Style.font.caption - 2)
                font.bold: true
              }
            }
          }

          IconButton {
            visible: !devRow.isTarget && devRow.isCapable && root.devices.length > 1 && Boolean(devRow.modelData.name)
            iconName: "mic"
            bordered: true
            foreground: root.dim
            accent: root.accent
            iconSize: Style.space(11)
            horizontalPadding: Style.space(4)
            verticalPadding: Style.space(2)
            onClicked: if (daemon) daemon.setVoiceDevice(devRow.modelData.name)
          }

          // Mode badge (LAN / Relay)
          Rectangle {
            implicitWidth: modeTxt.implicitWidth + Style.space(8)
            implicitHeight: Style.space(18)
            radius: Math.min(2, Style.cornerRadius)
            color: root.alpha(root.foreground, 0.06)

            Text {
              id: modeTxt
              anchors.centerIn: parent
              textFormat: Text.PlainText
              text: devRow.devMode === "relay" ? "Relay" : "LAN"
              color: devRow.devMode === "relay" ? root.accent : root.dim
              font.family: root.fontFamily
              font.pixelSize: Math.max(9, Style.font.caption - 2)
            }
          }
        }
      }
    }
  }

  PanelSeparator {
    width: parent.width
    foreground: root.foreground
  }

  // ---------- Recent Received Texts (up to 20) ----------
  RowLayout {
    width: parent.width
    spacing: Style.space(6)

    Text {
      Layout.fillWidth: true
      textFormat: Text.PlainText
      text: root.t("main.recent") + (root.historyItems.length > 0 ? (" (" + root.historyItems.length + ")") : "")
      color: root.dim
      font.family: root.fontFamily
      font.pixelSize: Math.max(10, Style.font.caption - 1)
      font.bold: true
    }

    Row {
      visible: root.historyItems.length > 0
      spacing: Style.space(4)

      IconButton {
        visible: !root.confirmingClear
        iconName: "trash"
        text: root.t("action.clear")
        foreground: root.dim
        accent: root.urgent
        fontFamily: root.fontFamily
        fontSize: Math.max(10, Style.font.caption - 1)
        iconSize: Style.space(11)
        horizontalPadding: Style.space(5)
        verticalPadding: Style.space(2)
        onClicked: root.confirmingClear = true
      }

      Button {
        visible: root.confirmingClear
        text: root.t("action.confirmClear")
        bordered: true
        foreground: root.urgent
        accent: root.urgent
        fontFamily: root.fontFamily
        fontSize: Math.max(10, Style.font.caption - 1)
        horizontalPadding: Style.space(6)
        verticalPadding: Style.space(2)
        onClicked: {
          root.confirmingClear = false
          if (daemon) daemon.clearHistory()
        }
      }

      Button {
        visible: root.confirmingClear
        text: root.t("action.cancel")
        bordered: true
        foreground: root.dim
        accent: root.accent
        fontFamily: root.fontFamily
        fontSize: Math.max(10, Style.font.caption - 1)
        horizontalPadding: Style.space(6)
        verticalPadding: Style.space(2)
        onClicked: root.confirmingClear = false
      }
    }
  }

  Text {
    visible: root.historyItems.length === 0
    width: parent.width
    textFormat: Text.PlainText
    text: root.t("main.emptyHistory")
    color: root.dim
    opacity: 0.75
    font.family: root.fontFamily
    font.pixelSize: Style.font.caption
  }

  Column {
    visible: root.historyItems.length > 0
    width: parent.width
    spacing: Style.space(4)

    Repeater {
      model: root.historyItems

      Item {
        id: histRow
        required property var modelData
        required property int index
        readonly property bool isCopied: String(modelData.id) === root.copiedItemId

        width: parent.width
        implicitHeight: histContent.implicitHeight + Style.space(10)

        Rectangle {
          anchors.fill: parent
          radius: Math.min(2, Style.cornerRadius)
          color: histRow.isCopied
            ? root.alpha(root.accent, 0.14)
            : (histMouse.containsMouse ? root.alpha(root.foreground, 0.08) : root.alpha(root.foreground, 0.03))
          border.width: 1
          border.color: histRow.isCopied
            ? root.alpha(root.accent, 0.40)
            : root.alpha(root.foreground, 0.08)
        }

        RowLayout {
          id: histContent
          anchors.left: parent.left
          anchors.right: parent.right
          anchors.verticalCenter: parent.verticalCenter
          anchors.leftMargin: Style.space(8)
          anchors.rightMargin: Style.space(8)
          spacing: Style.space(6)

          Column {
            Layout.fillWidth: true
            spacing: Style.space(2)

            Text {
              width: parent.width
              textFormat: Text.PlainText
              text: Helpers.singleLinePreview(histRow.modelData.content, 110)
              color: root.foreground
              font.family: root.fontFamily
              font.pixelSize: Style.font.caption
              elide: Text.ElideRight
            }

            Text {
              width: parent.width
              textFormat: Text.PlainText
              text: {
                var parts = []
                if (histRow.modelData.device) parts.push(String(histRow.modelData.device))
                var rel = Helpers.formatIsoRelative(histRow.modelData.createdAt, Date.now(), root.strings)
                if (rel) parts.push(rel)
                return parts.join(" · ")
              }
              color: root.dim
              font.family: root.fontFamily
              font.pixelSize: Math.max(9, Style.font.caption - 2)
              elide: Text.ElideRight
            }
          }

          Text {
            visible: histRow.isCopied
            textFormat: Text.PlainText
            text: root.t("action.copied")
            color: root.accent
            font.family: root.fontFamily
            font.pixelSize: Math.max(9, Style.font.caption - 2)
            font.bold: true
          }

          SvgIcon {
            visible: !histRow.isCopied && histMouse.containsMouse
            name: "copy"
            size: Style.space(11)
            color: root.dim
          }
        }

        HotkeyBadge {
          label: histRow.index < 3 ? String(histRow.index + 1) : ""
          shown: root.showHints && histRow.index < 3
          mode: "row"
          accent: root.accent
          fontFamily: root.fontFamily
        }

        MouseArea {
          id: histMouse
          anchors.fill: parent
          hoverEnabled: true
          cursorShape: Qt.PointingHandCursor
          onClicked: {
            if (daemon && histRow.modelData.content) {
              daemon.copyText(histRow.modelData.content)
              root.flashCopied(histRow.modelData.id)
            }
          }
        }
      }
    }
  }

  // ---------- Footer: Hotkey Tip Bar + ? Trigger ----------
  RowLayout {
    width: parent.width
    spacing: Style.space(6)

    HotkeyTipBar {
      Layout.fillWidth: true
      shown: root.showHints
      leftItems: [
        { key: "v", text: root.t("hint.voice") },
        { key: "q", text: root.t("hint.pair") },
        { key: "s", text: root.t("hint.settings") },
        { key: "1-3", text: root.t("hint.copy") }
      ]
      hideLabel: root.t("hint.hide")
      foreground: root.foreground
      accent: root.accent
      dim: root.dim
      fontFamily: root.fontFamily
    }

    Item { Layout.fillWidth: !root.showHints }

    HelpTrigger {
      active: root.showHints
      foreground: root.foreground
      accent: root.accent
      dim: root.dim
      onToggled: root.toggleHints()
    }
  }
}
