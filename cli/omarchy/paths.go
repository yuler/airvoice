package omarchy

//go:generate go run ./gen_bundle.go

import (
	"errors"
	"os"
	"path/filepath"
)

const (
	PluginID        = "airvoice"
	ServiceName     = "airvoice.service"
	managedFileName = ".airvoice-managed"
)

// ErrUnsupportedOS is returned when Omarchy integration is invoked on non-Linux systems.
var ErrUnsupportedOS = errors.New("omarchy integration is only supported on Linux")

// Paths holds the XDG user paths touched by the Omarchy integration.
type Paths struct {
	HomeDir    string
	ConfigHome string
	DataHome   string
}

// DefaultPaths resolves user XDG directories from the environment.
func DefaultPaths() (Paths, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return Paths{}, err
	}
	configHome := os.Getenv("XDG_CONFIG_HOME")
	if configHome == "" {
		configHome = filepath.Join(home, ".config")
	}
	dataHome := os.Getenv("XDG_DATA_HOME")
	if dataHome == "" {
		dataHome = filepath.Join(home, ".local", "share")
	}
	return Paths{
		HomeDir:    home,
		ConfigHome: configHome,
		DataHome:   dataHome,
	}, nil
}

func (p Paths) PluginDir() string {
	return filepath.Join(p.ConfigHome, "omarchy", "plugins", PluginID)
}

func (p Paths) MarkerPath() string {
	return filepath.Join(p.PluginDir(), managedFileName)
}

func (p Paths) ShellConfigPath() string {
	return filepath.Join(p.ConfigHome, "omarchy", "shell.json")
}

func (p Paths) DesktopFilePath() string {
	return filepath.Join(p.DataHome, "applications", PluginID+".desktop")
}

func (p Paths) IconPath() string {
	return filepath.Join(p.DataHome, "icons", "hicolor", "256x256", "apps", PluginID+".png")
}

func (p Paths) SystemdUnitPath() string {
	return filepath.Join(p.ConfigHome, "systemd", "user", ServiceName)
}
