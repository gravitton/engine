package main

import (
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
)

const (
	// sparkLife is how many ticks a spark lasts.
	sparkLife = 45
	// sparkCount is how many sparks the field holds at most.
	sparkCount = 64
	// sparkRise is how far a spark rises a tick, in points.
	sparkRise = 0.6
)

// field is the scene beneath the showcase, ticking while it is shown: a spark rises and fades where
// the left button goes down over it, and nowhere the showcase claims the mouse.
type field struct {
	showcase *showcase
	sparks   []spark
}

// spark is where a spark rose from and how many ticks old it is.
type spark struct {
	at  geom.Point[float64]
	age int
}

// newField returns the field beneath the showcase.
func newField(showcase *showcase) *field {
	return &field{showcase: showcase, sparks: make([]spark, 0, sparkCount)}
}

// Enter pushes the showcase above the field, keeping the field drawn and ticking beneath it.
//
//engine:simulation
func (f *field) Enter(context *engine.Context) error {
	context.Scenes.Push(f.showcase, engine.KeepBelowDrawn|engine.KeepBelowTicking)

	return nil
}

// Tick ages the sparks, drops those burned out, and makes one where the left button went down.
//
//engine:simulation
func (f *field) Tick(context *engine.Context) {
	kept := f.sparks[:0]
	for _, spark := range f.sparks {
		spark.age++
		if spark.age < sparkLife {
			kept = append(kept, spark)
		}
	}
	f.sparks = kept

	mouse := context.Input.Mouse
	if mouse.Pressed.Contains(input.MouseButtonLeft) && len(f.sparks) < sparkCount {
		f.sparks = append(f.sparks, spark{at: mouse.PressedAt})
	}
}

func (f *field) Draw(screen *engine.Screen, _ float64) {
	palette := f.showcase.theme.palette
	screen.Clear(palette.background)

	for _, spark := range f.sparks {
		left := 1 - float64(spark.age)/sparkLife
		center := spark.at.AddXY(0, -float64(spark.age)*sparkRise)
		bounds := geom.BoxFromCenter(center, geom.SzU(6+float64(18*(1-left))))
		screen.Draw(draw.UnitSprite(), bounds.Matrix(), draw.Style{Tint: palette.accent.MultiplyAlpha(left)})
	}
}
