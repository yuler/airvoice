import QtQuick
import qs.Commons
import qs.Commons as Commons

// Subtle bottom-right ? icon button that toggles shortcut hint badges.
Rectangle {
  id: root

  property bool active: false
  property color foreground: Commons.Color.foreground
  property color accent: Commons.Color.accent
  property color dim: Qt.darker(foreground, 1.45)

  signal toggled()

  implicitWidth: Style.space(22)
  implicitHeight: Style.space(22)
  width: implicitWidth
  height: implicitHeight
  radius: Math.min(2, Style.cornerRadius)
  color: active
    ? Qt.rgba(root.accent.r, root.accent.g, root.accent.b, 0.18)
    : (mouseArea.containsMouse ? Qt.rgba(root.foreground.r, root.foreground.g, root.foreground.b, 0.10) : "transparent")

  SvgIcon {
    anchors.centerIn: parent
    name: "help"
    size: Style.space(12)
    color: root.active ? root.accent : (mouseArea.containsMouse ? root.foreground : root.dim)
    opacity: root.active || mouseArea.containsMouse ? 1.0 : 0.7
  }

  MouseArea {
    id: mouseArea
    anchors.fill: parent
    hoverEnabled: true
    cursorShape: Qt.PointingHandCursor
    onClicked: root.toggled()
  }
}
