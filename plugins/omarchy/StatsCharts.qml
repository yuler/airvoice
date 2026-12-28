import QtQuick
import QtQuick.Layouts
import qs.Commons
import qs.Commons as Commons
import qs.Ui

// Daily trend (7D/30D) and 24-hour active-hours bar chart cards for StatsView.
Column {
  id: root

  property var strings: null
  property bool showHints: false
  property int rangeIdx: 0
  property var dailySeries: []
  property int maxDailyCount: 0
  property var hourlySeries: []
  property int maxHourlyCount: 0
  property int peakHour: -1
  property color foreground: Commons.Color.foreground
  property color accent: Commons.Color.accent
  property color dim: Qt.darker(foreground, 1.45)
  property string fontFamily: Style.font.family

  property int hoveredDayIdx: -1
  property int hoveredHourIdx: -1

  signal rangeSelected(int idx)

  spacing: Style.space(8)

  function t(key) {
    return strings ? strings.t(key) : key
  }

  function alpha(c, a) {
    return Qt.rgba(c.r, c.g, c.b, a)
  }

  function shortDate(dateStr) {
    var s = String(dateStr || "")
    return s.length >= 10 ? s.slice(5, 10) : s
  }

  function pad2(n) {
    var v = Number(n || 0)
    return v < 10 ? ("0" + v) : String(v)
  }

  function resetHover() {
    root.hoveredDayIdx = -1
    root.hoveredHourIdx = -1
  }

  // ---------- Daily Trend Card (7D / 30D) ----------
  Rectangle {
    width: parent.width
    implicitHeight: trendCol.implicitHeight + Style.space(16)
    radius: Math.min(2, Style.cornerRadius)
    color: root.alpha(root.foreground, 0.04)
    border.width: 1
    border.color: root.alpha(root.foreground, 0.10)

    Column {
      id: trendCol
      anchors.left: parent.left
      anchors.right: parent.right
      anchors.top: parent.top
      anchors.margins: Style.space(8)
      spacing: Style.space(6)

      RowLayout {
        width: parent.width
        spacing: Style.space(6)

        Text {
          textFormat: Text.PlainText
          text: root.t("stats.trend")
          color: root.foreground
          font.family: root.fontFamily
          font.pixelSize: Style.font.caption
          font.bold: true
        }

        Text {
          Layout.fillWidth: true
          textFormat: Text.PlainText
          text: (root.hoveredDayIdx >= 0 && root.hoveredDayIdx < root.dailySeries.length)
            ? (root.shortDate(root.dailySeries[root.hoveredDayIdx].date) + " · " + Number(root.dailySeries[root.hoveredDayIdx].count || 0))
            : ""
          color: root.accent
          font.family: root.fontFamily
          font.pixelSize: Math.max(9, Style.font.caption - 2)
          elide: Text.ElideRight
        }

        Row {
          spacing: Style.space(4)

          Repeater {
            model: [
              { idx: 0, label: root.t("stats.range7d"), key: "1" },
              { idx: 1, label: root.t("stats.range30d"), key: "2" }
            ]

            Item {
              required property var modelData
              implicitWidth: rangeBtn.implicitWidth
              implicitHeight: rangeBtn.implicitHeight

              Button {
                id: rangeBtn
                text: modelData.label
                bordered: true
                selected: root.rangeIdx === modelData.idx
                foreground: root.foreground
                accent: root.accent
                fontFamily: root.fontFamily
                fontSize: Math.max(9, Style.font.caption - 2)
                horizontalPadding: Style.space(6)
                verticalPadding: Style.space(2)
                onClicked: {
                  root.hoveredDayIdx = -1
                  root.rangeSelected(modelData.idx)
                }
              }

              HotkeyBadge {
                label: modelData.key
                shown: root.showHints
                mode: "corner"
                accent: root.accent
                fontFamily: root.fontFamily
              }
            }
          }
        }
      }

      RowLayout {
        width: parent.width
        height: Style.space(68)
        spacing: root.dailySeries.length > 10 ? 2 : Style.space(5)

        Repeater {
          model: root.dailySeries

          Item {
            required property var modelData
            required property int index
            readonly property int cnt: Number(modelData.count || 0)
            readonly property bool hovered: root.hoveredDayIdx === index
            readonly property real barHeight: {
              if (cnt <= 0 || root.maxDailyCount <= 0) return 3
              return Math.max(6, (cnt / root.maxDailyCount) * Style.space(64))
            }

            Layout.fillWidth: true
            Layout.fillHeight: true

            Rectangle {
              anchors.left: parent.left
              anchors.right: parent.right
              anchors.bottom: parent.bottom
              height: parent.barHeight
              radius: 2
              color: parent.cnt > 0
                ? (parent.hovered ? root.foreground : root.accent)
                : (parent.hovered ? root.alpha(root.foreground, 0.24) : root.alpha(root.foreground, 0.12))
            }

            MouseArea {
              anchors.fill: parent
              hoverEnabled: true
              onEntered: root.hoveredDayIdx = index
              onExited: if (root.hoveredDayIdx === index) root.hoveredDayIdx = -1
            }
          }
        }
      }

      RowLayout {
        visible: root.dailySeries.length > 0
        width: parent.width

        Text {
          textFormat: Text.PlainText
          text: root.dailySeries.length > 0 ? root.shortDate(root.dailySeries[0].date) : ""
          color: root.dim
          font.family: root.fontFamily
          font.pixelSize: Math.max(9, Style.font.caption - 2)
        }

        Item { Layout.fillWidth: true }

        Text {
          textFormat: Text.PlainText
          text: root.dailySeries.length > 0 ? root.shortDate(root.dailySeries[root.dailySeries.length - 1].date) : ""
          color: root.dim
          font.family: root.fontFamily
          font.pixelSize: Math.max(9, Style.font.caption - 2)
        }
      }
    }
  }

  // ---------- 24h Active Hours Card ----------
  Rectangle {
    width: parent.width
    implicitHeight: hourlyCol.implicitHeight + Style.space(16)
    radius: Math.min(2, Style.cornerRadius)
    color: root.alpha(root.foreground, 0.04)
    border.width: 1
    border.color: root.alpha(root.foreground, 0.10)

    Column {
      id: hourlyCol
      anchors.left: parent.left
      anchors.right: parent.right
      anchors.top: parent.top
      anchors.margins: Style.space(8)
      spacing: Style.space(6)

      RowLayout {
        width: parent.width
        spacing: Style.space(6)

        Text {
          Layout.fillWidth: true
          textFormat: Text.PlainText
          text: root.t("stats.activeHours")
          color: root.foreground
          font.family: root.fontFamily
          font.pixelSize: Style.font.caption
          font.bold: true
        }

        Text {
          visible: root.hoveredHourIdx >= 0 || root.peakHour >= 0
          textFormat: Text.PlainText
          text: root.hoveredHourIdx >= 0
            ? (root.pad2(root.hoveredHourIdx) + ":00 · " + Number(root.hourlySeries[root.hoveredHourIdx] || 0))
            : root.t("stats.peakHour").replace("%1", root.pad2(root.peakHour))
          color: root.accent
          font.family: root.fontFamily
          font.pixelSize: Math.max(9, Style.font.caption - 2)
        }
      }

      RowLayout {
        width: parent.width
        height: Style.space(42)
        spacing: 2

        Repeater {
          model: root.hourlySeries

          Item {
            required property var modelData
            required property int index
            readonly property int cnt: Number(modelData || 0)
            readonly property bool hovered: root.hoveredHourIdx === index
            readonly property bool isPeak: index === root.peakHour && cnt > 0
            readonly property real barHeight: {
              if (cnt <= 0 || root.maxHourlyCount <= 0) return 2
              return Math.max(4, (cnt / root.maxHourlyCount) * Style.space(38))
            }

            Layout.fillWidth: true
            Layout.fillHeight: true

            Rectangle {
              anchors.left: parent.left
              anchors.right: parent.right
              anchors.bottom: parent.bottom
              height: parent.barHeight
              radius: 1.5
              color: {
                if (parent.hovered) return root.foreground
                if (parent.isPeak) return root.accent
                if (parent.cnt > 0) return root.alpha(root.foreground, 0.45)
                return root.alpha(root.foreground, 0.12)
              }
            }

            MouseArea {
              anchors.fill: parent
              hoverEnabled: true
              onEntered: root.hoveredHourIdx = index
              onExited: if (root.hoveredHourIdx === index) root.hoveredHourIdx = -1
            }
          }
        }
      }

      RowLayout {
        width: parent.width

        Repeater {
          model: ["00", "06", "12", "18", "23"]

          Text {
            required property var modelData
            required property int index
            Layout.fillWidth: index < 4
            textFormat: Text.PlainText
            text: modelData
            color: root.dim
            font.family: root.fontFamily
            font.pixelSize: Math.max(9, Style.font.caption - 2)
          }
        }
      }
    }
  }
}
