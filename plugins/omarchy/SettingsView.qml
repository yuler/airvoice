import QtQuick
import QtQuick.Layouts
import qs.Commons
import qs.Commons as Commons
import qs.Ui

// Flat single-screen Settings router with General & Network tabs.
Column {
  id: root

  property var daemon: null
  property var strings: null
  property string activeTab: "general"
  property bool showHints: false
  property color foreground: Commons.Color.foreground
  property color accent: Commons.Color.accent
  property color urgent: Commons.Color.urgent
  property color dim: Qt.darker(foreground, 1.45)
  property string fontFamily: Style.font.family

  property bool fieldsLoaded: false

  readonly property bool inputFocused: generalTab.inputFocused || networkTab.inputFocused

  signal tabSelected(string tab)
  signal backRequested()
  signal toggleHints()

  spacing: Style.space(8)

  function t(key) {
    return strings ? strings.t(key) : key
  }

  function alpha(c, a) {
    return Qt.rgba(c.r, c.g, c.b, a)
  }

  function syncFields(force) {
    if (!daemon || !daemon.status) return
    if (!force && root.fieldsLoaded) return
    generalTab.syncFromStatus()
    networkTab.syncFromStatus()
    root.fieldsLoaded = true
  }

  function handleEscape() {
    if (root.activeTab === "general") return generalTab.handleEscape()
    return false
  }

  function handleKey(event) {
    var text = String(event.text || "")
    if (text === "1") { root.tabSelected("general"); return true }
    if (text === "2") { root.tabSelected("network"); return true }
    if (root.activeTab === "network") return networkTab.handleKey(event)
    return generalTab.handleKey(event)
  }

  onVisibleChanged: {
    if (visible) {
      generalTab.resetTransient()
      syncFields(true)
      if (daemon) daemon.refreshSystemdStatus()
    } else {
      root.fieldsLoaded = false
    }
  }

  Connections {
    target: root.daemon
    function onStateUpdated() {
      if (root.visible && !root.fieldsLoaded) {
        root.syncFields(true)
      }
    }
  }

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
          text: root.t("settings.title")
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

  // ---------- Tab Bar ----------
  FlatTabBar {
    width: parent.width
    tabs: [
      { value: "general", label: root.t("settings.tabGeneral"), hotkey: "1" },
      { value: "network", label: root.t("settings.tabNetwork"), hotkey: "2" }
    ]
    currentValue: root.activeTab
    showHints: root.showHints
    foreground: root.foreground
    accent: root.accent
    dim: root.dim
    fontFamily: root.fontFamily
    onTabSelected: function(val) { root.tabSelected(val) }
  }

  // ---------- Status Feedback ----------
  Text {
    visible: daemon !== null && daemon.configError !== ""
    width: parent.width
    textFormat: Text.PlainText
    text: daemon ? daemon.configError : ""
    color: root.urgent
    font.family: root.fontFamily
    font.pixelSize: Math.max(10, Style.font.caption - 1)
    wrapMode: Text.WordWrap
  }

  Text {
    visible: daemon !== null && daemon.configSavedNotice !== "" && daemon.configError === ""
    width: parent.width
    textFormat: Text.PlainText
    text: daemon ? daemon.configSavedNotice : ""
    color: root.accent
    font.family: root.fontFamily
    font.pixelSize: Math.max(10, Style.font.caption - 1)
  }

  // ---------- Tab Body ----------
  SettingsGeneralTab {
    id: generalTab
    visible: root.activeTab === "general"
    width: parent.width
    daemon: root.daemon
    strings: root.strings
    showHints: root.showHints
    foreground: root.foreground
    accent: root.accent
    urgent: root.urgent
    dim: root.dim
    fontFamily: root.fontFamily
    onToggleHints: root.toggleHints()
  }

  SettingsNetworkTab {
    id: networkTab
    visible: root.activeTab === "network"
    width: parent.width
    daemon: root.daemon
    strings: root.strings
    showHints: root.showHints
    foreground: root.foreground
    accent: root.accent
    urgent: root.urgent
    dim: root.dim
    fontFamily: root.fontFamily
    onToggleHints: root.toggleHints()
  }

  // ---------- Footer ----------
  RowLayout {
    width: parent.width
    spacing: Style.space(6)

    HotkeyTipBar {
      Layout.fillWidth: true
      shown: root.showHints
      leftItems: root.activeTab === "network"
        ? [
            { key: "1/2", text: root.t("hint.tabs") },
            { key: "t", text: root.t("hint.testRelay") },
            { key: "Esc", text: root.t("hint.back") }
          ]
        : [
            { key: "1/2", text: root.t("hint.tabs") },
            { key: "r", text: root.t("hint.restart") },
            { key: "c", text: root.t("hint.copy") },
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
