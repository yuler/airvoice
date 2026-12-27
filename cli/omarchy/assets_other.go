//go:build !linux

package omarchy

import "io/fs"

// Supported reports whether the current binary bundles Omarchy plugin assets.
const Supported = false

// PluginFS returns ErrUnsupportedOS on non-Linux builds.
func PluginFS() (fs.FS, error) {
	return nil, ErrUnsupportedOS
}

// AppIconPNG returns nil on non-Linux builds.
func AppIconPNG() []byte {
	return nil
}
