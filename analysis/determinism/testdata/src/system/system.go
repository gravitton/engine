//engine:simulation

package system

import (
	"net"
	"os"
	"os/exec"
)

func tick(path string) error {
	data, err := os.ReadFile(path) // want "os.ReadFile in simulation"
	if err != nil {
		return err
	}
	file, err := os.Create(path) // want "os.Create in simulation"
	if err != nil {
		return err
	}
	_, _ = file.Write(data)      // want "os.Write in simulation"
	_ = os.Getenv("HOME")        // want "os.Getenv in simulation"
	_ = os.Args                  // want "os.Args in simulation"
	_, _ = net.Dial("tcp", path) // want "net.Dial in simulation"
	_ = exec.Command(path)       // want "exec.Command in simulation"

	return nil
}
