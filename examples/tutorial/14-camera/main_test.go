package main

import (
	"testing"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/enginetest"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
	"github.com/gravitton/geometry/geomtest"
)

func TestScene(t *testing.T) {
	t.Run("draws the middle of the field in the middle of the screen", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)

		g.Step(1)
		geomtest.AssertPoint(t, box(g, 0, 0), geom.Pt[float32](320, 180))
	})
	t.Run("drags the field with the right mouse button", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)

		g.Drag(input.MouseButtonRight, geom.Pt(300.0, 200.0), geom.Pt(340.0, 225.0))
		geomtest.AssertPoint(t, box(g, 0, 0), geom.Pt[float32](360, 205))
	})
	t.Run("drags the field as far as the cursor moved in the tick the button came up", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)

		g.Input.Cursor = geom.Pt(300.0, 200.0)
		g.Input.MouseButtons = input.SetOf(input.MouseButtonRight)
		g.Step(1)
		g.Input.Cursor = geom.Pt(340.0, 225.0)
		g.Input.MouseButtons = input.SetOf[input.MouseButton]()
		g.Step(2)
		geomtest.AssertPoint(t, box(g, 0, 0), geom.Pt[float32](360, 205))
	})
	t.Run("zooms keeping the point under the cursor", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)

		g.Scroll(1, geom.Pt(400.0, 180.0))
		geomtest.AssertPoint(t, box(g, 0, 0), geom.Pt[float32](400-80*zoomStep, 180))
	})
	t.Run("turns the field about the cursor a quarter turn in a second of E held, and back with Q", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)
		g.Input.Cursor = geom.Pt(320.0+spacing, 180.0)
		g.Hold(input.KeyE, 60)
		geomtest.AssertPoint(t, box(g, 1, 0), geom.Pt[float32](320+spacing, 180))
		geomtest.AssertPoint(t, box(g, 0, 0), geom.Pt[float32](320+spacing, 180+spacing))

		g.Hold(input.KeyQ, 60)
		geomtest.AssertPoint(t, box(g, 0, 0), geom.Pt[float32](320, 180))
	})
	t.Run("puts the camera back with R", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)
		g.Scroll(2, geom.Pt(400.0, 100.0))
		g.Hold(input.KeyE, 20)
		g.Drag(input.MouseButtonRight, geom.Pt(300.0, 200.0), geom.Pt(250.0, 260.0))

		g.Press(input.KeyR)
		geomtest.AssertPoint(t, box(g, 0, 0), geom.Pt[float32](320, 180))
	})
	t.Run("keeps a mark on the point of the world clicked however the camera moves", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)
		g.Click(input.MouseButtonLeft, geom.Pt(400.0, 180.0))
		g.Hold(input.KeyE, 20)
		g.Scroll(2, geom.Pt(500.0, 300.0))

		g.Drag(input.MouseButtonRight, geom.Pt(300.0, 200.0), geom.Pt(250.0, 260.0))
		mark := enginetest.Center(g.CommandsOfOrder(orderMark)[0])
		geomtest.AssertPoint(t, box(g, 1, 0), mark)
	})
}

func box(g *enginetest.Game, column, row int) geom.Point[float32] {
	return enginetest.Center(g.CommandsOfOrder(orderBox)[(row+4)*9+column+4])
}
