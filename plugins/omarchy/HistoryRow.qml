import QtQuick
import QtQuick.Layouts
import qs.Commons
import "Helpers.js" as Helpers

// One received-text row, shared by the panel's Recent list and the history
// window. Click copies; the optional trash button deletes the entry.
Item {
  id: root

  property var entry: ({})
  property var strings: null
  property bool copied: false
  // Keyboard cursor in the history window.
  property bool selected: false
  property bool deletable: false
  property int previewChars: 110
  property string hotkeyLabel: ""
  property bool showHints: false
  property color foreground: Color.foreground
  property color accent: Color.accent
  property color urgent: Color.urgent
  property color dim: Qt.darker(foreground, 1.45)
  property string fontFamily: Style.font.family

  signal copyRequested()
  signal deleteRequested()

  implicitHeight: content.implicitHeight + Style.space(10)

  function alpha(c, a) {
    return Qt.rgba(c.r, c.g, c.b, a)
  }

  function t(key) {
    return strings ? strings.t(key) : key
  }

  Rectangle {
    anchors.fill: parent
    radius: Math.min(2, Style.cornerRadius)
    color: root.copied
      ? root.alpha(root.accent, 0.14)
      : (root.selected ? root.alpha(root.accent, 0.10)
        : (rowMouse.containsMouse ? root.alpha(root.foreground, 0.08) : root.alpha(root.foreground, 0.03)))
    border.width: 1
    border.color: (root.copied || root.selected) ? root.alpha(root.accent, 0.40) : root.alpha(root.foreground, 0.08)
  }

  MouseArea {
    id: rowMouse
    anchors.fill: parent
    hoverEnabled: true
    cursorShape: Qt.PointingHandCursor
    onClicked: root.copyRequested()
  }

  RowLayout {
    id: content
    anchors.left: parent.left
    anchors.right: parent.right
    anchors.verticalCenter: parent.verticalCenter
    anchors.leftMargin: Style.space(8)
    anchors.rightMargin: Style.space(8)
    spacing: Style.space(6)

    Column {
      Layout.fillWidth: true
      spacing: Style.space(2)

      Text {
        width: parent.width
        textFormat: Text.PlainText
        text: Helpers.singleLinePreview(root.entry.content, root.previewChars)
        color: root.foreground
        font.family: root.fontFamily
        font.pixelSize: Style.font.caption
        elide: Text.ElideRight
      }

      Text {
        width: parent.width
        textFormat: Text.PlainText
        text: {
          var parts = []
          if (root.entry.device) parts.push(String(root.entry.device))
          var rel = Helpers.formatIsoRelative(root.entry.createdAt, Date.now(), root.strings)
          if (rel) parts.push(rel)
          return parts.join(" · ")
        }
        color: root.dim
        font.family: root.fontFamily
        font.pixelSize: Math.max(9, Style.font.caption - 2)
        elide: Text.ElideRight
      }
    }

    Text {
      visible: root.copied
      textFormat: Text.PlainText
      text: root.t("action.copied")
      color: root.accent
      font.family: root.fontFamily
      font.pixelSize: Math.max(9, Style.font.caption - 2)
      font.bold: true
    }

    SvgIcon {
      visible: !root.copied && rowMouse.containsMouse && !root.deletable
      name: "copy"
      size: Style.space(11)
      color: root.dim
    }

    // Delete button (history window only); sits above rowMouse so it does not copy.
    Item {
      visible: root.deletable && !root.copied
      implicitWidth: Style.space(20)
      implicitHeight: Style.space(20)

      Rectangle {
        anchors.fill: parent
        radius: Math.min(2, Style.cornerRadius)
        color: delMouse.containsMouse ? root.alpha(root.urgent, 0.14) : "transparent"
      }

      SvgIcon {
        anchors.centerIn: parent
        name: "trash"
        size: Style.space(11)
        color: delMouse.containsMouse ? root.urgent : root.dim
      }

      MouseArea {
        id: delMouse
        anchors.fill: parent
        hoverEnabled: true
        cursorShape: Qt.PointingHandCursor
        onClicked: root.deleteRequested()
      }
    }
  }

  HotkeyBadge {
    label: root.hotkeyLabel
    shown: root.showHints && root.hotkeyLabel !== ""
    mode: "row"
    accent: root.accent
    fontFamily: root.fontFamily
  }
}
