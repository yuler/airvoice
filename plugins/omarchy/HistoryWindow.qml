import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import Quickshell
import Quickshell.Wayland
import qs.Commons
import qs.Commons as Commons
import qs.Ui

// Centered overlay with the full received-text history (up to 100 entries),
// styled like the Omarchy clipboard picker. Keyboard-first: ↑/↓ (j/k) select,
// Enter copies and closes, d/Delete deletes, / focuses search, Esc clears the
// search or closes. Lives on the bar widget so it stays open after the panel
// closes.
OverlayWindow {
  id: root

  property var daemon: null
  property var strings: null

  property var items: []
  property bool loading: false
  property bool confirmingClear: false
  property int selectedIndex: 0

  readonly property color background: Commons.Color.menu.background
  readonly property color foreground: Commons.Color.menu.text
  readonly property color scrim: Commons.Color.menu.scrim
  readonly property var borderSpec: Border.surfaceSpec("menu", "border", Commons.Color.menu.border, Math.max(1, Style.space(2)))
  readonly property color accent: Commons.Color.accent
  readonly property color urgent: Commons.Color.urgent
  readonly property color dim: Qt.darker(foreground, 1.45)
  readonly property string fontFamily: Style.font.family
  readonly property string query: searchField.text.trim()
  readonly property bool searching: searchField.activeFocus

  WlrLayershell.namespace: "airvoice-history"

  function t(key) {
    return strings ? strings.t(key) : key
  }

  function alpha(c, a) {
    return Qt.rgba(c.r, c.g, c.b, a)
  }

  function openWindow() {
    root.confirmingClear = false
    root.selectedIndex = 0
    searchField.text = ""
    root.shown = true
    root.reload()
    Qt.callLater(function() { keyCatcher.forceActiveFocus() })
  }

  function closeWindow() {
    root.shown = false
    root.confirmingClear = false
  }

  function reload() {
    if (!root.shown || !daemon) return
    root.loading = true
    daemon.fetchHistory(root.query, function(ok, list) {
      root.loading = false
      root.items = ok ? list : []
      root.select(0)
    })
  }

  // Move the cursor by delta and keep it on screen.
  function select(delta) {
    var n = root.items.length
    root.selectedIndex = n === 0 ? 0 : Math.max(0, Math.min(n - 1, root.selectedIndex + delta))
    if (n > 0) list.positionViewAtIndex(root.selectedIndex, ListView.Contain)
  }

  function selectAbsolute(index) {
    root.selectedIndex = 0
    root.select(index)
  }

  function copyAt(index) {
    var item = root.items[index]
    if (!item || !item.content || !root.daemon) return
    root.daemon.copyText(item.content)
    root.closeWindow()
  }

  function deleteAt(index) {
    var item = root.items[index]
    if (item && root.daemon) root.daemon.deleteHistoryItem(item.id)
  }

  function leaveSearch() {
    searchField.text = ""
    keyCatcher.forceActiveFocus()
  }

  // Keys shared by list and search mode. Returns true when handled.
  function handleNavKey(event) {
    switch (event.key) {
    case Qt.Key_Up: root.select(-1); return true
    case Qt.Key_Down: root.select(1); return true
    case Qt.Key_PageUp: root.select(-6); return true
    case Qt.Key_PageDown: root.select(6); return true
    case Qt.Key_Return:
    case Qt.Key_Enter: root.copyAt(root.selectedIndex); return true
    }
    return false
  }

  Timer {
    id: searchDebounce
    interval: 250
    repeat: false
    onTriggered: root.reload()
  }

  // daemon.history is reassigned on every snapshot, delete, and clear, so
  // following it keeps the window in sync with the store.
  Connections {
    target: root.daemon
    function onHistoryChanged() { root.reload() }
  }

  Rectangle {
    anchors.fill: parent
    color: root.scrim
  }

  MouseArea {
    anchors.fill: parent
    onClicked: root.closeWindow()
  }

  BorderSurface {
    width: Math.min(Style.space(560), root.width - Style.gapsOut * 2)
    height: Math.min(Style.space(640), root.height - Style.gapsOut * 2)
    radius: Style.cornerRadius
    anchors.centerIn: parent
    color: root.background
    borderSpec: root.borderSpec

    MouseArea { anchors.fill: parent; onClicked: keyCatcher.forceActiveFocus() }

    Item {
      id: keyCatcher
      anchors.fill: parent
      focus: true

      Keys.onPressed: function(event) {
        if (root.handleNavKey(event)) {
          event.accepted = true
          return
        }
        if (event.key === Qt.Key_Escape) {
          if (root.confirmingClear) root.confirmingClear = false
          else root.closeWindow()
        } else if (event.text === "k") {
          root.select(-1)
        } else if (event.text === "j") {
          root.select(1)
        } else if (event.key === Qt.Key_Home) {
          root.selectAbsolute(0)
        } else if (event.key === Qt.Key_End) {
          root.selectAbsolute(root.items.length - 1)
        } else if (event.text === "d" || event.key === Qt.Key_Delete) {
          root.deleteAt(root.selectedIndex)
        } else if (event.text === "/") {
          searchField.forceActiveFocus()
        } else {
          return
        }
        event.accepted = true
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
        placeholderText: root.t("history.searchPlaceholder") + "  /"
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
        onTextChanged: {
          root.selectedIndex = 0
          searchDebounce.restart()
        }

        // Search mode: typing filters; Esc cancels the search.
        Keys.onPressed: function(event) {
          if (event.key === Qt.Key_Escape) {
            root.leaveSearch()
            event.accepted = true
          } else if (root.handleNavKey(event)) {
            event.accepted = true
          }
        }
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
          required property int index

          width: ListView.view.width
          entry: modelData
          strings: root.strings
          selected: index === root.selectedIndex
          deletable: true
          previewChars: 200
          foreground: root.foreground
          accent: root.accent
          urgent: root.urgent
          dim: root.dim
          fontFamily: root.fontFamily
          onCopyRequested: root.copyAt(index)
          onDeleteRequested: if (root.daemon) root.daemon.deleteHistoryItem(modelData.id)
        }
      }

      HotkeyTipBar {
        Layout.fillWidth: true
        shown: true
        leftItems: root.searching
          ? [
              { key: "↑↓", text: root.t("hint.select") },
              { key: "↵", text: root.t("hint.copy") }
            ]
          : [
              { key: "↑↓", text: root.t("hint.select") },
              { key: "↵", text: root.t("hint.copy") },
              { key: "d", text: root.t("hint.delete") },
              { key: "/", text: root.t("hint.search") }
            ]
        hideKey: "Esc"
        hideLabel: root.searching ? root.t("hint.cancelSearch") : root.t("hint.close")
        foreground: root.foreground
        accent: root.accent
        dim: root.dim
        fontFamily: root.fontFamily
      }
    }
  }
}
