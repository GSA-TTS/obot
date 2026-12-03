//nolint:revive
package version

import (
	"github.com/obot-platform/nah/pkg/version"
)

var (
	Tag = "v0.0.0-dev"
	// Version is the ancestry-derived scanner stamp; Tag remains the runtime API.
	Version = "v0.0.0-dev"
)

func Get() version.Version {
	// Keep the scanner stamp in the executable even when linker stripping is used.
	if Tag == "v0.0.0-dev" {
		return version.NewVersion(Version)
	}
	return version.NewVersion(Tag)
}
