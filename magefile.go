//go:build mage

package main

import (
	"fmt"

	"github.com/magefile/mage/mg"
	"github.com/magefile/mage/sh"
)

func Build() error {
	mg.Deps(InstallDeps)
	fmt.Println("Building macos-mdm...")
	return sh.Run("go", "build", "-o", "macos-mdm", ".")
}
