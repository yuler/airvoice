import QtQuick
import QtQuick.Layouts
import qs.Commons
import qs.Commons as Commons

// Flat underlined tab bar following Omarchy panel conventions.
Item {
  id: root

  // Array of { value: "general", label: "General", hotkey: "1" }
  property var tabs: []
  property string currentValue: ""
  property bool showHints: false
  property color foreground: Commons.Color.foreground
  property color accent: Commons.Color.accent
  property color dim: Qt.darker(foreground, 1.45)
  property string fontFamily: Style.font.family

  signal tabSelected(string value)

  implicitHeight: tabRow.implicitHeight + Style.space(2)

  Rectangle {
    anchors.left: parent.left
    anchors.right: parent.right
    anchors.bottom: parent.bottom
    height: 1
    color: Qt.rgba(root.foreground.r, root.foreground.g, root.foreground.b, 0.12)
  }

  RowLayout {
    id: tabRow
    anchors.left: parent.left
    anchors.right: parent.right
    anchors.top: parent.top
    spacing: Style.space(14)

    Repeater {
      model: root.tabs

      Item {
        id: tabItem
        required property var modelData
        readonly property bool isActive: String(modelData.value || "") === root.currentValue
        implicitWidth: tabLabel.implicitWidth + Style.space(6)
        implicitHeight: tabLabel.implicitHeight + Style.space(10)

        Text {
          id: tabLabel
          anchors.left: parent.left
          anchors.leftMargin: Style.space(2)
          anchors.top: parent.top
          anchors.topMargin: Style.space(3)
          textFormat: Text.PlainText
          text: String(modelData.label || "")
          color: tabItem.isActive ? root.foreground : (tabMouse.containsMouse ? root.foreground : root.dim)
          font.family: root.fontFamily
          font.pixelSize: Style.font.caption
          font.bold: tabItem.isActive
        }

        Rectangle {
          visible: tabItem.isActive
          anchors.left: parent.left
          anchors.right: parent.right
          anchors.bottom: parent.bottom
          height: 2
          color: root.accent
        }

        HotkeyBadge {
          label: String(modelData.hotkey || "")
          shown: root.showHints
          mode: "corner"
          accent: root.accent
          fontFamily: root.fontFamily
        }

        MouseArea {
          id: tabMouse
          anchors.fill: parent
          hoverEnabled: true
          cursorShape: Qt.PointingHandCursor
          onClicked: root.tabSelected(String(modelData.value || ""))
        }
      }
    }

    Item { Layout.fillWidth: true }
  }
}
