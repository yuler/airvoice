import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import Quickshell
import Quickshell.Io
import qs.Commons
import qs.Commons as Commons
import qs.Ui

// Floating window with the full received-text history (up to 100 entries):
// server-side search, click to copy, per-row delete, and confirmed clear.
// Lives on the bar widget so it stays open after the panel closes.
FloatingWindow {
  id: root

  property var daemon: null
  property var strings: null

  property var items: []
  property bool loading: false
  property bool confirmingClear: false
  property string copiedItemId: ""

  readonly property color foreground: Commons.Color.popups.text
  readonly property color accent: Commons.Color.accent
  readonly property color urgent: Commons.Color.urgent
  readonly property color dim: Qt.darker(foreground, 1.45)
  readonly property string fontFamily: Style.font.family
  readonly property string query: searchField.text.trim()

  title: "Airvoice · " + t("history.title")
  color: Commons.Color.popups.background
  implicitWidth: 520
  implicitHeight: 640
  minimumSize: Qt.size(360, 360)
  visible: false

  function t(key) {
    return strings ? strings.t(key) : key
  }

  function alpha(c, a) {
    return Qt.rgba(c.r, c.g, c.b, a)
  }

  function open() {
    root.confirmingClear = false
    root.visible = true
    root.reload()
    Qt.callLater(function() { searchField.forceActiveFocus() })
  }

  function reload() {
    if (!root.visible || !daemon) return
    root.loading = true
    daemon.fetchHistory(root.query, function(ok, list) {
      root.loading = false
      root.items = ok ? list : []
    })
  }

  // Hyprland tiles plain toplevels; float, size, and center this one on show.
  Process {
    id: floatProc
    command: ["sh", "-c",
      "command -v hyprctl >/dev/null || exit 0; " +
      "w='title:^Airvoice · .*$'; " +
      "hyprctl dispatch \"hl.dsp.window.float({ action = \\\"on\\\", window = \\\"$w\\\" })\" >/dev/null; " +
      "hyprctl dispatch \"hl.dsp.window.resize({ x = 520, y = 640, window = \\\"$w\\\" })\" >/dev/null; " +
      "hyprctl dispatch \"hl.dsp.window.center({ window = \\\"$w\\\" })\" >/dev/null"]
    running: false
  }

  Timer {
    id: floatTimer
    interval: 120
    repeat: false
    onTriggered: floatProc.running = true
  }

  onVisibleChanged: if (visible) floatTimer.restart()

  Timer {
    id: searchDebounce
    interval: 250
    repeat: false
    onTriggered: root.reload()
  }

  Timer {
    id: copiedTimer
    interval: 1200
    repeat: false
    onTriggered: root.copiedItemId = ""
  }

  // daemon.history is reassigned on every snapshot, delete, and clear, so
  // following it keeps the window in sync with the store.
  Connections {
    target: root.daemon
    function onHistoryChanged() { root.reload() }
  }

  Shortcut {
    sequence: "Escape"
    onActivated: {
      if (root.confirmingClear) root.confirmingClear = false
      else root.visible = false
    }
  }

  ColumnLayout {
    anchors.fill: parent
    anchors.margins: Style.space(14)
    spacing: Style.space(10)

    RowLayout {
      Layout.fillWidth: true
      spacing: Style.space(6)

      Text {
        Layout.fillWidth: true
        textFormat: Text.PlainText
        text: root.t("history.title") + (root.daemon && root.daemon.historyTotal > 0 ? " (" + root.daemon.historyTotal + ")" : "")
        color: root.foreground
        font.family: root.fontFamily
        font.pixelSize: Style.font.body
        font.bold: true
      }

      IconButton {
        visible: !root.confirmingClear && root.items.length > 0 && root.query === ""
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
          if (root.daemon) root.daemon.clearHistory()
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

    TextField {
      id: searchField
      Layout.fillWidth: true
      placeholderText: root.t("history.searchPlaceholder")
      color: root.foreground
      placeholderTextColor: root.dim
      font.family: root.fontFamily
      font.pixelSize: Style.font.caption
      leftPadding: Style.space(26)
      background: Rectangle {
        radius: Math.min(2, Style.cornerRadius)
        color: root.alpha(root.foreground, 0.05)
        border.width: 1
        border.color: searchField.activeFocus ? root.accent : root.alpha(root.foreground, 0.16)

        SvgIcon {
          anchors.left: parent.left
          anchors.leftMargin: Style.space(8)
          anchors.verticalCenter: parent.verticalCenter
          name: "search"
          size: Style.space(12)
          color: root.dim
        }
      }
      onTextChanged: searchDebounce.restart()
    }

    Text {
      visible: root.items.length === 0 && !root.loading
      Layout.fillWidth: true
      textFormat: Text.PlainText
      text: root.query !== "" ? root.t("history.noMatches") : root.t("main.emptyHistory")
      color: root.dim
      font.family: root.fontFamily
      font.pixelSize: Style.font.caption
    }

    ListView {
      id: list
      Layout.fillWidth: true
      Layout.fillHeight: true
      clip: true
      spacing: Style.space(4)
      model: root.items
      boundsBehavior: Flickable.StopAtBounds
      ScrollBar.vertical: ScrollBar { policy: ScrollBar.AsNeeded }

      delegate: HistoryRow {
        required property var modelData

        width: ListView.view.width
        entry: modelData
        strings: root.strings
        copied: String(modelData.id) === root.copiedItemId
        deletable: true
        previewChars: 200
        foreground: root.foreground
        accent: root.accent
        urgent: root.urgent
        dim: root.dim
        fontFamily: root.fontFamily
        onCopyRequested: {
          if (root.daemon && modelData.content) {
            root.daemon.copyText(modelData.content)
            root.copiedItemId = String(modelData.id)
            copiedTimer.restart()
          }
        }
        onDeleteRequested: if (root.daemon) root.daemon.deleteHistoryItem(modelData.id)
      }
    }
  }
}
