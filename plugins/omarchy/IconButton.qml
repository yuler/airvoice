import QtQuick
import QtQuick.Layouts
import qs.Commons
import qs.Commons as Commons
import qs.Ui

// Omarchy-styled button supporting a crisp SvgIcon and optional text label.
BorderSurface {
  id: root

  property string iconName: ""
  property string text: ""
  property bool bordered: false
  property bool active: false
  property bool selected: false
  property bool focused: false
  property color foreground: Commons.Color.foreground
  property color accent: Commons.Color.accent
  property string fontFamily: Style.font.family
  property real fontSize: Style.font.body
  property real iconSize: Math.max(12, fontSize)
  property real horizontalPadding: Style.spacing.controlPaddingX
  property real verticalPadding: Style.spacing.controlPaddingY

  signal clicked()

  readonly property bool hot: mouseArea.containsMouse
  readonly property bool highlighted: active || selected || focused
  readonly property var _spec: Border.controlSpec(
    (mouseArea.pressed || focused) ? "focus" : (hot ? "hover-cursor" : (bordered ? "normal" : "none")),
    root.foreground,
    root.accent
  )

  implicitWidth: row.implicitWidth + horizontalPadding * 2 + Border.left(_spec) + Border.right(_spec)
  implicitHeight: row.implicitHeight + verticalPadding * 2 + Border.top(_spec) + Border.bottom(_spec)
  radius: Style.cornerRadius
  borderSpec: _spec
  color: Style.controlFill(highlighted, hot, root.foreground, root.accent)

  Row {
    id: row
    anchors.centerIn: parent
    spacing: (root.iconName !== "" && root.text !== "") ? Style.space(5) : 0

    SvgIcon {
      visible: root.iconName !== ""
      anchors.verticalCenter: parent.verticalCenter
      name: root.iconName
      size: root.iconSize
      color: root.highlighted ? root.accent : root.foreground
    }

    Text {
      visible: root.text !== ""
      anchors.verticalCenter: parent.verticalCenter
      textFormat: Text.PlainText
      text: root.text
      color: root.foreground
      font.family: root.fontFamily
      font.pixelSize: root.fontSize
    }
  }

  MouseArea {
    id: mouseArea
    anchors.fill: parent
    hoverEnabled: true
    cursorShape: Qt.PointingHandCursor
    onClicked: root.clicked()
  }
}
