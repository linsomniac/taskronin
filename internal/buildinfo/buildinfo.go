// Package buildinfo holds build-time version information.
package buildinfo

import (
	"regexp"
	"runtime/debug"
)

// Version is the release version, or "dev" if unknown.
var Version = "dev"

// Commit is the short git commit hash, or empty if unknown.
var Commit = ""

// APIVersion is the HTTP API version served and expected by Taskronin.
const APIVersion = "v1"

var (
	moduleVersion = regexp.MustCompile(`^v[0-9]+\.[0-9]+\.[0-9]+[0-9A-Za-z.+-]*$`)
	vcsRevision   = regexp.MustCompile(`^[0-9A-Fa-f]{7,}$`)
)

func init() {
	// AIDEV-NOTE: Makefile, .goreleaser.yaml and nix/package.nix set Version
	// and Commit via -ldflags. Go build information is the fallback for go install.
	info, ok := debug.ReadBuildInfo()
	Version, Commit = fromBuildInfo(Version, Commit, info, ok)
}

// fromBuildInfo returns the version and commit to report, given the values
// -ldflags left in place and the binary's Go build information.
func fromBuildInfo(version, commit string, info *debug.BuildInfo, ok bool) (string, string) {
	if version != "dev" || !ok || info == nil {
		return version, commit
	}
	// The version goes into an HTTP header and the MCP handshake. The
	// pattern also excludes empty versions and "(devel)".
	v := info.Main.Version
	if len(v) > 128 || !moduleVersion.MatchString(v) {
		return version, commit
	}
	if commit == "" {
		for _, setting := range info.Settings {
			if setting.Key == "vcs.revision" && vcsRevision.MatchString(setting.Value) {
				commit = setting.Value[:7]
				break
			}
		}
	}
	return v[1:], commit
}
