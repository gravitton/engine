package engine

import "errors"

var (
	// ErrNoScene is returned by New and Run when the setup returns no scene and no error, and is
	// the panic of Scenes.Push, Scenes.Replace and Scenes.Reset given no scene.
	ErrNoScene = errors.New("engine: no scene")
	// ErrNoScreen is the panic of View.Sprite, View.Fill and View.Stroke on a view Screen.View did
	// not make.
	ErrNoScreen = errors.New("engine: view with no screen")
	// ErrJoin is the panic of Screen.Stroke and View.Stroke given a stroke whose join is
	// draw.JoinNone or no join at all.
	ErrJoin = errors.New("engine: unknown join")
	// ErrCap is the panic of Screen.Stroke and View.Stroke given a stroke whose cap is draw.CapNone
	// or no cap at all.
	ErrCap = errors.New("engine: unknown cap")
	// ErrNoFormat is the panic of Audio.Load given a buffer of other than one or two channels or of
	// no sample rate.
	ErrNoFormat = errors.New("engine: buffer of no format")
	// ErrNoClip is the panic of Audio.Play given a clip it did not load.
	ErrNoClip = errors.New("engine: clip not loaded")
	// ErrDiverged is returned by Engine.Frame when a tick of Config.PlayFrom leaves another state
	// than it left when recorded.
	ErrDiverged = errors.New("engine: replay diverged")
	// ErrNotReplay is returned by Replay.UnmarshalBinary for bytes Replay.MarshalBinary did not
	// write.
	ErrNotReplay = errors.New("engine: not a replay")
)
