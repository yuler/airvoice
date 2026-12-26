//go:build linux

package omarchy

import (
	"archive/zip"
	"bytes"
	_ "embed"
	"fmt"
	"io/fs"
)

// Supported reports whether the current binary bundles Omarchy plugin assets.
const Supported = true

//go:embed bundle.zip
var embeddedBundleZip []byte

func openBundle() (*zip.Reader, error) {
	return zip.NewReader(bytes.NewReader(embeddedBundleZip), int64(len(embeddedBundleZip)))
}

// PluginFS returns the embedded Omarchy Shell plugin directory tree unpacked from bundle.zip.
func PluginFS() (fs.FS, error) {
	zr, err := openBundle()
	if err != nil {
		return nil, fmt.Errorf("open embedded omarchy bundle: %w", err)
	}
	return fs.Sub(zr, "plugin")
}

// AppIconPNG returns the embedded 256x256 Airvoice app icon PNG from bundle.zip.
func AppIconPNG() []byte {
	zr, err := openBundle()
	if err != nil {
		return nil
	}
	b, err := fs.ReadFile(zr, "airvoice.png")
	if err != nil {
		return nil
	}
	return b
}
