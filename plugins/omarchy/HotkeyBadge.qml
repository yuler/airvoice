import QtQuick
import qs.Commons
import qs.Commons as Commons

// Floating top-right corner hotkey badge shown only when ? hint mode is active.
Rectangle {
  id: root

  property string label: ""
  property bool shown: false
  // "corner" | "above" | "row"
  property string mode: "corner"
  property color accent: Commons.Color.accent
  property color surface: Qt.darker(Commons.Color.background, 1.25)
  property string fontFamily: Style.font.family

  visible: shown && label !== ""
  z: 10

  implicitWidth: Math.max(Style.space(15), badgeText.implicitWidth + Style.space(8))
  implicitHeight: Style.space(15)
  width: implicitWidth
  height: implicitHeight
  radius: Math.min(2, Style.cornerRadius)
  color: root.surface
  border.width: 1
  border.color: root.accent

  anchors.top: parent ? parent.top : undefined
  anchors.right: parent ? parent.right : undefined
  anchors.topMargin: mode === "above" ? -Style.space(13) : (mode === "row" ? -Style.space(4) : -Style.space(6))
  anchors.rightMargin: mode === "above" ? 0 : (mode === "row" ? Style.space(2) : -Style.space(5))

  Text {
    id: badgeText
    anchors.centerIn: parent
    textFormat: Text.PlainText
    text: root.label
    color: root.accent
    font.family: root.fontFamily
    font.pixelSize: Math.max(9, Style.font.caption - 2)
    font.bold: true
  }
}
