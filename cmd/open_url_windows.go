//go:build windows
// +build windows

package cmd

// openWithOS hands the URL to the Windows shell, which resolves the scheme via
// its registered protocol handler. The empty "" argument is the window title
// that `start` expects before the target.
func openWithOS(target string) error {
	return startDetached("cmd", "/c", "start", "", target)
}
