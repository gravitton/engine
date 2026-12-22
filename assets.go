package engine

import (
	"bytes"
	"image/png"
	"io/fs"
	"log/slog"
	"maps"
	"slices"
	"time"

	"github.com/gravitton/engine/audio"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/internal/journal"
	"github.com/gravitton/engine/internal/watch"
	"github.com/gravitton/errors"
)

// reloadInterval is how often the files of a game are looked at for a change.
const reloadInterval = time.Second / 2

// Assets loads the files of a game, which gets it from its Services: a picture into a texture, a
// sound into a clip, decoded or kept encoded, and any other file into a value through a decoder the
// game gives, each named by its path in Config.Files. With Config.HotReload, a file that changes
// while the game runs is loaded again between two ticks, and what was loaded from it shows the
// change from the next tick: a texture keeps its name and takes the new pixels, a clip takes the
// new sound for every play after, and the handle of a value gives the new value. A value made again
// lets go of the textures its decoder created, so a scene keeps the handle and never the value. A
// picture of another size becomes a texture of its own, which every value whose decoder loaded it
// is made again with; a texture the game holds keeps the picture it had. A file that fails to load
// again keeps what it had and is logged as a warning through slog. A game loads in its setup or
// between two ticks, never in one.
type Assets struct {
	files     fs.FS
	hotReload bool
	watch     watch.Watch
	textures  *Textures
	audio     *Audio
	phase     *phase

	loadedTextures map[string]draw.Texture
	loadedClips    map[string]audio.Clip
	encodedClips   map[string]audio.Clip
	values         []value
	using          *[]string
	changed        []string
	replayed       map[string][]byte
	made           []journal.File
}

// Texture returns the texture of the PNG picture at the path, created by the textures of the
// services the first time it is asked for and the same after, and an error matching
// ErrAssetNotLoaded for a file that cannot be read or is no PNG picture. It panics with ErrInTick
// asked from a tick.
func (a *Assets) Texture(path string) (draw.Texture, error) {
	if a.phase.isTicking() {
		panic(ErrInTick)
	}
	a.use(path)
	if texture, ok := a.loadedTextures[path]; ok {
		return texture, nil
	}

	data, err := a.read(path)
	if err != nil {
		return draw.Texture{}, a.fail(path, err)
	}
	picture, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return draw.Texture{}, a.fail(path, err)
	}

	outer := a.textures.record(nil)
	texture := a.textures.CreateFromImage(picture)
	a.textures.record(outer)
	a.loadedTextures[path] = texture
	a.watch.Add(path)

	return texture, nil
}

// Clip returns the clip of the sound at the path, a WAV or a QOA file, loaded by the audio of the
// services the first time it is asked for and the same after, and an error matching
// ErrAssetNotLoaded for a file that cannot be read or decoded. It panics with ErrInTick asked from
// a tick.
func (a *Assets) Clip(path string) (audio.Clip, error) {
	if a.phase.isTicking() {
		panic(ErrInTick)
	}
	if clip, ok := a.loadedClips[path]; ok {
		return clip, nil
	}

	buffer, err := a.buffer(path)
	if err != nil {
		return 0, a.fail(path, err)
	}

	clip := a.audio.Load(buffer)
	a.loadedClips[path] = clip
	a.watch.Add(path)

	return clip, nil
}

// EncodedClip returns the clip of the QOA file at the path, kept encoded by the audio of the
// services as Audio.LoadEncoded keeps it the first time it is asked for and the same after, and an
// error matching ErrAssetNotLoaded for a file that cannot be read or decoded. It is another clip
// than Clip returns for the path. It panics with ErrInTick asked from a tick.
func (a *Assets) EncodedClip(path string) (audio.Clip, error) {
	if a.phase.isTicking() {
		panic(ErrInTick)
	}
	if clip, ok := a.encodedClips[path]; ok {
		return clip, nil
	}

	data, err := a.read(path)
	if err != nil {
		return 0, a.fail(path, err)
	}
	clip, err := a.audio.LoadEncoded(data)
	if err != nil {
		return 0, a.fail(path, err)
	}

	a.encodedClips[path] = clip
	a.watch.Add(path)

	return clip, nil
}

// Load returns the handle of the value the decoder makes of the file at the path, given the assets
// to load what the file names and its path to name it from, and an error matching ErrAssetNotLoaded
// for a file that cannot be read or that the decoder fails on, the decoder's error its cause. Every
// call loads the file again into a value of its own. It panics with ErrInTick asked from a tick.
func (a *Assets) Load[T any](path string, decode func(assets *Assets, path string, data []byte) (T, error)) (Asset[T], error) {
	if a.phase.isTicking() {
		panic(ErrInTick)
	}
	loaded := value{path: path, decode: func(assets *Assets, path string, data []byte) (any, error) {
		return decode(assets, path, data)
	}}
	if err := loaded.reload(a); err != nil {
		return Asset[T]{}, err
	}

	a.values = append(a.values, loaded)
	a.watch.Add(path)

	return Asset[T]{index: uint32(len(a.values))}, nil
}

// look looks at the files, with hot reload on, once the elapsed time of the frames adds up to the
// interval, and keeps those that changed since it last looked for the next reload.
func (a *Assets) look(elapsed time.Duration) {
	if !a.hotReload {
		return
	}

	for _, path := range a.watch.Advance(elapsed) {
		delete(a.replayed, path)
		if !slices.Contains(a.changed, path) {
			a.changed = append(a.changed, path)
		}
	}
}

// reload loads again the files look kept. The pictures and sounds go first, so a value made again
// loads the textures they left.
func (a *Assets) reload() {
	a.reloadPaths(a.changed)
	a.changed = a.changed[:0]
}

// replay takes, of the files a replay recorded values were made of before a tick, the last of each
// path, and where no value of the path is made of its bytes, gives the path those bytes, which
// stand for the file until it changes again or the replay ends, and loads again, of those paths
// alone, the values made of other bytes.
//
//engine:simulation
func (a *Assets) replay(files []journal.File) {
	if len(files) == 0 {
		return
	}

	var seen, remade []string
	for i := len(files) - 1; i >= 0; i-- {
		file := files[i]
		if slices.Contains(seen, file.Path) {
			continue
		}
		seen = append(seen, file.Path)
		if a.isMadeOf(file) {
			continue
		}
		if a.replayed == nil {
			a.replayed = map[string][]byte{}
		}
		a.replayed[file.Path] = file.Data
		remade = append(remade, file.Path)
	}
	a.reloadPaths(remade)
}

// isMadeOf reports whether the values of the path of the file are made of its bytes, at least one
// of them.
//
//engine:simulation
func (a *Assets) isMadeOf(file journal.File) bool {
	made := false
	for _, v := range a.values {
		if v.path == file.Path && !bytes.Equal(v.data, file.Data) {
			return false
		}
		made = made || v.path == file.Path
	}

	return made
}

// endReplay lets the files a replay gave be read from the files again, each loaded again at the
// next reload.
//
//engine:simulation
func (a *Assets) endReplay() {
	for _, path := range slices.Sorted(maps.Keys(a.replayed)) {
		if !slices.Contains(a.changed, path) {
			a.changed = append(a.changed, path)
		}
	}
	clear(a.replayed)
}

// takeMade returns the path and the bytes of the file of every value made since it was last asked,
// at its first load and at every reload, in the order made, which a record keeps so a replay makes
// each value again of the same bytes before the same tick; they are the assets' until the next ask.
//
//engine:simulation
func (a *Assets) takeMade() []journal.File {
	made := a.made
	a.made = a.made[:0]

	return made
}

// reloadPaths loads again the files at the paths: the pictures and sounds first, then every value
// made of one of them or of a picture of them resized.
//
//engine:simulation
func (a *Assets) reloadPaths(paths []string) {
	var resized []string
	for _, path := range paths {
		if texture, ok := a.loadedTextures[path]; ok {
			recreated, err := a.reloadTexture(texture, path)
			a.warn(err)
			if recreated {
				resized = append(resized, path)
			}
		}
		if clip, ok := a.loadedClips[path]; ok {
			a.warn(a.reloadClip(clip, path))
		}
		if clip, ok := a.encodedClips[path]; ok {
			a.warn(a.reloadEncodedClip(clip, path))
		}
	}

	for i := range a.values {
		if a.values[i].isStale(paths, resized) {
			a.warn(a.values[i].reload(a))
		}
	}
}

// reloadTexture uploads the picture at the path into the texture, or creates a texture of its own
// for a picture of another size, and reports whether it created one. It returns the error of a
// file that cannot be read or is no PNG picture.
func (a *Assets) reloadTexture(texture draw.Texture, path string) (bool, error) {
	data, err := a.read(path)
	if err != nil {
		return false, a.fail(path, err)
	}
	picture, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return false, a.fail(path, err)
	}

	if size := picture.Bounds().Size(); size.X != texture.Size.Width || size.Y != texture.Size.Height {
		a.loadedTextures[path] = a.textures.CreateFromImage(picture)
		return true, nil
	}
	a.textures.upload(texture, picture)

	return false, nil
}

// reloadClip loads the sound at the path into the clip, and returns the error of a file that cannot
// be read or decoded.
func (a *Assets) reloadClip(clip audio.Clip, path string) error {
	buffer, err := a.buffer(path)
	if err != nil {
		return a.fail(path, err)
	}

	a.audio.replace(clip, buffer)

	return nil
}

// reloadEncodedClip loads the QOA file at the path into the clip, kept encoded, and returns the
// error of a file that cannot be read or decoded.
func (a *Assets) reloadEncodedClip(clip audio.Clip, path string) error {
	data, err := a.read(path)
	if err != nil {
		return a.fail(path, err)
	}
	if err := a.audio.replaceEncoded(clip, data); err != nil {
		return a.fail(path, err)
	}

	return nil
}

// buffer returns the sound of the file at the path, decoded as QOA where it opens as a QOA file
// and as WAV otherwise.
func (a *Assets) buffer(path string) (audio.Buffer, error) {
	data, err := a.read(path)
	if err != nil {
		return audio.Buffer{}, err
	}
	if bytes.HasPrefix(data, []byte("qoaf")) {
		return audio.DecodeQOA(bytes.NewReader(data))
	}

	return audio.DecodeWAV(bytes.NewReader(data))
}

// read returns the bytes of the file at the path, those a replay gave it where it gave any, and
// fs.ErrNotExist for a game of no files.
func (a *Assets) read(path string) ([]byte, error) {
	if data, ok := a.replayed[path]; ok {
		return data, nil
	}
	if a.files == nil {
		return nil, &fs.PathError{Op: "open", Path: path, Err: fs.ErrNotExist}
	}

	return fs.ReadFile(a.files, path)
}

// use notes the path among the files the decoder that runs loads, if one runs.
func (a *Assets) use(path string) {
	if a.using != nil {
		*a.using = append(*a.using, path)
	}
}

// fail returns ErrAssetNotLoaded of the path, caused by the error.
func (a *Assets) fail(path string, err error) error {
	return errors.Wrap(ErrAssetNotLoaded).WithField("path", path).WithCause(err)
}

// warn logs the error of a reload, if any, as a warning.
func (a *Assets) warn(err error) {
	if err != nil {
		slog.Warn("engine: reload", "err", err)
	}
}

// Asset is the handle of a value Assets.Load made of a file, plain data, kept in the state of a
// scene in place of the value so the scene reads the value loaded last. The zero value is no
// asset.
type Asset[T any] struct {
	index uint32
}

// Get returns the value of the asset in the assets, as the file was when last loaded, and the zero
// value of T for no asset. It panics with ErrUnknownAsset for an asset the assets did not load.
func (a Asset[T]) Get(assets *Assets) T {
	if a.index == 0 {
		var zero T
		return zero
	}

	if int(a.index) <= len(assets.values) {
		if current, ok := assets.values[a.index-1].current.(T); ok {
			return current
		}
	}

	panic(errors.Wrap(ErrUnknownAsset).WithField("asset", int(a.index)))
}

// value is a value Assets.Load made of a file, the decoder that makes it again, the pictures it
// loaded and the textures it created, which are its own.
type value struct {
	path     string
	decode   func(assets *Assets, path string, data []byte) (any, error)
	data     []byte
	current  any
	uses     []string
	textures []draw.TextureID
}

// reload makes the value again of the file, letting go of the textures the value it replaces
// created, and returns ErrAssetNotLoaded of a file that cannot be read or that the decoder fails
// on, keeping the value it had and letting go of what the failed decoder created.
func (v *value) reload(assets *Assets) error {
	data, err := assets.read(v.path)
	if err != nil {
		return assets.fail(v.path, err)
	}

	var uses []string
	var made []draw.TextureID
	using := assets.using
	assets.using = &uses
	recording := assets.textures.record(&made)
	current, err := v.decode(assets, v.path, data)
	assets.using = using
	assets.textures.record(recording)
	if err != nil {
		assets.textures.free(made)
		return assets.fail(v.path, err)
	}
	assets.textures.free(v.textures)
	v.data, v.current, v.uses, v.textures = data, current, uses, made
	assets.made = append(assets.made, journal.File{Path: v.path, Data: data})

	return nil
}

// isStale reports whether the value is to be made again: its file changed, or a picture it loaded
// was resized into a texture of its own.
func (v *value) isStale(changed, resized []string) bool {
	if slices.Contains(changed, v.path) {
		return true
	}

	return slices.ContainsFunc(v.uses, func(path string) bool {
		return slices.Contains(resized, path)
	})
}
