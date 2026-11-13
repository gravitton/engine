package main

import (
	"log"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/driver/ebitengine"
	"github.com/gravitton/engine/examples/hello"
)

func main() {
	if err := engine.Run(engine.Config{Title: "Hello"}, hello.Setup, ebitengine.New()); err != nil {
		log.Fatal(err)
	}
}
