import QtQuick
import QtQuick.Layouts
import qs.Commons
import qs.Commons as Commons
import qs.Ui

// Flat left-accent warning banner shown when UFW or firewalld likely blocks the LAN port.
Item {
  id: root

  property var daemon: null
  property var strings: null
  property bool dismissible: false
  property color foreground: Commons.Color.foreground
  property color accent: Commons.Color.accent
  property color urgent: Commons.Color.urgent
  property color dim: Qt.darker(foreground, 1.45)
  property string fontFamily: Style.font.family

  property bool copied: false

  implicitHeight: fwCol.implicitHeight + Style.space(12)

  function t(key) {
    return strings ? strings.t(key) : key
  }

  Timer {
    id: copiedTimer
    interval: 1500
    repeat: false
    onTriggered: root.copied = false
  }

  Rectangle {
    anchors.fill: parent
    radius: Math.min(2, Style.cornerRadius)
    color: Qt.rgba(root.urgent.r, root.urgent.g, root.urgent.b, 0.08)
  }

  Rectangle {
    anchors.top: parent.top
    anchors.bottom: parent.bottom
    anchors.left: parent.left
    width: 2
    color: root.urgent
  }

  Column {
    id: fwCol
    anchors.left: parent.left
    anchors.right: parent.right
    anchors.verticalCenter: parent.verticalCenter
    anchors.leftMargin: Style.space(10)
    anchors.rightMargin: Style.space(8)
    spacing: Style.space(5)

    RowLayout {
      width: parent.width
      spacing: Style.space(6)

      Text {
        Layout.fillWidth: true
        textFormat: Text.PlainText
        text: root.t("firewall.title")
        color: root.urgent
        font.family: root.fontFamily
        font.pixelSize: Style.font.caption
        font.bold: true
        elide: Text.ElideRight
      }

      IconButton {
        visible: root.dismissible
        iconName: "x"
        iconSize: Style.space(11)
        foreground: root.dim
        accent: root.urgent
        horizontalPadding: Style.space(4)
        verticalPadding: Style.space(2)
        onClicked: if (daemon) daemon.dismissFirewallWarning()
      }
    }

    Text {
      width: parent.width
      textFormat: Text.PlainText
      text: strings
        ? strings.t("firewall.body", "Firewall (%1) is enabled and TCP port %2 is not allowed, so phones on your LAN cannot reach this PC.")
            .arg(daemon && daemon.firewallFrontend ? daemon.firewallFrontend.toUpperCase() : "UFW")
            .arg(daemon ? daemon.firewallBlockedPort : 7654)
        : ("Firewall is blocking TCP port " + (daemon ? daemon.firewallBlockedPort : 7654) + ".")
      color: root.dim
      font.family: root.fontFamily
      font.pixelSize: Math.max(10, Style.font.caption - 1)
      wrapMode: Text.WordWrap
    }

    Text {
      visible: daemon !== null && daemon.firewallError !== ""
      width: parent.width
      textFormat: Text.PlainText
      text: daemon ? daemon.firewallError : ""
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
        text: (daemon && daemon.firewallBusy) ? root.t("firewall.allowing") : root.t("firewall.allowPort")
        bordered: true
        selected: true
        foreground: root.foreground
        accent: root.accent
        fontFamily: root.fontFamily
        fontSize: Math.max(10, Style.font.caption - 1)
        horizontalPadding: Style.space(6)
        verticalPadding: Style.space(3)
        opacity: (daemon && daemon.firewallBusy) ? 0.55 : 1.0
        onClicked: if (daemon) daemon.allowFirewallPort()
      }

      Button {
        Layout.fillWidth: true
        text: root.copied ? root.t("action.copied") : root.t("firewall.copyCommand")
        bordered: true
        foreground: root.foreground
        accent: root.accent
        fontFamily: root.fontFamily
        fontSize: Math.max(10, Style.font.caption - 1)
        horizontalPadding: Style.space(6)
        verticalPadding: Style.space(3)
        onClicked: {
          if (daemon && daemon.firewallCommand) {
            daemon.copyText(daemon.firewallCommand)
            root.copied = true
            copiedTimer.restart()
          }
        }
      }
    }
  }
}
