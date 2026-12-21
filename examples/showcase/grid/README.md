# Grid

A lab of [`gravitton/grid`][link-grid], live: the map every gravitton library draws in its README,
walls, rough ground, a scout and its goal on fifteen by nine cells, on a grid of each layout, and
three things happening on it, each the work of one call.

- **`Grid.Path`** – the scout walks the cheapest path to the goal a click sets, around the walls
  and through rough ground only where it pays, a step every fifth of a second. Squares and
  diamonds step to their four sides at first, and with M to their corners too; a hexagon always
  steps to its six neighbors.
- **`Grid.FieldOfView`** – the scout lights the cells it sees within six steps, the walls hiding
  what lies behind them; the rest of the map is darkened.
- **`Grid.DrawOrder`** – every tile is a block: its top face fills its cell, its side hangs below
  toward the viewer, and a forest or a range of peaks rises above it over the cells behind. The
  tiles are drawn cell by cell back to front on every layout, row by row on squares and hexagons
  and by the sum of column and row on diamonds, so what stands in front covers what stands behind
  it.

Each layout has its sheet, a row of the tiles of grass, forest on rough ground and mountains on
walls, drawn in the style of a painted map, outlined in ink, by the program in
[`generator`](generator): `go run .` there draws every sheet again into `assets`, the same each
time. The scout and the goal are a white marker of their own, tinted, drawn with the path over the
map.

Each grid lies in the world at a fixed scale, and a camera shows it: framed above the legend at
first, then panned and zoomed about the cursor. It never turns: the order is back to front for the
map as it lies unturned. A click is taken back through the camera into the world by
`Grid.IndexAt`, at the point the button went down, so it lands on the cell clicked however the map
is panned and zoomed. Switching the layout frames it again and keeps the scout, its goal and its
way.

![Grid](https://gravitton.github.io/engine/showcase/grid/screencast.gif)

## Run

[Play it in the browser](https://gravitton.github.io/engine/showcase/grid/), or run it:

```shell
go -C examples run ./showcase/grid
```

## Input

| Input                       | Action                                                   |
|-----------------------------|----------------------------------------------------------|
| Left mouse button           | Sets the goal on the cell clicked, if a path reaches it  |
| Right mouse button, dragged | Pans the map                                             |
| Mouse wheel                 | Zooms about the cursor, from half to eight times the fit |
| M                           | Squares and diamonds step to four neighbors or eight     |
| 1                           | Square cells                                             |
| 2                           | Isometric diamonds                                       |
| 3                           | Flat-top hexagons                                        |
| 4                           | Pointy-top hexagons                                      |
| The key of the layout shown | Frames the map again                                     |
| Closing the window          | Quits                                                    |

[link-grid]: https://github.com/gravitton/grid
