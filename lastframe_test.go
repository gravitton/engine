package engine_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/audio"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/driver"
	"github.com/gravitton/engine/driver/headless"
)

var _ engine.FrameWatcher = (*engine.LastFrame)(nil)

func TestLastFrame_Watch(t *testing.T) {
	t.Run("keeps what the scenes drew", func(t *testing.T) {
		g := start(t, sceneFunc(func(screen *engine.Screen) {
			screen.Clear(dark)
			screen.Draw(unit, at(1), draw.Style{Order: 1})
			screen.Annotate("one", 1)
		}))

		g.step(1)
		assert.Equal(t, g.recording.Clears, []draw.Clear{{Color: dark}})
		assert.Equal(t, g.recording.Commands, []draw.Command{{Sprite: unit, Transform: drawnAt(1), Style: draw.Style{Order: 1}}})
		assert.Equal(t, g.recording.Annotations, []draw.Annotation{{Text: "one", First: 0, Count: 1}})
	})
	t.Run("keeps only the last frame", func(t *testing.T) {
		frames := 0
		g := start(t, sceneFunc(func(screen *engine.Screen) {
			frames++
			if frames == 1 {
				screen.Clear(dark)
				screen.Draw(unit, at(0), draw.Style{})
			}
			screen.Clear(faint)
		}))

		g.step(2)
		assert.Equal(t, g.recording.Clears, []draw.Clear{{Color: faint}})
		assert.Empty(t, g.recording.Commands)
	})
	t.Run("keeps a copy the next frame does not write", func(t *testing.T) {
		var recording engine.LastFrame
		frames := 0
		recorder := watcherFunc(func(drawing engine.Drawing) {
			if frames == 1 {
				recording.Watch(drawing, nil, engine.FrameStatistics{})
			}
		})
		g := startWatched(t, recorder, sceneFunc(func(screen *engine.Screen) {
			frames++
			screen.Draw(unit, at(float64(frames)), draw.Style{})
		}))

		g.step(2)
		assert.Equal(t, recording.Commands[0].Transform, drawnAt(1))
	})
	t.Run("keeps a copy of the paths the next frame does not write", func(t *testing.T) {
		var recording engine.LastFrame
		var path draw.Path
		frames := 0
		recorder := watcherFunc(func(drawing engine.Drawing) {
			if frames == 1 {
				recording.Watch(drawing, nil, engine.FrameStatistics{})
			}
		})
		g := startWatched(t, recorder, sceneFunc(func(screen *engine.Screen) {
			frames++
			path.Reset()
			path.PointXY(float64(frames), 0)
			path.PointXY(9, 9)
			screen.Fill(&path, at(0), draw.Style{})
			screen.Draw(unit, at(0), draw.Style{})
		}))

		g.step(2)
		var expected draw.Path
		expected.PointXY(1, 0)
		expected.PointXY(9, 9)
		assert.Equal(t, recording.Shapes[recording.Commands[0].Shape].Path, expected)
	})
	t.Run("keeps the clips the ticks of the frame played, in the order asked", func(t *testing.T) {
		g, clip := played(t)
		g.Input.Elapsed = 2 * tick

		g.step(1)
		assert.Equal(t, g.recording.Plays, []audio.Play{{Clip: clip, Playback: audio.Playback{Pan: 1}}, {Clip: clip, Playback: audio.Playback{Pan: 2}}})
	})
	t.Run("keeps no clips of a frame that runs no tick", func(t *testing.T) {
		g, _ := played(t)
		g.step(1)
		g.Input.Elapsed = 0

		g.step(1)
		assert.Empty(t, g.recording.Plays)
	})
	t.Run("allocates nothing for the clips played once it has room", func(t *testing.T) {
		g, _ := played(t)
		g.step(1)

		assert.Allocates(t, func() {
			g.step(1)
		}, 0)
	})
	t.Run("allocates nothing once it has room", func(t *testing.T) {
		g := start(t, sceneFunc(func(screen *engine.Screen) {
			screen.Clear(dark)
			screen.Draw(unit, at(0), draw.Style{})
			screen.Fill(&box, at(0), draw.Style{})
			screen.Stroke(&box, draw.Stroke{Width: 1}, at(0), draw.Style{})
			screen.Annotate("all", 3)
		}))
		g.step(1)

		assert.Allocates(t, func() {
			g.step(1)
		}, 0)
	})
}

// played returns a recorded game whose scene plays the clip it returns every tick, panned by the
// number of the tick.
func played(t *testing.T) (*game, audio.Clip) {
	t.Helper()
	var (
		sounds *engine.Audio
		clip   audio.Clip
	)
	ticks := 0
	scene := &scripted{every: func(*engine.Context) {
		ticks++
		sounds.Play(clip, audio.Playback{Pan: float32(ticks)})
	}}
	recording := &engine.LastFrame{}
	e, err := engine.New(engine.Config{}, func(services engine.Services) (engine.Scene, error) {
		services.Watchers.Add(recording)
		sounds = services.Audio
		clip = sounds.Load(mono(0.5))

		return scene, nil
	}, driver.Features{})
	assert.NoError(t, err)

	return &game{Driver: headless.New(), t: t, engine: e, recording: recording}, clip
}
