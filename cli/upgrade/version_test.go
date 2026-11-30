package upgrade

import "testing"

func TestParseAndCompare(t *testing.T) {
	valid := []struct {
		raw  string
		want Semver
	}{
		{"0.4.8", Semver{0, 4, 8}},
		{"v0.4.8", Semver{0, 4, 8}},
		{"  v1.20.300  ", Semver{1, 20, 300}},
	}
	for _, tc := range valid {
		got, err := Parse(tc.raw)
		if err != nil {
			t.Fatalf("Parse(%q) unexpected err: %v", tc.raw, err)
		}
		if got != tc.want {
			t.Fatalf("Parse(%q) = %+v, want %+v", tc.raw, got, tc.want)
		}
	}

	for _, bad := range []string{"", "dev", "0.4", "0.4.8-rc1", "v1.2.x", "-1.0.0"} {
		if _, err := Parse(bad); err == nil {
			t.Fatalf("Parse(%q) expected error, got nil", bad)
		}
	}

	if !IsNewer("0.4.7", "0.4.8") {
		t.Fatal("expected 0.4.8 > 0.4.7")
	}
	if !IsNewer("0.4.9", "0.10.0") {
		t.Fatal("expected 0.10.0 > 0.4.9")
	}
	if IsNewer("0.4.8", "0.4.8") {
		t.Fatal("equal versions should not be newer")
	}
	if IsNewer("0.5.0", "0.4.9") {
		t.Fatal("older version should not be newer")
	}
	if IsNewer("dev", "0.4.8") {
		t.Fatal("dev build should not report IsNewer")
	}
}

func TestAssetName(t *testing.T) {
	cases := []struct {
		goos, goarch, want string
	}{
		{"darwin", "arm64", "airvoice-cli-darwin-arm64"},
		{"darwin", "amd64", "airvoice-cli-darwin-amd64"},
		{"linux", "arm64", "airvoice-cli-linux-arm64"},
		{"linux", "amd64", "airvoice-cli-linux-amd64"},
		{"windows", "amd64", "airvoice-cli-windows-amd64.exe"},
	}
	for _, tc := range cases {
		got, err := AssetName(tc.goos, tc.goarch)
		if err != nil {
			t.Fatalf("AssetName(%s,%s) err: %v", tc.goos, tc.goarch, err)
		}
		if got != tc.want {
			t.Fatalf("AssetName(%s,%s) = %q, want %q", tc.goos, tc.goarch, got, tc.want)
		}
	}
	if _, err := AssetName("windows", "arm64"); err == nil {
		t.Fatal("expected error for unsupported windows/arm64")
	}
	if _, err := AssetName("freebsd", "amd64"); err == nil {
		t.Fatal("expected error for unsupported freebsd/amd64")
	}
}
