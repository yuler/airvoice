//go:build darwin

package paste

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

type commandCall struct {
	extraEnv []string
	name     string
	stdin    string
	args     []string
}

func TestDarwinPasters(t *testing.T) {
	origRunCommand := runCommand
	origRunCommandWithEnv := runCommandWithEnv
	defer func() {
		runCommand = origRunCommand
		runCommandWithEnv = origRunCommandWithEnv
	}()

	var calls []commandCall
	runCommand = func(name string, stdin string, args ...string) error {
		calls = append(calls, commandCall{name: name, stdin: stdin, args: args})
		return nil
	}
	runCommandWithEnv = func(extraEnv []string, name string, stdin string, args ...string) error {
		calls = append(calls, commandCall{extraEnv: extraEnv, name: name, stdin: stdin, args: args})
		return nil
	}

	t.Run("darwinPaster success", func(t *testing.T) {
		calls = nil
		p := &darwinPaster{}
		if p.Name() != "darwin (pbcopy + osascript)" {
			t.Errorf("expected darwin (pbcopy + osascript), got %s", p.Name())
		}
		err := p.Paste("你好，你好")
		if err != nil {
			t.Fatalf("Paste failed: %v", err)
		}
		expected := []commandCall{
			{extraEnv: []string{"LC_ALL=", "LC_CTYPE=UTF-8"}, name: "pbcopy", stdin: "你好，你好", args: nil},
			{name: "osascript", stdin: "", args: []string{"-e", pasteKeystrokeScript}},
		}
		if !reflect.DeepEqual(calls, expected) {
			t.Errorf("got calls %+v, expected %+v", calls, expected)
		}
	})

	t.Run("darwinPaster first command failure", func(t *testing.T) {
		origWithEnv := runCommandWithEnv
		defer func() { runCommandWithEnv = origWithEnv }()
		runCommandWithEnv = func(extraEnv []string, name string, stdin string, args ...string) error {
			if name == "pbcopy" {
				return errors.New("pbcopy failed")
			}
			return nil
		}
		p := &darwinPaster{}
		err := p.Paste("hello")
		if err == nil || !strings.Contains(err.Error(), "pbcopy failed") {
			t.Errorf("expected pbcopy failed error, got: %v", err)
		}
	})

	t.Run("New function switches", func(t *testing.T) {
		origGOOS := goos
		defer func() {
			goos = origGOOS
		}()

		goos = "darwin"
		p, err := New()
		if err != nil {
			t.Fatalf("New failed on darwin: %v", err)
		}
		if p.Name() != "darwin (pbcopy + osascript)" {
			t.Errorf("expected darwin (pbcopy + osascript), got %s", p.Name())
		}

		goos = "windows"
		_, err = New()
		if err == nil {
			t.Error("expected error on windows session, got nil")
		}
	})

	t.Run("formatDarwinKeystrokeError accessibility", func(t *testing.T) {
		err := formatDarwinKeystrokeError(fmt.Errorf(`36:68: execution error: System Events got an error: osascript is not allowed to send keystrokes. (1002)`))
		if !strings.Contains(err.Error(), "辅助功能") {
			t.Fatalf("expected accessibility hint, got: %v", err)
		}
		if !strings.Contains(err.Error(), "Cmd+V") {
			t.Fatalf("expected clipboard fallback hint, got: %v", err)
		}
	})

	t.Run("darwinAccessibilityTargets includes osascript", func(t *testing.T) {
		targets := darwinAccessibilityTargets()
		found := false
		for _, t := range targets {
			if t.Path == "/usr/bin/osascript" {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("expected osascript in targets: %+v", targets)
		}
	})

	t.Run("darwinPaster SendKey success", func(t *testing.T) {
		calls = nil
		p := &darwinPaster{}
		if err := p.SendKey(KeyCombo{Key: "c", Modifiers: []string{"cmd"}}); err != nil {
			t.Fatalf("SendKey failed: %v", err)
		}
		expected := []commandCall{
			{name: "osascript", stdin: "", args: []string{"-e", `tell application "System Events" to key code 8 using {command down}`}},
		}
		if !reflect.DeepEqual(calls, expected) {
			t.Errorf("got calls %+v, expected %+v", calls, expected)
		}
	})

	t.Run("darwinPaster SendKey permission error", func(t *testing.T) {
		origRun := runCommand
		defer func() { runCommand = origRun }()
		runCommand = func(name string, stdin string, args ...string) error {
			return fmt.Errorf(`osascript is not allowed to send keystrokes. (1002)`)
		}
		p := &darwinPaster{}
		err := p.SendKey(KeyCombo{Key: "enter"})
		if err == nil || !IsKeystrokePermissionError(err) {
			t.Fatalf("expected permission error, got: %v", err)
		}
	})
}
