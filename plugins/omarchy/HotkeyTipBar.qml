import QtQuick
import QtQuick.Layouts
import qs.Commons
import qs.Commons as Commons

// Minimal navigation-only bottom tip bar shown when ? shortcut hints are enabled.
Rectangle {
  id: root

  property bool shown: false
  property var leftItems: []
  property string hideLabel: "hide"
  property string hideKey: "?"
  property color foreground: Commons.Color.foreground
  property color accent: Commons.Color.accent
  property color dim: Qt.darker(foreground, 1.45)
  property string fontFamily: Style.font.family

  visible: shown
  implicitHeight: visible ? (tipRow.implicitHeight + Style.space(12)) : 0
  color: Qt.darker(Commons.Color.background, 1.18)
  radius: Math.min(2, Style.cornerRadius)

  Rectangle {
    anchors.top: parent.top
    anchors.left: parent.left
    anchors.right: parent.right
    height: 1
    color: Qt.rgba(root.foreground.r, root.foreground.g, root.foreground.b, 0.12)
  }

  RowLayout {
    id: tipRow
    anchors.left: parent.left
    anchors.right: parent.right
    anchors.verticalCenter: parent.verticalCenter
    anchors.leftMargin: Style.space(10)
    anchors.rightMargin: Style.space(10)
    spacing: Style.space(8)

    // Clip instead of overflowing into the trailing hint when space runs out.
    Item {
      Layout.fillWidth: true
      Layout.minimumWidth: 0
      implicitHeight: leftRow.implicitHeight
      clip: true

      Row {
        id: leftRow
        anchors.verticalCenter: parent.verticalCenter
        spacing: Style.space(8)

        Repeater {
          model: root.leftItems

          Row {
            required property var modelData
            required property int index
            spacing: Style.space(4)

            Text {
              visible: index > 0
              anchors.verticalCenter: parent.verticalCenter
              textFormat: Text.PlainText
              text: "·"
              color: root.dim
              font.family: root.fontFamily
              font.pixelSize: Math.max(10, Style.font.caption - 1)
            }

            Rectangle {
              anchors.verticalCenter: parent.verticalCenter
              implicitWidth: kbdTxt.implicitWidth + Style.space(8)
              implicitHeight: kbdTxt.implicitHeight + Style.space(2)
              radius: Math.min(2, Style.cornerRadius)
              color: Qt.rgba(root.foreground.r, root.foreground.g, root.foreground.b, 0.08)
              border.width: 1
              border.color: Qt.rgba(root.foreground.r, root.foreground.g, root.foreground.b, 0.22)

              Text {
                id: kbdTxt
                anchors.centerIn: parent
                textFormat: Text.PlainText
                text: String(modelData.key || "")
                color: root.accent
                font.family: root.fontFamily
                font.pixelSize: Math.max(9, Style.font.caption - 1)
                font.bold: true
              }
            }

            Text {
              anchors.verticalCenter: parent.verticalCenter
              textFormat: Text.PlainText
              text: String(modelData.text || "")
              color: root.dim
              font.family: root.fontFamily
              font.pixelSize: Math.max(10, Style.font.caption - 1)
            }
          }
        }
      }
    }

    Row {
      spacing: Style.space(4)

      Rectangle {
        anchors.verticalCenter: parent.verticalCenter
        implicitWidth: qTxt.implicitWidth + Style.space(8)
        implicitHeight: qTxt.implicitHeight + Style.space(2)
        radius: Math.min(2, Style.cornerRadius)
        color: Qt.rgba(root.foreground.r, root.foreground.g, root.foreground.b, 0.08)
        border.width: 1
        border.color: Qt.rgba(root.foreground.r, root.foreground.g, root.foreground.b, 0.22)

        Text {
          id: qTxt
          anchors.centerIn: parent
          textFormat: Text.PlainText
          text: root.hideKey
          color: root.accent
          font.family: root.fontFamily
          font.pixelSize: Math.max(9, Style.font.caption - 1)
          font.bold: true
        }
      }

      Text {
        anchors.verticalCenter: parent.verticalCenter
        textFormat: Text.PlainText
        text: root.hideLabel
        color: root.dim
        font.family: root.fontFamily
        font.pixelSize: Math.max(10, Style.font.caption - 1)
      }
    }
  }
}
