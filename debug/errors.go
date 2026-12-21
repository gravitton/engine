package debug

import "github.com/gravitton/errors"

// ErrNoRestart is returned by Restart in a browser, which has no process to replace.
var ErrNoRestart = errors.Sentinel("debug: no restart in a browser")
