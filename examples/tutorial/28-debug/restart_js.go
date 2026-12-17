package main

import "github.com/gravitton/errors"

// restart fails in a browser, which has no process to replace and no build to start.
func restart(string, []string) error {
	return errors.New("debug: a rebuild needs a desktop")
}
