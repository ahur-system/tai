package main

import (
	"fmt"
	"os"

	"github.com/ahur-system/tai/cmd"
)

// Version constant for TAI - updated according to version management rules
const Version = "0.1.0"

func main() {
	if err := cmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

// GetVersion returns the current version of TAI
func GetVersion() string {
	return "0.1.0"
}
