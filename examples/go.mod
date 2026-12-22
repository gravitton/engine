module github.com/gravitton/engine/examples

go 1.27

replace (
	github.com/gravitton/engine => ..
	github.com/gravitton/engine/analysis => ../analysis
	github.com/gravitton/engine/driver/ebitengine => ../driver/ebitengine
	github.com/gravitton/engine/driver/raylib => ../driver/raylib
)

require (
	github.com/gravitton/assert v1.9.0
	github.com/gravitton/container v1.2.0
	github.com/gravitton/ecs v0.2.0
	github.com/gravitton/engine v0.0.0-00010101000000-000000000000
	github.com/gravitton/engine/driver/ebitengine v0.0.0-00010101000000-000000000000
	github.com/gravitton/engine/driver/raylib v0.0.0-00010101000000-000000000000
	github.com/gravitton/errors v1.6.0
	github.com/gravitton/geometry v1.27.0
	github.com/gravitton/grid v1.9.0
	github.com/gravitton/spatial v0.2.0
)

require (
	github.com/ebitengine/gomobile v0.0.0-20260820040257-d11f821a26a6 // indirect
	github.com/ebitengine/hideconsole v1.0.0 // indirect
	github.com/ebitengine/oto/v3 v3.5.0 // indirect
	github.com/ebitengine/purego v0.11.3 // indirect
	github.com/gen2brain/raylib-go/raylib v0.63.0 // indirect
	github.com/gravitton/engine/analysis v0.0.0-00010101000000-000000000000 // indirect
	github.com/gravitton/hexagon v1.10.0 // indirect
	github.com/hajimehoshi/ebiten/v2 v2.10.6 // indirect
	github.com/jfreymuth/pulse v0.1.3 // indirect
	github.com/jupiterrider/ffi v0.8.0 // indirect
	golang.org/x/image v0.49.0 // indirect
	golang.org/x/mod v0.43.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
	golang.org/x/text v0.45.0 // indirect
	golang.org/x/tools v0.53.0 // indirect
)

tool github.com/gravitton/engine/analysis/cmd/enginevet
