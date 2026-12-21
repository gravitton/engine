//go:build unix || plan9

package debug

import (
	"os"
	"syscall"
)

// Restart replaces the process with the build at the path, given the arguments of this one and the
// environment, for Rebuild.Start; it returns only why it could not.
func Restart(binary string, environment []string) error {
	return syscall.Exec(binary, append([]string{binary}, os.Args[1:]...), environment)
}
