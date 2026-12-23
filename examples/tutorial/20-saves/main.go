// Saves is a board of boxes a left click places, each in the next of a few colors, and a right
// click deletes, kept between runs as a save: it is read as the game starts, and S keeps it. The
// save is of the second version; one of the first, which kept no color, is still read, its boxes
// given the first color, and one of a version the game does not know is refused, the board
// starting empty.
package main

import (
	"flag"
	"fmt"
	"log/slog"
	"os"
	"slices"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/examples/internal/window"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/save"
	"github.com/gravitton/engine/text"
	"github.com/gravitton/errors"
	geom "github.com/gravitton/geometry"
)

const (
	version  = 2
	maxBoxes = 64
	colors   = 4
	side     = 32
	margin   = 8
	help     = "Left click places a box, right click deletes one, S saves"
	// saveName is the name the boxes are kept under.
	saveName = "boxes"
)

const (
	orderBox int32 = iota
	orderText
)

var (
	config     = engine.Config{Title: "Saves", Saves: "gravitton/saves"}
	background = draw.RGB(24, 24, 40)
	white      = draw.RGB(240, 240, 240)
)

func main() {
	run := config
	flag.StringVar(&run.Saves, "saves", config.Saves, "the directory the save is kept in, under the user's configuration directory unless absolute")
	flag.Parse()

	if err := engine.Run(run, setup, window.New()); err != nil {
		slog.Error("run", "err", err)
		os.Exit(1)
	}
}

// setup returns the board of the boxes kept, which it starts by reading.
func setup(services engine.Services) (engine.Scene, error) {
	s := &scene{font: text.BasicFont(services.Textures)}
	s.status = s.load(services.Saves)

	return s, nil
}

// scene is the board: its font, the boxes placed, and what the last save or the load did.
type scene struct {
	font   text.Font
	boxes  []box
	status string
}

// box is a box placed on the board: its center on the screen and the index of its color in
// palette.
type box struct {
	center geom.Point[float64]
	color  uint64
}

//engine:simulation
func (s *scene) Tick(context *engine.Context) {
	keys, mouse := context.Input.Keys.Pressed, context.Input.Mouse

	switch {
	case keys.Contains(input.KeyS):
		s.status = s.store(context.Saves)
	case mouse.Pressed.Contains(input.MouseButtonRight):
		s.delete(mouse.PressedAt)
	case mouse.Pressed.Contains(input.MouseButtonLeft) && len(s.boxes) < maxBoxes:
		s.boxes = append(s.boxes, box{center: mouse.PressedAt, color: uint64(len(s.boxes) % colors)})
	}
}

func (s *scene) Draw(screen *engine.Screen, _ float64) {
	screen.Clear(background)

	for _, b := range s.boxes {
		screen.Draw(draw.SolidSprite(geom.SzU(side)), geom.TranslationMatrix(b.center.XY()), draw.Style{Order: orderBox, Tint: palette()[b.color]})
	}
	s.drawLines(screen, s.status, help)
}

// delete deletes the box at the point, the one placed last where several overlap, which is drawn
// on top, and does nothing where there is none.
//
//engine:simulation
func (s *scene) delete(point geom.Point[float64]) {
	for i, b := range slices.Backward(s.boxes) {
		if b.area().Contains(point) {
			s.boxes = slices.Delete(s.boxes, i, i+1)
			return
		}
	}
}

// store asks for the boxes to be kept after the tick, and returns what it asked. A write that fails
// is logged by the engine.
//
//engine:simulation
func (s *scene) store(saves *engine.Saves) string {
	e := save.NewEncoder(version)
	e.Uint(uint64(len(s.boxes)))
	for _, b := range s.boxes {
		e.Float(b.center.X)
		e.Float(b.center.Y)
		e.Uint(b.color)
	}

	saves.Write(saveName, e)

	return fmt.Sprintf("Saving %d boxes", len(s.boxes))
}

// load reads the boxes kept back, leaving the board empty where it fails, and returns what it did.
func (s *scene) load(saves *engine.Saves) string {
	d, status, err := saves.ReadVersion(saveName, version)
	switch status {
	case engine.SaveNone:
		return "Nothing saved yet"
	case engine.SaveFailed, engine.SaveUnreadable:
		return "Not loaded: " + err.Error()
	case engine.SaveNewer:
		return "Not loaded: a version newer than this game reads"
	case engine.SaveOlder:
		if d.Version() == 0 {
			return "Not loaded: version 0 is not one this game wrote"
		}
	case engine.SaveCurrent:
	}

	boxes, err := readBoxes(d)
	if err != nil {
		return "Not loaded: " + err.Error()
	}
	s.boxes = boxes

	return fmt.Sprintf("Loaded %d boxes from a save of version %d", len(boxes), d.Version())
}

// drawLines draws the lines in the bottom left corner, the last lowest.
func (s *scene) drawLines(screen *engine.Screen, lines ...string) {
	bottom := float64(screen.Size().Height) - margin - float64(len(lines))*s.font.LineHeight()
	for i, line := range lines {
		at := geom.TranslationMatrix[float64](margin, bottom+float64(i)*s.font.LineHeight())
		s.font.Draw(screen, line, geom.TopLeft, at, draw.Style{Order: orderText, Tint: white})
	}
}

// readBoxes reads the boxes of a save of a version the game reads: their count, then each box, its
// color from the second version on, the boxes of the first given the first color.
func readBoxes(d *save.Decoder) ([]box, error) {
	count := d.Uint()
	if count > maxBoxes {
		return nil, errors.New("saves: more boxes than the board holds").WithField("count", count)
	}

	boxes := make([]box, count)
	for i := range boxes {
		x, y := d.Float(), d.Float()
		boxes[i].center = geom.Pt(x, y)
		if d.Version() >= 2 {
			boxes[i].color = d.Uint()
		}
		if boxes[i].color >= colors {
			return nil, errors.New("saves: a color the game does not know").WithField("color", boxes[i].color)
		}
	}

	return boxes, d.Err()
}

// area returns the part of the screen the box covers.
//
//engine:simulation
func (b box) area() geom.Box[float64] {
	return geom.BoxFromCenter(b.center, geom.SzU[float64](side))
}

// palette returns the colors the boxes are placed in, in turn.
func palette() [colors]draw.Color {
	return [colors]draw.Color{draw.RGB(240, 130, 60), draw.RGB(90, 170, 250), draw.RGB(110, 200, 110), draw.RGB(230, 200, 80)}
}
