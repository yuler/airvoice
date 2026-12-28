package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/yuler/airvoice/cli/config"
	"github.com/yuler/airvoice/cli/daemon"
	"github.com/yuler/airvoice/cli/history"
	"github.com/yuler/airvoice/cli/instance"
	"github.com/yuler/airvoice/cli/notify"
)

func runDaemon(args []string) int {
	var socketPath string
	fs := flag.NewFlagSet("airvoice daemon", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage:\n  airvoice daemon [--socket <path>]\n")
	}
	fs.StringVar(&socketPath, "socket", "", "Unix domain socket path (default $XDG_STATE_HOME/airvoice/daemon.sock)")
	if err := fs.Parse(args); err != nil {
		return 1
	}
	if fs.NArg() > 0 {
		fs.Usage()
		return 1
	}

	lock, err := instance.Acquire(config.LockPath(), instance.KindDaemon)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 1
	}
	defer lock.Release()

	d, err := daemon.New(daemon.Options{
		SettingsPath: config.Path(),
		SocketPath:   socketPath,
		HistoryPath:  history.DefaultPath(),
		Version:      productVersion(),
		Channel:      channel,
		Lock:         lock,
		Notifier:     notify.New(),
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 1
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := d.Run(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "Daemon failed: %v\n", err)
		return 1
	}
	return 0
}
