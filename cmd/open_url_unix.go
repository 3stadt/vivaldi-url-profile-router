//go:build !windows
// +build !windows

package cmd

// openWithOS hands the URL to the desktop's default protocol handler.
// For a rewritten msteams: URL this launches the Teams app (e.g. teams-for-linux),
// since it registers the msteams: scheme with the desktop environment.
func openWithOS(target string) error {
	return startDetached("xdg-open", target)
}
