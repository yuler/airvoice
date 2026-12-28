import QtQuick
import QtQuick.Layouts
import qs.Commons
import qs.Commons as Commons
import qs.Ui

// Usage Stats sub-screen: summary metrics, trend/hourly charts (StatsCharts.qml),
// device breakdown, and confirmed Reset Statistics.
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

  // 0 = 7D, 1 = 30D
  property int rangeIdx: 0
  property bool confirmingReset: false
  property string resetNotice: ""

  signal backRequested()
  signal toggleHints()

  spacing: Style.space(8)

  function t(key) {
    return strings ? strings.t(key) : key
  }

  function alpha(c, a) {
    return Qt.rgba(c.r, c.g, c.b, a)
  }

  function formatCompactInt(n) {
    var num = Number(n || 0)
    if (num >= 1000000) return (num / 1000000).toFixed(1) + "M"
    if (num >= 10000) return (num / 1000).toFixed(1) + "K"
    return String(Math.round(num))
  }

  function handleEscape() {
    if (root.confirmingReset) {
      root.confirmingReset = false
      return true
    }
    return false
  }

  function handleKey(event) {
    var text = String(event.text || "")
    if (root.confirmingReset) {
      if (event.key === Qt.Key_Return || event.key === Qt.Key_Enter) {
        root.performReset()
        return true
      }
      return false
    }
    if (text === "1") {
      root.rangeIdx = 0
      charts.resetHover()
      return true
    }
    if (text === "2") {
      root.rangeIdx = 1
      charts.resetHover()
      return true
    }
    return false
  }

  function performReset() {
    root.confirmingReset = false
    if (!daemon) return
    daemon.resetStats(function(ok) {
      if (ok) {
        root.resetNotice = root.t("stats.resetDone")
        resetNoticeTimer.restart()
      }
    })
  }

  onVisibleChanged: {
    if (visible) {
      root.confirmingReset = false
      root.resetNotice = ""
      charts.resetHover()
      if (daemon) daemon.refreshStats()
    }
  }

  Connections {
    target: root.daemon
    function onStatsChanged() {
      if (root.visible && daemon) daemon.refreshStats()
    }
  }

  Timer {
    id: resetNoticeTimer
    interval: 2000
    repeat: false
    onTriggered: root.resetNotice = ""
  }

  readonly property var statsData: (daemon && daemon.stats) ? daemon.stats : null
  readonly property int totalCount: statsData ? Number(statsData.totalCount || 0) : 0
  readonly property int totalChars: statsData ? Number(statsData.totalChars || 0) : 0
  readonly property int currentStreak: statsData ? Number(statsData.currentStreak || 0) : 0
  readonly property int peakHour: (statsData && statsData.peakHour !== undefined) ? Number(statsData.peakHour) : -1
  readonly property var dailySeries: {
    if (!statsData) return []
    var arr = root.rangeIdx === 1 ? statsData.daily30 : statsData.daily7
    return Array.isArray(arr) ? arr : []
  }
  readonly property int maxDailyCount: {
    var m = 0
    for (var i = 0; i < dailySeries.length; i++) {
      var c = Number(dailySeries[i].count || 0)
      if (c > m) m = c
    }
    return m
  }
  readonly property var hourlySeries: {
    if (statsData && Array.isArray(statsData.hourly) && statsData.hourly.length === 24) {
      return statsData.hourly
    }
    return [0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0]
  }
  readonly property int maxHourlyCount: {
    var m = 0
    for (var i = 0; i < hourlySeries.length; i++) {
      var c = Number(hourlySeries[i] || 0)
      if (c > m) m = c
    }
    return m
  }
  readonly property var deviceList: (statsData && Array.isArray(statsData.devices)) ? statsData.devices : []
  readonly property int maxDeviceCount: deviceList.length > 0 ? Math.max(1, Number(deviceList[0].count || 1)) : 1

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
          text: root.t("stats.title")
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

  // ---------- Error / Reset Notice ----------
  Text {
    visible: daemon !== null && daemon.statsError !== ""
    width: parent.width
    textFormat: Text.PlainText
    text: daemon ? daemon.statsError : ""
    color: root.urgent
    font.family: root.fontFamily
    font.pixelSize: Math.max(10, Style.font.caption - 1)
    wrapMode: Text.WordWrap
  }

  Text {
    visible: root.resetNotice !== ""
    width: parent.width
    textFormat: Text.PlainText
    text: root.resetNotice
    color: root.accent
    font.family: root.fontFamily
    font.pixelSize: Math.max(10, Style.font.caption - 1)
  }

  // ---------- Summary Metric Cards ----------
  RowLayout {
    width: parent.width
    spacing: Style.space(6)

    Repeater {
      model: [
        { value: root.formatCompactInt(root.totalCount), label: root.t("stats.totalCount") },
        { value: root.formatCompactInt(root.totalChars), label: root.t("stats.totalChars") },
        { value: String(root.currentStreak) + root.t("stats.daysUnit"), label: root.t("stats.streak") }
      ]

      Rectangle {
        required property var modelData
        Layout.fillWidth: true
        Layout.preferredWidth: 1
        implicitHeight: metricCol.implicitHeight + Style.space(14)
        radius: Math.min(2, Style.cornerRadius)
        color: root.alpha(root.foreground, 0.04)
        border.width: 1
        border.color: root.alpha(root.foreground, 0.10)

        Column {
          id: metricCol
          anchors.left: parent.left
          anchors.right: parent.right
          anchors.verticalCenter: parent.verticalCenter
          anchors.leftMargin: Style.space(8)
          anchors.rightMargin: Style.space(8)
          spacing: Style.space(2)

          Text {
            width: parent.width
            textFormat: Text.PlainText
            text: modelData.value
            color: root.foreground
            font.family: root.fontFamily
            font.pixelSize: Style.font.body + 3
            font.bold: true
            elide: Text.ElideRight
          }

          Text {
            width: parent.width
            textFormat: Text.PlainText
            text: modelData.label
            color: root.dim
            font.family: root.fontFamily
            font.pixelSize: Math.max(9, Style.font.caption - 2)
            elide: Text.ElideRight
          }
        }
      }
    }
  }

  // ---------- Trend & Active Hours Charts ----------
  StatsCharts {
    id: charts
    width: parent.width
    strings: root.strings
    showHints: root.showHints
    rangeIdx: root.rangeIdx
    dailySeries: root.dailySeries
    maxDailyCount: root.maxDailyCount
    hourlySeries: root.hourlySeries
    maxHourlyCount: root.maxHourlyCount
    peakHour: root.peakHour
    foreground: root.foreground
    accent: root.accent
    dim: root.dim
    fontFamily: root.fontFamily
    onRangeSelected: function(idx) { root.rangeIdx = idx }
  }

  // ---------- Device Breakdown Card ----------
  Rectangle {
    width: parent.width
    implicitHeight: devicesCol.implicitHeight + Style.space(16)
    radius: Math.min(2, Style.cornerRadius)
    color: root.alpha(root.foreground, 0.04)
    border.width: 1
    border.color: root.alpha(root.foreground, 0.10)

    Column {
      id: devicesCol
      anchors.left: parent.left
      anchors.right: parent.right
      anchors.top: parent.top
      anchors.margins: Style.space(8)
      spacing: Style.space(6)

      Text {
        width: parent.width
        textFormat: Text.PlainText
        text: root.t("stats.devices")
        color: root.foreground
        font.family: root.fontFamily
        font.pixelSize: Style.font.caption
        font.bold: true
      }

      Text {
        visible: root.deviceList.length === 0
        width: parent.width
        textFormat: Text.PlainText
        text: root.t("stats.empty")
        color: root.dim
        font.family: root.fontFamily
        font.pixelSize: Math.max(10, Style.font.caption - 1)
      }

      Repeater {
        model: root.deviceList

        Column {
          required property var modelData
          readonly property int cnt: Number(modelData.count || 0)
          readonly property int pct: root.totalCount > 0 ? Math.floor(cnt * 100 / root.totalCount) : 0
          readonly property real ratio: Math.max(0.02, Math.min(1.0, cnt / root.maxDeviceCount))

          width: parent.width
          spacing: Style.space(3)

          RowLayout {
            width: parent.width
            spacing: Style.space(6)

            Text {
              Layout.fillWidth: true
              textFormat: Text.PlainText
              text: String(modelData.device || "Unknown")
              color: root.foreground
              font.family: root.fontFamily
              font.pixelSize: Math.max(10, Style.font.caption - 1)
              elide: Text.ElideRight
            }

            Text {
              textFormat: Text.PlainText
              text: cnt + " (" + pct + "%)"
              color: root.dim
              font.family: root.fontFamily
              font.pixelSize: Math.max(9, Style.font.caption - 2)
            }
          }

          Rectangle {
            width: parent.width
            height: 4
            radius: 2
            color: root.alpha(root.foreground, 0.12)

            Rectangle {
              width: Math.max(4, parent.width * ratio)
              height: parent.height
              radius: 2
              color: root.accent
            }
          }
        }
      }
    }
  }

  // ---------- Reset Statistics ----------
  Column {
    visible: root.totalCount > 0
    width: parent.width
    spacing: Style.space(6)

    IconButton {
      visible: !root.confirmingReset
      width: parent.width
      iconName: "trash"
      text: root.t("stats.resetBtn")
      bordered: true
      foreground: root.urgent
      accent: root.urgent
      fontFamily: root.fontFamily
      fontSize: Style.font.caption
      onClicked: root.confirmingReset = true
    }

    Rectangle {
      visible: root.confirmingReset
      width: parent.width
      implicitHeight: resetConfirmCol.implicitHeight + Style.space(16)
      radius: Math.min(2, Style.cornerRadius)
      color: root.alpha(root.foreground, 0.04)
      border.width: 1
      border.color: root.urgent

      Column {
        id: resetConfirmCol
        anchors.left: parent.left
        anchors.right: parent.right
        anchors.top: parent.top
        anchors.margins: Style.space(8)
        spacing: Style.space(6)

        Text {
          width: parent.width
          textFormat: Text.PlainText
          text: root.t("stats.resetConfirm")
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
            text: root.t("stats.resetConfirmBtn")
            bordered: true
            foreground: root.urgent
            accent: root.urgent
            fontFamily: root.fontFamily
            fontSize: Style.font.caption
            onClicked: root.performReset()
          }

          Button {
            Layout.fillWidth: true
            text: root.t("action.cancel")
            bordered: true
            foreground: root.dim
            accent: root.accent
            fontFamily: root.fontFamily
            fontSize: Style.font.caption
            onClicked: root.confirmingReset = false
          }
        }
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
        { key: "1/2", text: root.t("hint.range") },
        { key: "Esc", text: root.t("hint.back") }
      ]
      hideLabel: root.t("hint.hide")
      foreground: root.foreground
      accent: root.accent
      dim: root.dim
      fontFamily: root.fontFamily
    }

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
