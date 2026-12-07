package engine

import "github.com/gravitton/errors"

var (
	// ErrNoScene is returned by New and Run when the setup returns no scene and no error, and is
	// the panic of Scenes.Push, Scenes.Replace and Scenes.Reset given no scene.
	ErrNoScene = errors.Sentinel("engine: no scene")
	// ErrNoScreen is the panic of the methods of a view or a canvas the screen did not make.
	ErrNoScreen = errors.Sentinel("engine: no screen")
	// ErrNotTarget is the panic of Screen.Canvas given a texture that is not a target.
	ErrNotTarget = errors.Sentinel("engine: texture not a target")
	// ErrOwnTexture is the panic of Canvas.Sprite, and of View.Sprite of a canvas, given a sprite of
	// the texture of the canvas.
	ErrOwnTexture = errors.Sentinel("engine: canvas drawn from its own texture")
	// ErrEmptyTarget is the panic of Textures.CreateTarget given a size of no area.
	ErrEmptyTarget = errors.Sentinel("engine: target of no area")
	// ErrUnknownJoin is the panic of Screen.Stroke, Canvas.Stroke and View.Stroke given a stroke whose
	// join is draw.JoinNone or no join at all.
	ErrUnknownJoin = errors.Sentinel("engine: unknown join")
	// ErrUnknownCap is the panic of Screen.Stroke, Canvas.Stroke and View.Stroke given a stroke whose
	// cap is draw.CapNone or no cap at all.
	ErrUnknownCap = errors.Sentinel("engine: unknown cap")
	// ErrUnknownBlend is the panic of the methods of Screen, Canvas and View that record a sprite or a
	// path, given a style whose blend is draw.BlendNone or no blend at all.
	ErrUnknownBlend = errors.Sentinel("engine: unknown blend")
	// ErrUnknownFilter is the panic of the methods of Screen, Canvas and View that record a sprite or
	// a path, given a style whose filter is draw.FilterNone or no filter at all.
	ErrUnknownFilter = errors.Sentinel("engine: unknown filter")
	// ErrNoFormat is the panic of Audio.Load given a buffer of other than one or two channels or of
	// no sample rate, with both as fields.
	ErrNoFormat = errors.Sentinel("engine: buffer of no format")
	// ErrUnknownClip is the panic of Audio.Play given a clip it did not load, with the clip as a
	// field.
	ErrUnknownClip = errors.Sentinel("engine: clip not loaded")
	// ErrDiverged is returned by Engine.Frame when a tick of Config.PlayFrom leaves another state
	// than it left when recorded.
	ErrDiverged = errors.Sentinel("engine: replay diverged")
	// ErrNotReplay is returned by Replay.UnmarshalBinary for bytes Replay.MarshalBinary did not
	// write.
	ErrNotReplay = errors.Sentinel("engine: not a replay")
	// ErrLoad is returned by Assets.Texture, Assets.Clip and Load for a file that cannot be read or
	// decoded, with the path as a field and the error of the read or the decoder as its cause.
	ErrLoad = errors.Sentinel("engine: asset not loaded")
	// ErrUnknownAsset is the panic of Asset.Get given an asset the assets did not load.
	ErrUnknownAsset = errors.Sentinel("engine: asset not loaded by the assets")
)
