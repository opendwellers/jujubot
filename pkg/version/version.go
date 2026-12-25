// Package version holds build information injected at link time:
//
//	go build -ldflags "-X github.com/opendwellers/jujubot/pkg/version.Version=1.2.3 \
//	  -X github.com/opendwellers/jujubot/pkg/version.Commit=abc1234"
//
// The Makefile and Dockerfile set these; a plain `go build` reports "dev".
package version

import "fmt"

var (
	// Version is the semantic version of the release (without a leading "v").
	Version = "dev"
	// Commit is the short git commit the binary was built from.
	Commit = "unknown"
)

// String returns a human-readable version, e.g. "1.2.3 (abc1234)".
func String() string {
	return fmt.Sprintf("%s (%s)", Version, Commit)
}
