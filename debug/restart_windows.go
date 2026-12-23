//go:build windows

package debug

import (
	"os"
	"os/exec"
)

// binaryName is the name of the file a rebuild builds the game into, with the extension Windows
// starts a program by.
const binaryName = "game.exe"

// Restart starts the build at the path with the arguments of this process and the environment, and
// ends this one, since Windows cannot replace a process, for Rebuild.Start; it returns only why it
// could not.
func Restart(binary string, environment []string) error {
	cmd := exec.Command(binary, os.Args[1:]...)
	cmd.Env = environment
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := cmd.Start(); err != nil {
		return err
	}

	os.Exit(0)

	return nil
}
