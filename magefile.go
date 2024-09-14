//go:build mage

package main

import (
	"fmt"

	"github.com/magefile/mage/mg"
	"github.com/magefile/mage/sh"
)

// Default target to run when none is specified.
var Default = Build

// Build compiles the application into a binary named "macos-mdm".
func Build() error {
	mg.Deps(InstallDeps)
	fmt.Println("Building macos-mdm...")
	return sh.Run("go", "build", "-o", "macos-mdm", ".")
}

// InstallDeps ensures the module dependencies are tidy.
func InstallDeps() error {
	fmt.Println("Tidying module dependencies...")
	return sh.Run("go", "mod", "tidy")
}

// Clean removes the compiled binary.
func Clean() error {
	fmt.Println("Cleaning up...")
	return sh.Rm("macos-mdm")
}
