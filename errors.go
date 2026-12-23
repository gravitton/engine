package engine

import (
	"github.com/gravitton/engine/internal/storage"
	"github.com/gravitton/errors"
)

var (
	// ErrNoScene is returned by New and Run when the setup returns no scene and no error, and is
	// the panic of Scenes.Push, Scenes.Replace, Scenes.ReplaceBelow and Scenes.Reset given no
	// scene.
	ErrNoScene = errors.Sentinel("engine: no scene")
	// ErrNoScreen is the panic of the methods of a view that never looked and of a canvas never
	// aimed.
	ErrNoScreen = errors.Sentinel("engine: no screen")
	// ErrPastFrame is the panic of the methods of a view that looked, and of a canvas aimed, in an
	// earlier frame.
	ErrPastFrame = errors.Sentinel("engine: view or canvas of a past frame")
	// ErrNotTarget is the panic of Canvas.Aim given a texture that is not a target.
	ErrNotTarget = errors.Sentinel("engine: texture not a target")
	// ErrOwnTexture is the panic of Canvas.Draw, and of View.Draw of a canvas, given a sprite of
	// the texture of the canvas.
	ErrOwnTexture = errors.Sentinel("engine: canvas drawn from its own texture")
	// ErrEmptyTarget is the panic of Textures.CreateTarget given a size of no area.
	ErrEmptyTarget = errors.Sentinel("engine: target of no area")
	// ErrUnknownJoin is the panic of Screen.Stroke, Canvas.Stroke and View.Stroke given a stroke
	// whose join is none of the joins.
	ErrUnknownJoin = errors.Sentinel("engine: unknown join")
	// ErrUnknownCap is the panic of Screen.Stroke, Canvas.Stroke and View.Stroke given a stroke
	// whose cap is none of the caps.
	ErrUnknownCap = errors.Sentinel("engine: unknown cap")
	// ErrUnknownBlend is the panic of the methods of Screen, Canvas and View that record a sprite
	// or a path, given a style whose blend is none of the blends.
	ErrUnknownBlend = errors.Sentinel("engine: unknown blend")
	// ErrUnknownFilter is the panic of the methods of Screen, Canvas and View that record a sprite
	// or a path, given a style whose filter is none of the filters.
	ErrUnknownFilter = errors.Sentinel("engine: unknown filter")
	// ErrNoFormat is the panic of Audio.Load given a buffer of other than one or two channels or of
	// no sample rate, with both as fields.
	ErrNoFormat = errors.Sentinel("engine: buffer of no format")
	// ErrUnknownClip is the panic of Audio.Play given a clip it did not load, with the clip as a
	// field.
	ErrUnknownClip = errors.Sentinel("engine: unknown clip")
	// ErrUnknownBus is the panic of Audio.Play and Audio.SetBusVolume given a bus of
	// audio.MaxBuses or more, with the bus as a field.
	ErrUnknownBus = errors.Sentinel("engine: unknown bus")
	// ErrDiverged is returned by Engine.Frame when a tick of Config.PlayFrom leaves another state
	// than it left when recorded.
	ErrDiverged = errors.Sentinel("engine: replay diverged")
	// ErrRerunDiverged is returned by Engine.Frame, with Config.CheckHistory, when a tick of the
	// history run again from its checkpoint leaves another state than it left live: state the
	// snapshot of a scene leaves out changes what its ticks do.
	ErrRerunDiverged = errors.Sentinel("engine: tick run again diverged")
	// ErrOtherLayout is returned by Engine.Frame when Config.PlayFrom started from state laid out
	// otherwise than the game's: a replay recorded by a build of other state.
	ErrOtherLayout = errors.Sentinel("engine: replay of another layout")
	// ErrNotReplay is returned by Replay.UnmarshalBinary and Replay.ReadFile for bytes
	// Replay.MarshalBinary did not write.
	ErrNotReplay = errors.Sentinel("engine: not a replay")
	// ErrAssetNotLoaded is returned by Assets.Texture, Assets.Clip, Assets.EncodedClip and
	// Assets.Load for a file that cannot be read or decoded, with the path as a field and the error
	// of the read or the decoder as its cause.
	ErrAssetNotLoaded = errors.Sentinel("engine: asset not loaded")
	// ErrInTick is the panic of Assets.Texture, Assets.Clip, Assets.EncodedClip, Assets.Load,
	// Textures.CreateFromImage, Textures.CreateTarget, Textures.Bake, Audio.Load,
	// Audio.LoadEncoded, Audio.IsHeard, Saves.Read, Saves.ReadVersion and Watchers.Add asked from a
	// tick, which a scene's Enter, Exit, Pause and Resume are part of.
	ErrInTick = errors.Sentinel("engine: asked in a tick")
	// ErrNotInSetup is the panic of Shared.Track asked once the setup has returned.
	ErrNotInSetup = errors.Sentinel("engine: asked outside the setup")
	// ErrInDraw is the panic of Audio.Play asked from a draw or a frame watcher.
	ErrInDraw = errors.Sentinel("engine: asked in a draw")
	// ErrUnknownAsset is the panic of Asset.Get given an asset the assets did not load.
	ErrUnknownAsset = errors.Sentinel("engine: unknown asset")
	// ErrNoEncoder is the panic of Saves.Write given no encoder.
	ErrNoEncoder = errors.Sentinel("engine: no encoder")
	// ErrInvalidSaveName is returned by Saves.Read, and logged for what Saves.Write and
	// Saves.Delete asked, for a name no save is kept under, with the name as a field: a save is
	// named by one to sixty-four lower-case letters, digits, hyphens and underscores, other than a
	// device name Windows reserves, the same on every platform.
	ErrInvalidSaveName = storage.ErrInvalidName
	// ErrNoStorage is returned by Saves.Read in a page with no local storage, and logged for what
	// Saves.Write and Saves.Delete asked there and for a write of a config that places no saves,
	// with the name as a field.
	ErrNoStorage = storage.ErrNoStorage
)
