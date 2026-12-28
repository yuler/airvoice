import QtQuick
import Quickshell.Io
import qs.Commons as Commons

// Plugin strings with an Airvoice-owned language choice. Commons.Translations
// always follows the Omarchy language, so this keeps the same flat-catalog
// lookup but picks the language from the daemon setting:
//   "" or "en-US" -> English (default), "zh-CN" -> Chinese,
//   "system"      -> the language picked under Omarchy Setup > Language.
// Missing strings fall back to en.json, then to the given fallback or key.
QtObject {
  id: root

  property var directory: ""
  property string preference: ""

  readonly property string language: {
    if (preference === "zh-CN") return "zh-CN"
    if (preference === "system") {
      var sys = String(Commons.I18n.language || "en")
      return sys.indexOf("zh") === 0 ? "zh-CN" : sys
    }
    return "en"
  }

  readonly property string directoryPath: String(directory).replace(/^file:\/\//, "").replace(/\/+$/, "")
  readonly property var englishStrings: parseCatalog(englishFile.text())
  readonly property var languageStrings: parseCatalog(languageFile.text())
  readonly property var strings: {
    var merged = ({})
    for (var k in root.englishStrings) merged[k] = root.englishStrings[k]
    for (var k2 in root.languageStrings) merged[k2] = root.languageStrings[k2]
    return merged
  }

  function t(key, fallback) {
    var value = root.strings[key]
    if (typeof value === "string" && value.length > 0) return value
    return fallback !== undefined ? fallback : key
  }

  function parseCatalog(raw) {
    try {
      var parsed = JSON.parse(raw || "{}")
      return (parsed && typeof parsed === "object" && !Array.isArray(parsed)) ? parsed : ({})
    } catch (e) {
      return ({})
    }
  }

  function catalogPath(code) {
    return root.directoryPath !== "" ? root.directoryPath + "/" + code + ".json" : ""
  }

  property FileView englishFile: FileView {
    path: root.catalogPath("en")
    watchChanges: true
    printErrors: false
    blockLoading: true
    onFileChanged: reload()
  }

  property FileView languageFile: FileView {
    path: root.language !== "en" ? root.catalogPath(root.language) : ""
    watchChanges: true
    printErrors: false
    blockLoading: true
    onFileChanged: reload()
  }
}
