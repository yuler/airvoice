import QtQuick
import qs.Commons
import "QRCode.js" as QR

// Crisp, zero-dependency QR code renderer with a clean white quiet zone so
// phone cameras scan reliably regardless of the active Omarchy dark/light theme.
Rectangle {
  id: root

  property string value: ""
  property real qrSize: Style.space(180)
  readonly property var qrData: QR.encode(value)

  implicitWidth: qrSize
  implicitHeight: qrSize
  width: qrSize
  height: qrSize
  radius: Math.min(Style.space(6), Style.cornerRadius)
  color: "#ffffff"
  visible: qrData !== null

  onValueChanged: canvas.requestPaint()
  onQrSizeChanged: canvas.requestPaint()
  onQrDataChanged: canvas.requestPaint()
  onVisibleChanged: if (visible) canvas.requestPaint()

  Canvas {
    id: canvas
    anchors.fill: parent
    antialiasing: false
    onWidthChanged: requestPaint()
    onHeightChanged: requestPaint()

    onPaint: {
      var ctx = getContext("2d")
      ctx.reset()
      ctx.fillStyle = "#ffffff"
      ctx.fillRect(0, 0, width, height)

      var data = root.qrData
      if (!data || !data.size) return

      var quiet = 3
      var total = data.size + quiet * 2
      var minDim = Math.min(width, height)
      var cell = minDim / total
      var ox = (width - minDim) / 2
      var oy = (height - minDim) / 2

      ctx.fillStyle = "#111111"
      var mods = data.modules
      var n = data.size
      for (var r = 0; r < n; r++) {
        var y0 = Math.floor(oy + (r + quiet) * cell)
        var y1 = Math.ceil(oy + (r + quiet + 1) * cell)
        for (var c = 0; c < n; c++) {
          if (mods[r * n + c] === 1) {
            var x0 = Math.floor(ox + (c + quiet) * cell)
            var x1 = Math.ceil(ox + (c + quiet + 1) * cell)
            ctx.fillRect(x0, y0, x1 - x0, y1 - y0)
          }
        }
      }
    }
  }
}
