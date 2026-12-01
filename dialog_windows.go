package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

// pickFolder uses Windows Forms' native folder browser and returns the selected
// path, or an empty path if the user cancels. Use UTF-8 for non-ASCII paths.
func pickFolder() (string, error) {
	output, err := runPowerShell(`
$dialog = New-Object System.Windows.Forms.FolderBrowserDialog
$dialog.Description = 'Choose the folder containing the retail CSV files.'
$dialog.ShowNewFolderButton = $false
if ($dialog.ShowDialog() -eq [System.Windows.Forms.DialogResult]::OK) {
    [Console]::OutputEncoding = [System.Text.UTF8Encoding]::new($false)
    [Console]::Write($dialog.SelectedPath)
}
`, "")
	return string(output), err
}

// showMessage displays the conversion result in a native Windows message box.
func showMessage(message string) error {
	_, err := runPowerShell(`
[void][System.Windows.Forms.MessageBox]::Show($env:BSC_RETAIL_MESSAGE, 'Retail Sales Import')
`, message)
	return err
}

// runPowerShell loads Windows Forms in the single-threaded apartment required by
// its dialogs. It returns stdout, reporting stderr if the script fails.
func runPowerShell(script, message string) ([]byte, error) {
	const createNoWindow = 0x08000000 // Suppress the PowerShell console, not the dialog.
	powerShell := filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
	cmd := exec.Command(powerShell, "-NoProfile", "-NonInteractive", "-STA", "-Command",
		"$ErrorActionPreference = 'Stop'; Add-Type -AssemblyName System.Windows.Forms;\n"+script)
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: createNoWindow}
	// Pass message text as data rather than interpolating it into PowerShell code.
	cmd.Env = append(os.Environ(), "BSC_RETAIL_MESSAGE="+message)
	output, err := cmd.Output()
	if exit, ok := err.(*exec.ExitError); ok {
		return nil, fmt.Errorf("Windows dialog: %w: %s", exit, exit.Stderr)
	}
	return output, err
}
