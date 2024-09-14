//go:build mage

package main

import (
	"fmt"
	"os"

	"github.com/magefile/mage/mg"
	"github.com/magefile/mage/sh"
)

// Default target to run when none is specified.
var Default = Build

// Build compiles the application into a binary named "macos-mdm" for macOS.
func Build() error {
	mg.Deps(InstallDeps)
	fmt.Println("Building macos-mdm for darwin...")
	if err := os.MkdirAll("build", 0755); err != nil {
		return fmt.Errorf("failed to create build directory: %w", err)
	}
	env := map[string]string{"GOOS": "darwin"}
	return sh.RunWith(env, "go", "build", "-o", "build/macos-mdm", ".")
}

// InstallDeps ensures the module dependencies are tidy.
func InstallDeps() error {
	fmt.Println("Tidying module dependencies...")
	return sh.Run("go", "mod", "tidy")
}

// Clean removes the compiled binary.
func Clean() error {
	fmt.Println("Cleaning up...")
	return sh.Rm("build")
}
