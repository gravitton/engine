package main

import (
	"html/template"
	"os"
	"path/filepath"

	"github.com/gravitton/errors"
)

const (
	// site is the address the site is published at.
	site = "https://gravitton.github.io/engine/"
	// source is where the code of the examples is read.
	source = "https://github.com/gravitton/engine/tree/main/examples/"
	// style is the look the pages share: light on dark, as the games are.
	style = `
html, body { margin: 0; background: #181828; color: #e8e8f0; font: 16px/1.5 system-ui, sans-serif }
a { color: #5aaafa }
`
)

// writePages writes the index of the games at the root of the site and the page of each game in its
// directory.
func writePages(out string, games []game) error {
	sections := []section{
		{Title: "Tutorial", Games: gamesOfGroup(games, "tutorial")},
		{Title: "Showcase", Games: gamesOfGroup(games, "showcase")},
	}
	if err := writeTemplate(filepath.Join(out, "index.html"), indexPage, sections); err != nil {
		return err
	}
	for _, g := range games {
		if err := writeTemplate(filepath.Join(out, filepath.FromSlash(g.Dir), "index.html"), gamePage, g); err != nil {
			return err
		}
	}

	return nil
}

// writeTemplate writes the template executed on the data to the file of the path, creating its
// directory.
func writeTemplate(name string, page *template.Template, data any) error {
	if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
		return errors.Wrap(err)
	}
	file, err := os.Create(name)
	if err != nil {
		return errors.Wrap(err)
	}

	if err := errors.Join(page.Execute(file, data), file.Close()); err != nil {
		return errors.Wrap(err)
	}

	return nil
}

// section is a group of the games the index lists under its title.
type section struct {
	Title string
	Games []game
}

var (
	// indexPage is the index of the games, each linked to its page, opened in a new tab, and
	// its code.
	indexPage = template.Must(template.New("index").Parse(`<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Gravitton engine – examples</title>
<style>` + style + `
main { max-width: 48rem; margin: 0 auto; padding: 2rem 1rem }
li { margin-bottom: 0.75rem }
</style>
</head>
<body>
<main>
<h1>Gravitton engine</h1>
<p>Every example of the <a href="https://github.com/gravitton/engine">engine</a>, running in the
browser. The tutorial is a ladder: each step adds one idea to the one before.</p>
{{range .}}
<h2>{{.Title}}</h2>
<ol>
{{range .Games}}<li><a href="{{.Dir}}/" target="_blank"><strong>{{.Title}}</strong></a> – {{.Description}} <a href="{{.Source}}">Code</a></li>
{{end}}</ol>
{{end}}
</main>
</body>
</html>
`))
	// gamePage is the page of a game, which decompresses and runs it filling the tab and says so while
	// it loads.
	gamePage = template.Must(template.New("game").Parse(`<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>{{.Title}} – Gravitton engine</title>
<style>` + style + `
#status { position: fixed; inset: 0; display: grid; place-items: center }
</style>
</head>
<body>
<p id="status">Loading {{.Title}}…</p>
<script src="../../wasm_exec.js"></script>
<script>
const status = document.getElementById("status");
const go = new Go();
const game = fetch("game.wasm.gz").then((response) => {
	if (!response.ok) {
		throw new Error(response.statusText);
	}
	const wasm = response.body.pipeThrough(new DecompressionStream("gzip"));
	return new Response(wasm, {headers: {"Content-Type": "application/wasm"}});
});
WebAssembly.instantiateStreaming(game, go.importObject).then((result) => {
	status.remove();
	go.run(result.instance);
}).catch((err) => {
	status.textContent = "{{.Title}} failed to load: " + err;
});
</script>
</body>
</html>
`))
)
