module github.com/gravitton/engine/driver/ebitengine

go 1.27

replace github.com/gravitton/engine => ../..

require (
	github.com/gravitton/assert v1.9.0
	github.com/gravitton/engine v0.0.0-00010101000000-000000000000
	github.com/gravitton/errors v1.6.0
	github.com/gravitton/geometry v1.27.0
	github.com/hajimehoshi/ebiten/v2 v2.10.6
)

require (
	github.com/ebitengine/gomobile v0.0.0-20260820040257-d11f821a26a6 // indirect
	github.com/ebitengine/hideconsole v1.0.0 // indirect
	github.com/ebitengine/oto/v3 v3.5.0 // indirect
	github.com/ebitengine/purego v0.11.3 // indirect
	github.com/jfreymuth/pulse v0.1.3 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
)
