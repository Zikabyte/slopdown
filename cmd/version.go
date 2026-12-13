package cmd

import (
	"runtime/debug"
	"strings"
)

// version is filled in by GoReleaser (-ldflags "-X .../cmd.version=1.2.3").
// A plain `go build` leaves it empty and buildVersion looks elsewhere.
var version = ""

// buildVersion is what `slopdown --version` prints: the release version when
// there is one, the module version for `go install ...@v1.2.3`, and "dev"
// for a build from a checkout.
func buildVersion() string {
	if version != "" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok {
		if v := info.Main.Version; v != "" && v != "(devel)" {
			return strings.TrimPrefix(v, "v")
		}
	}
	return "dev"
}
