import QtQuick
import Quickshell
import Quickshell.Io

// Manages Linux systemd user service (airvoice.service), pkexec firewall port allow
// (UFW or firewalld), dev-info inspection, and plugin rescan reload.
Item {
  id: root

  property string pluginDir: ""
  property var strings: null

  property bool systemdEnabled: false
  property bool systemdBusy: false
  property string systemdError: ""

  property bool firewallDismissed: false
  property bool firewallBusy: false
  property string firewallError: ""
  property int _lastBlockedPort: 0

  property var devInfo: null
  property bool pluginReloading: false

  signal firewallUpdated()

  property string _lastSystemdStderr: ""
  property string _lastFirewallStderr: ""

  onPluginDirChanged: {
    if (root.pluginDir !== "") root.refreshDevInfo()
  }

  Process {
    id: systemdCheckProc
    command: ["systemctl", "--user", "is-enabled", "airvoice.service"]
    running: false
    onExited: function(exitCode, exitStatus) {
      root.systemdEnabled = (exitCode === 0)
      root.systemdBusy = false
    }
  }

  Process {
    id: systemdActionProc
    running: false
    stderr: StdioCollector {
      waitForEnd: true
      onStreamFinished: {
        var msg = String(text || "").trim()
        if (msg) root._lastSystemdStderr = msg
      }
    }
    onExited: function(exitCode, exitStatus) {
      root.systemdError = exitCode !== 0 ? (root._lastSystemdStderr || "systemctl failed") : ""
      root._lastSystemdStderr = ""
      root.refreshSystemdStatus()
    }
  }

  Process {
    id: firewallAllowProc
    running: false
    stderr: StdioCollector {
      waitForEnd: true
      onStreamFinished: {
        var msg = String(text || "").trim()
        if (msg) root._lastFirewallStderr = msg
      }
    }
    onExited: function(exitCode, exitStatus) {
      root.firewallBusy = false
      if (exitCode !== 0) {
        root.firewallError = root._lastFirewallStderr || (root.strings ? root.strings.t("firewall.allowFailed") : "Authorization cancelled or failed")
      } else {
        root.firewallError = ""
      }
      root._lastFirewallStderr = ""
      root.firewallUpdated()
    }
  }

  Process {
    id: devInfoProc
    running: false
    stdout: StdioCollector {
      waitForEnd: true
      onStreamFinished: {
        var trimmed = String(text || "").trim()
        if (!trimmed) return
        try {
          root.devInfo = JSON.parse(trimmed)
        } catch (e) {}
      }
    }
  }

  Process {
    id: pluginReloadProc
    command: ["omarchy-shell", "-q", "shell", "rescanPlugins"]
    running: false
    onExited: function(exitCode, exitStatus) {
      root.pluginReloading = false
      root.refreshDevInfo()
    }
  }

  function syncBlockedPort(port) {
    var p = Number(port || 0)
    if (p !== root._lastBlockedPort) {
      root._lastBlockedPort = p
      root.firewallDismissed = false
    }
    if (p <= 0) root.firewallError = ""
  }

  function allowFirewallPort(frontend, port) {
    var p = Number(port || 0)
    if (root.firewallBusy || firewallAllowProc.running || p <= 0) return
    root.firewallBusy = true
    root.firewallError = ""
    root._lastFirewallStderr = ""

    var fw = String(frontend || "ufw").toLowerCase()
    if (fw === "firewalld") {
      firewallAllowProc.command = [
        "pkexec", "sh", "-c",
        "firewall-cmd --add-port=" + p + "/tcp --permanent && firewall-cmd --reload"
      ]
    } else {
      firewallAllowProc.command = [
        "pkexec", "ufw", "allow",
        String(p) + "/tcp",
        "comment", "Airvoice"
      ]
    }
    firewallAllowProc.running = true
  }

  function dismissFirewallWarning() {
    root.firewallDismissed = true
  }

  function refreshSystemdStatus() {
    if (systemdCheckProc.running) return
    systemdCheckProc.running = true
  }

  function setSystemdEnabled(enabled) {
    if (root.systemdBusy || systemdActionProc.running) return
    root.systemdBusy = true
    root.systemdError = ""
    root._lastSystemdStderr = ""
    if (enabled) {
      var unitSrc = root.pluginDir + "/systemd/airvoice.service"
      systemdActionProc.command = [
        "sh", "-c",
        "mkdir -p \"${XDG_CONFIG_HOME:-$HOME/.config}/systemd/user\" && " +
        "if [ ! -f \"${XDG_CONFIG_HOME:-$HOME/.config}/systemd/user/airvoice.service\" ] && [ -f \"$1\" ]; then cp \"$1\" \"${XDG_CONFIG_HOME:-$HOME/.config}/systemd/user/airvoice.service\"; fi && " +
        "systemctl --user daemon-reload && systemctl --user enable --now airvoice.service",
        "sh", unitSrc
      ]
    } else {
      systemdActionProc.command = ["systemctl", "--user", "disable", "--now", "airvoice.service"]
    }
    systemdActionProc.running = true
  }

  function startDaemon() {
    Quickshell.execDetached([
      "sh", "-c",
      "if systemctl --user cat airvoice.service >/dev/null 2>&1; then systemctl --user start airvoice.service; else nohup airvoice daemon >/dev/null 2>&1 & fi"
    ])
  }

  function restartDaemon() {
    Quickshell.execDetached([
      "sh", "-c",
      "if systemctl --user cat airvoice.service >/dev/null 2>&1; then systemctl --user restart airvoice.service; else pkill -f 'airvoice daemon' 2>/dev/null || true; sleep 0.2; nohup airvoice daemon >/dev/null 2>&1 & fi"
    ])
  }

  function refreshDevInfo() {
    if (!root.pluginDir || devInfoProc.running) return
    devInfoProc.command = ["python3", "-u", root.pluginDir + "/daemon_bridge.py", "dev-info"]
    devInfoProc.running = true
  }

  function reloadPlugin() {
    if (root.pluginReloading || pluginReloadProc.running) return
    root.pluginReloading = true
    pluginReloadProc.running = true
  }
}
