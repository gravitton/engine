package enginetest_test

import (
	"fmt"
	"image"
	"image/color"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/audio"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/enginetest"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/save"
	"github.com/gravitton/engine/scene"
	"github.com/gravitton/errors"
	geom "github.com/gravitton/geometry"
)

func TestStart(t *testing.T) {
	t.Run("puts the game on the screen of the config", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{Size: geom.Sz(64, 48)}, setupOf(&probe{}))

		assert.Equal(t, g.Input.Screen, geom.Sz(64, 48))
	})
	t.Run("puts the game on the default screen of a config without a size", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setupOf(&probe{}))

		assert.Equal(t, g.Input.Screen, geom.Sz(640, 360))
	})
	t.Run("watches the frames beside the watchers of the game", func(t *testing.T) {
		watched := 0
		g := enginetest.Start(t, engine.Config{}, func(services engine.Services) (engine.Scene, error) {
			services.Watchers.Add(watcherFunc(func(engine.Drawing) {
				watched++
			}))

			return &probe{}, nil
		})

		g.Step(1)
		assert.Equal(t, watched, 1)
		assert.Length(t, g.Commands(), 2)
	})
	t.Run("ends a game still running once the test is done, the files it asked to write landed", func(t *testing.T) {
		directory := t.TempDir()

		t.Run("writing", func(t *testing.T) {
			g := enginetest.Start(t, engine.Config{Saves: directory}, setupOf(&writer{name: "kept"}))
			g.Step(1)
		})
		_, err := save.ReadFile(filepath.Join(directory, "kept.save"))
		assert.NoError(t, err)
	})
	t.Run("keeps the saves of a relative place in a directory of the test", func(t *testing.T) {
		home := t.TempDir()
		t.Setenv("HOME", home)
		t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
		t.Setenv("AppData", filepath.Join(home, "AppData"))
		var saves *engine.Saves

		t.Run("writing", func(t *testing.T) {
			g := enginetest.Start(t, engine.Config{Saves: "game"}, func(services engine.Services) (engine.Scene, error) {
				saves = services.Saves
				return &writer{name: "kept"}, nil
			})
			g.Step(1)
			_, err := saves.Read("kept")
			assert.NoError(t, err)
		})
		configuration, err := os.UserConfigDir()
		assert.NoError(t, err)
		_, err = os.Stat(filepath.Join(configuration, "game"))
		assert.ErrorIs(t, err, fs.ErrNotExist)
	})
	t.Run("fails the test on an error of the setup", func(t *testing.T) {
		failing := &failures{TB: t}

		enginetest.Start(failing, engine.Config{}, func(engine.Services) (engine.Scene, error) {
			return nil, errors.Newf("no scene")
		})
		assert.Equal(t, failing.messages, []string{`enginetest: the setup failed: err.msg="no scene"`})
	})
}

func TestGame_Step(t *testing.T) {
	t.Run("runs the frames", func(t *testing.T) {
		p := &probe{}
		g := enginetest.Start(t, engine.Config{}, setupOf(p))

		g.Step(3)
		assert.Equal(t, p.ticks, 3)
	})
	t.Run("runs no frame after the one the game ends in", func(t *testing.T) {
		p := &probe{quits: true}
		g := enginetest.Start(t, engine.Config{}, setupOf(p))

		g.Step(5)
		g.Step(1)
		assert.Equal(t, p.ticks, 2)
	})
	t.Run("watches every frame with its picture, the gestures' frames included", func(t *testing.T) {
		p := &probe{}
		g := enginetest.Start(t, engine.Config{Size: geom.Sz(16, 12)}, setupOf(p))
		var pictures []*image.RGBA
		g.Watch = func(picture *image.RGBA) {
			pictures = append(pictures, picture)
		}

		g.Step(2)
		g.Press(input.KeySpace)
		assert.Equal(t, p.ticks, 4)
		assert.Length(t, pictures, 4)
		assert.Equal(t, pictures[3].RGBAAt(0, 0), color.RGBA{R: 1, G: 2, B: 3, A: 255})
	})
	t.Run("watches no frame the game ends in", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setupOf(&probe{quits: true}))
		watched := 0
		g.Watch = func(*image.RGBA) {
			watched++
		}

		g.Step(5)
		assert.Equal(t, watched, 1)
	})
	t.Run("fails the test on an error of a frame, ending the game", func(t *testing.T) {
		replay := &engine.Replay{}
		enginetest.Start(t, engine.Config{RecordTo: replay}, setupOf(&tape{})).Step(2)
		failing := &failures{TB: t}
		g := enginetest.Start(failing, engine.Config{PlayFrom: replay}, setupOf(&tape{drifts: true}))

		g.Step(5)
		assert.Equal(t, failing.messages, []string{`enginetest: the game failed: err.msg="engine: replay diverged" err.fields.tick=1 err.fields.ticks=2`})
		assert.True(t, g.IsEnded())
	})
}

func TestGame_Settle(t *testing.T) {
	t.Run("runs frames past a fade, and one in which the scene it left ticks", func(t *testing.T) {
		p := &probe{}
		g := enginetest.Start(t, engine.Config{}, setupOf(&fading{next: p, ticks: 5}))

		g.Settle()
		assert.Equal(t, p.ticks, 1)
	})
	t.Run("runs a frame of a game in no transition", func(t *testing.T) {
		p := &probe{}
		g := enginetest.Start(t, engine.Config{}, setupOf(p))
		g.Step(1)

		g.Settle()
		assert.Equal(t, p.ticks, 2)
	})
	t.Run("runs no frame past the end of the game", func(t *testing.T) {
		p := &probe{quits: true}
		g := enginetest.Start(t, engine.Config{}, setupOf(&fading{next: p, ticks: 1}))
		g.Settle()

		g.Settle()
		g.Settle()
		assert.True(t, g.IsEnded())
	})
	t.Run("fails a game that does not settle", func(t *testing.T) {
		failing := &failures{TB: t}
		g := enginetest.Start(failing, engine.Config{}, setupOf(&fading{next: &probe{}, ticks: 1000}))

		g.Settle()
		assert.Equal(t, failing.messages, []string{"enginetest: the game has not settled in 600 frames"})
	})
}

func TestGame_StepUntil(t *testing.T) {
	t.Run("runs frames until the condition holds, and reports it", func(t *testing.T) {
		p := &probe{}
		g := enginetest.Start(t, engine.Config{}, setupOf(p))

		assert.True(t, g.StepUntil(func() bool {
			return p.ticks == 3
		}, 10))
		assert.Equal(t, p.ticks, 3)
	})
	t.Run("runs no frame for a condition that holds already", func(t *testing.T) {
		p := &probe{}
		g := enginetest.Start(t, engine.Config{}, setupOf(p))

		assert.True(t, g.StepUntil(func() bool {
			return true
		}, 10))
		assert.Zero(t, p.ticks)
	})
	t.Run("asks the condition once more after the last frame", func(t *testing.T) {
		p := &probe{}
		g := enginetest.Start(t, engine.Config{}, setupOf(p))

		assert.True(t, g.StepUntil(func() bool {
			return p.ticks == 3
		}, 3))
	})
	t.Run("asks the condition alone for a limit of none", func(t *testing.T) {
		p := &probe{}
		g := enginetest.Start(t, engine.Config{}, setupOf(p))

		assert.False(t, g.StepUntil(func() bool {
			return false
		}, 0))
		assert.Zero(t, p.ticks)
	})
	t.Run("reports false once the limit runs out", func(t *testing.T) {
		p := &probe{}
		g := enginetest.Start(t, engine.Config{}, setupOf(p))

		assert.False(t, g.StepUntil(func() bool {
			return false
		}, 4))
		assert.Equal(t, p.ticks, 4)
	})
	t.Run("reports false once the game ends first", func(t *testing.T) {
		p := &probe{quits: true}
		g := enginetest.Start(t, engine.Config{}, setupOf(p))

		assert.False(t, g.StepUntil(func() bool {
			return false
		}, 10))
		assert.Equal(t, p.ticks, 2)
	})
}

func TestGame_Press(t *testing.T) {
	t.Run("presses the key once and lets it go", func(t *testing.T) {
		p := &probe{}
		g := enginetest.Start(t, engine.Config{}, setupOf(p))
		g.Press(input.KeySpace)

		assert.Equal(t, p.pressed, []input.Key{input.KeySpace})
		assert.Equal(t, g.Input.Keys, input.Set[input.Key]{})
	})
	t.Run("keeps the keys the test holds", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setupOf(&probe{}))
		g.Input.Keys = input.SetOf(input.KeyShiftLeft)
		g.Press(input.KeySpace)

		assert.Equal(t, g.Input.Keys, input.SetOf(input.KeyShiftLeft))
	})
}

func TestGame_Hold(t *testing.T) {
	t.Run("holds the key for the frames and lets it go", func(t *testing.T) {
		p := &probe{}
		g := enginetest.Start(t, engine.Config{}, setupOf(p))
		g.Hold(input.KeySpace, 3)

		assert.Equal(t, p.spaceHeld, 3)
		assert.Equal(t, g.Input.Keys, input.Set[input.Key]{})
	})
	t.Run("holds the key beside the keys the test holds", func(t *testing.T) {
		p := &probe{}
		g := enginetest.Start(t, engine.Config{}, setupOf(p))
		g.Input.Keys = input.SetOf(input.KeyShiftLeft)
		g.Hold(input.KeySpace, 3)

		assert.Equal(t, p.shiftHeld, 4)
		assert.Equal(t, g.Input.Keys, input.SetOf(input.KeyShiftLeft))
	})
}

func TestGame_Click(t *testing.T) {
	t.Run("clicks at the point and lets the button go", func(t *testing.T) {
		p := &probe{}
		g := enginetest.Start(t, engine.Config{}, setupOf(p))
		g.Click(input.MouseButtonLeft, geom.Pt(3.0, 4.0))

		assert.Equal(t, p.clicks, []geom.Point[float64]{geom.Pt(3.0, 4.0)})
		assert.Equal(t, g.Input.MouseButtons, input.Set[input.MouseButton]{})
	})
	t.Run("keeps the buttons the test holds", func(t *testing.T) {
		p := &probe{}
		g := enginetest.Start(t, engine.Config{}, setupOf(p))
		g.Input.MouseButtons = input.SetOf(input.MouseButtonRight)
		g.Click(input.MouseButtonLeft, geom.Pt(3.0, 4.0))

		assert.Equal(t, p.held, []geom.Point[float64]{geom.Pt(3.0, 4.0), geom.Pt(3.0, 4.0), geom.Pt(3.0, 4.0)})
		assert.Equal(t, g.Input.MouseButtons, input.SetOf(input.MouseButtonRight))
	})
}

func TestGame_Drag(t *testing.T) {
	t.Run("holds the button from the one point to the other and lets it go", func(t *testing.T) {
		p := &probe{}
		g := enginetest.Start(t, engine.Config{}, setupOf(p))
		g.Drag(input.MouseButtonRight, geom.Pt(1.0, 2.0), geom.Pt(5.0, 7.0))

		assert.Equal(t, p.held, []geom.Point[float64]{geom.Pt(1.0, 2.0), geom.Pt(5.0, 7.0)})
		assert.Equal(t, g.Input.MouseButtons, input.Set[input.MouseButton]{})
	})
	t.Run("keeps the buttons the test holds", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setupOf(&probe{}))
		g.Input.MouseButtons = input.SetOf(input.MouseButtonLeft)
		g.Drag(input.MouseButtonRight, geom.Pt(1.0, 2.0), geom.Pt(5.0, 7.0))

		assert.Equal(t, g.Input.MouseButtons, input.SetOf(input.MouseButtonLeft))
	})
}

func TestGame_Scroll(t *testing.T) {
	p := &probe{}
	g := enginetest.Start(t, engine.Config{}, setupOf(p))

	g.Scroll(2, geom.Pt(6.0, 8.0))
	assert.Equal(t, p.scrolled, 2)
	assert.Equal(t, g.Input.Cursor, geom.Pt(6.0, 8.0))
	assert.Equal(t, g.Input.Wheel, geom.Vector[float64]{})
}

func TestGame_Type(t *testing.T) {
	p := &probe{}
	g := enginetest.Start(t, engine.Config{}, setupOf(p))

	g.Type("héllo")
	assert.Equal(t, p.typed, "héllo")
	assert.True(t, g.Input.Text.IsEmpty())
}

func TestGame_PressGamepadButton(t *testing.T) {
	p := &probe{}
	g := enginetest.Start(t, engine.Config{}, setupOf(p))

	g.PressGamepadButton(2, input.GamepadButtonSouth)
	g.PressGamepadButton(2, input.GamepadButtonSouth)
	assert.Equal(t, p.south, []int{2, 2})
	assert.True(t, g.Input.Gamepads[2].Connected)
	assert.True(t, g.Input.Gamepads[2].Buttons.IsEmpty())
}

func TestGame_Clears(t *testing.T) {
	g := enginetest.Start(t, engine.Config{}, setupOf(&probe{}))

	g.Step(1)
	assert.Equal(t, g.Clears(), []draw.Clear{{Color: draw.RGB(1, 2, 3)}})
}

func TestGame_Commands(t *testing.T) {
	g := enginetest.Start(t, engine.Config{}, setupOf(&probe{}))
	g.Step(1)
	commands := g.Commands()

	t.Run("returns the sprites of the last frame", func(t *testing.T) {
		assert.Equal(t, commands, []draw.Command{
			{Sprite: draw.UnitSprite(), Transform: geom.TranslationMatrix[float32](7, 9)},
			{Sprite: draw.SolidSprite(geom.Sz(2, 2)), Transform: geom.TranslationMatrix[float32](2, 3), Style: draw.Style{Order: 1}},
		})
	})
	t.Run("returns a copy the frames after it leave as it is", func(t *testing.T) {
		g.Step(1)
		g.Commands()[0].Style.Order = 5

		assert.Equal(t, commands[0].Style.Order, int32(0))
	})
}

func TestGame_Annotations(t *testing.T) {
	g := enginetest.Start(t, engine.Config{}, setupOf(&probe{}))
	g.Step(1)
	annotations := g.Annotations()

	t.Run("returns the annotations of the last frame", func(t *testing.T) {
		assert.Equal(t, annotations, []draw.Annotation{{Text: "squares", First: 0, Count: 2}})
	})
	t.Run("returns a copy the frames after it leave as it is", func(t *testing.T) {
		g.Step(1)
		g.Annotations()[0].Count = 5

		assert.Equal(t, annotations[0].Count, 2)
	})
}

func TestGame_Texts(t *testing.T) {
	g := enginetest.Start(t, engine.Config{}, setupOf(&probe{}))
	g.Step(1)
	texts := g.Texts()

	t.Run("returns the text of every annotation of the last frame", func(t *testing.T) {
		assert.Equal(t, texts, []string{"squares"})
	})
	t.Run("returns a fresh slice the frames after it leave as it is", func(t *testing.T) {
		g.Step(1)
		g.Texts()[0] = "changed"

		assert.Equal(t, texts, []string{"squares"})
	})
}

func TestGame_CommandsOfOrder(t *testing.T) {
	g := enginetest.Start(t, engine.Config{}, setupOf(&probe{}))
	g.Step(1)

	t.Run("returns the sprites of the order", func(t *testing.T) {
		assert.Equal(t, g.CommandsOfOrder(1), []draw.Command{
			{Sprite: draw.SolidSprite(geom.Sz(2, 2)), Transform: geom.TranslationMatrix[float32](2, 3), Style: draw.Style{Order: 1}},
		})
	})
	t.Run("returns none for an order nothing is drawn in", func(t *testing.T) {
		assert.Empty(t, g.CommandsOfOrder(2))
	})
}

func TestGame_Shape(t *testing.T) {
	t.Run("returns the shape of a fill or a stroke of the last frame", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setupOf(&outline{}))
		g.Step(1)

		command := g.Commands()[0]
		assert.Equal(t, command.Kind, draw.KindFill)
		assert.Equal(t, g.Shape(command), draw.Shape{Path: triangleAt(1)})
	})
	t.Run("returns a path the frames after it leave as it is", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setupOf(&outline{}))
		g.Step(1)
		first := g.Shape(g.Commands()[0])

		g.Step(1)
		assert.Equal(t, first.Path, triangleAt(1))
	})
	t.Run("returns the zero shape for a sprite", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setupOf(&probe{}))
		g.Step(1)

		assert.Equal(t, g.Shape(g.Commands()[0]), draw.Shape{})
	})
}

func TestGame_Plays(t *testing.T) {
	var clip audio.Clip
	g := enginetest.Start(t, engine.Config{}, func(services engine.Services) (engine.Scene, error) {
		clip = services.Audio.Load(audio.Buffer{SampleRate: 8000, Channels: 1, Samples: []float32{1}})

		return &chime{audio: services.Audio, clip: clip}, nil
	})
	g.Step(1)
	plays := g.Plays()

	t.Run("returns the clips the last frame played", func(t *testing.T) {
		assert.Equal(t, plays, []audio.Play{{Clip: clip, Playback: audio.Playback{Pan: -1}}})
	})
	t.Run("returns a copy the frames after it leave as it is", func(t *testing.T) {
		g.Step(1)
		g.Plays()[0].Playback.Pan = 1

		assert.Equal(t, plays[0].Playback.Pan, float32(-1))
	})
}

func TestGame_Capture(t *testing.T) {
	t.Run("returns the pixels the frame drew on the screen", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{Size: geom.Sz(16, 12)}, setupOf(&probe{}))

		screenshot := g.Capture()
		assert.Equal(t, screenshot.Bounds(), image.Rect(0, 0, 16, 12))
		assert.Equal(t, screenshot.RGBAAt(0, 0), color.RGBA{R: 1, G: 2, B: 3, A: 255})
		assert.Equal(t, screenshot.RGBAAt(2, 3), color.RGBA{R: 255, G: 255, B: 255, A: 255})
	})
	t.Run("returns pixels of its own, which the screenshots after it leave as they are", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{Size: geom.Sz(16, 12)}, setupOf(&probe{}))

		screenshot := g.Capture()
		g.Capture().Pix[0] = 9
		assert.Equal(t, screenshot.RGBAAt(0, 0), color.RGBA{R: 1, G: 2, B: 3, A: 255})
	})
	t.Run("hands the watch the picture it returns", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{Size: geom.Sz(16, 12)}, setupOf(&probe{}))
		var watched *image.RGBA
		g.Watch = func(picture *image.RGBA) {
			watched = picture
		}

		assert.Same(t, g.Capture(), watched)
	})
	t.Run("returns nil for a game that ends in its frame", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setupOf(&probe{quits: true}))

		g.Step(1)
		assert.Nil(t, g.Capture())
		assert.True(t, g.IsEnded())
	})
}

func TestGame_IsEnded(t *testing.T) {
	t.Run("is false while the game runs", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setupOf(&probe{quits: true}))

		g.Step(1)
		assert.False(t, g.IsEnded())
		assert.Length(t, g.Commands(), 2)
	})
	t.Run("is true once the last scene is popped, the game read back as drawing nothing", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setupOf(&probe{quits: true}))

		g.Step(2)
		assert.True(t, g.IsEnded())
		assert.Empty(t, g.Clears())
		assert.Empty(t, g.Commands())
		assert.Empty(t, g.Plays())
	})
	t.Run("is true once the window is asked to close", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setupOf(&probe{}))

		g.Input.Close = true
		g.Step(1)
		assert.True(t, g.IsEnded())
	})
	t.Run("is true after a key that ends the game is pressed", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setupOf(&probe{quits: true}))

		g.Step(1)
		g.Press(input.KeySpace)
		assert.True(t, g.IsEnded())
	})
}

func TestCenter(t *testing.T) {
	t.Run("is the origin of the transform for a sprite of the zero origin", func(t *testing.T) {
		command := draw.Command{Sprite: draw.SolidSprite(geom.Sz(4, 2)), Transform: geom.TranslationMatrix[float32](5, 6).Rotate(1).Scale(3, 3)}

		assert.Equal(t, enginetest.Center(command), geom.Pt[float32](5, 6))
	})
	t.Run("is the center of the region, the origin of the sprite drawn at the origin", func(t *testing.T) {
		sprite := draw.SolidSprite(geom.Sz(4, 2))
		sprite.Origin = geom.Pt(2.0, 1)
		command := draw.Command{Sprite: sprite, Transform: geom.TranslationMatrix[float32](5, 6).Scale(3, 3)}

		assert.Equal(t, enginetest.Center(command), geom.Pt[float32](-1, 3))
	})
}

// triangleAt returns the path outline fills, its first corner at x.
func triangleAt(x float64) draw.Path {
	var path draw.Path
	path.PointXY(x, 0)
	path.PointXY(9, 9)
	path.PointXY(0, 9)

	return path
}

// setupOf returns the setup that starts with the scene.
func setupOf(first engine.Scene) engine.Setup {
	return func(engine.Services) (engine.Scene, error) {
		return first, nil
	}
}

// fading is a scene that fades to the next in as many ticks each way as it enters.
type fading struct {
	next  engine.Scene
	ticks int
}

func (f *fading) Enter(context *engine.Context) error {
	context.Scenes.Push(&scene.Fade{Next: f.next, Ticks: f.ticks}, engine.KeepBelowDrawn)

	return nil
}

func (f *fading) Tick(*engine.Context) {
}

func (f *fading) Draw(*engine.Screen, float64) {
}

// watcherFunc is a watcher that calls the function with the drawing.
type watcherFunc func(drawing engine.Drawing)

func (w watcherFunc) Watch(drawing engine.Drawing, _ []audio.Play, _ engine.FrameStatistics) {
	w(drawing)
}

// tape is a scene of a count it snapshots, raised every tick, and raised once more on its first
// tick when it drifts.
type tape struct {
	count  int64
	drifts bool
}

func (s *tape) Snapshot(visit func(pointer any)) {
	visit(&s.count)
}

func (s *tape) Tick(*engine.Context) {
	s.count++
	if s.drifts && s.count == 1 {
		s.count++
	}
}

func (s *tape) Draw(*engine.Screen, float64) {
}

// chime is a scene that plays its clip on the left every tick.
type chime struct {
	audio *engine.Audio
	clip  audio.Clip
}

func (c *chime) Tick(*engine.Context) {
	c.audio.Play(c.clip, audio.Playback{Pan: -1})
}

func (c *chime) Draw(*engine.Screen, float64) {
}

// probe is a scene that annotations the input of its ticks, draws one clear and a sprite of each of
// two orders, and quits on its second tick when asked to.
type probe struct {
	quits     bool
	ticks     int
	pressed   []input.Key
	spaceHeld int
	shiftHeld int
	clicks    []geom.Point[float64]
	held      []geom.Point[float64]
	scrolled  float64
	typed     string
	south     []int
}

func (p *probe) Tick(context *engine.Context) {
	p.ticks++
	keys, mouse := context.Input.Keys, context.Input.Mouse
	if keys.Pressed.Contains(input.KeySpace) {
		p.pressed = append(p.pressed, input.KeySpace)
	}
	if keys.Held.Contains(input.KeySpace) {
		p.spaceHeld++
	}
	if keys.Held.Contains(input.KeyShiftLeft) {
		p.shiftHeld++
	}
	if mouse.Pressed.Contains(input.MouseButtonLeft) {
		p.clicks = append(p.clicks, mouse.PressedAt)
	}
	if mouse.Held.Contains(input.MouseButtonRight) {
		p.held = append(p.held, mouse.Cursor)
	}
	p.scrolled += mouse.Wheel.Y
	p.typed += context.Input.Text.String()
	for place, pad := range context.Input.Gamepads {
		if pad.Pressed.Contains(input.GamepadButtonSouth) {
			p.south = append(p.south, place)
		}
	}
	if p.quits && p.ticks == 2 {
		context.Scenes.Pop()
	}
}

func (p *probe) Draw(screen *engine.Screen, _ float64) {
	screen.Clear(draw.RGB(1, 2, 3))
	screen.Draw(draw.UnitSprite(), geom.TranslationMatrix[float64](7, 9), draw.Style{})
	screen.Draw(draw.SolidSprite(geom.Sz(2, 2)), geom.TranslationMatrix[float64](2, 3), draw.Style{Order: 1})
	screen.Annotate("squares", 2)
}

// writer is a scene that asks for a save to be kept under its name every tick.
type writer struct {
	name string
}

func (w *writer) Tick(context *engine.Context) {
	context.Saves.Write(w.name, save.NewEncoder(1))
}

func (w *writer) Draw(*engine.Screen, float64) {}

// outline is a scene that fills the triangle of triangleAt the count of frames it drew.
type outline struct {
	frames int
	path   draw.Path
}

func (o *outline) Tick(*engine.Context) {}

func (o *outline) Draw(screen *engine.Screen, _ float64) {
	o.frames++
	o.path.Reset()
	o.path.PointXY(float64(o.frames), 0)
	o.path.PointXY(9, 9)
	o.path.PointXY(0, 9)
	screen.Fill(&o.path, geom.IdentityMatrix[float64](), draw.Style{})
}

// failures is a test that annotations the messages it is failed with and goes on.
type failures struct {
	testing.TB
	messages []string
}

func (f *failures) Helper() {
}

func (f *failures) Fatalf(format string, args ...any) {
	f.messages = append(f.messages, fmt.Sprintf(format, args...))
}
