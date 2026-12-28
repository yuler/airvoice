import QtQuick
import QtQuick.Layouts
import qs.Commons
import qs.Commons as Commons

// Compact footer version / DEV badge.
// - DEV (plugin symlink OR dev daemon): [DEV] branch@hash [*] + mini Reload icon
// - Prod: subtle vX.Y.Z
Item {
  id: root

  property var daemon: null
  property var strings: null
  property color foreground: Commons.Color.foreground
  property color accent: Commons.Color.accent
  property color urgent: Commons.Color.urgent
  property color dim: Qt.darker(foreground, 1.45)
  property string fontFamily: Style.font.family

  readonly property var info: daemon ? daemon.devInfo : null
  readonly property bool pluginIsDev: info !== null && info !== undefined && info.plugin_dev === true
  readonly property string daemonVersion: (daemon && daemon.status && daemon.status.daemon_version)
    ? String(daemon.status.daemon_version).trim()
    : ""
  readonly property bool daemonIsDev: daemonVersion === "dev"
    || daemonVersion.indexOf("dev+") === 0
    || daemonVersion.indexOf("dev-") === 0
    || (daemon && daemon.status && daemon.status.channel === "dev")
  readonly property bool isDev: pluginIsDev || daemonIsDev

  readonly property string prodVersionLabel: {
    var raw = daemonVersion
    if (!raw && info && info.plugin_version) raw = String(info.plugin_version).trim()
    if (!raw) return ""
    return raw.charAt(0) === "v" ? raw : ("v" + raw)
  }

  readonly property string devDetailLabel: {
    if (pluginIsDev) {
      var branch = info && info.branch ? String(info.branch) : ""
      var commit = info && info.commit ? String(info.commit) : ""
      var tag = info && info.tag ? String(info.tag) : ""
      var dirty = info && info.dirty === true
      var ref = branch && commit ? (branch + "@" + commit) : (commit || branch || "local")
      if (tag) ref = tag + " (" + ref + ")"
      if (dirty) ref += "*"
      return ref
    }
    if (daemonIsDev) {
      return daemonVersion.replace(/^dev[+-]/, "") || "dev"
    }
    return ""
  }

  function t(key, fallback) {
    if (!strings) return fallback || key
    var val = strings.t(key)
    return (val && val !== key) ? val : (fallback || key)
  }

  function alpha(c, a) {
    return Qt.rgba(c.r, c.g, c.b, a)
  }

  readonly property bool hasLabel: isDev || prodVersionLabel.length > 0

  visible: hasLabel
  implicitWidth: row.implicitWidth
  implicitHeight: row.implicitHeight

  Row {
    id: row
    spacing: Style.space(5)

    Rectangle {
      visible: root.isDev
      anchors.verticalCenter: parent.verticalCenter
      implicitWidth: devTxt.implicitWidth + Style.space(8)
      implicitHeight: Style.space(16)
      radius: Math.min(2, Style.cornerRadius)
      color: root.alpha(root.accent, 0.20)
      border.width: 1
      border.color: root.alpha(root.accent, 0.35)

      Text {
        id: devTxt
        anchors.centerIn: parent
        textFormat: Text.PlainText
        text: root.t("dev.badge", "DEV")
        color: root.accent
        font.family: root.fontFamily
        font.pixelSize: Math.max(9, Style.font.caption - 2)
        font.bold: true
      }
    }

    Text {
      anchors.verticalCenter: parent.verticalCenter
      textFormat: Text.PlainText
      text: root.isDev ? root.devDetailLabel : root.prodVersionLabel
      color: (root.isDev && root.pluginIsDev && root.info && root.info.dirty === true)
        ? root.urgent
        : root.dim
      opacity: root.isDev ? 0.92 : 0.65
      font.family: root.fontFamily
      font.pixelSize: Math.max(10, Style.font.caption - 1)
    }

    Item {
      visible: root.isDev
      anchors.verticalCenter: parent.verticalCenter
      implicitWidth: Style.space(18)
      implicitHeight: Style.space(18)

      Rectangle {
        anchors.fill: parent
        radius: Math.min(2, Style.cornerRadius)
        color: reloadMouse.containsMouse
          ? root.alpha(root.accent, 0.22)
          : root.alpha(root.foreground, 0.06)
        border.width: 1
        border.color: reloadMouse.containsMouse
          ? root.alpha(root.accent, 0.45)
          : root.alpha(root.foreground, 0.12)
      }

      SvgIcon {
        anchors.centerIn: parent
        name: "refresh"
        size: Style.space(10)
        color: reloadMouse.containsMouse ? root.accent : root.dim
      }

      MouseArea {
        id: reloadMouse
        anchors.fill: parent
        hoverEnabled: true
        cursorShape: Qt.PointingHandCursor
        enabled: root.daemon !== null && !root.daemon.pluginReloading
        onClicked: if (root.daemon) root.daemon.reloadPlugin()
      }
    }
  }
}
