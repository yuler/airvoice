import QtQuick
import qs.Commons

// Airvoice bar icon: crisp microphone capsule with cradle + flanking sound waves.
// Drawn on Canvas so it stays sharp at any scale and tracks the active Omarchy theme color.
Item {
  id: root

  property real iconSize: Style.bar.iconCanvas
  property color color: Color.foreground
  property bool connected: false
  property bool listening: false
  property bool hasError: false

  implicitWidth: iconSize
  implicitHeight: iconSize
  width: iconSize
  height: iconSize

  onColorChanged: canvas.requestPaint()
  onConnectedChanged: canvas.requestPaint()
  onListeningChanged: canvas.requestPaint()
  onHasErrorChanged: canvas.requestPaint()
  onIconSizeChanged: canvas.requestPaint()

  Canvas {
    id: canvas
    anchors.fill: parent
    antialiasing: true
    renderStrategy: Canvas.Threaded

    onPaint: {
      var ctx = getContext("2d")
      var w = width
      var h = height
      ctx.reset()
      ctx.clearRect(0, 0, w, h)

      var s = Math.min(w, h)
      var ox = (w - s) / 2
      var oy = (h - s) / 2
      var lw = Math.max(1.3, s * 0.088)

      ctx.strokeStyle = root.color
      ctx.fillStyle = root.color
      ctx.lineWidth = lw
      ctx.lineCap = "round"
      ctx.lineJoin = "round"

      // 1. Microphone capsule
      var cx = ox + s * 0.50
      var capW = s * 0.24
      var capH = s * 0.42
      var capX = cx - capW / 2
      var capY = oy + s * 0.14
      var capR = capW / 2

      ctx.beginPath()
      ctx.moveTo(capX + capR, capY)
      ctx.arcTo(capX + capW, capY, capX + capW, capY + capR, capR)
      ctx.lineTo(capX + capW, capY + capH - capR)
      ctx.arcTo(capX + capW, capY + capH, capX + capR, capY + capH, capR)
      ctx.arcTo(capX, capY + capH, capX, capY + capH - capR, capR)
      ctx.lineTo(capX, capY + capR)
      ctx.arcTo(capX, capY, capX + capR, capY, capR)
      ctx.closePath()
      if (root.listening) {
        ctx.fill()
      } else {
        ctx.stroke()
      }

      // 2. Cradle U-arc
      var arcR = s * 0.22
      var arcY = oy + s * 0.48
      ctx.beginPath()
      ctx.arc(cx, arcY, arcR, 0.08 * Math.PI, 0.92 * Math.PI, false)
      ctx.stroke()

      // 3. Stand stem + base
      ctx.beginPath()
      ctx.moveTo(cx, arcY + arcR)
      ctx.lineTo(cx, oy + s * 0.86)
      ctx.moveTo(cx - s * 0.13, oy + s * 0.86)
      ctx.lineTo(cx + s * 0.13, oy + s * 0.86)
      ctx.stroke()

      // 4. Flanking air waves when connected or listening
      if (root.connected || root.listening) {
        ctx.lineWidth = Math.max(1.1, s * 0.072)
        // Left wave
        ctx.beginPath()
        ctx.arc(cx, oy + s * 0.36, s * 0.36, 0.78 * Math.PI, 1.22 * Math.PI, false)
        ctx.stroke()
        // Right wave
        ctx.beginPath()
        ctx.arc(cx, oy + s * 0.36, s * 0.36, -0.22 * Math.PI, 0.22 * Math.PI, false)
        ctx.stroke()
      }
    }
  }
}
