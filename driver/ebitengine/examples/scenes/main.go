package main

import (
	"log"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/driver/ebitengine"
	"github.com/gravitton/engine/examples/scenes"
)

func main() {
	if err := engine.Run(scenes.Config(), scenes.Setup(), ebitengine.New()); err != nil {
		log.Fatal(err)
	}
}
