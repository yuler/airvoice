package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestUpdaterManifestTarget(t *testing.T) {
	tests := []struct {
		goos, goarch string
		want         string
	}{
		{"darwin", "arm64", "darwin-universal"},
		{"darwin", "amd64", "darwin-universal"},
		{"windows", "amd64", "windows-amd64"},
		{"linux", "amd64", "linux-amd64"},
		{"linux", "arm64", "linux-arm64"},
	}
	for _, tc := range tests {
		if got := updaterManifestTarget(tc.goos, tc.goarch); got != tc.want {
			t.Errorf("updaterManifestTarget(%q, %q) = %q, want %q", tc.goos, tc.goarch, got, tc.want)
		}
	}
}

func TestBuildRangeReleaseNotesFiltersSortsAndCleans(t *testing.T) {
	releases := []githubRelease{
		{TagName: "v0.9.0", Body: "* Future release"},
		{TagName: "v0.6.0", Body: "## What's Changed\r\n* Added A\r\n\r\n**Full Changelog**: https://github.com/yuler/airvoice/compare/v0.5.0...v0.6.0"},
		{TagName: "v0.8.0", Body: "## What's Changed\n* Added C\n* Fixed D\n\n**Full Changelog**: https://github.com/yuler/airvoice/compare/v0.7.0...v0.8.0"},
		{TagName: "v0.7.0", Body: "## What's Changed\n* Added B\n\n**Full Changelog**: https://github.com/yuler/airvoice/compare/v0.6.0...v0.7.0"},
		{TagName: "v0.7.1-beta.1", Prerelease: true, Body: "* Beta feature"},
		{TagName: "v0.7.2", Draft: true, Body: "* Draft feature"},
		{TagName: "v0.6.5", Body: "## What's Changed\n\n**Full Changelog**: https://github.com/yuler/airvoice/compare/v0.6.0...v0.6.5"},
		{TagName: "v0.5.0", Body: "* Current version should not appear"},
		{TagName: "v0.4.0", Body: "* Older version should not appear"},
		{TagName: "non-semver", Body: "* Ignored"},
	}

	got := buildRangeReleaseNotes(releases, "0.5.0", "0.8.0", false, "yuler/airvoice", "https://github.com", 20)

	want := strings.Join([]string{
		"## v0.8.0",
		"",
		"* Added C",
		"* Fixed D",
		"",
		"## v0.7.0",
		"",
		"* Added B",
		"",
		"## v0.6.0",
		"",
		"* Added A",
		"",
		"**Full Changelog**: https://github.com/yuler/airvoice/compare/v0.5.0...v0.8.0",
	}, "\n")

	if got != want {
		t.Fatalf("notes mismatch:\n--- got ---\n%s\n--- want ---\n%s", got, want)
	}
}

func TestBuildRangeReleaseNotesIncludesPrereleasesWhenEnabled(t *testing.T) {
	releases := []githubRelease{
		{TagName: "v0.7.0-beta.2", Prerelease: true, Body: "* Beta 2"},
		{TagName: "v0.7.0-beta.1", Prerelease: true, Body: "* Beta 1"},
		{TagName: "v0.6.0", Body: "* Stable 0.6"},
	}

	got := buildRangeReleaseNotes(releases, "0.6.0", "0.7.0-beta.2", true, "yuler/airvoice", "https://github.com", 20)
	if !strings.Contains(got, "## v0.7.0-beta.2") || !strings.Contains(got, "## v0.7.0-beta.1") {
		t.Fatalf("expected prereleases in notes, got:\n%s", got)
	}
	if strings.Contains(got, "## v0.6.0") {
		t.Fatalf("current version v0.6.0 must not appear, got:\n%s", got)
	}
}

func TestBuildRangeReleaseNotesTruncatesAtMaxReleases(t *testing.T) {
	var releases []githubRelease
	for patch := 1; patch <= 25; patch++ {
		releases = append(releases, githubRelease{
			TagName: fmt.Sprintf("v0.6.%d", patch),
			Body:    fmt.Sprintf("* Change %d", patch),
		})
	}

	got := buildRangeReleaseNotes(releases, "0.6.0", "0.6.25", false, "yuler/airvoice", "https://github.com", 20)

	if !strings.Contains(got, "## v0.6.25") || !strings.Contains(got, "## v0.6.6") {
		t.Fatalf("expected newest 20 releases (v0.6.25..v0.6.6), got:\n%s", got)
	}
	if strings.Contains(got, "## v0.6.5") {
		t.Fatalf("expected v0.6.5 to be truncated, got:\n%s", got)
	}
	if !strings.Contains(got, "*… and 5 earlier releases.*") {
		t.Fatalf("expected truncation notice for 5 earlier releases, got:\n%s", got)
	}
	if !strings.Contains(got, "https://github.com/yuler/airvoice/compare/v0.6.0...v0.6.25") {
		t.Fatalf("expected full compare link, got:\n%s", got)
	}
}

func TestGitHubUpdaterSourceManifestInjectsNotesAndPreservesFields(t *testing.T) {
	var apiCalls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/yuler/airvoice/releases/latest/download/update-darwin-universal.json":
			_, _ = w.Write([]byte(`{
				"version": "0.8.0",
				"date": "2026-12-15T00:00:00Z",
				"url": "https://example.com/airvoice-0.8.0.tar.gz",
				"size": 12345,
				"signature": "sig-abc",
				"deltas": [{"from": "0.7.0", "url": "https://example.com/d.delta", "size": 100, "signature": "dsig"}]
			}`))
		case "/repos/yuler/airvoice/releases":
			apiCalls.Add(1)
			_ = json.NewEncoder(w).Encode([]githubRelease{
				{TagName: "v0.8.0", Body: "## What's Changed\n* Feature 8"},
				{TagName: "v0.7.0", Body: "## What's Changed\n* Feature 7"},
				{TagName: "v0.6.0", Body: "## What's Changed\n* Feature 6"},
				{TagName: "v0.5.0", Body: "## What's Changed\n* Feature 5"},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	src := &githubUpdaterSource{
		repo:           "yuler/airvoice",
		target:         "darwin-universal",
		currentVersion: func() string { return "0.5.0" },
		httpClient:     srv.Client(),
		webBaseURL:     srv.URL,
		apiBaseURL:     srv.URL,
		maxReleases:    20,
		notesTimeout:   2 * time.Second,
	}

	rc, err := src.Manifest(context.Background(), false)
	if err != nil {
		t.Fatalf("Manifest() error = %v", err)
	}
	defer rc.Close()

	var m map[string]any
	if err := json.NewDecoder(rc).Decode(&m); err != nil {
		t.Fatalf("decode manifest: %v", err)
	}
	if apiCalls.Load() != 1 {
		t.Fatalf("expected 1 releases API call, got %d", apiCalls.Load())
	}
	if m["signature"] != "sig-abc" || m["url"] != "https://example.com/airvoice-0.8.0.tar.gz" {
		t.Fatalf("manifest fields were not preserved: %#v", m)
	}
	deltas, ok := m["deltas"].([]any)
	if !ok || len(deltas) != 1 {
		t.Fatalf("manifest deltas were not preserved: %#v", m["deltas"])
	}
	notes, _ := m["notes"].(string)
	if !strings.Contains(notes, "## v0.8.0") || !strings.Contains(notes, "## v0.7.0") || !strings.Contains(notes, "## v0.6.0") {
		t.Fatalf("expected v0.8.0, v0.7.0, v0.6.0 in notes, got:\n%s", notes)
	}
	if strings.Contains(notes, "## v0.5.0") {
		t.Fatalf("did not expect current version v0.5.0 in notes, got:\n%s", notes)
	}
}

func TestGitHubUpdaterSourceSkipsAPIWhenUpToDate(t *testing.T) {
	var apiCalls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/yuler/airvoice/releases/latest/download/update-darwin-universal.json":
			_, _ = w.Write([]byte(`{"version":"0.8.0","url":"https://example.com/a.tar.gz","signature":"sig"}`))
		case "/repos/yuler/airvoice/releases":
			apiCalls.Add(1)
			http.Error(w, "should not be called", http.StatusInternalServerError)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	src := &githubUpdaterSource{
		repo:           "yuler/airvoice",
		target:         "darwin-universal",
		currentVersion: func() string { return "0.8.0" },
		httpClient:     srv.Client(),
		webBaseURL:     srv.URL,
		apiBaseURL:     srv.URL,
		maxReleases:    20,
		notesTimeout:   2 * time.Second,
	}

	rc, err := src.Manifest(context.Background(), false)
	if err != nil {
		t.Fatalf("Manifest() error = %v", err)
	}
	_, _ = io.ReadAll(rc)
	_ = rc.Close()

	if apiCalls.Load() != 0 {
		t.Fatalf("expected 0 releases API calls when up to date, got %d", apiCalls.Load())
	}
}

func TestGitHubUpdaterSourceFallsBackOnAPIFailure(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/yuler/airvoice/releases/latest/download/update-darwin-universal.json":
			_, _ = w.Write([]byte(`{"version":"0.8.0","notes":"fallback notes","url":"https://example.com/a.tar.gz","signature":"sig"}`))
		case "/repos/yuler/airvoice/releases":
			http.Error(w, "rate limit exceeded", http.StatusForbidden)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	src := &githubUpdaterSource{
		repo:           "yuler/airvoice",
		target:         "darwin-universal",
		currentVersion: func() string { return "0.5.0" },
		httpClient:     srv.Client(),
		webBaseURL:     srv.URL,
		apiBaseURL:     srv.URL,
		maxReleases:    20,
		notesTimeout:   2 * time.Second,
	}

	rc, err := src.Manifest(context.Background(), false)
	if err != nil {
		t.Fatalf("Manifest() should not fail when releases API fails: %v", err)
	}
	defer rc.Close()

	var m map[string]any
	if err := json.NewDecoder(rc).Decode(&m); err != nil {
		t.Fatalf("decode manifest: %v", err)
	}
	if m["notes"] != "fallback notes" {
		t.Fatalf("expected original manifest notes on fallback, got %#v", m["notes"])
	}
}

func TestGitHubUpdaterSourceOpenRefusesInsecureNonLoopbackURL(t *testing.T) {
	src := newGitHubUpdaterSource(func() string { return "0.5.0" })
	_, err := src.Open(context.Background(), "http://example.com/update.tar.gz")
	if err == nil || !strings.Contains(err.Error(), "HTTPS") {
		t.Fatalf("expected HTTPS error, got %v", err)
	}
}
