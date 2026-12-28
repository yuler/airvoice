import QtQuick
import qs.Commons
import qs.Commons as Commons

// Crisp Lucide SVG icons tinted dynamically to the active Omarchy theme color.
Item {
  id: root

  property string name: ""
  property real size: Style.font.body
  property color color: Commons.Color.foreground
  property real strokeWidth: 1.85

  implicitWidth: size
  implicitHeight: size
  width: size
  height: size

  function _hexColor(c) {
    function ch(v) {
      var n = Math.max(0, Math.min(255, Math.round(v * 255)))
      var s = n.toString(16)
      return s.length < 2 ? "0" + s : s
    }
    return "#" + ch(c.r) + ch(c.g) + ch(c.b)
  }

  function _paths(iconName) {
    switch (iconName) {
      case "mic":
        return '<path d="M12 2a3 3 0 0 0-3 3v7a3 3 0 0 0 6 0V5a3 3 0 0 0-3-3Z"/><path d="M19 10v2a7 7 0 0 1-14 0v-2"/><line x1="12" x2="12" y1="19" y2="22"/>'
      case "arrow-left":
        return '<path d="m12 19-7-7 7-7"/><path d="M19 12H5"/>'
      case "chevron-down":
        return '<path d="m6 9 6 6 6-6"/>'
      case "chevron-up":
        return '<path d="m18 15-6-6-6 6"/>'
      case "settings":
        return '<path d="M12.22 2h-.44a2 2 0 0 0-2 2v.18a2 2 0 0 1-1 1.73l-.43.25a2 2 0 0 1-2 0l-.15-.08a2 2 0 0 0-2.73.73l-.22.38a2 2 0 0 0 .73 2.73l.15.1a2 2 0 0 1 1 1.72v.51a2 2 0 0 1-1 1.74l-.15.09a2 2 0 0 0-.73 2.73l.22.38a2 2 0 0 0 2.73.73l.15-.08a2 2 0 0 1 2 0l.43.25a2 2 0 0 1 1 1.73V20a2 2 0 0 0 2 2h.44a2 2 0 0 0 2-2v-.18a2 2 0 0 1 1-1.73l.43-.25a2 2 0 0 1 2 0l.15.08a2 2 0 0 0 2.73-.73l.22-.39a2 2 0 0 0-.73-2.73l-.15-.08a2 2 0 0 1-1-1.74v-.5a2 2 0 0 1 1-1.74l.15-.09a2 2 0 0 0 .73-2.73l-.22-.38a2 2 0 0 0-2.73-.73l-.15.08a2 2 0 0 1-2 0l-.43-.25a2 2 0 0 1-1-1.73V4a2 2 0 0 0-2-2z"/><circle cx="12" cy="12" r="3"/>'
      case "qrcode":
      case "qr-code":
        return '<rect width="5" height="5" x="3" y="3" rx="1"/><rect width="5" height="5" x="16" y="3" rx="1"/><rect width="5" height="5" x="3" y="16" rx="1"/><path d="M21 16h-3a2 2 0 0 0-2 2v3"/><path d="M21 21v.01"/><path d="M12 7v3a2 2 0 0 1-2 2H7"/><path d="M3 12h.01"/><path d="M12 3h.01"/><path d="M12 16v.01"/><path d="M16 12h1"/><path d="M21 12v.01"/><path d="M12 21v-1"/>'
      case "copy":
        return '<rect width="14" height="14" x="8" y="8" rx="2" ry="2"/><path d="M4 16c-1.1 0-2-.9-2-2V4c0-1.1.9-2 2-2h10c1.1 0 2 .9 2 2"/>'
      case "trash":
        return '<path d="M3 6h18"/><path d="M19 6v14c0 1-1 2-2 2H7c-1 0-2-1-2-2V6"/><path d="M8 6V4c0-1 1-2 2-2h4c1 0 2 1 2 2v2"/>'
      case "refresh":
        return '<path d="M3 12a9 9 0 0 1 9-9 9.75 9.75 0 0 1 6.74 2.74L21 8"/><path d="M21 3v5h-5"/><path d="M21 12a9 9 0 0 1-9 9 9.75 9.75 0 0 1-6.74-2.74L3 16"/><path d="M8 16H3v5"/>'
      case "check":
        return '<path d="M20 6 9 17l-5-5"/>'
      case "help":
        return '<circle cx="12" cy="12" r="10"/><path d="M9.09 9a3 3 0 0 1 5.83 1c0 2-3 3-3 3"/><path d="M12 17h.01"/>'
      case "smartphone":
        return '<rect width="14" height="20" x="5" y="2" rx="2" ry="2"/><path d="M12 18h.01"/>'
      case "shield":
        return '<path d="M20 13c0 5-3.5 7.5-7.66 8.95a1 1 0 0 1-.67-.01C7.5 20.5 4 18 4 13V6a1 1 0 0 1 1-1c2 0 4.5-1.2 6.24-2.72a1.17 1.17 0 0 1 1.52 0C14.51 3.81 17 5 19 5a1 1 0 0 1 1 1z"/>'
      case "x":
        return '<path d="M18 6 6 18"/><path d="m6 6 12 12"/>'
      case "history":
        return '<path d="M3 12a9 9 0 1 0 9-9 9.75 9.75 0 0 0-6.74 2.74L3 8"/><path d="M3 3v5h5"/><path d="M12 7v5l4 2"/>'
      case "search":
        return '<circle cx="11" cy="11" r="8"/><path d="m21 21-4.3-4.3"/>'
      case "wifi":
        return '<path d="M12 20h.01"/><path d="M2 8.82a15 15 0 0 1 20 0"/><path d="M5 12.859a10 10 0 0 1 14 0"/><path d="M8.5 16.429a5 5 0 0 1 7 0"/>'
      case "globe":
        return '<circle cx="12" cy="12" r="10"/><path d="M12 2a14.5 14.5 0 0 0 0 20 14.5 14.5 0 0 0 0-20"/><path d="M2 12h20"/>'
      case "bar-chart":
        return '<path d="M18 20V10"/><path d="M12 20V4"/><path d="M6 20v-6"/>'
      default:
        return ""
    }
  }

  readonly property string _svgDataUri: {
    var body = _paths(root.name)
    if (!body) return ""
    var hex = _hexColor(root.color)
    var svg = '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="' + hex +
      '" stroke-width="' + root.strokeWidth + '" stroke-linecap="round" stroke-linejoin="round">' + body + '</svg>'
    return "data:image/svg+xml;utf8," + encodeURIComponent(svg)
  }

  Image {
    anchors.fill: parent
    source: root._svgDataUri
    sourceSize: Qt.size(Math.max(16, Math.ceil(root.size * 2)), Math.max(16, Math.ceil(root.size * 2)))
    smooth: true
    mipmap: true
    opacity: root.color.a
    fillMode: Image.PreserveAspectFit
  }
}
