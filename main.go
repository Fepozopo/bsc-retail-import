//go:build darwin || windows

package main

import (
	"fmt"
	"os"
	"time"
)

// main prompts for a directory, runs the conversion, and shows its result.
// Closing the picker without a selection exits without writing anything.
func main() {
	dir, err := pickFolder()
	if err == nil && dir == "" {
		return
	}

	var output string
	if err == nil {
		output, err = convertDirectory(dir, time.Now())
	}
	message := "Created " + output
	if err != nil {
		message = "Failed to create " + outputName + ":\n" + err.Error()
	}
	if err := showMessage(message); err != nil {
		fmt.Fprintf(os.Stderr, "%s\nCould not show result: %v\n", message, err)
		os.Exit(1)
	}
	if err != nil {
		os.Exit(1)
	}
}
