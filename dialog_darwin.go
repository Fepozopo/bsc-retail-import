package main

import (
	"fmt"
	"os/exec"
	"strings"
)

// pickFolder uses macOS Standard Additions' folder chooser and returns the
// selected POSIX path, or an empty path if the user cancels (error -128).
func pickFolder() (string, error) {
	output, err := runAppleScript(`
activate
try
    return POSIX path of (choose folder with prompt "Choose the folder containing the retail CSV files.")
on error number -128
    return ""
end try
`)
	return strings.TrimSuffix(string(output), "\n"), err
}

// showMessage displays the conversion result in a native macOS dialog. The
// result text is passed as an argument, not interpolated into AppleScript.
func showMessage(message string) error {
	_, err := runAppleScript(`
on run argv
    activate
    display dialog (item 1 of argv) with title "Retail Sales Import" buttons {"OK"} default button "OK"
end run
`, message)
	return err
}

// runAppleScript runs macOS's script interpreter, returning stdout or an error
// with stderr. Args are passed to the script's run handler.
func runAppleScript(script string, args ...string) ([]byte, error) {
	cmd := exec.Command("/usr/bin/osascript", append([]string{"-e", script}, args...)...)
	output, err := cmd.Output()
	if exit, ok := err.(*exec.ExitError); ok {
		return nil, fmt.Errorf("macOS dialog: %w: %s", exit, exit.Stderr)
	}
	return output, err
}
