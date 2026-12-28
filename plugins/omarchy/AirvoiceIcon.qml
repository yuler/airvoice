import QtQuick
import qs.Commons

// Airvoice bar icon: the app logo's five waveform bars plus the top-right dot,
// with the same geometry and pulse frames as the macOS tray icon
// (desktop/dock_icon.go). Bars use `color`; state shows on the dot.
// pulse() plays the incoming-message animation (3 cycles); `listening` loops it.
Item {
  id: root

  property real iconSize: Style.bar.iconCanvas
  property color color: Color.foreground
  property color dotColor: color
  property bool listening: false

  // Same frames and timing as the macOS tray animation.
  readonly property var frames: [0.72, 0.86, 1, 1.18, 1, 0.86, 0.72, 1]
  readonly property int pulseCycles: 3
  property real barScale: 1
  property int _frame: 0
  property int _framesLeft: 0

  implicitWidth: iconSize
  implicitHeight: iconSize
  width: iconSize
  height: iconSize

  function pulse() {
    _framesLeft = Math.max(_framesLeft, frames.length * pulseCycles)
    frameTimer.start()
  }

  onColorChanged: canvas.requestPaint()
  onDotColorChanged: canvas.requestPaint()
  onBarScaleChanged: canvas.requestPaint()
  onIconSizeChanged: canvas.requestPaint()
  onListeningChanged: if (listening) frameTimer.start()

  Timer {
    id: frameTimer
    interval: 114
    repeat: true
    onTriggered: {
      if (root._framesLeft > 0) root._framesLeft--
      root._frame = (root._frame + 1) % root.frames.length
      root.barScale = root.frames[root._frame]
      if (root._framesLeft === 0 && !root.listening && root._frame === root.frames.length - 1) {
        stop()
        root.barScale = 1
      }
    }
  }

  Canvas {
    id: canvas
    anchors.fill: parent
    antialiasing: true
    renderStrategy: Canvas.Threaded

    // Tray geometry on a 72px canvas, scaled to the bar icon size.
    readonly property var ratios: [0.34, 0.66, 1.00, 0.58, 0.34]

    function capsule(ctx, cx, top, bottom, r) {
      ctx.beginPath()
      ctx.arc(cx, top, r, Math.PI, 0, false)
      ctx.lineTo(cx + r, bottom)
      ctx.arc(cx, bottom, r, 0, Math.PI, false)
      ctx.closePath()
      ctx.fill()
    }

    onPaint: {
      var ctx = getContext("2d")
      ctx.reset()
      ctx.clearRect(0, 0, width, height)

      var s = Math.min(width, height)
      var k = s / 72
      var ox = (width - s) / 2
      var oy = (height - s) / 2
      var barW = 8.8 * k
      var gap = 6.0 * k
      var r = barW / 2
      var n = ratios.length
      var startX = ox + (s - (n * barW + (n - 1) * gap)) / 2 + r
      var centerY = oy + s / 2
      var maxHalf = s / 2 - 1.5 * k

      ctx.fillStyle = root.color
      for (var i = 0; i < n; i++) {
        var half = Math.min(maxHalf, Math.max(r, s * 0.80 * ratios[i] * root.barScale / 2))
        var cx = startX + i * (barW + gap)
        capsule(ctx, cx, centerY - half + r, centerY + half - r, r)
      }

      ctx.fillStyle = root.dotColor
      ctx.beginPath()
      ctx.arc(ox + 64.0 * k, oy + 10.5 * k, 5.5 * k, 0, 2 * Math.PI, false)
      ctx.fill()
    }
  }
}
