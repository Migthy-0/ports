// Package version holds the single place where the app version lives.
package version

// Version is the semantic version without the leading "v". Release builds can
// override it without editing the code:
//
//	go build -ldflags "-X openports/internal/version.Version=0.7.0" .
var Version = "0.7.0"

// String is the version as users read it, for example "v0.7.0".
func String() string {
	return "v" + Version
}
