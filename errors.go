package engine

import "github.com/gravitton/errors"

var (
	// ErrNoScene is returned by New and Run when the setup returns no scene and no error, and is
	// the panic of Scenes.Push, Scenes.Replace and Scenes.Reset given no scene.
	ErrNoScene = errors.Sentinel("engine: no scene")
	// ErrNoScreen is the panic of View.Sprite, View.Fill and View.Stroke on a view Screen.View did
	// not make.
	ErrNoScreen = errors.Sentinel("engine: view with no screen")
	// ErrJoin is the panic of Screen.Stroke and View.Stroke given a stroke whose join is
	// draw.JoinNone or no join at all.
	ErrJoin = errors.Sentinel("engine: unknown join")
	// ErrCap is the panic of Screen.Stroke and View.Stroke given a stroke whose cap is draw.CapNone
	// or no cap at all.
	ErrCap = errors.Sentinel("engine: unknown cap")
	// ErrNoFormat is the panic of Audio.Load given a buffer of other than one or two channels or of
	// no sample rate.
	ErrNoFormat = errors.Sentinel("engine: buffer of no format")
	// ErrNoClip is the panic of Audio.Play given a clip it did not load.
	ErrNoClip = errors.Sentinel("engine: clip not loaded")
	// ErrDiverged is returned by Engine.Frame when a tick of Config.PlayFrom leaves another state
	// than it left when recorded.
	ErrDiverged = errors.Sentinel("engine: replay diverged")
	// ErrNotReplay is returned by Replay.UnmarshalBinary for bytes Replay.MarshalBinary did not
	// write.
	ErrNotReplay = errors.Sentinel("engine: not a replay")
)
