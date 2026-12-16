//go:build windows

package main

import (
	"os"
	"os/exec"
)

// restart starts the build at the path with the arguments of this process and the environment, and
// ends this one, since Windows cannot replace a process.
func restart(binary string, environment []string) error {
	command := exec.Command(binary, os.Args[1:]...)
	command.Env, command.Stdin, command.Stdout, command.Stderr = environment, os.Stdin, os.Stdout, os.Stderr
	if err := command.Start(); err != nil {
		return err
	}

	os.Exit(0)
	return nil
}
