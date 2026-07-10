// Package version exposes build metadata, injected at release time via
// -ldflags by goreleaser.
package version

import "fmt"

// These variables are overridden at build time, e.g.:
//
//	go build -ldflags "-X github.com/carloslimasis/skald/internal/version.Version=v1.2.3"
var (
	Version = "dev"
	Commit  = "none"
	Date    = "unknown"
)

// String returns a human-readable version line.
func String() string {
	return fmt.Sprintf("skald %s (commit %s, built %s)", Version, Commit, Date)
}
