package debug

// binaryName is the name of the file a rebuild builds the game into.
const binaryName = "game"

// Restart returns ErrNoRestart, since a browser has no process to replace and no build to start.
func Restart(string, []string) error {
	return ErrNoRestart
}
