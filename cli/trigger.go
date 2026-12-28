package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/yuler/airvoice/cli/config"
	"github.com/yuler/airvoice/cli/daemon"
	"github.com/yuler/airvoice/cli/instance"
	"github.com/yuler/airvoice/cli/notify"
	"github.com/yuler/airvoice/cli/protocol"
	"github.com/yuler/airvoice/cli/server"
)

type triggerOptions struct {
	action string
	device string
	port   int
}

func parseTriggerFlags(args []string, errOut io.Writer) (triggerOptions, error) {
	var opts triggerOptions
	fs := flag.NewFlagSet("airvoice trigger", flag.ContinueOnError)
	fs.SetOutput(errOut)
	fs.Usage = func() {
		fmt.Fprintf(errOut, "Usage:\n  airvoice trigger [--action toggle|start|stop] [--device <name>] [--port <port>]\n")
	}
	fs.StringVar(&opts.action, "action", protocol.VoiceActionToggle, "voice action: toggle, start, or stop")
	fs.StringVar(&opts.device, "device", "", "target mobile device name (optional)")
	fs.IntVar(&opts.port, "port", 0, "local Airvoice HTTP port (auto-detected if omitted)")
	fs.IntVar(&opts.port, "p", 0, "local Airvoice HTTP port (shorthand)")
	if err := fs.Parse(args); err != nil {
		return triggerOptions{}, err
	}
	if fs.NArg() > 0 {
		fs.Usage()
		return triggerOptions{}, fmt.Errorf("unexpected arguments: %s", strings.Join(fs.Args(), " "))
	}
	normAction, err := protocol.NormalizeVoiceAction(opts.action)
	if err != nil {
		return triggerOptions{}, err
	}
	opts.action = normAction
	opts.device = strings.TrimSpace(opts.device)
	return opts, nil
}

func resolveTriggerPort(flagPort int, lockPath string, savedPort int) int {
	if flagPort >= config.MinPort && flagPort <= config.MaxPort {
		return flagPort
	}
	if info := instance.ReadInfo(lockPath); info.Port >= config.MinPort && info.Port <= config.MaxPort {
		return info.Port
	}
	return config.ResolvePort(savedPort)
}

func runTrigger(args []string) int {
	return runTriggerIO(args, config.Path(), config.LockPath(), nil, os.Stdout, os.Stderr)
}

// notifyTriggerFailure shows a trigger failure the daemon did not already
// report (daemon unreachable, or the desktop app HTTP fallback failed), so a
// Hyprland hotkey run without a terminal still surfaces the error.
var notifyTriggerFailure = func(settingsPath, code, message string) {
	n := notify.New()
	if n == nil {
		return
	}
	s, _ := config.Load(settingsPath)
	n.Send(notify.VoiceErrorText(notify.ResolveLanguage(s.Language), code, message))
}

// daemonSocketReachable reports whether a running daemon accepts connections
// on its Unix socket.
func daemonSocketReachable() bool {
	conn, err := net.DialTimeout("unix", daemon.SocketPath(), 500*time.Millisecond)
	if err != nil {
		return false
	}
	_ = conn.Close()
	return true
}

func runTriggerIO(args []string, settingsPath, lockPath string, client *http.Client, out, errOut io.Writer) int {
	opts, err := parseTriggerFlags(args, errOut)
	if err != nil {
		if !strings.Contains(err.Error(), "help requested") {
			fmt.Fprintf(errOut, "Error: %v\n", err)
		}
		return 1
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	payload := server.VoiceTriggerRequest{
		Action: opts.action,
		Device: opts.device,
	}

	var (
		res       server.VoiceTriggerResult
		ok        bool
		viaDaemon bool
	)
	if opts.port == 0 && client == nil {
		sockRes, sockErr := daemon.TriggerViaSocket(ctx, "", payload)
		if sockErr == nil {
			res = sockRes
			ok = true
			viaDaemon = true
		} else if !errors.Is(sockErr, daemon.ErrSocketUnavailable) {
			fmt.Fprintf(errOut, "Error: %v\n", sockErr)
			notifyTriggerFailure(settingsPath, "daemon_unreachable", "")
			return 1
		}
	}

	if !ok {
		s, err := config.Load(settingsPath)
		if err != nil {
			fmt.Fprintf(errOut, "Error loading settings: %v\n", err)
			return 1
		}
		token := strings.TrimSpace(s.Token)
		if token == "" {
			fmt.Fprintf(errOut, "Error: no pairing token found in %s (is Airvoice running?)\n", settingsPath)
			notifyTriggerFailure(settingsPath, "daemon_unreachable", "")
			return 1
		}

		port := resolveTriggerPort(opts.port, lockPath, s.Port)
		endpoint := fmt.Sprintf("http://127.0.0.1:%d/api/trigger", port)

		res, err = sendTriggerRequest(ctx, client, endpoint, token, payload)
		if err != nil {
			fmt.Fprintf(errOut, "Error: %v\n", err)
			notifyTriggerFailure(settingsPath, "daemon_unreachable", "")
			return 1
		}
	}

	if !res.OK {
		// The daemon already notified for failures it handled: either this
		// call went through its socket, or the HTTP fallback reached the
		// daemon's own /api/trigger (the daemon and desktop app share one
		// instance lock, so a reachable daemon socket means the daemon owns
		// the HTTP endpoint). Only notify here when the desktop app answered.
		if !viaDaemon && !daemonSocketReachable() {
			notifyTriggerFailure(settingsPath, res.Code, res.Message)
		}
		if res.Code != "" && res.Message != "" {
			fmt.Fprintf(errOut, "Error [%s]: %s\n", res.Code, res.Message)
		} else if res.Message != "" {
			fmt.Fprintf(errOut, "Error: %s\n", res.Message)
		} else if res.Code != "" {
			fmt.Fprintf(errOut, "Error: %s\n", res.Code)
		} else {
			fmt.Fprintf(errOut, "Error: voice trigger failed\n")
		}
		return 1
	}

	state := res.State
	if state == "" {
		state = "ok"
	}
	if res.Device != "" {
		fmt.Fprintf(out, "%s (%s)\n", state, res.Device)
	} else {
		fmt.Fprintf(out, "%s\n", state)
	}
	return 0
}

func sendTriggerRequest(ctx context.Context, client *http.Client, endpoint, token string, payload server.VoiceTriggerRequest) (server.VoiceTriggerResult, error) {
	if client == nil {
		client = &http.Client{Timeout: 5 * time.Second}
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return server.VoiceTriggerResult{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return server.VoiceTriggerResult{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := client.Do(req)
	if err != nil {
		return server.VoiceTriggerResult{}, fmt.Errorf("failed to reach local Airvoice instance at %s: %w", endpoint, err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 8192))
	if err != nil {
		return server.VoiceTriggerResult{}, fmt.Errorf("failed to read response: %w", err)
	}

	var res server.VoiceTriggerResult
	if err := json.Unmarshal(respBody, &res); err != nil {
		if resp.StatusCode >= 400 {
			return server.VoiceTriggerResult{}, fmt.Errorf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(respBody)))
		}
		return server.VoiceTriggerResult{}, fmt.Errorf("invalid response JSON: %w", err)
	}
	if resp.StatusCode >= 400 && res.OK {
		res.OK = false
	}
	return res, nil
}
