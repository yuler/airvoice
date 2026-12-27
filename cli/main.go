package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"strings"
	"syscall"
	"time"

	"github.com/yuler/airvoice/cli/config"
	"github.com/yuler/airvoice/cli/history"
	"github.com/yuler/airvoice/cli/instance"
	"github.com/yuler/airvoice/cli/pairing"
	"github.com/yuler/airvoice/cli/paste"
	"github.com/yuler/airvoice/cli/relayclient"
	"github.com/yuler/airvoice/cli/server"
	"github.com/yuler/airvoice/cli/upgrade"
)

// version is injected by release builds via -ldflags. go install leaves it as "dev"
// and productVersion falls back to the module version embedded in the binary.
var version = "dev"

// channel is optionally injected as "dev" by local dev builds.
var channel = ""

var (
	serveFn   = runServer
	daemonFn  = runDaemon
	omarchyFn = runOmarchy
	upgradeFn = runUpgrade
	triggerFn = runTrigger
)

type serveOptions struct {
	port         int
	portExplicit bool
	relay        bool
	relayURL     string
	relayAuthKey string
}

func (o serveOptions) useRelay() bool {
	return o.relay || strings.TrimSpace(o.relayURL) != ""
}

func parseServeFlags(args []string, errOut io.Writer) (serveOptions, error) {
	var opts serveOptions
	fs := flag.NewFlagSet("airvoice", flag.ContinueOnError)
	fs.SetOutput(errOut)
	fs.Usage = func() { writeUsage(errOut) }
	fs.IntVar(&opts.port, "port", config.DefaultPort, "port to listen on (LAN mode)")
	fs.IntVar(&opts.port, "p", config.DefaultPort, "port to listen on (shorthand)")
	fs.BoolVar(&opts.relay, "relay", false, "enable E2E cross-LAN relay mode")
	fs.StringVar(&opts.relayURL, "relay-url", "", "relay WebSocket URL (implicitly enables relay mode)")
	fs.StringVar(&opts.relayAuthKey, "relay-auth-key", "", "optional Bearer auth key for private relay server")
	if err := fs.Parse(args); err != nil {
		return serveOptions{}, err
	}
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "port" || f.Name == "p" {
			opts.portExplicit = true
		}
	})
	return opts, nil
}

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	if len(args) > 0 && isHelp(args[0]) {
		writeUsage(os.Stdout)
		return 0
	}

	if len(args) == 0 || strings.HasPrefix(args[0], "-") {
		return serveFn(args)
	}

	switch args[0] {
	case "daemon":
		return daemonFn(args[1:])
	case "omarchy":
		return omarchyFn(args[1:])
	case "upgrade":
		return upgradeFn(args[1:])
	case "trigger":
		return triggerFn(args[1:])
	case "version":
		fmt.Println("airvoice " + productVersion())
		return 0
	case "doctor":
		return paste.PrintDoctor(os.Stdout)
	case "stats":
		return runStats(args[1:])
	case "history":
		return runHistory(args[1:])
	case "settings":
		return runSettings()
	case "token":
		if len(args) < 2 || args[1] != "refresh" {
			printUsage()
			return 1
		}
		return runTokenRefresh()
	default:
		printUsage()
		return 1
	}
}

func runUpgrade(args []string) int {
	var checkOnly bool
	var targetVersion string

	fs := flag.NewFlagSet("airvoice upgrade", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage:\n  airvoice upgrade [--check] [--version X.Y.Z]\n")
	}
	fs.BoolVar(&checkOnly, "check", false, "check for updates without installing")
	fs.StringVar(&targetVersion, "version", "", "install a specific version (e.g. 0.4.8)")
	if err := fs.Parse(args); err != nil {
		return 1
	}
	if fs.NArg() > 0 {
		fs.Usage()
		return 1
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	if err := upgrade.Run(ctx, upgrade.Options{
		CurrentVersion: productVersion(),
		TargetVersion:  targetVersion,
		CheckOnly:      checkOnly,
		Out:            os.Stdout,
	}); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 1
	}
	if !checkOnly && runtime.GOOS == "linux" {
		if exe, err := os.Executable(); err == nil {
			realExe := upgrade.ResolveExecutablePath(exe)
			cmd := exec.CommandContext(ctx, realExe, "omarchy", "install", "--upgrade")
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr
			if err := cmd.Run(); err != nil {
				fmt.Fprintf(os.Stderr, "Warning: could not refresh Omarchy integration: %v\n", err)
			}
		}
	}
	return 0
}

func runSettings() int {
	path := config.Path()
	s, err := config.EnsureToken(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 1
	}
	display := s
	if strings.TrimSpace(display.RelayAuthKey) != "" {
		display.RelayAuthKey = "********"
	}
	data, err := json.MarshalIndent(display, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 1
	}
	fmt.Println(path)
	fmt.Println(string(data))
	return 0
}

func runTokenRefresh() int {
	s, err := config.RotateToken(config.Path())
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 1
	}
	fmt.Println(s.Token)
	return 0
}

func runServer(args []string) int {
	opts, err := parseServeFlags(args, os.Stderr)
	if err != nil {
		return 1
	}

	lock, err := instance.Acquire(config.LockPath(), instance.KindCLI)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 1
	}
	defer lock.Release()

	if opts.useRelay() {
		return runRelayServer(opts, lock)
	}
	return runLANServer(opts, lock)
}

func resolveLANPort(opts serveOptions, savedPort int) (preferred int, allowFallback bool) {
	if opts.portExplicit {
		return opts.port, false
	}
	return config.ResolvePort(savedPort), true
}

func runLANServer(opts serveOptions, lock *instance.Lock) int {
	s, err := config.EnsureToken(config.Path())
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading settings: %v\n", err)
		return 1
	}
	token := s.Token

	preferredPort, allowFallback := resolveLANPort(opts, s.Port)
	ln, port, err := server.ListenAvailable(preferredPort, allowFallback)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 1
	}
	_ = lock.SetPort(port)
	listenerClosed := false
	defer func() {
		if !listenerClosed {
			_ = ln.Close()
		}
	}()

	paster, err := paste.New()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error initializing paster: %v\n", err)
		return 1
	}

	hostname, _ := os.Hostname()
	if hostname == "" {
		hostname = "PC"
	}

	histStore, _ := history.Open(history.DefaultPath())
	if histStore != nil {
		defer histStore.Close()
	}

	addr := fmt.Sprintf("0.0.0.0:%d", port)
	srv := server.New(server.Config{
		Addr:     addr,
		Port:     port,
		Hostname: hostname,
		Version:  productVersion(),
		Paster:   paster,
		OnTextReceived: func(content, device string) {
			if histStore != nil && strings.TrimSpace(content) != "" {
				_ = histStore.Add(content, device)
			}
		},
	})
	srv.SetToken(token)

	if _, err := pairing.PrintPairingWithIdentity(port, token, s.HostID, hostname, "", productVersion()); err != nil {
		fmt.Fprintf(os.Stderr, "Error creating pairing session: %v\n", err)
		return 1
	}

	if port != preferredPort {
		fmt.Fprintf(os.Stderr, "  [airvoice] port %d is in use, listening on %d instead\n", preferredPort, port)
	}
	fmt.Fprintf(os.Stderr, "  Paste backend: %s\n", paster.Name())
	fmt.Fprintf(os.Stderr, "  [airvoice] listening on %s (health: /health, ws: /ws)\n\n", addr)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	startUpdateCheck(ctx)

	go config.WatchToken(ctx, config.Path(), time.Second, token, func(newToken string) {
		srv.SetToken(newToken)
		srv.DisconnectClients()
		fmt.Fprintf(os.Stderr, "  [airvoice] pairing token refreshed\n")
		if _, err := pairing.PrintPairingWithIdentity(port, newToken, s.HostID, hostname, "", productVersion()); err != nil {
			fmt.Fprintf(os.Stderr, "Error reprinting pairing: %v\n", err)
		}
	})

	go func() {
		<-ctx.Done()
		_ = srv.Close()
	}()

	listenerClosed = true
	if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
		fmt.Fprintf(os.Stderr, "Server failed: %v\n", err)
		return 1
	}
	return 0
}

func runRelayServer(opts serveOptions, lock *instance.Lock) int {
	settingsPath := config.Path()
	s, err := config.EnsureToken(settingsPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading settings: %v\n", err)
		return 1
	}
	s, err = config.EnsureRelayKey(settingsPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading relay key: %v\n", err)
		return 1
	}

	relayURL := config.ResolveRelayURLForMode(config.EffectiveRelayMode(s), opts.relayURL, s.RelayURL)
	if err := relayclient.ValidateRelayURL(relayURL); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 1
	}

	authKey := strings.TrimSpace(opts.relayAuthKey)
	if authKey == "" {
		authKey = strings.TrimSpace(s.RelayAuthKey)
	}

	paster, err := paste.New()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error initializing paster: %v\n", err)
		return 1
	}

	hostname, _ := os.Hostname()
	if hostname == "" {
		hostname = "PC"
	}

	histStore, _ := history.Open(history.DefaultPath())
	if histStore != nil {
		defer histStore.Close()
	}
	recordHistory := func(content, device string) {
		if histStore != nil && strings.TrimSpace(content) != "" {
			_ = histStore.Add(content, device)
		}
	}

	var (
		lanSrv  *server.Server
		lanWS   string
		lanPort int
	)
	preferredPort, allowFallback := resolveLANPort(opts, s.Port)
	ln, port, listenErr := server.ListenAvailable(preferredPort, allowFallback)
	if listenErr != nil {
		if opts.portExplicit {
			fmt.Fprintf(os.Stderr, "Error: %v\n", listenErr)
			return 1
		}
		fmt.Fprintf(os.Stderr, "  [airvoice] LAN unavailable (%v); continuing in relay-only mode\n", listenErr)
	} else {
		lanPort = port
		_ = lock.SetPort(port)
		lanSrv = server.New(server.Config{
			Addr:           fmt.Sprintf("0.0.0.0:%d", port),
			Port:           port,
			Hostname:       hostname,
			Version:        productVersion(),
			Paster:         paster,
			OnTextReceived: recordHistory,
		})
		lanSrv.SetToken(s.Token)
		if ip, ipErr := pairing.LocalIPv4(); ipErr == nil {
			lanWS = fmt.Sprintf("ws://%s:%d/ws", ip, port)
		} else {
			fmt.Fprintf(os.Stderr, "  [airvoice] LAN IP unavailable (%v); QR will omit LAN endpoint\n", ipErr)
		}
	}

	client, err := relayclient.New(relayclient.Config{
		RelayURL:       relayURL,
		RelayKey:       s.RelayKey,
		AuthKey:        authKey,
		Hostname:       hostname,
		Version:        productVersion(),
		Paster:         paster,
		OnTextReceived: recordHistory,
	})
	if err != nil {
		if ln != nil {
			_ = ln.Close()
		}
		fmt.Fprintf(os.Stderr, "Error initializing relay client: %v\n", err)
		return 1
	}

	if lanSrv != nil {
		lanSrv.SetVoiceTriggerHandler(func(ctx context.Context, req server.VoiceTriggerRequest) server.VoiceTriggerResult {
			return relayclient.RouteVoiceTriggerWithPreference(ctx, lanSrv, client, req.Action, req.Device, s.VoiceDevice)
		})
	}

	if _, err := pairing.PrintDualPairingWithIdentity(relayURL, s.RelayKey, authKey, lanWS, s.Token, s.HostID, hostname, "", productVersion()); err != nil {
		if ln != nil {
			_ = ln.Close()
		}
		fmt.Fprintf(os.Stderr, "Error creating relay pairing session: %v\n", err)
		return 1
	}
	if lanSrv != nil && lanPort != preferredPort {
		fmt.Fprintf(os.Stderr, "  [airvoice] port %d is in use, listening on %d instead\n", preferredPort, lanPort)
	}
	fmt.Fprintf(os.Stderr, "  Paste backend: %s\n", paster.Name())
	if lanSrv != nil {
		fmt.Fprintf(os.Stderr, "  [airvoice] LAN listening on 0.0.0.0:%d (health: /health, ws: /ws)\n\n", lanPort)
	} else {
		fmt.Fprintf(os.Stderr, "\n")
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	startUpdateCheck(ctx)

	if lanSrv != nil {
		go func() {
			if err := lanSrv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
				fmt.Fprintf(os.Stderr, "  [airvoice] LAN server stopped: %v\n", err)
			}
		}()
		go func() {
			<-ctx.Done()
			_ = lanSrv.Close()
		}()
	}

	currentToken := s.Token
	currentKey := s.RelayKey
	go config.WatchCredentials(ctx, settingsPath, time.Second, currentToken, currentKey, func(updated config.Settings) {
		newToken := strings.TrimSpace(updated.Token)
		newKey := strings.TrimSpace(updated.RelayKey)
		tokenChanged := newToken != "" && newToken != currentToken
		keyChanged := newKey != "" && newKey != currentKey
		if !tokenChanged && !keyChanged {
			return
		}
		if tokenChanged {
			currentToken = newToken
			if lanSrv != nil {
				lanSrv.SetToken(newToken)
				lanSrv.DisconnectClients()
			}
		}
		if keyChanged {
			if err := client.UpdateRelayKey(newKey); err != nil {
				fmt.Fprintf(os.Stderr, "Error applying refreshed relay key: %v\n", err)
				return
			}
			currentKey = newKey
		}
		fmt.Fprintf(os.Stderr, "  [airvoice] pairing credentials refreshed\n")
		if _, err := pairing.PrintDualPairingWithIdentity(relayURL, currentKey, authKey, lanWS, currentToken, s.HostID, hostname, "", productVersion()); err != nil {
			fmt.Fprintf(os.Stderr, "Error reprinting relay pairing: %v\n", err)
		}
	})

	if err := client.Run(ctx); err != nil {
		var authErr *relayclient.AuthError
		if errors.As(err, &authErr) {
			fmt.Fprintf(os.Stderr, "Error: %v\n", authErr)
		} else {
			fmt.Fprintf(os.Stderr, "Relay client failed: %v\n", err)
		}
		return 1
	}
	return 0
}

func startUpdateCheck(ctx context.Context) {
	execPath, _ := os.Executable()
	upgrade.StartBackgroundCheck(ctx, upgrade.BackgroundOptions{
		CurrentVersion: productVersion(),
		ExecPath:       execPath,
		Notify: func(current, latest, hint string) {
			fmt.Fprintf(os.Stderr, "  [airvoice] update available: v%s -> v%s (run `%s`)\n", current, latest, hint)
		},
	})
}

func isHelp(arg string) bool {
	return arg == "help" || arg == "--help" || arg == "-h"
}

func printUsage() {
	writeUsage(os.Stderr)
}

func writeUsage(w io.Writer) {
	fmt.Fprintf(w, "Usage:\n")
	fmt.Fprintf(w, "  airvoice [--port 7654]\n")
	fmt.Fprintf(w, "  airvoice daemon [--socket <path>]\n")
	fmt.Fprintf(w, "  airvoice --relay [--relay-url wss://...] [--relay-auth-key <key>]\n")
	fmt.Fprintf(w, "  airvoice --relay-url wss://... [--relay-auth-key <key>]\n")
	fmt.Fprintf(w, "  airvoice trigger [--action toggle|start|stop] [--device <name>] [--port <port>]\n")
	fmt.Fprintf(w, "  airvoice omarchy <install|uninstall|status>\n")
	fmt.Fprintf(w, "  airvoice upgrade [--check] [--version X.Y.Z]\n")
	fmt.Fprintf(w, "  airvoice stats [--days 7|30] [--json] [--reset]\n")
	fmt.Fprintf(w, "  airvoice history [status|clear]\n")
	fmt.Fprintf(w, "  airvoice settings\n")
	fmt.Fprintf(w, "  airvoice token refresh\n")
	fmt.Fprintf(w, "  airvoice doctor\n")
	fmt.Fprintf(w, "  airvoice version\n")
	fmt.Fprintf(w, "  airvoice help\n")
}
