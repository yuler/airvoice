import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import Quickshell
import qs.Commons
import qs.Commons as Commons
import qs.Ui
import "Helpers.js" as Helpers

Panel {
  id: root
  moduleName: "airvoice"
  ipcTarget: "airvoice"
  manageIpc: false

  property var anchorItem: null
  property var hostWidget: null
  property var daemon: null
  property var strings: null

  // Active sub-screen: "main" | "pair" | "settings" | "stats"
  property string screen: "main"
  property string settingsTab: "general"
  property bool showHints: false

  readonly property var barIdentity: hostWidget || root
  readonly property color foreground: bar ? bar.foreground : Commons.Color.foreground
  readonly property color accent: Commons.Color.accent
  readonly property color urgent: bar ? bar.urgent : Commons.Color.urgent
  readonly property color dim: Qt.darker(foreground, 1.45)
  readonly property string fontFamily: bar ? bar.fontFamily : Style.font.family

  readonly property bool daemonReady: daemon !== null && daemon.daemonConnected
  readonly property bool anyInputFocused: settingsView.visible && settingsView.inputFocused

  function alpha(c, a) {
    return Qt.rgba(c.r, c.g, c.b, a)
  }

  function t(key) {
    return strings ? strings.t(key) : key
  }

  function open() {
    root.controller.show()
  }

  function close() {
    root.controller.hide()
  }

  function toggle() {
    if (root.opened) root.close()
    else root.open()
  }

  function openSettings(tab) {
    root.settingsTab = tab || "general"
    root.screen = "settings"
    if (daemon) {
      daemon.configError = ""
      daemon.configSavedNotice = ""
      daemon.relayTestMessage = ""
      daemon.refreshSystemdStatus()
      daemon.refresh()
    }
  }

  function openPair() {
    root.screen = "pair"
    if (daemon) daemon.refreshPairing()
  }

  function openStats() {
    root.screen = "stats"
    if (daemon) daemon.refreshStats()
  }

  // The history window lives on the bar widget so it outlives the panel.
  function openHistory() {
    if (root.hostWidget && typeof root.hostWidget.openHistory === "function") {
      root.close()
      root.hostWidget.openHistory()
    }
  }

  function switchPanel(direction) {
    if (root.bar && typeof root.bar.switchPanelFrom === "function")
      return root.bar.switchPanelFrom(root.barIdentity, direction)
    return false
  }

  onOpenedChanged: {
    if (root.opened) {
      if (daemon) {
        daemon.voiceTriggerError = ""
        daemon.refresh()
        daemon.refreshPairing()
        daemon.refreshDevInfo()
        if (root.screen === "settings") daemon.refreshSystemdStatus()
      }
    } else {
      root.screen = "main"
    }
  }

  readonly property var badgeInfo: {
    if (!daemon || !daemon.daemonConnected) {
      return { label: root.t("status.offline"), tone: "muted" }
    }
    return Helpers.statusBadgeInfo(daemon.status, strings || { t: function(k) { return k } })
  }

  function _handleKey(event) {
    if (root.anyInputFocused) {
      if (event.key === Qt.Key_Escape) {
        keyCatcher.forceActiveFocus()
        event.accepted = true
      }
      return
    }

    var text = String(event.text || "")
    var shift = (event.modifiers & Qt.ShiftModifier) !== 0

    if (event.key === Qt.Key_Tab || event.key === Qt.Key_Backtab) {
      root.switchPanel(shift || event.key === Qt.Key_Backtab ? -1 : 1)
      event.accepted = true
      return
    }

    if (text === "?") {
      root.showHints = !root.showHints
      event.accepted = true
      return
    }

    if (event.key === Qt.Key_Escape) {
      if (root.screen === "settings") {
        if (!settingsView.handleEscape()) root.screen = "main"
      } else if (root.screen === "pair") {
        if (!pairView.handleEscape()) root.screen = "main"
      } else if (root.screen === "stats") {
        if (!statsView.handleEscape()) root.screen = "main"
      } else if (root.screen === "main") {
        if (!mainView.handleEscape()) root.close()
      } else {
        root.screen = "main"
      }
      event.accepted = true
      return
    }

    if (root.screen === "settings") {
      if (settingsView.handleKey(event)) event.accepted = true
      return
    }
    if (root.screen === "pair") {
      if (pairView.handleKey(event)) event.accepted = true
      return
    }
    if (root.screen === "stats") {
      if (statsView.handleKey(event)) event.accepted = true
      return
    }

    if (text === "s") {
      root.openSettings("general")
      event.accepted = true
      return
    }

    if (!root.daemonReady) return

    if (text === "a") {
      root.openStats()
      event.accepted = true
      return
    }
    if (text === "q") {
      root.openPair()
      event.accepted = true
      return
    }
    if (text === "h") {
      root.openHistory()
      event.accepted = true
      return
    }
    if (text === "v" || event.key === Qt.Key_Space) {
      if (daemon.connected) daemon.triggerVoice("toggle")
      event.accepted = true
      return
    }
    if (text >= "1" && text <= "5") {
      var idx = parseInt(text, 10) - 1
      var items = Array.isArray(daemon.history) ? daemon.history : []
      if (idx >= 0 && idx < items.length && items[idx]) {
        daemon.copyText(items[idx].content)
        mainView.flashCopied(items[idx].id)
      }
      event.accepted = true
      return
    }
  }

  KeyboardPanel {
    id: panel
    anchorItem: root.anchorItem
    owner: root.barIdentity
    bar: root.bar
    open: root.opened
    focusTarget: keyCatcher
    contentWidth: panel.fittedContentWidth(Style.space(368))
    contentHeight: panel.fittedContentHeight(contentCol.implicitHeight, Style.space(620))

    Item {
      id: keyCatcher
      anchors.fill: parent
      focus: true
      Keys.priority: Keys.BeforeItem
      Keys.onPressed: function(event) { root._handleKey(event) }

      Flickable {
        id: flickable
        anchors.fill: parent
        contentWidth: width
        contentHeight: contentCol.implicitHeight
        clip: true
        boundsBehavior: Flickable.StopAtBounds
        ScrollBar.vertical: ScrollBar { policy: ScrollBar.AsNeeded }

        // Inset so corner hotkey badges, which overhang their buttons, are not
        // clipped by the Flickable.
        Column {
          id: contentCol
          x: Style.space(5)
          width: flickable.width - Style.space(10)
          topPadding: Style.space(6)
          spacing: Style.space(8)

          // ---------- Flat Main Header ----------
          RowLayout {
            visible: root.screen === "main"
            width: parent.width
            spacing: Style.space(6)

            Rectangle {
              width: Style.space(6)
              height: Style.space(6)
              radius: width / 2
              color: !root.daemonReady
                ? root.dim
                : (daemon.hasError
                  ? root.urgent
                  : ((daemon.connected || daemon.voiceListening) ? root.accent : root.dim))
            }

            Text {
              textFormat: Text.PlainText
              text: "Airvoice"
              color: root.foreground
              font.family: root.fontFamily
              font.pixelSize: Style.font.body
              font.bold: true
            }

            Text {
              textFormat: Text.PlainText
              text: "· " + root.badgeInfo.label
              color: (daemon && daemon.hasError)
                ? root.urgent
                : ((daemon && daemon.voiceListening) ? root.accent : root.dim)
              font.family: root.fontFamily
              font.pixelSize: Style.font.caption
              elide: Text.ElideRight
              Layout.fillWidth: true
            }

            // Usage Stats flat icon button
            Item {
              visible: root.daemonReady
              implicitWidth: Style.space(24)
              implicitHeight: Style.space(24)

              Rectangle {
                anchors.fill: parent
                radius: Math.min(2, Style.cornerRadius)
                color: statsMouse.containsMouse ? root.alpha(root.foreground, 0.08) : "transparent"
              }

              SvgIcon {
                anchors.centerIn: parent
                name: "bar-chart"
                size: Style.space(12)
                color: root.foreground
              }

              HotkeyBadge {
                label: "a"
                shown: root.showHints
                mode: "corner"
                accent: root.accent
                fontFamily: root.fontFamily
              }

              MouseArea {
                id: statsMouse
                anchors.fill: parent
                hoverEnabled: true
                cursorShape: Qt.PointingHandCursor
                onClicked: root.openStats()
              }
            }

            // Pair QR flat icon button
            Item {
              visible: root.daemonReady
              implicitWidth: Style.space(24)
              implicitHeight: Style.space(24)

              Rectangle {
                anchors.fill: parent
                radius: Math.min(2, Style.cornerRadius)
                color: qrMouse.containsMouse ? root.alpha(root.foreground, 0.08) : "transparent"
              }

              SvgIcon {
                anchors.centerIn: parent
                name: "qrcode"
                size: Style.space(12)
                color: root.foreground
              }

              HotkeyBadge {
                label: "q"
                shown: root.showHints
                mode: "corner"
                accent: root.accent
                fontFamily: root.fontFamily
              }

              MouseArea {
                id: qrMouse
                anchors.fill: parent
                hoverEnabled: true
                cursorShape: Qt.PointingHandCursor
                onClicked: root.openPair()
              }
            }

            // Settings flat icon button
            Item {
              implicitWidth: Style.space(24)
              implicitHeight: Style.space(24)

              Rectangle {
                anchors.fill: parent
                radius: Math.min(2, Style.cornerRadius)
                color: settingsMouse.containsMouse ? root.alpha(root.foreground, 0.08) : "transparent"
              }

              SvgIcon {
                anchors.centerIn: parent
                name: "settings"
                size: Style.space(12)
                color: root.foreground
              }

              HotkeyBadge {
                label: "s"
                shown: root.showHints
                mode: "corner"
                accent: root.accent
                fontFamily: root.fontFamily
              }

              MouseArea {
                id: settingsMouse
                anchors.fill: parent
                hoverEnabled: true
                cursorShape: Qt.PointingHandCursor
                onClicked: root.openSettings("general")
              }
            }
          }

          PanelSeparator {
            visible: root.screen === "main"
            width: parent.width
            foreground: root.foreground
          }

          // ---------- Body Router ----------
          SettingsView {
            id: settingsView
            visible: root.screen === "settings"
            width: parent.width
            daemon: root.daemon
            strings: root.strings
            activeTab: root.settingsTab
            showHints: root.showHints
            foreground: root.foreground
            accent: root.accent
            urgent: root.urgent
            dim: root.dim
            fontFamily: root.fontFamily
            onTabSelected: function(tab) { root.settingsTab = tab }
            onBackRequested: root.screen = "main"
            onToggleHints: root.showHints = !root.showHints
          }

          // Daemon offline
          Column {
            visible: root.screen === "main" && !root.daemonReady
            width: parent.width
            spacing: Style.space(10)

            Text {
              width: parent.width
              textFormat: Text.PlainText
              text: root.t("disconnected.body")
              color: root.dim
              font.family: root.fontFamily
              font.pixelSize: Style.font.body
              wrapMode: Text.WordWrap
            }

            Button {
              width: parent.width
              text: root.t("action.startDaemon")
              bordered: true
              selected: true
              foreground: root.foreground
              accent: root.accent
              fontFamily: root.fontFamily
              onClicked: if (daemon) daemon.startDaemon()
            }
          }

          // Smart Main screen (inline QR when disconnected; devices + voice trigger + history when connected)
          MainView {
            id: mainView
            visible: root.daemonReady && root.screen === "main"
            width: parent.width
            daemon: root.daemon
            strings: root.strings
            showHints: root.showHints
            foreground: root.foreground
            accent: root.accent
            urgent: root.urgent
            dim: root.dim
            fontFamily: root.fontFamily
            onOpenPair: root.openPair()
            onOpenHistory: root.openHistory()
            onOpenSettings: function(tab) { root.openSettings(tab) }
            onToggleHints: root.showHints = !root.showHints
          }

          // Dedicated Pair QR screen
          PairView {
            id: pairView
            visible: root.daemonReady && root.screen === "pair"
            width: parent.width
            daemon: root.daemon
            strings: root.strings
            showHints: root.showHints
            foreground: root.foreground
            accent: root.accent
            urgent: root.urgent
            dim: root.dim
            fontFamily: root.fontFamily
            onBackRequested: root.screen = "main"
            onToggleHints: root.showHints = !root.showHints
          }

          // Dedicated Usage Stats screen
          StatsView {
            id: statsView
            visible: root.daemonReady && root.screen === "stats"
            width: parent.width
            daemon: root.daemon
            strings: root.strings
            showHints: root.showHints
            foreground: root.foreground
            accent: root.accent
            urgent: root.urgent
            dim: root.dim
            fontFamily: root.fontFamily
            onBackRequested: root.screen = "main"
            onToggleHints: root.showHints = !root.showHints
          }
        }
      }
    }
  }
}
