package main

import (
	"bytes"
	_ "embed"
	"image/png"

	"github.com/egoist/mygo/ui"
)

//go:embed logo.png
var logoPNG []byte

var logoBitmap *ui.Bitmap

func init() {
	img, err := png.Decode(bytes.NewReader(logoPNG))
	if err != nil {
		return
	}
	logoBitmap = ui.NewBitmap(img)
}
