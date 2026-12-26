package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/yuler/airvoice/cli/omarchy"
)

func runOmarchy(args []string) int {
	if len(args) == 0 || isHelp(args[0]) {
		printOmarchyUsage()
		return 0
	}
	switch args[0] {
	case "install":
		return runOmarchyInstall(args[1:])
	case "uninstall":
		return runOmarchyUninstall(args[1:])
	case "status":
		return runOmarchyStatus(args[1:])
	default:
		printOmarchyUsage()
		return 1
	}
}

func printOmarchyUsage() {
	fmt.Fprintf(os.Stderr, "Usage:\n")
	fmt.Fprintf(os.Stderr, "  airvoice omarchy install [--link <dir>] [--no-bar] [--no-desktop] [--no-systemd]\n")
	fmt.Fprintf(os.Stderr, "  airvoice omarchy uninstall\n")
	fmt.Fprintf(os.Stderr, "  airvoice omarchy status [--json]\n")
}

func runOmarchyInstall(args []string) int {
	var linkDir string
	var noBar, noDesktop, noSystemd, upgradeOnly bool

	fs := flag.NewFlagSet("airvoice omarchy install", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	fs.StringVar(&linkDir, "link", "", "symlink a local plugins/omarchy directory for development")
	fs.BoolVar(&noBar, "no-bar", false, "do not enable the widget in the Omarchy bar")
	fs.BoolVar(&noDesktop, "no-desktop", false, "do not install the .desktop launcher and app icon")
	fs.BoolVar(&noSystemd, "no-systemd", false, "do not install or enable the systemd user service")
	fs.BoolVar(&upgradeOnly, "upgrade", false, "only refresh an existing CLI-managed install")
	if err := fs.Parse(args); err != nil {
		return 1
	}
	if fs.NArg() > 0 {
		printOmarchyUsage()
		return 1
	}

	paths, err := omarchy.DefaultPaths()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 1
	}

	binPath := ""
	if exe, err := os.Executable(); err == nil {
		if resolved, err := filepath.EvalSymlinks(exe); err == nil {
			binPath = resolved
		} else {
			binPath = exe
		}
	}

	err = omarchy.Install(context.Background(), paths, omarchy.ExecRunner{}, omarchy.InstallOptions{
		LinkDir:    linkDir,
		NoBar:      noBar,
		NoDesktop:  noDesktop,
		NoSystemd:  noSystemd,
		Upgrade:    upgradeOnly,
		BinaryPath: binPath,
		Version:    productVersion(),
		Out:        os.Stdout,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 1
	}
	return 0
}

func runOmarchyUninstall(args []string) int {
	fs := flag.NewFlagSet("airvoice omarchy uninstall", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	if err := fs.Parse(args); err != nil {
		return 1
	}
	if fs.NArg() > 0 {
		printOmarchyUsage()
		return 1
	}

	paths, err := omarchy.DefaultPaths()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 1
	}
	if err := omarchy.Uninstall(context.Background(), paths, omarchy.ExecRunner{}, os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 1
	}
	return 0
}

func runOmarchyStatus(args []string) int {
	var asJSON bool
	fs := flag.NewFlagSet("airvoice omarchy status", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	fs.BoolVar(&asJSON, "json", false, "print status as JSON")
	if err := fs.Parse(args); err != nil {
		return 1
	}
	if fs.NArg() > 0 {
		printOmarchyUsage()
		return 1
	}

	paths, err := omarchy.DefaultPaths()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 1
	}
	rep := omarchy.Status(context.Background(), paths, omarchy.ExecRunner{})
	if asJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(rep); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return 1
		}
		return 0
	}
	fmt.Fprint(os.Stdout, rep.Format())
	return 0
}
