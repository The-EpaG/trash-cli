package version

import "runtime/debug"

// Version is the application version.
//
// The source tree only contains the "dev" placeholder: the real version comes
// from the git tag and is injected at build time with:
//
//	go build -ldflags "-X forgejo.epag-home-internal.duckdns.org/epag/Trash-Cli/internal/version.Version=v1.2.3"
//
// When the binary is installed with `go install module@version`, the module
// version reported by the Go toolchain is used as a fallback.
var Version = "dev"

// Get returns the version of the running binary.
func Get() string {
	if Version != "dev" {
		return Version
	}

	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}

	return Version
}
