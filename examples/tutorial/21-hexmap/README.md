# Hex map

A map of hexagons of grass, forest, hills and water, a unit on one of them with the cells it
reaches shaded, and the cheapest route from it to the cell under the cursor.

New since [asteroids](../20-asteroids), whose world is open space: the world is a `grid` of
flat-top hexagons, each holding its terrain, placed in the world by the grid and seen through the
camera of [camera](../14-camera), started on the middle of the map. The cell under the cursor is
the point of the world `WorldAt` gives for it, turned into a cell by `Grid.IndexAt`, so it stays
right however the camera is panned or zoomed. Every cell is drawn as the hexagon `Cell.Polygon`
gives, filled by its terrain and outlined. A step onto a cell costs what its terrain costs, one
on grass, two in a forest, three on hills, and water costs `+Inf`, a step never taken.
`Grid.Reachable` gives the field of the cells the unit reaches for its budget of six, shaded, and
`Grid.Path` the cheapest route to the cell under the cursor, found anew every tick. The route is
orange as far as the field reaches and white beyond. A left click on a cell of the field moves the
unit there and finds its field again. The cell clicked is the one under `PressedAt`, where the
button went down, not under `Cursor`: the mouse is read once a frame, so a quick click and the move
after it come in one frame, and the cursor of that frame is already on the next cell.

![Hex map](screenshot.png)

## Run

```shell
go -C examples run ./tutorial/21-hexmap
```

## Input

| Input                       | Action                                                   |
|-----------------------------|----------------------------------------------------------|
| Mouse                       | Routes the unit to the cell under the cursor             |
| Left mouse button           | Moves the unit to the cell clicked, if it reaches it     |
| Right mouse button, dragged | Pans the map                                             |
| Mouse wheel                 | Zooms about the cursor                                   |
| Closing the window          | Quits                                                    |
