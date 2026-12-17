// Web builds every example for a browser into a site of pages: each game compiled to WebAssembly
// beside a page that runs it filling the tab, the runtime Go ships for it, and an index of the
// tutorial in its order and then the showcases, each named and described as its README is. It
// runs from the module of the examples:
//
//	go run ./internal/web -out site
package main

import (
	"flag"
	"log/slog"
	"os"
)

func main() {
	out := flag.String("out", "site", "the directory the site is written into, replacing a site written there before")
	flag.Parse()

	if err := build(".", *out); err != nil {
		slog.Error("web", "err", err)
		os.Exit(1)
	}
}
