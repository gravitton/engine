package main

import (
	"embed"
	"io/fs"
	"path"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/atlas"
	"github.com/gravitton/engine/ui"
	"github.com/gravitton/errors"
	geom "github.com/gravitton/geometry"
)

//go:embed assets/kenney.json assets/kenney.png
var embedded embed.FS

// iconNames are the names of the icons the assets page shows, in the order shown.
var iconNames = []string{"shield", "sword", "dice_skull", "crown_a", "award", "book_open"}

// sprites are the pictures of the Kenney sheet the showcase shows, white to be tinted.
type sprites struct {
	panel   ui.NineSlice
	divider ui.NineSlice
	dice    ui.NineSlice
	icons   []ui.NineSlice
}

// files returns the files of the showcase, those of its assets directory.
func files() fs.FS {
	files, err := fs.Sub(embedded, "assets")
	if err != nil {
		panic(err)
	}

	return files
}

// loadSprites returns the sprites of the sheet in the data, its picture loaded from beside it.
func loadSprites(assets *engine.Assets, file string, data []byte) (sprites, error) {
	sheet, err := atlas.Parse(data)
	if err != nil {
		return sprites{}, err
	}
	texture, err := assets.Texture(path.Join(path.Dir(file), sheet.Image()))
	if err != nil {
		return sprites{}, err
	}

	nineSlice := func(name string, insets int) (ui.NineSlice, error) {
		sprite, ok := sheet.Sprite(texture, name)
		if !ok {
			return ui.NineSlice{}, errors.New("showcase: no sprite of the sheet").WithField("name", name)
		}

		return ui.NineSlice{Sprite: sprite, Insets: geom.PadU(insets)}, nil
	}

	var loaded sprites
	if loaded.panel, err = nineSlice("panel_017", 16); err != nil {
		return sprites{}, err
	}
	if loaded.divider, err = nineSlice("divider_000", 0); err != nil {
		return sprites{}, err
	}
	if loaded.dice, err = nineSlice("dice_sword", 0); err != nil {
		return sprites{}, err
	}
	for _, name := range iconNames {
		icon, err := nineSlice(name, 0)
		if err != nil {
			return sprites{}, err
		}
		loaded.icons = append(loaded.icons, icon)
	}

	return loaded, nil
}
