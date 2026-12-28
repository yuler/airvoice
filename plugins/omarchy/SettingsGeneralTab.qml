import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import qs.Commons
import qs.Commons as Commons
import qs.Ui

// General settings tab: UI language, systemd autostart & restart, preferred voice device,
// copyable Hyprland keybind snippet, and confirmed Clear History.
Column {
  id: root

  property var daemon: null
  property var strings: null
  property bool showHints: false
  property color foreground: Commons.Color.foreground
  property color accent: Commons.Color.accent
  property color urgent: Commons.Color.urgent
  property color dim: Qt.darker(foreground, 1.45)
  property string fontFamily: Style.font.family

  property bool confirmingClear: false
  property bool shortcutCopied: false

  readonly property bool inputFocused: voiceDeviceField.activeFocus
  readonly property string hyprlandSnippet:
    "# Trigger remote phone voice input via Airvoice\n" +
    "o.bind(\"ALT, SPACE\", \"airvoice trigger\")"

  signal toggleHints()

  spacing: Style.space(8)

  function t(key) {
    return strings ? strings.t(key) : key
  }

  function alpha(c, a) {
    return Qt.rgba(c.r, c.g, c.b, a)
  }

  function syncFromStatus() {
    if (!daemon || !daemon.status) return
    voiceDeviceField.text = String(daemon.status.voice_device || "")
  }

  function resetTransient() {
    root.confirmingClear = false
  }

  function saveVoiceDevice() {
    if (daemon && !daemon.busy) {
      daemon.setVoiceDevice(voiceDeviceField.text.trim())
    }
  }

  function copyBindings() {
    if (!daemon) return
    daemon.copyText(root.hyprlandSnippet)
    root.shortcutCopied = true
    shortcutCopiedTimer.restart()
  }

  function handleEscape() {
    if (root.confirmingClear) {
      root.confirmingClear = false
      return true
    }
    return false
  }

  function handleKey(event) {
    var shift = (event.modifiers & Qt.ShiftModifier) !== 0
    var text = String(event.text || "")

    if (root.confirmingClear) {
      if (event.key === Qt.Key_Return || event.key === Qt.Key_Enter) {
        root.confirmingClear = false
        if (daemon) daemon.clearHistory()
        return true
      }
      return false
    }

    if (text === "r") {
      if (daemon) {
        if (daemon.daemonConnected) daemon.restartDaemon()
        else daemon.startDaemon()
      }
      return true
    }
    if (text === "c") {
      root.copyBindings()
      return true
    }
    if (shift && event.key === Qt.Key_Delete) {
      if (daemon && daemon.history.length > 0) root.confirmingClear = true
      return true
    }
    return false
  }

  Timer {
    id: shortcutCopiedTimer
    interval: 1500
    repeat: false
    onTriggered: root.shortcutCopied = false
  }

  // ---------- Language ----------
  Column {
    width: parent.width
    spacing: Style.space(4)

    Text {
      width: parent.width
      textFormat: Text.PlainText
      text: root.t("settings.language")
      color: root.foreground
      font.family: root.fontFamily
      font.pixelSize: Style.font.caption
      font.bold: true
    }

    RowLayout {
      width: parent.width
      spacing: Style.space(4)

      Repeater {
        // "" (unset) and "en-US" both mean English, the default.
        model: [
          { value: "en-US", label: "English" },
          { value: "zh-CN", label: "简体中文" },
          { value: "system", label: root.t("settings.languageSystem") }
        ]

        Button {
          required property var modelData
          readonly property string current: (daemon && daemon.language) ? daemon.language : "en-US"
          Layout.fillWidth: true
          text: String(modelData.label)
          bordered: true
          selected: current === String(modelData.value)
          foreground: root.foreground
          accent: root.accent
          fontFamily: root.fontFamily
          fontSize: Math.max(10, Style.font.caption - 1)
          horizontalPadding: Style.space(6)
          verticalPadding: Style.space(4)
          onClicked: if (daemon && !daemon.busy && !selected) daemon.setLanguage(String(modelData.value))
        }
      }
    }
  }

  PanelSeparator {
    width: parent.width
    foreground: root.foreground
  }

  // ---------- Systemd Autostart Row ----------
  RowLayout {
    width: parent.width
    spacing: Style.space(8)

    Column {
      Layout.fillWidth: true
      spacing: Style.space(1)

      Text {
        width: parent.width
        textFormat: Text.PlainText
        text: root.t("settings.autostart")
        color: root.foreground
        font.family: root.fontFamily
        font.pixelSize: Style.font.caption
        font.bold: true
      }

      Text {
        width: parent.width
        textFormat: Text.PlainText
        text: root.t("settings.autostartDesc")
        color: root.dim
        font.family: root.fontFamily
        font.pixelSize: Math.max(9, Style.font.caption - 2)
        wrapMode: Text.WordWrap
      }
    }

    Button {
      text: (daemon && daemon.systemdEnabled) ? root.t("state.on") : root.t("state.off")
      bordered: true
      selected: daemon !== null && daemon.systemdEnabled
      foreground: root.foreground
      accent: root.accent
      fontFamily: root.fontFamily
      fontSize: Math.max(10, Style.font.caption - 1)
      horizontalPadding: Style.space(8)
      verticalPadding: Style.space(3)
      opacity: (daemon && daemon.systemdBusy) ? 0.55 : 1.0
      onClicked: if (daemon && !daemon.systemdBusy) daemon.setSystemdEnabled(!daemon.systemdEnabled)
    }
  }

  Text {
    visible: daemon !== null && daemon.systemdError !== ""
    width: parent.width
    textFormat: Text.PlainText
    text: daemon ? daemon.systemdError : ""
    color: root.urgent
    font.family: root.fontFamily
    font.pixelSize: Math.max(9, Style.font.caption - 2)
    wrapMode: Text.WordWrap
  }

  // ---------- Daemon Service Control ----------
  RowLayout {
    width: parent.width
    spacing: Style.space(6)

    Text {
      Layout.fillWidth: true
      textFormat: Text.PlainText
      text: root.t("settings.daemonControl")
      color: root.dim
      font.family: root.fontFamily
      font.pixelSize: Style.font.caption
    }

    Item {
      implicitWidth: restartBtn.implicitWidth
      implicitHeight: restartBtn.implicitHeight

      IconButton {
        id: restartBtn
        iconName: "refresh"
        text: (daemon && daemon.daemonConnected) ? root.t("action.restartDaemon") : root.t("action.startDaemon")
        bordered: true
        foreground: root.foreground
        accent: root.accent
        fontFamily: root.fontFamily
        fontSize: Math.max(10, Style.font.caption - 1)
        horizontalPadding: Style.space(8)
        verticalPadding: Style.space(3)
        onClicked: {
          if (!daemon) return
          if (daemon.daemonConnected) daemon.restartDaemon()
          else daemon.startDaemon()
        }
      }

      HotkeyBadge {
        label: "r"
        shown: root.showHints
        mode: "corner"
        accent: root.accent
        fontFamily: root.fontFamily
      }
    }
  }

  PanelSeparator {
    width: parent.width
    foreground: root.foreground
  }

  // ---------- Preferred Voice Target Device ----------
  Column {
    width: parent.width
    spacing: Style.space(4)

    Text {
      width: parent.width
      textFormat: Text.PlainText
      text: root.t("settings.voiceDevice")
      color: root.foreground
      font.family: root.fontFamily
      font.pixelSize: Style.font.caption
      font.bold: true
    }

    RowLayout {
      width: parent.width
      spacing: Style.space(6)

      TextField {
        id: voiceDeviceField
        Layout.fillWidth: true
        placeholderText: root.t("settings.voiceDevicePlaceholder")
        color: root.foreground
        placeholderTextColor: root.dim
        font.family: root.fontFamily
        font.pixelSize: Style.font.caption
        background: Rectangle {
          radius: Math.min(2, Style.cornerRadius)
          color: root.alpha(root.foreground, 0.05)
          border.width: 1
          border.color: voiceDeviceField.activeFocus ? root.accent : root.alpha(root.foreground, 0.16)
        }
        onAccepted: root.saveVoiceDevice()
      }

      Button {
        text: root.t("action.save")
        bordered: true
        foreground: root.foreground
        accent: root.accent
        fontFamily: root.fontFamily
        fontSize: Math.max(10, Style.font.caption - 1)
        horizontalPadding: Style.space(8)
        verticalPadding: Style.space(4)
        onClicked: root.saveVoiceDevice()
      }
    }
  }

  PanelSeparator {
    width: parent.width
    foreground: root.foreground
  }

  // ---------- Hyprland Keybind Snippet (read-only, copyable) ----------
  Column {
    width: parent.width
    spacing: Style.space(4)

    RowLayout {
      width: parent.width
      spacing: Style.space(6)

      Text {
        Layout.fillWidth: true
        textFormat: Text.PlainText
        text: root.t("settings.hyprlandTitle")
        color: root.foreground
        font.family: root.fontFamily
        font.pixelSize: Style.font.caption
        font.bold: true
      }

      Item {
        implicitWidth: copyBindBtn.implicitWidth
        implicitHeight: copyBindBtn.implicitHeight

        IconButton {
          id: copyBindBtn
          iconName: root.shortcutCopied ? "check" : "copy"
          text: root.shortcutCopied ? root.t("action.copied") : root.t("action.copy")
          bordered: true
          selected: root.shortcutCopied
          foreground: root.foreground
          accent: root.accent
          fontFamily: root.fontFamily
          fontSize: Math.max(10, Style.font.caption - 1)
          horizontalPadding: Style.space(6)
          verticalPadding: Style.space(2)
          onClicked: root.copyBindings()
        }

        HotkeyBadge {
          label: "c"
          shown: root.showHints
          mode: "corner"
          accent: root.accent
          fontFamily: root.fontFamily
        }
      }
    }

    Rectangle {
      width: parent.width
      implicitHeight: snippetTxt.implicitHeight + Style.space(10)
      radius: Math.min(2, Style.cornerRadius)
      color: root.alpha(root.foreground, 0.05)
      border.width: 1
      border.color: root.alpha(root.foreground, 0.10)

      Text {
        id: snippetTxt
        anchors.left: parent.left
        anchors.right: parent.right
        anchors.verticalCenter: parent.verticalCenter
        anchors.leftMargin: Style.space(8)
        anchors.rightMargin: Style.space(8)
        textFormat: Text.PlainText
        text: root.hyprlandSnippet
        color: root.dim
        font.family: root.fontFamily
        font.pixelSize: Math.max(9, Style.font.caption - 2)
        wrapMode: Text.WrapAnywhere
      }
    }
  }

  PanelSeparator {
    width: parent.width
    foreground: root.foreground
  }

  // ---------- Clear History ----------
  RowLayout {
    width: parent.width
    spacing: Style.space(6)

    Text {
      Layout.fillWidth: true
      textFormat: Text.PlainText
      text: root.t("settings.clearHistory")
      color: root.dim
      font.family: root.fontFamily
      font.pixelSize: Style.font.caption
    }

    IconButton {
      visible: !root.confirmingClear
      iconName: "trash"
      text: root.t("action.clear")
      bordered: true
      foreground: root.urgent
      accent: root.urgent
      fontFamily: root.fontFamily
      fontSize: Math.max(10, Style.font.caption - 1)
      horizontalPadding: Style.space(8)
      verticalPadding: Style.space(3)
      onClicked: root.confirmingClear = true
    }

    Button {
      visible: root.confirmingClear
      text: root.t("action.confirmClear")
      bordered: true
      foreground: root.urgent
      accent: root.urgent
      fontFamily: root.fontFamily
      fontSize: Math.max(10, Style.font.caption - 1)
      horizontalPadding: Style.space(8)
      verticalPadding: Style.space(3)
      onClicked: {
        root.confirmingClear = false
        if (daemon) daemon.clearHistory()
      }
    }

    Button {
      visible: root.confirmingClear
      text: root.t("action.cancel")
      bordered: true
      foreground: root.dim
      accent: root.accent
      fontFamily: root.fontFamily
      fontSize: Math.max(10, Style.font.caption - 1)
      horizontalPadding: Style.space(6)
      verticalPadding: Style.space(3)
      onClicked: root.confirmingClear = false
    }
  }
}
