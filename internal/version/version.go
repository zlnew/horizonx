// Package version carries the build version shared by server and agent.
// P2-18: agent version pinning — the server warns when an agent's version
// does not match its own, so stale agents are visible before they drift.
package version

import (
	"runtime/debug"
	"strings"
)

// Version is the semantic version of this build. Overridable at build time:
//
//	go build -ldflags "-X horizonx/internal/version.Version=1.2.3"
var Version = "dev"

// AgentVersionHeader is the HTTP header agents send so the server can
// compare versions.
const AgentVersionHeader = "X-Agent-Version"

// normalize drops surrounding spaces and one leading "v" or "V" so that
// "v1.2.3", " 1.2.3 " and "1.2.3" all collapse to the same string.
func normalize(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > 0 && (s[0] == 'v' || s[0] == 'V') {
		return s[1:]
	}
	return s
}

// Same reports whether two version strings name the same version. They are
// equal when they differ at most by surrounding spaces and by one leading "v"
// or "V". HXT-1.1.
func Same(a, b string) bool {
	return normalize(a) == normalize(b)
}

// BuildInfo returns a short description of the build (module version if
// available). Used in startup logs.
func BuildInfo() string {
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return Version
}
