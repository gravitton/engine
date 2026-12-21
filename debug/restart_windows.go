//go:build windows

package debug

import (
	"os"
	"os/exec"
)

// Restart starts the build at the path with the arguments of this process and the environment, and
// ends this one, since Windows cannot replace a process, for Rebuild.Start; it returns only why it
// could not.
func Restart(binary string, environment []string) error {
	command := exec.Command(binary, os.Args[1:]...)
	command.Env = environment
	command.Stdin, command.Stdout, command.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := command.Start(); err != nil {
		return err
	}

	os.Exit(0)

	return nil
}
