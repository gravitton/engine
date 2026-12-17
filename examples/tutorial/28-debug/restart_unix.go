//go:build !windows && !js

package main

import (
	"os"
	"syscall"
)

// restart replaces the process with the build at the path, given the arguments of this one and the
// environment.
func restart(binary string, environment []string) error {
	return syscall.Exec(binary, append([]string{binary}, os.Args[1:]...), environment)
}
