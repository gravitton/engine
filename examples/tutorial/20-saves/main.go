// Saves is a board of boxes a left click places, each in the next of a few colors, and a right
// click deletes, kept between runs in a save file: it is loaded as the game starts, S writes it
// and L reads it back. The save is of the second version; one of the first, which kept no color,
// is still read, its boxes given the first color, and one of a version the game does not know is
// refused, the board left as it was.
package main

import (
	"flag"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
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
	help     = "Left click places a box, right click deletes one, S saves, L loads"
)

const (
	orderBox int32 = iota
	orderText
)

var (
	config     = engine.Config{Title: "Saves"}
	background = draw.RGB(24, 24, 40)
	white      = draw.RGB(240, 240, 240)
)

func main() {
	file := flag.String("file", "", "the save file, in the user's configuration directory by default")
	flag.Parse()

	path, err := savePath(*file)
	if err != nil {
		slog.Error("save file", "err", err)
		os.Exit(1)
	}
	if err := engine.Run(config, setupAt(path), window.New()); err != nil {
		slog.Error("run", "err", err)
		os.Exit(1)
	}
}

// savePath returns the path of the save file: the file given, or the one of the game in the user's
// configuration directory.
func savePath(file string) (string, error) {
	if file != "" {
		return file, nil
	}

	directory, err := os.UserConfigDir()
	if err != nil {
		return "", errors.Wrap(err)
	}

	return filepath.Join(directory, "gravitton", "saves", "boxes.save"), nil
}

// setupAt returns the setup of the board kept in the save file of the path, which it starts by
// loading.
func setupAt(path string) engine.Setup {
	return func(services engine.Services) (engine.Scene, error) {
		s := &scene{font: text.BasicFont(services.Textures), path: path}
		s.status = s.load()

		return s, nil
	}
}

// scene is the board: its font and the path of its save file, the boxes placed, and what the last
// save or load did.
type scene struct {
	font   text.Font
	path   string
	boxes  []box
	status string
}

// box is a box placed on the board: its center on the screen and the index of its color in
// palette.
type box struct {
	center geom.Point[float64]
	color  uint64
}

func (s *scene) Tick(context *engine.Context) {
	keys, mouse := context.Input.Keys.Pressed, context.Input.Mouse

	switch {
	case keys.Contains(input.KeyS):
		s.status = s.store()
	case keys.Contains(input.KeyL):
		s.status = s.load()
	case mouse.Buttons.Pressed.Contains(input.MouseButtonRight):
		s.delete(mouse.PressedAt)
	case mouse.Buttons.Pressed.Contains(input.MouseButtonLeft) && len(s.boxes) < maxBoxes:
		s.boxes = append(s.boxes, box{center: mouse.PressedAt, color: uint64(len(s.boxes) % colors)})
	}
}

func (s *scene) Draw(screen *engine.Screen, _ float64) {
	screen.Clear(background)

	for _, b := range s.boxes {
		screen.Sprite(draw.SolidSprite(geom.SzU(side)), geom.TranslationMatrix(b.center.XY()), draw.Style{Order: orderBox, Tint: palette()[b.color]})
	}
	s.drawLines(screen, s.status, help)
}

// delete deletes the box at the point, the one placed last where several overlap, which is drawn
// on top, and does nothing where there is none.
func (s *scene) delete(point geom.Point[float64]) {
	for i, b := range slices.Backward(s.boxes) {
		if b.area().Contains(point) {
			s.boxes = slices.Delete(s.boxes, i, i+1)
			return
		}
	}
}

// store writes the boxes to the save file, and returns what it did.
func (s *scene) store() string {
	e := save.NewEncoder(version)
	e.Uint(uint64(len(s.boxes)))
	for _, b := range s.boxes {
		e.Float(b.center.X)
		e.Float(b.center.Y)
		e.Uint(b.color)
	}

	if err := e.WriteFile(s.path); err != nil {
		return "Not saved: " + err.Error()
	}

	return fmt.Sprintf("Saved %d boxes", len(s.boxes))
}

// load reads the boxes back from the save file, leaving them as they were where it fails, and
// returns what it did.
func (s *scene) load() string {
	data, err := os.ReadFile(s.path)
	if errors.Is(err, fs.ErrNotExist) {
		return "Nothing saved yet"
	}
	if err != nil {
		return "Not loaded: " + err.Error()
	}

	d, err := save.NewDecoder(data)
	if err != nil {
		return "Not loaded: " + err.Error()
	}
	if d.Version() == 0 || d.Version() > version {
		return fmt.Sprintf("Not loaded: version %d is not one this game reads", d.Version())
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
		s.font.Draw(screen, line, at, draw.Style{Order: orderText, Tint: white})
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
func (b box) area() geom.Box[float64] {
	return geom.BoxFromSize(geom.SzU[float64](side)).MoveTo(b.center)
}

// palette returns the colors the boxes are placed in, in turn.
func palette() [colors]draw.Color {
	return [colors]draw.Color{draw.RGB(240, 130, 60), draw.RGB(90, 170, 250), draw.RGB(110, 200, 110), draw.RGB(230, 200, 80)}
}
