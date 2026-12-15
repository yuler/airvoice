package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/netproxy"
)

const (
	defaultUpdaterRepo        = "yuler/airvoice"
	defaultGitHubWebBaseURL   = "https://github.com"
	defaultGitHubAPIBaseURL   = "https://api.github.com"
	defaultMaxReleaseNotes    = 20
	defaultReleasesFetchLimit = 100
	defaultReleasesAPITimeout = 5 * time.Second
	maxUpdaterManifestBytes   = 1 << 20 // 1 MiB, matching mygo's update.MaxManifestSize
	maxReleasesResponseBytes  = 4 << 20 // 4 MiB safety cap for GitHub Releases API response
	updaterUserAgent          = "airvoice-updater"
)

type githubRelease struct {
	TagName    string `json:"tag_name"`
	Body       string `json:"body"`
	Draft      bool   `json:"draft"`
	Prerelease bool   `json:"prerelease"`
}

// githubUpdaterSource implements mygo.UpdateSource against GitHub Releases and
// injects aggregated release notes for versions in (current, latest].
type githubUpdaterSource struct {
	repo           string
	target         string
	currentVersion func() string
	httpClient     *http.Client
	webBaseURL     string
	apiBaseURL     string
	maxReleases    int
	notesTimeout   time.Duration
}

func newGitHubUpdaterSource(currentVersion func() string) *githubUpdaterSource {
	transport := netproxy.Transport().Clone()
	transport.ResponseHeaderTimeout = 30 * time.Second
	return &githubUpdaterSource{
		repo:           defaultUpdaterRepo,
		target:         updaterManifestTarget(runtime.GOOS, runtime.GOARCH),
		currentVersion: currentVersion,
		httpClient:     &http.Client{Transport: transport},
		webBaseURL:     defaultGitHubWebBaseURL,
		apiBaseURL:     defaultGitHubAPIBaseURL,
		maxReleases:    defaultMaxReleaseNotes,
		notesTimeout:   defaultReleasesAPITimeout,
	}
}

func updaterManifestTarget(goos, goarch string) string {
	if goos == "darwin" {
		return "darwin-universal"
	}
	return goos + "-" + goarch
}

func (s *githubUpdaterSource) manifestURL() string {
	base := strings.TrimRight(s.webBaseURL, "/")
	return fmt.Sprintf("%s/%s/releases/latest/download/update-%s.json", base, s.repo, s.target)
}

func (s *githubUpdaterSource) releasesAPIURL() string {
	base := strings.TrimRight(s.apiBaseURL, "/")
	return fmt.Sprintf("%s/repos/%s/releases?per_page=%d", base, s.repo, defaultReleasesFetchLimit)
}

func (s *githubUpdaterSource) Manifest(ctx context.Context, prereleases bool) (io.ReadCloser, error) {
	body, err := s.Open(ctx, s.manifestURL())
	if err != nil {
		return nil, err
	}
	raw, err := io.ReadAll(io.LimitReader(body, maxUpdaterManifestBytes+1))
	_ = body.Close()
	if err != nil {
		return nil, err
	}
	if len(raw) > maxUpdaterManifestBytes {
		return nil, fmt.Errorf("airvoice: update manifest exceeds %d bytes", maxUpdaterManifestBytes)
	}

	var manifest map[string]any
	if err := json.Unmarshal(raw, &manifest); err != nil {
		return io.NopCloser(bytes.NewReader(raw)), nil
	}

	latestVersion, _ := manifest["version"].(string)
	current := ""
	if s.currentVersion != nil {
		current = s.currentVersion()
	}
	if latestVersion == "" || compareUpdaterSemver(latestVersion, current) <= 0 {
		return io.NopCloser(bytes.NewReader(raw)), nil
	}

	releases, err := s.fetchReleases(ctx)
	if err != nil {
		return io.NopCloser(bytes.NewReader(raw)), nil
	}

	notes := buildRangeReleaseNotes(
		releases,
		current,
		latestVersion,
		prereleases,
		s.repo,
		s.webBaseURL,
		s.maxReleases,
	)
	if notes == "" {
		return io.NopCloser(bytes.NewReader(raw)), nil
	}

	manifest["notes"] = notes
	updated, err := json.Marshal(manifest)
	if err != nil {
		return io.NopCloser(bytes.NewReader(raw)), nil
	}
	return io.NopCloser(bytes.NewReader(updated)), nil
}

func (s *githubUpdaterSource) Open(ctx context.Context, rawURL string) (io.ReadCloser, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return nil, err
	}
	if u.Scheme != "https" && !(u.Scheme == "http" && isLoopbackHost(u.Hostname())) {
		return nil, fmt.Errorf("refusing to download %s: updates need HTTPS", rawURL)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", updaterUserAgent)

	resp, err := s.client().Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		_ = resp.Body.Close()
		return nil, fmt.Errorf("GET %s: %s", rawURL, resp.Status)
	}
	return resp.Body, nil
}

func (s *githubUpdaterSource) fetchReleases(ctx context.Context) ([]githubRelease, error) {
	timeout := s.notesTimeout
	if timeout <= 0 {
		timeout = defaultReleasesAPITimeout
	}
	reqCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, s.releasesAPIURL(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", updaterUserAgent)

	resp, err := s.client().Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET %s: %s", s.releasesAPIURL(), resp.Status)
	}

	var releases []githubRelease
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxReleasesResponseBytes)).Decode(&releases); err != nil {
		return nil, err
	}
	return releases, nil
}

func (s *githubUpdaterSource) client() *http.Client {
	if s.httpClient != nil {
		return s.httpClient
	}
	return http.DefaultClient
}

func isLoopbackHost(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

type matchedRelease struct {
	version updaterSemver
	tag     string
	body    string
}

func buildRangeReleaseNotes(
	releases []githubRelease,
	current, latest string,
	includePrereleases bool,
	repo, webBaseURL string,
	maxReleases int,
) string {
	latestVer, ok := parseUpdaterSemver(latest)
	if !ok {
		return ""
	}
	currentVer, hasCurrent := parseUpdaterSemver(current)
	if hasCurrent && compareParsedSemver(latestVer, currentVer) <= 0 {
		return ""
	}
	if maxReleases <= 0 {
		maxReleases = defaultMaxReleaseNotes
	}

	var matched []matchedRelease
	var oldestFetched *updaterSemver
	for _, rel := range releases {
		if rel.Draft {
			continue
		}
		if rel.Prerelease && !includePrereleases {
			continue
		}
		ver, ok := parseUpdaterSemver(rel.TagName)
		if !ok {
			continue
		}
		if oldestFetched == nil || compareParsedSemver(ver, *oldestFetched) < 0 {
			v := ver
			oldestFetched = &v
		}
		if compareParsedSemver(ver, latestVer) > 0 {
			continue
		}
		if hasCurrent && compareParsedSemver(ver, currentVer) <= 0 {
			continue
		}
		cleaned := cleanReleaseBody(rel.Body)
		if cleaned == "" {
			continue
		}
		tag := strings.TrimSpace(rel.TagName)
		if !strings.HasPrefix(tag, "v") {
			tag = "v" + tag
		}
		matched = append(matched, matchedRelease{
			version: ver,
			tag:     tag,
			body:    cleaned,
		})
	}
	if len(matched) == 0 {
		return ""
	}

	// Newest version first (e.g. 0.8 -> 0.7 -> 0.6).
	sort.Slice(matched, func(i, j int) bool {
		return compareParsedSemver(matched[i].version, matched[j].version) > 0
	})

	omittedCount := 0
	if len(matched) > maxReleases {
		omittedCount = len(matched) - maxReleases
		matched = matched[:maxReleases]
	}
	mayHaveMorePages := len(releases) >= defaultReleasesFetchLimit &&
		hasCurrent && oldestFetched != nil && compareParsedSemver(*oldestFetched, currentVer) > 0

	var b strings.Builder
	for i, item := range matched {
		if i > 0 {
			b.WriteString("\n\n")
		}
		b.WriteString("## ")
		b.WriteString(item.tag)
		b.WriteString("\n\n")
		b.WriteString(item.body)
	}

	switch {
	case omittedCount > 0 && mayHaveMorePages:
		fmt.Fprintf(&b, "\n\n*… and %d+ earlier releases.*", omittedCount)
	case omittedCount > 0:
		if omittedCount == 1 {
			b.WriteString("\n\n*… and 1 earlier release.*")
		} else {
			fmt.Fprintf(&b, "\n\n*… and %d earlier releases.*", omittedCount)
		}
	case mayHaveMorePages:
		b.WriteString("\n\n*… and earlier releases.*")
	}

	if hasCurrent && !currentVer.isZero() && repo != "" {
		base := strings.TrimRight(webBaseURL, "/")
		if base == "" {
			base = defaultGitHubWebBaseURL
		}
		fmt.Fprintf(&b, "\n\n**Full Changelog**: %s/%s/compare/v%s...v%s", base, repo, currentVer.raw, latestVer.raw)
	}

	return b.String()
}

// cleanReleaseBody strips repetitive GitHub --generate-notes boilerplate
// ("## What's Changed" heading and per-release "**Full Changelog**: ..." line).
func cleanReleaseBody(body string) string {
	normalized := strings.ReplaceAll(body, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.EqualFold(trimmed, "## what's changed") {
			continue
		}
		if strings.HasPrefix(strings.ToLower(trimmed), "**full changelog**:") {
			continue
		}
		out = append(out, line)
	}
	return strings.TrimSpace(strings.Join(out, "\n"))
}

type updaterSemver struct {
	major int
	minor int
	patch int
	pre   string
	raw   string // normalized without leading "v"
}

func (v updaterSemver) isZero() bool {
	return v.major == 0 && v.minor == 0 && v.patch == 0 && v.pre == ""
}

func parseUpdaterSemver(raw string) (updaterSemver, bool) {
	s := strings.TrimSpace(raw)
	s = strings.TrimPrefix(s, "v")
	if s == "" {
		return updaterSemver{}, false
	}
	// Strip build metadata (+...) if present.
	core := s
	if idx := strings.IndexByte(core, '+'); idx >= 0 {
		core = core[:idx]
	}
	pre := ""
	if idx := strings.IndexByte(core, '-'); idx >= 0 {
		pre = core[idx+1:]
		core = core[:idx]
		if pre == "" {
			return updaterSemver{}, false
		}
	}
	parts := strings.Split(core, ".")
	if len(parts) != 3 {
		return updaterSemver{}, false
	}
	var nums [3]int
	for i, p := range parts {
		if p == "" {
			return updaterSemver{}, false
		}
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return updaterSemver{}, false
		}
		nums[i] = n
	}
	return updaterSemver{
		major: nums[0],
		minor: nums[1],
		patch: nums[2],
		pre:   pre,
		raw:   s,
	}, true
}

func compareUpdaterSemver(a, b string) int {
	va, okA := parseUpdaterSemver(a)
	vb, okB := parseUpdaterSemver(b)
	if !okA || !okB {
		return 0
	}
	return compareParsedSemver(va, vb)
}

func compareParsedSemver(a, b updaterSemver) int {
	if a.major != b.major {
		return cmpInt(a.major, b.major)
	}
	if a.minor != b.minor {
		return cmpInt(a.minor, b.minor)
	}
	if a.patch != b.patch {
		return cmpInt(a.patch, b.patch)
	}
	if a.pre == b.pre {
		return 0
	}
	if a.pre == "" {
		return 1
	}
	if b.pre == "" {
		return -1
	}
	return comparePrerelease(a.pre, b.pre)
}

func comparePrerelease(a, b string) int {
	pa := strings.Split(a, ".")
	pb := strings.Split(b, ".")
	for i := 0; i < len(pa) && i < len(pb); i++ {
		if pa[i] == pb[i] {
			continue
		}
		na, errA := strconv.Atoi(pa[i])
		nb, errB := strconv.Atoi(pb[i])
		switch {
		case errA == nil && errB == nil:
			return cmpInt(na, nb)
		case errA == nil:
			return -1
		case errB == nil:
			return 1
		default:
			if pa[i] < pb[i] {
				return -1
			}
			return 1
		}
	}
	return cmpInt(len(pa), len(pb))
}

func cmpInt(a, b int) int {
	if a < b {
		return -1
	}
	if a > b {
		return 1
	}
	return 0
}
