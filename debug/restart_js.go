package debug

// Restart returns ErrNoRestart, since a browser has no process to replace and no build to start.
func Restart(string, []string) error {
	return ErrNoRestart
}
