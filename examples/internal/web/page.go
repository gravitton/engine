package main

import (
	_ "embed"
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
	// blog is the address of the blog, whose style, switch between light and dark and icon the index
	// loads, so the two look the same and a theme chosen on one holds on the other.
	blog = "https://gravitton.github.io/blog/"
)

// indexStyle is the style of the cards of the index, over that of the blog.
//
//go:embed index.css
var indexStyle string

// writePages writes the index of the games at the root of the site and the page of each game in its
// directory.
func writePages(out string, games []game) error {
	sections := []section{
		{Title: "Tutorial", Steps: true, Games: gamesOfGroup(games, "tutorial")},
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

// section is a group of the games the index lists under its title, numbered where they are the steps
// of a ladder.
type section struct {
	Title string
	Steps bool
	Games []game
}

var (
	// indexPage is the index of the games, each a card of its picture, linked to its page, opened in
	// a new tab, and its code.
	indexPage = template.Must(template.New("index").Parse(`<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Gravitton engine – examples</title>
<meta name="description" content="Every example of the Gravitton engine, a 2D game engine in Go, running in the browser.">
<link rel="icon" type="image/svg+xml" href="` + blog + `images/favicon.svg">
<link rel="stylesheet" href="` + blog + `css/main.css">
<style>
` + indexStyle + `</style>
<script src="` + blog + `js/theme.js"></script>
</head>
<body>
<header class="site-header">
<a class="site-title" href="` + blog + `">
<svg class="logo" viewBox="16 11 72 82" aria-hidden="true" focusable="false">
<g class="logo-lines" fill="none" stroke-linejoin="round">
<polygon points="85.8,71.5 52.0,91.0 18.2,71.5 18.2,32.5 52.0,13.0 85.8,32.5" stroke-width="1.6" opacity="0.45"/>
<polygon points="80.6,68.5 52.0,85.0 23.4,68.5 23.4,35.5 52.0,19.0 80.6,35.5" stroke-width="2.0" opacity="0.65"/>
<polygon points="75.4,65.5 52.0,79.0 28.6,65.5 28.6,38.5 52.0,25.0 75.4,38.5" stroke-width="2.4" opacity="0.85"/>
<polygon points="70.2,62.5 52.0,73.0 33.8,62.5 33.8,41.5 52.0,31.0 70.2,41.5" stroke-width="3.0"/>
</g>
<polygon class="logo-mass" points="65.0,59.5 52.0,67.0 39.0,59.5 39.0,44.5 52.0,37.0 65.0,44.5"/>
</svg>
<span>Gravitton</span>
</a>
<nav>
<a href="` + blog + `">Blog</a>
<a href="./" aria-current="true">Engine</a>
<a href="https://github.com/gravitton">GitHub</a>
<button class="theme-toggle" type="button" aria-label="Switch between light and dark theme" hidden>
<svg class="icon-moon" viewBox="0 0 24 24" aria-hidden="true" focusable="false">
<path d="M20 14.5A8.5 8.5 0 0 1 9.5 4a8.5 8.5 0 1 0 10.5 10.5Z"/>
</svg>
<svg class="icon-sun" viewBox="0 0 24 24" aria-hidden="true" focusable="false">
<circle cx="12" cy="12" r="4"/>
<path d="M12 2.5v2M12 19.5v2M2.5 12h2M19.5 12h2M5.3 5.3l1.4 1.4M17.3 17.3l1.4 1.4M5.3 18.7l1.4-1.4M17.3 6.7l1.4-1.4"/>
</svg>
</button>
</nav>
</header>
<main>
<h1>Engine examples</h1>
<section class="intro">
<p>Every example of the <a href="https://github.com/gravitton/engine">engine</a>, running in the
browser. The tutorial is a ladder: each step adds one idea to the one before.</p>
</section>
{{range .}}
<h2>{{.Title}}</h2>
<ol class="games{{if .Steps}} steps{{end}}">
{{range .Games}}<li>
<a class="play" href="{{.Dir}}/" target="_blank">
<img src="{{.Dir}}/{{.Picture}}" alt="" width="640" height="360" loading="lazy">
<h3>{{.Title}}</h3>
</a>
<p>{{.Description}}</p>
<a class="code" href="{{.Source}}">Code</a>
</li>
{{end}}</ol>
{{end}}
</main>
<footer class="site-footer">
<p class="license">© Tomáš Novotný. Code MIT.</p>
</footer>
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
<style>
html, body { margin: 0; background: #181828; color: #e8e8f0; font: 16px/1.5 system-ui, sans-serif }
a { color: #5aaafa }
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
