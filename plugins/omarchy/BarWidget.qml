import QtQuick
import Quickshell
import Quickshell.Io
import qs.Commons
import qs.Commons as Commons
import qs.Ui
import "Helpers.js" as Helpers

BarWidget {
  id: root
  moduleName: "airvoice"

  readonly property string pluginDir: {
    var here = Qt.resolvedUrl(".").toString()
    return here.replace(/^file:\/\//, "").replace(/\/$/, "")
  }

  readonly property bool opened: panelLoader.item ? panelLoader.item.opened === true : false
  readonly property bool popoutSwitchClosing: panelLoader.item ? panelLoader.item.popoutSwitchClosing === true : false

  function open() {
    if (panelLoader.item) panelLoader.item.open()
  }

  function close() {
    if (panelLoader.item) panelLoader.item.close()
  }

  function togglePanel() {
    if (panelLoader.item) panelLoader.item.toggle()
  }

  function closeForPopoutSwitch() {
    if (panelLoader.item) panelLoader.item.closeForPopoutSwitch()
  }

  function injectPanel() {
    var target = panelLoader.item
    if (!target) return
    if ("bar" in target) target.bar = root.bar
    if ("settings" in target) target.settings = root.settings
    if ("anchorItem" in target) target.anchorItem = button
    if ("hostWidget" in target) target.hostWidget = root
    if ("daemon" in target) target.daemon = daemonClient
    if ("strings" in target) target.strings = strings
  }

  implicitWidth: button.implicitWidth
  implicitHeight: button.implicitHeight

  onBarChanged: injectPanel()
  onSettingsChanged: injectPanel()

  Commons.Translations {
    id: strings
    directory: Qt.resolvedUrl("i18n")
  }

  DaemonClient {
    id: daemonClient
    pluginDir: root.pluginDir
    settings: root.settings
    strings: strings
  }

  Loader {
    id: panelLoader
    active: true
    source: Qt.resolvedUrl("Panel.qml")
    visible: false
    onLoaded: {
      root.injectPanel()
      Qt.callLater(root.injectPanel)
    }
  }

  IpcHandler {
    target: "airvoice"

    function open() { root.open() }
    function close() { root.close() }
    function show() { root.open() }
    function hide() { root.close() }
    function toggle() { root.togglePanel() }
    function trigger() { daemonClient.triggerVoice("toggle") }
    function startVoice() { daemonClient.triggerVoice("start") }
    function stopVoice() { daemonClient.triggerVoice("stop") }
  }

  readonly property color iconTint: {
    if (!daemonClient.daemonConnected) return button.foreground
    if (daemonClient.voiceListening) return Commons.Color.accent
    if (daemonClient.hasError) return Commons.Color.urgent
    return button.foreground
  }

  readonly property bool isDevBuild: {
    var info = daemonClient.devInfo
    if (info && info.plugin_dev === true) return true
    var ver = (daemonClient.status && daemonClient.status.daemon_version)
      ? String(daemonClient.status.daemon_version)
      : ""
    return ver === "dev" || ver.indexOf("dev+") === 0 || ver.indexOf("dev-") === 0
  }

  readonly property real iconAlpha: {
    if (!daemonClient.daemonConnected) return 0.45
    if (daemonClient.connected || daemonClient.voiceListening) return 1.0
    return 0.65
  }

  BarIconButton {
    id: button
    anchors.fill: parent
    bar: root.bar
    text: ""
    active: false

    iconComponent: Component {
      AirvoiceIcon {
        iconSize: Style.bar.iconCanvas
        color: root.iconTint
        opacity: root.iconAlpha
        connected: daemonClient.connected
        listening: daemonClient.voiceListening
        hasError: daemonClient.hasError
      }
    }

    tooltipText: {
      var title = root.isDevBuild ? "Airvoice [DEV]" : "Airvoice"
      if (!daemonClient.daemonConnected) {
        return title + "\n" + Helpers.neutralizeMarkup(strings.t("tooltip.daemonStopped"))
      }
      var badge = Helpers.statusBadgeInfo(daemonClient.status, strings)
      var lines = [title + " · " + Helpers.neutralizeMarkup(badge.label)]
      if (daemonClient.devices.length > 0 && daemonClient.devices[0].name) {
        lines.push(Helpers.neutralizeMarkup(String(daemonClient.devices[0].name)))
      }
      lines.push(Helpers.neutralizeMarkup(strings.t("tooltip.middleClickHint")))
      return lines.join("\n")
    }

    onPressed: function(b) {
      if (b === Qt.MiddleButton) {
        daemonClient.triggerVoice("toggle")
      } else {
        root.togglePanel()
      }
    }
  }
}
