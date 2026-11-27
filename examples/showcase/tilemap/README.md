# Tilemap

The map every gravitton library draws in its README, running live on a `grid`: walls, rough ground,
a scout and its goal on fifteen by nine cells. The scout walks the cheapest path to the goal,
around the walls and through rough ground only where it pays, a step every fifth of a second, and
lights the cells it sees within six steps; the rest of the map is darkened.

The same map lies on four grids, one of each layout. Every tile is a sprite of a sheet drawn under
the matrix of its cell: one square picture serves the squares and, turned and squashed, the
diamonds, and one flat-top hexagon serves both hexagonal layouts, turned a quarter for pointy-top.
Each grid lies in the world at a fixed scale, and a camera shows it: framed to fit the window at
first, then panned, zoomed about the cursor and turned. A click is taken back through the camera
into the world, so it lands on the cell under the cursor however the map is turned. Switching the
layout frames it again and keeps the scout, its goal and its way.

Squares and diamonds step to their four sides at first, and with M to their corners too, which
also turns the scout's sight from a diamond into a square; a hexagon always steps to its six
neighbors.

![Tilemap](animation.gif)

## Run

```shell
go -C examples run ./showcase/tilemap
```

## Input

| Input                       | Action                                                   |
|-----------------------------|----------------------------------------------------------|
| Left mouse button           | Sets the goal on the cell clicked, if a path reaches it  |
| Right mouse button, dragged | Pans the map                                             |
| Mouse wheel                 | Zooms about the cursor, from half to eight times the fit |
| Q and E, held               | Turns the map, a quarter turn a second                   |
| M                           | Squares and diamonds step to four neighbors or eight     |
| 1                           | Square cells                                             |
| 2                           | Isometric diamonds                                       |
| 3                           | Flat-top hexagons                                        |
| 4                           | Pointy-top hexagons                                      |
| The key of the layout shown | Frames the map again                                     |
| Closing the window          | Quits                                                    |
