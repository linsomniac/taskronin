package buildinfo

import (
	"runtime/debug"
	"strings"
	"testing"
)

func TestAPIVersion(t *testing.T) {
	if APIVersion != "v1" {
		t.Fatalf("APIVersion = %q", APIVersion)
	}
}

func TestFromBuildInfo(t *testing.T) {
	info := func(version, revision string) *debug.BuildInfo {
		b := &debug.BuildInfo{Main: debug.Module{Version: version}}
		if revision != "" {
			b.Settings = []debug.BuildSetting{
				{Key: "vcs", Value: "git"},
				{Key: "vcs.revision", Value: revision},
			}
		}
		return b
	}
	const revision = "666ace649bdd"
	atLimit := "v0.1.1-" + strings.Repeat("a", 121)
	for _, tc := range []struct {
		name, version, commit   string
		info                    *debug.BuildInfo
		ok                      bool
		wantVersion, wantCommit string
	}{
		{"ldflags win", "1.2.3", "abcdef0", info("v0.1.1", revision), true, "1.2.3", "abcdef0"},
		{"ldflags leave commit empty", "1.2.3", "", info("v0.1.1", revision), true, "1.2.3", ""},
		{"unavailable", "dev", "", info("v0.1.1", revision), false, "dev", ""},
		{"nil info", "dev", "", nil, true, "dev", ""},
		{"empty", "dev", "", info("", revision), true, "dev", ""},
		{"devel", "dev", "", info("(devel)", revision), true, "dev", ""},
		{"tag", "dev", "", info("v0.1.1", ""), true, "0.1.1", ""},
		{"pseudo-version", "dev", "", info("v0.1.2-0.20261224180000-666ace649bdd+dirty", ""), true, "0.1.2-0.20261224180000-666ace649bdd+dirty", ""},
		{"missing v", "dev", "", info("0.1.1", revision), true, "dev", ""},
		{"missing patch", "dev", "", info("v0.1", revision), true, "dev", ""},
		{"space", "dev", "", info("v0.1.1 rc", revision), true, "dev", ""},
		{"newline", "dev", "", info("v0.1.1\n", revision), true, "dev", ""},
		{"non-ASCII", "dev", "", info("v0.1.1-\xff", revision), true, "dev", ""},
		{"128 bytes", "dev", "", info(atLimit, ""), true, atLimit[1:], ""},
		{"129 bytes", "dev", "", info(atLimit+"a", revision), true, "dev", ""},
		{"revision", "dev", "", info("v0.1.1", revision), true, "0.1.1", "666ace6"},
		{"seven hex digits", "dev", "", info("v0.1.1", "AbC1234"), true, "0.1.1", "AbC1234"},
		{"existing commit", "dev", "abcdef0", info("v0.1.1", revision), true, "0.1.1", "abcdef0"},
		{"short revision", "dev", "", info("v0.1.1", "123abc"), true, "0.1.1", ""},
		{"non-hex revision", "dev", "", info("v0.1.1", "666ace6x"), true, "0.1.1", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			version, commit := fromBuildInfo(tc.version, tc.commit, tc.info, tc.ok)
			if version != tc.wantVersion || commit != tc.wantCommit {
				t.Fatalf("got (%q, %q), want (%q, %q)", version, commit, tc.wantVersion, tc.wantCommit)
			}
		})
	}
}
