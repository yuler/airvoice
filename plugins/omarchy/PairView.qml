import QtQuick
import QtQuick.Layouts
import qs.Commons
import qs.Commons as Commons
import qs.Ui
import "Helpers.js" as Helpers

// Dedicated Pair QR sub-screen: large QR, LAN/Relay info, Copy Link, and confirmed Rotate Token.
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

  property bool copied: false
  property bool confirmingRotate: false

  signal backRequested()
  signal toggleHints()

  spacing: Style.space(8)

  function t(key) {
    return strings ? strings.t(key) : key
  }

  function alpha(c, a) {
    return Qt.rgba(c.r, c.g, c.b, a)
  }

  function copyLink() {
    if (!daemon || !daemon.pairing || !daemon.pairing.pairing_uri) return
    daemon.copyText(daemon.pairing.pairing_uri)
    root.copied = true
    copiedTimer.restart()
  }

  function handleEscape() {
    if (root.confirmingRotate) {
      root.confirmingRotate = false
      return true
    }
    return false
  }

  function handleKey(event) {
    var text = String(event.text || "")
    if (root.confirmingRotate) {
      if (event.key === Qt.Key_Return || event.key === Qt.Key_Enter) {
        root.confirmingRotate = false
        if (daemon) daemon.rotateToken()
        return true
      }
      return false
    }
    if (text === "c") {
      root.copyLink()
      return true
    }
    if (text === "r") {
      root.confirmingRotate = true
      return true
    }
    return false
  }

  onVisibleChanged: {
    if (visible) {
      root.confirmingRotate = false
      if (daemon) daemon.refreshPairing()
    }
  }

  Timer {
    id: copiedTimer
    interval: 1500
    repeat: false
    onTriggered: root.copied = false
  }

  readonly property string qrPayload: (daemon && daemon.pairing && daemon.pairing.qr_payload) ? String(daemon.pairing.qr_payload) : ""
  readonly property string pairingUri: (daemon && daemon.pairing && daemon.pairing.pairing_uri) ? String(daemon.pairing.pairing_uri) : ""

  // ---------- Back Header ----------
  RowLayout {
    width: parent.width
    spacing: Style.space(6)

    Item {
      implicitWidth: backRow.implicitWidth + Style.space(6)
      implicitHeight: Style.space(24)

      Rectangle {
        anchors.fill: parent
        radius: Math.min(2, Style.cornerRadius)
        color: backMouse.containsMouse ? root.alpha(root.foreground, 0.08) : "transparent"
      }

      Row {
        id: backRow
        anchors.verticalCenter: parent.verticalCenter
        anchors.left: parent.left
        anchors.leftMargin: Style.space(2)
        spacing: Style.space(6)

        SvgIcon {
          anchors.verticalCenter: parent.verticalCenter
          name: "arrow-left"
          size: Style.space(12)
          color: backMouse.containsMouse ? root.foreground : root.dim
        }

        Text {
          anchors.verticalCenter: parent.verticalCenter
          textFormat: Text.PlainText
          text: root.t("pair.title")
          color: root.foreground
          font.family: root.fontFamily
          font.pixelSize: Style.font.body
          font.bold: true
        }
      }

      HotkeyBadge {
        label: "Esc"
        shown: root.showHints
        mode: "corner"
        accent: root.accent
        fontFamily: root.fontFamily
      }

      MouseArea {
        id: backMouse
        anchors.fill: parent
        hoverEnabled: true
        cursorShape: Qt.PointingHandCursor
        onClicked: root.backRequested()
      }
    }

    Item { Layout.fillWidth: true }
  }

  PanelSeparator {
    width: parent.width
    foreground: root.foreground
  }

  // ---------- QR Code ----------
  Item {
    width: parent.width
    height: qrView.visible ? (qrView.height + Style.space(6)) : Style.space(28)

    QRCodeView {
      id: qrView
      anchors.centerIn: parent
      value: root.qrPayload
      qrSize: Style.space(196)
    }

    Text {
      visible: !qrView.visible
      anchors.centerIn: parent
      textFormat: Text.PlainText
      text: root.t("pair.loading")
      color: root.dim
      font.family: root.fontFamily
      font.pixelSize: Style.font.caption
    }
  }

  // ---------- Endpoint Info ----------
  Column {
    width: parent.width
    spacing: Style.space(2)

    Text {
      visible: Boolean(daemon && daemon.pairing && daemon.pairing.lan_ws)
      width: parent.width
      textFormat: Text.PlainText
      text: "LAN: " + (daemon && daemon.pairing ? String(daemon.pairing.lan_ws || "") : "")
      color: root.dim
      font.family: root.fontFamily
      font.pixelSize: Math.max(10, Style.font.caption - 1)
      elide: Text.ElideMiddle
    }

    Text {
      visible: Boolean(daemon && daemon.pairing && daemon.pairing.relay_url)
      width: parent.width
      textFormat: Text.PlainText
      text: "Relay: " + (daemon && daemon.pairing ? String(daemon.pairing.relay_url || "") : "")
      color: root.dim
      font.family: root.fontFamily
      font.pixelSize: Math.max(10, Style.font.caption - 1)
      elide: Text.ElideMiddle
    }

    Text {
      visible: root.pairingUri !== ""
      width: parent.width
      textFormat: Text.PlainText
      text: Helpers.maskPairingLink(root.pairingUri)
      color: root.dim
      opacity: 0.72
      font.family: root.fontFamily
      font.pixelSize: Math.max(9, Style.font.caption - 2)
      elide: Text.ElideMiddle
    }
  }

  // ---------- Actions: Copy Link + Rotate Credentials ----------
  RowLayout {
    width: parent.width
    spacing: Style.space(6)

    Item {
      Layout.fillWidth: true
      implicitHeight: copyBtn.implicitHeight

      IconButton {
        id: copyBtn
        width: parent.width
        iconName: root.copied ? "check" : "copy"
        text: root.copied ? root.t("action.copied") : root.t("action.copyLink")
        bordered: true
        selected: root.copied
        foreground: root.foreground
        accent: root.accent
        fontFamily: root.fontFamily
        fontSize: Style.font.caption
        onClicked: root.copyLink()
      }

      HotkeyBadge {
        label: "c"
        shown: root.showHints
        mode: "corner"
        accent: root.accent
        fontFamily: root.fontFamily
      }
    }

    Item {
      visible: !root.confirmingRotate
      Layout.fillWidth: true
      implicitHeight: rotateBtn.implicitHeight

      IconButton {
        id: rotateBtn
        width: parent.width
        iconName: "refresh"
        text: root.t("pair.rotateToken")
        bordered: true
        foreground: root.foreground
        accent: root.urgent
        fontFamily: root.fontFamily
        fontSize: Style.font.caption
        onClicked: root.confirmingRotate = true
      }

      HotkeyBadge {
        label: "r"
        shown: root.showHints
        mode: "corner"
        accent: root.accent
        fontFamily: root.fontFamily
      }
    }
  }

  // 2-step confirmation for rotating credentials
  Column {
    visible: root.confirmingRotate
    width: parent.width
    spacing: Style.space(6)

    Text {
      width: parent.width
      textFormat: Text.PlainText
      text: root.t("pair.rotateConfirmBody")
      color: root.urgent
      font.family: root.fontFamily
      font.pixelSize: Math.max(10, Style.font.caption - 1)
      wrapMode: Text.WordWrap
    }

    RowLayout {
      width: parent.width
      spacing: Style.space(6)

      Button {
        Layout.fillWidth: true
        text: root.t("pair.rotateConfirmBtn")
        bordered: true
        foreground: root.urgent
        accent: root.urgent
        fontFamily: root.fontFamily
        fontSize: Style.font.caption
        onClicked: {
          root.confirmingRotate = false
          if (daemon) daemon.rotateToken()
        }
      }

      Button {
        Layout.fillWidth: true
        text: root.t("action.cancel")
        bordered: true
        foreground: root.dim
        accent: root.accent
        fontFamily: root.fontFamily
        fontSize: Style.font.caption
        onClicked: root.confirmingRotate = false
      }
    }
  }

  // ---------- Footer ----------
  RowLayout {
    width: parent.width
    spacing: Style.space(6)

    HotkeyTipBar {
      Layout.fillWidth: true
      shown: root.showHints
      leftItems: [
        { key: "c", text: root.t("hint.copy") },
        { key: "r", text: root.t("hint.rotate") },
        { key: "Esc", text: root.t("hint.back") }
      ]
      hideLabel: root.t("hint.hide")
      foreground: root.foreground
      accent: root.accent
      dim: root.dim
      fontFamily: root.fontFamily
    }

    // Version / DEV badge; the hotkey tip bar takes its place while ? is on.
    BuildVersionBadge {
      visible: !root.showHints && hasLabel
      daemon: root.daemon
      strings: root.strings
      foreground: root.foreground
      accent: root.accent
      urgent: root.urgent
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
